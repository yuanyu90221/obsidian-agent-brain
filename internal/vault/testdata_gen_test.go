package vault_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// 決定性交叉引用規則：每篇筆記固定連結前一篇；每隔 crossLinkInterval 篇，
// 額外連結一篇距離固定偏移量（crossLinkOffset）之外、模擬跨區塊參照的筆記。
// 不使用 math/rand，確保同一個 n 每次呼叫都產生結構相同的 vault。
const (
	crossLinkInterval = 10
	crossLinkOffset   = 137
)

func syntheticNoteTitle(i int) string {
	return fmt.Sprintf("Synthetic Note %04d", i)
}

func syntheticNoteBody(i, n int) string {
	var links []string
	if i > 0 {
		links = append(links, syntheticNoteTitle(i-1))
	}
	if i%crossLinkInterval == 0 {
		if target := (i + crossLinkOffset) % n; target != i {
			links = append(links, syntheticNoteTitle(target))
		}
	}

	var b strings.Builder
	b.WriteString("Synthetic body for note ")
	b.WriteString(strconv.Itoa(i))
	b.WriteString("。\n")
	for _, link := range links {
		b.WriteString("參考 [[")
		b.WriteString(link)
		b.WriteString("]]。\n")
	}
	return b.String()
}

// generateSyntheticVault 於 dir 下產生 n 篇皆具備合法 Frontmatter 的 .md 筆記，
// 並以決定性規則在筆記之間建立 Wikilink 交叉引用，供 benchmark 與整合測試共用。
func generateSyntheticVault(dir string, n int) error {
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("20260101-%06d", i)
		title := syntheticNoteTitle(i)
		body := syntheticNoteBody(i, n)

		content := "---\n" +
			"id: " + id + "\n" +
			"title: " + title + "\n" +
			"date: 2026-01-01\n" +
			"type: resource\n" +
			"status: active\n" +
			"---\n\n" + body

		path := filepath.Join(dir, fmt.Sprintf("note-%04d.md", i))
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return err
		}
	}
	return nil
}
