package vault

import "sort"

// HealthReport 彙整全庫健康檢查結果：孤立筆記與斷鏈。
type HealthReport struct {
	// OrphanNotes 是完全沒有連結進出的筆記，依 Frontmatter.Title 排序。
	OrphanNotes []*Note
	// BrokenLinks 重用 idx.Unresolved 的內容，依來源筆記 Title 再依 Target 排序。
	BrokenLinks []UnresolvedLink
}

// HasBrokenLinks 回報是否存在任何斷鏈，供 CLI 判斷輸出與結束碼。
func (r *HealthReport) HasBrokenLinks() bool {
	return len(r.BrokenLinks) > 0
}

// RunHealthCheck 依 idx 判定孤立筆記與斷鏈，回傳一份決定性排序的健康檢查報告。
// RunHealthCheck 不修改傳入的 idx 或其中任何 *Note/UnresolvedLink 的欄位，不進行任何 I/O。
func RunHealthCheck(idx *Index) *HealthReport {
	report := &HealthReport{
		BrokenLinks: append([]UnresolvedLink{}, idx.Unresolved...),
	}

	for note := range idx.Outbound {
		if len(idx.Outbound[note]) == 0 && len(idx.Inbound[note]) == 0 {
			report.OrphanNotes = append(report.OrphanNotes, note)
		}
	}

	sort.Slice(report.OrphanNotes, func(i, j int) bool {
		return report.OrphanNotes[i].Frontmatter.Title < report.OrphanNotes[j].Frontmatter.Title
	})

	sort.Slice(report.BrokenLinks, func(i, j int) bool {
		a, b := report.BrokenLinks[i], report.BrokenLinks[j]
		if a.Source.Frontmatter.Title != b.Source.Frontmatter.Title {
			return a.Source.Frontmatter.Title < b.Source.Frontmatter.Title
		}
		return a.Target < b.Target
	})

	return report
}
