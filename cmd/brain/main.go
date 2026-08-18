package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/yuanyu90221/obsidian-agent-brain/internal/capture"
	"github.com/yuanyu90221/obsidian-agent-brain/internal/vault"
)

const vaultRoot = "vault"

func newScanCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "scan",
		Short: "掃描 vault 目錄下所有筆記並輸出清單與統計",
		RunE: func(cmd *cobra.Command, args []string) error {
			notes, scanErrors, err := vault.Scan(vaultRoot)
			if err != nil {
				return err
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
}

func newHealthCmd(root string) *cobra.Command {
	return &cobra.Command{
		Use:   "health",
		Short: "偵測 vault 中的孤立筆記與斷鏈",
		RunE: func(cmd *cobra.Command, args []string) error {
			notes, scanErrors, err := vault.Scan(root)
			if err != nil {
				return err
			}

			idx := vault.BuildIndex(notes)
			report := vault.RunHealthCheck(idx)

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

			if report.HasBrokenLinks() {
				return fmt.Errorf("偵測到 %d 筆斷鏈", len(report.BrokenLinks))
			}

			return nil
		},
	}
}

func newCaptureCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "capture <content...>",
		Short: "把一段文字快速捕捉為 00_Inbox 底下的一篇筆記",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			content := strings.Join(args, " ")

			note, err := capture.BuildNote(content, time.Now())
			if err != nil {
				return err
			}

			path, err := capture.Write(vaultRoot, note)
			if err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "已捕捉筆記：%s（id: %s）\n", path, note.Frontmatter.ID)
			return nil
		},
	}
}

func main() {
	rootCmd := &cobra.Command{
		Use:   "brain",
		Short: "obsidian-agent-brain 的核心 CLI",
	}

	rootCmd.AddCommand(newScanCmd())
	rootCmd.AddCommand(newCaptureCmd())
	rootCmd.AddCommand(newHealthCmd(vaultRoot))

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
