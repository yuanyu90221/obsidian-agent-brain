package vault

import (
	"regexp"
	"strings"
)

// GraphifyExtraction 對應 graphify skill 的 extraction schema
// （即 graphify-out/.graphify_extract.json 的格式），讓 vault 的連結圖資料可以直接
// 餵給 graphify 既有的 build_from_json() -> cluster() -> to_json() 管線，取得社群偵測、
// 視覺化與 query/path/explain 等下游能力，而不需要 graphify 重新掃描 vault 原始檔案。
type GraphifyExtraction struct {
	Nodes        []GraphifyNode      `json:"nodes"`
	Edges        []GraphifyEdge      `json:"edges"`
	Hyperedges   []GraphifyHyperedge `json:"hyperedges"`
	InputTokens  int                 `json:"input_tokens"`
	OutputTokens int                 `json:"output_tokens"`
}

// GraphifyNode 對應 extraction schema 中的一個節點，欄位與 graphify 抽取子代理產出的
// JSON 完全一致；source_location/source_url/captured_at/author/contributor 皆為
// vault 筆記沒有對應資料的欄位，固定輸出 null。
type GraphifyNode struct {
	ID             string  `json:"id"`
	Label          string  `json:"label"`
	FileType       string  `json:"file_type"`
	SourceFile     string  `json:"source_file"`
	SourceLocation *string `json:"source_location"`
	SourceURL      *string `json:"source_url"`
	CapturedAt     *string `json:"captured_at"`
	Author         *string `json:"author"`
	Contributor    *string `json:"contributor"`
}

// GraphifyEdge 對應 extraction schema 中的一條邊。Wikilink 是筆記正文中明確寫出的連結，
// 對應 graphify 的 EXTRACTED 信心等級（confidence_score 固定 1.0），relation 固定為
// "references"。
type GraphifyEdge struct {
	Source          string  `json:"source"`
	Target          string  `json:"target"`
	Relation        string  `json:"relation"`
	Confidence      string  `json:"confidence"`
	ConfidenceScore float64 `json:"confidence_score"`
	SourceFile      string  `json:"source_file"`
	SourceLocation  *string `json:"source_location"`
	Weight          float64 `json:"weight"`
}

// GraphifyHyperedge 對應 extraction schema 的 hyperedges 欄位。BuildGraphifyExtraction
// 不會產生任何 hyperedge（vault 的雙向連結只有成對關係），保留此型別僅為符合 schema。
type GraphifyHyperedge struct {
	ID              string   `json:"id"`
	Label           string   `json:"label"`
	Nodes           []string `json:"nodes"`
	Relation        string   `json:"relation"`
	Confidence      string   `json:"confidence"`
	ConfidenceScore float64  `json:"confidence_score"`
	SourceFile      string   `json:"source_file"`
}

var graphifyIDDisallowed = regexp.MustCompile(`[^a-z0-9_]+`)

// GraphifyNodeID 依 graphify skill 的節點 ID 規則（僅允許 [a-z0-9_]）將筆記自身的
// Frontmatter ID（格式 YYYYMMDD-HHMMSS）轉成 graphify 可接受的節點 ID。
// 不以 FilePath 轉換：vault 中的筆記標題與檔名多為中文，去除非 ASCII 字元後
// 容易讓不同筆記的 ID 相撞（例如兩篇標題完全是中文的筆記都會被剝到只剩資料夾路徑）；
// Frontmatter ID 本身已是全庫唯一、全 ASCII 的主鍵（BuildGraph 也是以此欄位識別筆記），
// 轉換沒有資訊損失風險。
func GraphifyNodeID(frontmatterID string) string {
	sanitized := graphifyIDDisallowed.ReplaceAllString(strings.ToLower(frontmatterID), "_")
	return "note_" + strings.Trim(sanitized, "_")
}

// BuildGraphifyExtraction 將全庫筆記與連結關係轉換成 graphify skill 的 extraction schema：
// 每篇筆記對應一個 file_type: "document" 節點，每一筆可透過 idx.Resolve 解析的 Wikilink
// 對應一條 relation: "references" 的邊；無法解析的連結直接跳過，與 BuildGraph 行為一致。
// 不修改傳入的 idx、notes 或其中任何 *Note 的欄位，不進行任何檔案或網路 I/O。
func BuildGraphifyExtraction(idx *Index, notes []*Note) *GraphifyExtraction {
	extraction := &GraphifyExtraction{
		Nodes:      []GraphifyNode{},
		Edges:      []GraphifyEdge{},
		Hyperedges: []GraphifyHyperedge{},
	}

	graphifyIDs := make(map[string]string, len(notes))
	for _, note := range notes {
		graphifyIDs[note.Frontmatter.ID] = GraphifyNodeID(note.Frontmatter.ID)
	}

	for _, note := range notes {
		extraction.Nodes = append(extraction.Nodes, GraphifyNode{
			ID:         graphifyIDs[note.Frontmatter.ID],
			Label:      note.Frontmatter.Title,
			FileType:   "document",
			SourceFile: note.FilePath,
		})
	}

	for _, note := range notes {
		for _, target := range idx.Outbound[note] {
			resolved, ok := idx.Resolve(target)
			if !ok {
				continue
			}
			extraction.Edges = append(extraction.Edges, GraphifyEdge{
				Source:          graphifyIDs[note.Frontmatter.ID],
				Target:          graphifyIDs[resolved.Frontmatter.ID],
				Relation:        "references",
				Confidence:      "EXTRACTED",
				ConfidenceScore: 1.0,
				SourceFile:      note.FilePath,
				Weight:          1.0,
			})
		}
	}

	return extraction
}
