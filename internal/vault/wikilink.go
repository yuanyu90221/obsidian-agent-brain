package vault

import (
	"regexp"
	"strings"

	"github.com/yuin/goldmark/ast"
)

var wikilinkPattern = regexp.MustCompile(`\[\[([^\]]+)\]\]`)

// ExtractWikilinks 走訪傳入的 AST 節點樹，跳過程式碼區塊與行內程式碼節點，
// 從其餘文字節點中抓取 [[Target]] 或 [[Target|Alias]] 格式的 Wikilink，
// 回傳去除重複、依第一次出現順序排列的 Target 清單。
//
// goldmark 的行內 parser 會因為連結語法的判斷邏輯，把連續的文字在 "[" 字元處
// 拆成多個相鄰的 *ast.Text 兄弟節點（即使最終沒有形成合法連結），因此不能逐一對
// 單一 Text 節點的內容做正則比對，必須先把同一層級中連續出現的 Text 節點內容
// 串接起來，再整段做比對；遇到非 Text 的兄弟節點（例如 CodeSpan、Emphasis）時
// 就把目前累積的內容比對完並清空，避免跨節點誤接。
func ExtractWikilinks(root ast.Node, source []byte) []string {
	var targets []string
	seen := make(map[string]struct{})
	var buf strings.Builder

	flush := func() {
		if buf.Len() == 0 {
			return
		}
		for _, match := range wikilinkPattern.FindAllStringSubmatch(buf.String(), -1) {
			target := parseWikilinkTarget(match[1])
			if _, exists := seen[target]; exists {
				continue
			}
			seen[target] = struct{}{}
			targets = append(targets, target)
		}
		buf.Reset()
	}

	var visit func(n ast.Node)
	visit = func(n ast.Node) {
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			switch c.Kind() {
			case ast.KindFencedCodeBlock, ast.KindCodeBlock, ast.KindCodeSpan:
				flush()
				continue
			}

			if textNode, ok := c.(*ast.Text); ok {
				buf.Write(textNode.Segment.Value(source))
				continue
			}

			flush()
			visit(c)
		}
		flush()
	}

	visit(root)
	return targets
}

// parseWikilinkTarget 從 [[Target]] 或 [[Target|Alias]] 的括號內容中取出 Target 部分。
func parseWikilinkTarget(inner string) string {
	target, _, found := strings.Cut(inner, "|")
	if !found {
		return strings.TrimSpace(inner)
	}
	return strings.TrimSpace(target)
}
