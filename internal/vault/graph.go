package vault

// GraphNode 代表圖中一個節點，對應一篇筆記。
type GraphNode struct {
	ID    string
	Label string
}

// GraphEdge 代表圖中一條有向邊，對應一筆已解析的 Wikilink。
type GraphEdge struct {
	Source string
	Target string
}

// Graph 是全庫筆記連結關係的圖表示，供 Graphify 等外部工具消費。
type Graph struct {
	Nodes []GraphNode
	Edges []GraphEdge
}

// BuildGraph 依 idx 與 notes 建構一份 *Graph：每篇筆記對應一個節點（含沒有任何連結的孤立筆記），
// 每一筆可透過 idx.Resolve 解析的 outbound 連結對應一條邊；無法解析的連結直接跳過，不記錄額外錯誤。
// BuildGraph 不修改傳入的 idx、notes 或其中任何 *Note 的欄位，不進行任何檔案或網路 I/O。
func BuildGraph(idx *Index, notes []*Note) *Graph {
	graph := &Graph{}

	for _, note := range notes {
		graph.Nodes = append(graph.Nodes, GraphNode{
			ID:    note.Frontmatter.ID,
			Label: note.Frontmatter.Title,
		})
	}

	for _, note := range notes {
		for _, target := range idx.Outbound[note] {
			resolved, ok := idx.Resolve(target)
			if !ok {
				continue
			}
			graph.Edges = append(graph.Edges, GraphEdge{
				Source: note.Frontmatter.ID,
				Target: resolved.Frontmatter.ID,
			})
		}
	}

	return graph
}
