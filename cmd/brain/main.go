package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/yuanyu90221/obsidian-agent-brain/internal/capture"
	"github.com/yuanyu90221/obsidian-agent-brain/internal/vault"
)

const vaultRoot = "vault"

// scanJSONOutput 是 `scan --json` 的輸出結構，欄位對應純文字模式逐行列出的同一批資料。
type scanJSONOutput struct {
	Notes      []scanJSONNote  `json:"notes"`
	Errors     []scanJSONError `json:"errors"`
	NoteCount  int             `json:"noteCount"`
	ErrorCount int             `json:"errorCount"`
}

type scanJSONNote struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Type   string `json:"type"`
	Status string `json:"status"`
	Path   string `json:"path"`
}

type scanJSONError struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

// healthJSONOutput 是 `health --json` 的輸出結構，欄位對應純文字模式的孤立筆記清單、斷鏈清單、解析失敗清單與統計數字。
type healthJSONOutput struct {
	OrphanNotes     []healthJSONOrphanNote `json:"orphanNotes"`
	BrokenLinks     []healthJSONBrokenLink `json:"brokenLinks"`
	Errors          []scanJSONError        `json:"errors"`
	OrphanCount     int                    `json:"orphanCount"`
	BrokenLinkCount int                    `json:"brokenLinkCount"`
}

type healthJSONOrphanNote struct {
	Title string `json:"title"`
	Path  string `json:"path"`
}

type healthJSONBrokenLink struct {
	Source string `json:"source"`
	Target string `json:"target"`
}

// captureJSONOutput 是 `capture --json` 的輸出結構，對應純文字模式輸出的檔案路徑與 id。
type captureJSONOutput struct {
	Path string `json:"path"`
	ID   string `json:"id"`
}

// graphJSONOutput 是 `graph --json` 的輸出結構，欄位對應純文字模式列出的同一批節點與邊，供 Graphify 消費。
type graphJSONOutput struct {
	Nodes     []graphJSONNode `json:"nodes"`
	Edges     []graphJSONEdge `json:"edges"`
	NodeCount int             `json:"nodeCount"`
	EdgeCount int             `json:"edgeCount"`
}

type graphJSONNode struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type graphJSONEdge struct {
	Source string `json:"source"`
	Target string `json:"target"`
}

func writeJSON(w io.Writer, v interface{}) error {
	encoder := json.NewEncoder(w)
	return encoder.Encode(v)
}

func newScanCmd(root string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "scan",
		Short: "掃描 vault 目錄下所有筆記並輸出清單與統計",
		RunE: func(cmd *cobra.Command, args []string) error {
			notes, scanErrors, err := vault.Scan(root)
			if err != nil {
				return err
			}

			jsonOutput, _ := cmd.Flags().GetBool("json")
			if jsonOutput {
				return writeJSON(cmd.OutOrStdout(), buildScanJSONOutput(notes, scanErrors))
			}

			for _, note := range notes {
				fm := note.Frontmatter
				fmt.Fprintf(cmd.OutOrStdout(), "- [%s] %s (%s/%s)\n", fm.ID, fm.Title, fm.Type, fm.Status)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "共 %d 篇筆記，%d 筆解析失敗\n", len(notes), len(scanErrors))

			for _, scanErr := range scanErrors {
				fmt.Fprintf(cmd.OutOrStdout(), "  失敗：%s\n", scanErr.Error())
			}

			return nil
		},
	}
	cmd.Flags().Bool("json", false, "以 JSON 格式輸出結果")
	return cmd
}

func buildScanJSONOutput(notes []*vault.Note, scanErrors []vault.ScanError) scanJSONOutput {
	jsonNotes := make([]scanJSONNote, 0, len(notes))
	for _, note := range notes {
		fm := note.Frontmatter
		jsonNotes = append(jsonNotes, scanJSONNote{
			ID:     fm.ID,
			Title:  fm.Title,
			Type:   fm.Type,
			Status: fm.Status,
			Path:   note.FilePath,
		})
	}

	jsonErrors := make([]scanJSONError, 0, len(scanErrors))
	for _, scanErr := range scanErrors {
		jsonErrors = append(jsonErrors, scanJSONError{
			Path:    scanErr.FilePath,
			Message: scanErr.Err.Error(),
		})
	}

	return scanJSONOutput{
		Notes:      jsonNotes,
		Errors:     jsonErrors,
		NoteCount:  len(notes),
		ErrorCount: len(scanErrors),
	}
}

func newHealthCmd(root string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "health",
		Short: "偵測 vault 中的孤立筆記與斷鏈",
		RunE: func(cmd *cobra.Command, args []string) error {
			notes, scanErrors, err := vault.Scan(root)
			if err != nil {
				return err
			}

			idx := vault.BuildIndex(notes)
			report := vault.RunHealthCheck(idx)

			jsonOutput, _ := cmd.Flags().GetBool("json")
			if jsonOutput {
				if err := writeJSON(cmd.OutOrStdout(), buildHealthJSONOutput(report, scanErrors)); err != nil {
					return err
				}
			} else {
				fmt.Fprintln(cmd.OutOrStdout(), "孤立筆記：")
				for _, note := range report.OrphanNotes {
					fmt.Fprintf(cmd.OutOrStdout(), "- %s (%s)\n", note.Frontmatter.Title, note.FilePath)
				}

				fmt.Fprintln(cmd.OutOrStdout(), "斷鏈：")
				for _, link := range report.BrokenLinks {
					fmt.Fprintf(cmd.OutOrStdout(), "- %s -> %s\n", link.Source.Frontmatter.Title, link.Target)
				}

				fmt.Fprintf(cmd.OutOrStdout(), "共 %d 篇孤立筆記，%d 筆斷鏈\n", len(report.OrphanNotes), len(report.BrokenLinks))

				for _, scanErr := range scanErrors {
					fmt.Fprintf(cmd.OutOrStdout(), "  解析失敗：%s\n", scanErr.Error())
				}
			}

			if report.HasBrokenLinks() {
				return fmt.Errorf("偵測到 %d 筆斷鏈", len(report.BrokenLinks))
			}

			return nil
		},
	}
	cmd.Flags().Bool("json", false, "以 JSON 格式輸出結果")
	return cmd
}

func buildHealthJSONOutput(report *vault.HealthReport, scanErrors []vault.ScanError) healthJSONOutput {
	orphanNotes := make([]healthJSONOrphanNote, 0, len(report.OrphanNotes))
	for _, note := range report.OrphanNotes {
		orphanNotes = append(orphanNotes, healthJSONOrphanNote{
			Title: note.Frontmatter.Title,
			Path:  note.FilePath,
		})
	}

	brokenLinks := make([]healthJSONBrokenLink, 0, len(report.BrokenLinks))
	for _, link := range report.BrokenLinks {
		brokenLinks = append(brokenLinks, healthJSONBrokenLink{
			Source: link.Source.Frontmatter.Title,
			Target: link.Target,
		})
	}

	jsonErrors := make([]scanJSONError, 0, len(scanErrors))
	for _, scanErr := range scanErrors {
		jsonErrors = append(jsonErrors, scanJSONError{
			Path:    scanErr.FilePath,
			Message: scanErr.Err.Error(),
		})
	}

	return healthJSONOutput{
		OrphanNotes:     orphanNotes,
		BrokenLinks:     brokenLinks,
		Errors:          jsonErrors,
		OrphanCount:     len(report.OrphanNotes),
		BrokenLinkCount: len(report.BrokenLinks),
	}
}

func newGraphCmd(root string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "graph",
		Short: "產出全庫連結圖資料，供 Graphify 等工具消費",
		RunE: func(cmd *cobra.Command, args []string) error {
			notes, _, err := vault.Scan(root)
			if err != nil {
				return err
			}

			idx := vault.BuildIndex(notes)

			graphifyOutput, _ := cmd.Flags().GetBool("graphify")
			if graphifyOutput {
				return writeJSON(cmd.OutOrStdout(), vault.BuildGraphifyExtraction(idx, notes))
			}

			graph := vault.BuildGraph(idx, notes)

			jsonOutput, _ := cmd.Flags().GetBool("json")
			if jsonOutput {
				return writeJSON(cmd.OutOrStdout(), buildGraphJSONOutput(graph))
			}

			for _, node := range graph.Nodes {
				fmt.Fprintf(cmd.OutOrStdout(), "- [%s] %s\n", node.ID, node.Label)
			}

			for _, edge := range graph.Edges {
				fmt.Fprintf(cmd.OutOrStdout(), "%s -> %s\n", edge.Source, edge.Target)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "共 %d 個節點，%d 條邊\n", len(graph.Nodes), len(graph.Edges))

			return nil
		},
	}
	cmd.Flags().Bool("json", false, "以 JSON 格式輸出結果")
	cmd.Flags().Bool("graphify", false, "輸出符合 graphify skill extraction schema 的 JSON，可直接存成 graphify-out/.graphify_extract.json 匯入 graphify 管線")
	return cmd
}

func buildGraphJSONOutput(graph *vault.Graph) graphJSONOutput {
	nodes := make([]graphJSONNode, 0, len(graph.Nodes))
	for _, node := range graph.Nodes {
		nodes = append(nodes, graphJSONNode{ID: node.ID, Label: node.Label})
	}

	edges := make([]graphJSONEdge, 0, len(graph.Edges))
	for _, edge := range graph.Edges {
		edges = append(edges, graphJSONEdge{Source: edge.Source, Target: edge.Target})
	}

	return graphJSONOutput{
		Nodes:     nodes,
		Edges:     edges,
		NodeCount: len(nodes),
		EdgeCount: len(edges),
	}
}

func newCaptureCmd(root string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "capture <content...>",
		Short: "把一段文字快速捕捉為 00_Inbox 底下的一篇筆記",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			content := strings.Join(args, " ")

			note, err := capture.BuildNote(content, time.Now())
			if err != nil {
				return err
			}

			path, err := capture.Write(root, note)
			if err != nil {
				return err
			}

			jsonOutput, _ := cmd.Flags().GetBool("json")
			if jsonOutput {
				return writeJSON(cmd.OutOrStdout(), captureJSONOutput{
					Path: path,
					ID:   note.Frontmatter.ID,
				})
			}

			fmt.Fprintf(cmd.OutOrStdout(), "已捕捉筆記：%s（id: %s）\n", path, note.Frontmatter.ID)
			return nil
		},
	}
	cmd.Flags().Bool("json", false, "以 JSON 格式輸出結果")
	return cmd
}

func main() {
	rootCmd := &cobra.Command{
		Use:   "brain",
		Short: "obsidian-agent-brain 的核心 CLI",
	}

	rootCmd.AddCommand(newScanCmd(vaultRoot))
	rootCmd.AddCommand(newCaptureCmd(vaultRoot))
	rootCmd.AddCommand(newHealthCmd(vaultRoot))
	rootCmd.AddCommand(newGraphCmd(vaultRoot))

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
