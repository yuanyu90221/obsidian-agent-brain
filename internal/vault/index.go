package vault

// UnresolvedLink 記錄一筆無法解析到任何筆記的 outbound 連結。
type UnresolvedLink struct {
	Source *Note
	Target string
}

// AliasConflict 記錄一筆重複的 Title/Alias 字串衝突。
type AliasConflict struct {
	Key        string
	WinnerNote *Note
	LoserNote  *Note
}

// Index 是全庫筆記關係的記憶體索引，由 BuildIndex 建構。
type Index struct {
	byTitleOrAlias map[string]*Note
	Outbound       map[*Note][]string
	Inbound        map[*Note][]*Note
	Tags           map[string][]*Note
	Unresolved     []UnresolvedLink
	Conflicts      []AliasConflict
}

// BuildIndex 依 notes 切片順序，建立標題/別名查找表、標籤查找表與 outbound/inbound 連結圖。
// BuildIndex 不修改傳入的 notes 切片或其中任何 *Note 的欄位。
//
// 建構分為兩階段：第一階段先走訪所有筆記建立標題/別名查找表與標籤查找表，
// 第二階段才走訪每篇筆記的 Wikilink 並嘗試解析，避免筆記在切片中位置較晚時，
// 尚未建好查找表就誤判成 unresolved。
func BuildIndex(notes []*Note) *Index {
	idx := &Index{
		byTitleOrAlias: make(map[string]*Note),
		Outbound:       make(map[*Note][]string),
		Inbound:        make(map[*Note][]*Note),
		Tags:           make(map[string][]*Note),
	}

	for _, note := range notes {
		idx.Inbound[note] = []*Note{}
		idx.indexTitleAndAliases(note)
		idx.indexTags(note)
	}

	for _, note := range notes {
		targets := ExtractWikilinks(note.BodyAST, note.BodySource)
		idx.Outbound[note] = targets

		for _, target := range targets {
			resolved, ok := idx.Resolve(target)
			if !ok {
				idx.Unresolved = append(idx.Unresolved, UnresolvedLink{Source: note, Target: target})
				continue
			}
			idx.Inbound[resolved] = append(idx.Inbound[resolved], note)
		}
	}

	return idx
}

// Resolve 依標題或別名字串查詢對應筆記。
func (idx *Index) Resolve(target string) (*Note, bool) {
	note, ok := idx.byTitleOrAlias[target]
	return note, ok
}

func (idx *Index) indexTitleAndAliases(note *Note) {
	keys := append([]string{note.Frontmatter.Title}, note.Frontmatter.Aliases...)
	seen := make(map[string]struct{}, len(keys))

	for _, key := range keys {
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}

		existing, exists := idx.byTitleOrAlias[key]
		if !exists {
			idx.byTitleOrAlias[key] = note
			continue
		}
		idx.Conflicts = append(idx.Conflicts, AliasConflict{
			Key:        key,
			WinnerNote: existing,
			LoserNote:  note,
		})
	}
}

func (idx *Index) indexTags(note *Note) {
	seen := make(map[string]struct{}, len(note.Frontmatter.Tags))
	for _, tag := range note.Frontmatter.Tags {
		if _, dup := seen[tag]; dup {
			continue
		}
		seen[tag] = struct{}{}
		idx.Tags[tag] = append(idx.Tags[tag], note)
	}
}
