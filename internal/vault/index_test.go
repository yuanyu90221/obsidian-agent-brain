package vault_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yuanyu90221/obsidian-agent-brain/internal/vault"
)

func newTestNote(filePath, title string, aliases, tags []string, body string) *vault.Note {
	source := []byte(body)
	return &vault.Note{
		FilePath: filePath,
		Frontmatter: vault.Frontmatter{
			Title:   title,
			Aliases: aliases,
			Tags:    tags,
		},
		Body:       body,
		BodyAST:    vault.ParseBodyAST(source),
		BodySource: source,
	}
}

func TestBuildIndex_ResolveByTitle(t *testing.T) {
	target := newTestNote("target.md", "Target Note", nil, nil, "")
	notes := []*vault.Note{target}

	idx := vault.BuildIndex(notes)
	resolved, ok := idx.Resolve("Target Note")

	assert.True(t, ok)
	assert.Same(t, target, resolved)
}

func TestBuildIndex_ResolveByAlias(t *testing.T) {
	target := newTestNote("target.md", "Target Note", []string{"TN"}, nil, "")
	notes := []*vault.Note{target}

	idx := vault.BuildIndex(notes)
	resolved, ok := idx.Resolve("TN")

	assert.True(t, ok)
	assert.Same(t, target, resolved)
}

func TestBuildIndex_ResolveNoMatch(t *testing.T) {
	notes := []*vault.Note{newTestNote("a.md", "A", nil, nil, "")}

	idx := vault.BuildIndex(notes)
	resolved, ok := idx.Resolve("Nonexistent")

	assert.False(t, ok)
	assert.Nil(t, resolved)
}

func TestBuildIndex_DuplicateTitleFirstOccurrenceWins(t *testing.T) {
	winner := newTestNote("winner.md", "Duplicate", nil, nil, "")
	loser := newTestNote("loser.md", "Duplicate", nil, nil, "")
	notes := []*vault.Note{winner, loser}

	idx := vault.BuildIndex(notes)
	resolved, ok := idx.Resolve("Duplicate")

	assert.True(t, ok)
	assert.Same(t, winner, resolved)
	assert.Equal(t, []vault.AliasConflict{
		{Key: "Duplicate", WinnerNote: winner, LoserNote: loser},
	}, idx.Conflicts)
}

func TestBuildIndex_AliasConflictsWithAnotherNoteTitle(t *testing.T) {
	winner := newTestNote("winner.md", "Shared", nil, nil, "")
	loser := newTestNote("loser.md", "Other Title", []string{"Shared"}, nil, "")
	notes := []*vault.Note{winner, loser}

	idx := vault.BuildIndex(notes)
	resolved, ok := idx.Resolve("Shared")

	assert.True(t, ok)
	assert.Same(t, winner, resolved)
	assert.Equal(t, []vault.AliasConflict{
		{Key: "Shared", WinnerNote: winner, LoserNote: loser},
	}, idx.Conflicts)
}

func TestBuildIndex_TagLookupReturnsAllReferencingNotes(t *testing.T) {
	a := newTestNote("a.md", "A", nil, []string{"golang"}, "")
	b := newTestNote("b.md", "B", nil, []string{"golang"}, "")
	notes := []*vault.Note{a, b}

	idx := vault.BuildIndex(notes)

	assert.ElementsMatch(t, []*vault.Note{a, b}, idx.Tags["golang"])
}

func TestBuildIndex_UnusedTagAbsentOrEmpty(t *testing.T) {
	notes := []*vault.Note{newTestNote("a.md", "A", nil, []string{"golang"}, "")}

	idx := vault.BuildIndex(notes)

	assert.Empty(t, idx.Tags["unused"])
}

func TestBuildIndex_ResolvedOutboundCreatesInboundRelation(t *testing.T) {
	target := newTestNote("target.md", "Target Note", nil, nil, "")
	source := newTestNote("source.md", "Source Note", nil, nil, "參考 [[Target Note]]。\n")
	notes := []*vault.Note{target, source}

	idx := vault.BuildIndex(notes)

	assert.Equal(t, []string{"Target Note"}, idx.Outbound[source])
	assert.Equal(t, []*vault.Note{source}, idx.Inbound[target])
}

func TestBuildIndex_UnresolvedOutboundRecordedWithoutAffectingInbound(t *testing.T) {
	source := newTestNote("source.md", "Source Note", nil, nil, "參考 [[Missing Note]]。\n")
	notes := []*vault.Note{source}

	idx := vault.BuildIndex(notes)

	assert.Equal(t, []string{"Missing Note"}, idx.Outbound[source])
	assert.Equal(t, []vault.UnresolvedLink{
		{Source: source, Target: "Missing Note"},
	}, idx.Unresolved)
	assert.Empty(t, idx.Inbound[source])
}

func TestBuildIndex_UnreferencedNoteHasEmptyInboundEntry(t *testing.T) {
	lonely := newTestNote("lonely.md", "Lonely Note", nil, nil, "")
	notes := []*vault.Note{lonely}

	idx := vault.BuildIndex(notes)

	inbound, exists := idx.Inbound[lonely]
	assert.True(t, exists)
	assert.Empty(t, inbound)
}

func TestBuildIndex_DoesNotMutateInputNotes(t *testing.T) {
	target := newTestNote("target.md", "Target Note", []string{"TN"}, []string{"golang"}, "")
	source := newTestNote("source.md", "Source Note", nil, nil, "參考 [[Target Note]]。\n")
	notes := []*vault.Note{target, source}

	before := []vault.Note{*target, *source}

	vault.BuildIndex(notes)

	assert.Equal(t, before[0], *target)
	assert.Equal(t, before[1], *source)
	assert.Same(t, target, notes[0])
	assert.Same(t, source, notes[1])
}
