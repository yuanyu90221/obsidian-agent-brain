package vault_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yuanyu90221/obsidian-agent-brain/internal/vault"
)

func newTestNoteWithID(filePath, id, title string, body string) *vault.Note {
	note := newTestNote(filePath, title, nil, nil, body)
	note.Frontmatter.ID = id
	return note
}

func TestBuildGraph_EveryNoteProducesNode(t *testing.T) {
	a := newTestNoteWithID("a.md", "20260101-000001", "A", "")
	b := newTestNoteWithID("b.md", "20260101-000002", "B", "")
	notes := []*vault.Note{a, b}
	idx := vault.BuildIndex(notes)

	graph := vault.BuildGraph(idx, notes)

	assert.Equal(t, []vault.GraphNode{
		{ID: "20260101-000001", Label: "A"},
		{ID: "20260101-000002", Label: "B"},
	}, graph.Nodes)
}

func TestBuildGraph_OrphanNoteStillProducesNode(t *testing.T) {
	lonely := newTestNoteWithID("lonely.md", "20260101-000001", "Lonely", "")
	notes := []*vault.Note{lonely}
	idx := vault.BuildIndex(notes)

	graph := vault.BuildGraph(idx, notes)

	assert.Equal(t, []vault.GraphNode{{ID: "20260101-000001", Label: "Lonely"}}, graph.Nodes)
	assert.Empty(t, graph.Edges)
}

func TestBuildGraph_ResolvableLinkProducesEdge(t *testing.T) {
	target := newTestNoteWithID("target.md", "20260101-000001", "Target Note", "")
	source := newTestNoteWithID("source.md", "20260101-000002", "Source Note", "參考 [[Target Note]]。\n")
	notes := []*vault.Note{target, source}
	idx := vault.BuildIndex(notes)

	graph := vault.BuildGraph(idx, notes)

	assert.Equal(t, []vault.GraphEdge{
		{Source: "20260101-000002", Target: "20260101-000001"},
	}, graph.Edges)
}

func TestBuildGraph_UnresolvableLinkProducesNoEdgeAndDoesNotMutateUnresolved(t *testing.T) {
	source := newTestNoteWithID("source.md", "20260101-000001", "Source Note", "參考 [[Missing Note]]。\n")
	notes := []*vault.Note{source}
	idx := vault.BuildIndex(notes)
	beforeUnresolved := append([]vault.UnresolvedLink{}, idx.Unresolved...)

	graph := vault.BuildGraph(idx, notes)

	assert.Empty(t, graph.Edges)
	assert.Equal(t, beforeUnresolved, idx.Unresolved)
}

func TestBuildGraph_EdgeCountEqualsResolvableLinksOnly(t *testing.T) {
	target := newTestNoteWithID("target.md", "20260101-000001", "Target Note", "")
	source := newTestNoteWithID("source.md", "20260101-000002", "Source Note", "參考 [[Target Note]] 與 [[Missing Note]]。\n")
	notes := []*vault.Note{target, source}
	idx := vault.BuildIndex(notes)

	graph := vault.BuildGraph(idx, notes)

	assert.Len(t, graph.Edges, 1)
	assert.Equal(t, vault.GraphEdge{Source: "20260101-000002", Target: "20260101-000001"}, graph.Edges[0])
}

func TestBuildGraph_DoesNotMutateIndexOrNotes(t *testing.T) {
	target := newTestNoteWithID("target.md", "20260101-000001", "Target Note", "")
	source := newTestNoteWithID("source.md", "20260101-000002", "Source Note", "參考 [[Target Note]] 與 [[Missing Note]]。\n")
	notes := []*vault.Note{target, source}
	idx := vault.BuildIndex(notes)

	beforeOutbound := idx.Outbound[source]
	beforeInbound := idx.Inbound[target]
	beforeUnresolved := append([]vault.UnresolvedLink{}, idx.Unresolved...)
	beforeTarget := *target
	beforeSource := *source

	vault.BuildGraph(idx, notes)

	assert.Equal(t, beforeOutbound, idx.Outbound[source])
	assert.Equal(t, beforeInbound, idx.Inbound[target])
	assert.Equal(t, beforeUnresolved, idx.Unresolved)
	assert.Equal(t, beforeTarget, *target)
	assert.Equal(t, beforeSource, *source)
}
