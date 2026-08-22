package vault_test

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yuanyu90221/obsidian-agent-brain/internal/vault"
)

var graphifyIDPattern = regexp.MustCompile(`^[a-z0-9_]+$`)

func TestGraphifyNodeID_SanitizesToAllowedCharset(t *testing.T) {
	assert.Equal(t, "note_20260101_000001", vault.GraphifyNodeID("20260101-000001"))
}

func TestBuildGraphifyExtraction_EveryNoteProducesDocumentNode(t *testing.T) {
	a := newTestNoteWithID("vault/a.md", "20260101-000001", "A", "")
	b := newTestNoteWithID("vault/b.md", "20260101-000002", "B", "")
	notes := []*vault.Note{a, b}
	idx := vault.BuildIndex(notes)

	extraction := vault.BuildGraphifyExtraction(idx, notes)

	assert.Equal(t, []vault.GraphifyNode{
		{ID: "note_20260101_000001", Label: "A", FileType: "document", SourceFile: "vault/a.md"},
		{ID: "note_20260101_000002", Label: "B", FileType: "document", SourceFile: "vault/b.md"},
	}, extraction.Nodes)
	assert.Empty(t, extraction.Edges)
	assert.Empty(t, extraction.Hyperedges)
}

func TestBuildGraphifyExtraction_ResolvableLinkProducesReferencesEdge(t *testing.T) {
	target := newTestNoteWithID("vault/target.md", "20260101-000001", "Target Note", "")
	source := newTestNoteWithID("vault/source.md", "20260101-000002", "Source Note", "參考 [[Target Note]]。\n")
	notes := []*vault.Note{target, source}
	idx := vault.BuildIndex(notes)

	extraction := vault.BuildGraphifyExtraction(idx, notes)

	assert.Equal(t, []vault.GraphifyEdge{
		{
			Source:          "note_20260101_000002",
			Target:          "note_20260101_000001",
			Relation:        "references",
			Confidence:      "EXTRACTED",
			ConfidenceScore: 1.0,
			SourceFile:      "vault/source.md",
			Weight:          1.0,
		},
	}, extraction.Edges)
}

func TestBuildGraphifyExtraction_ChineseOnlyTitlesDoNotCollide(t *testing.T) {
	a := newTestNoteWithID("vault/30_Resources/零散想法一.md", "20260101-000001", "零散想法一", "")
	b := newTestNoteWithID("vault/30_Resources/零散想法二.md", "20260101-000002", "零散想法二", "")
	notes := []*vault.Note{a, b}
	idx := vault.BuildIndex(notes)

	extraction := vault.BuildGraphifyExtraction(idx, notes)

	assert.NotEqual(t, extraction.Nodes[0].ID, extraction.Nodes[1].ID)
}

func TestBuildGraphifyExtraction_UnresolvableLinkProducesNoEdge(t *testing.T) {
	source := newTestNoteWithID("vault/source.md", "20260101-000001", "Source Note", "參考 [[Missing Note]]。\n")
	notes := []*vault.Note{source}
	idx := vault.BuildIndex(notes)

	extraction := vault.BuildGraphifyExtraction(idx, notes)

	assert.Empty(t, extraction.Edges)
}

func TestBuildGraphifyExtraction_NodeIDsMatchGraphifyCharset(t *testing.T) {
	note := newTestNoteWithID("vault/10_Projects/My Note.md", "20260101-000001", "My Note", "")
	notes := []*vault.Note{note}
	idx := vault.BuildIndex(notes)

	extraction := vault.BuildGraphifyExtraction(idx, notes)

	for _, node := range extraction.Nodes {
		assert.Regexp(t, graphifyIDPattern, node.ID)
	}
}

func TestBuildGraphifyExtraction_EdgesOnlyReferenceExistingNodeIDs(t *testing.T) {
	target := newTestNoteWithID("vault/target.md", "20260101-000001", "Target Note", "")
	source := newTestNoteWithID("vault/source.md", "20260101-000002", "Source Note", "參考 [[Target Note]]。\n")
	notes := []*vault.Note{target, source}
	idx := vault.BuildIndex(notes)

	extraction := vault.BuildGraphifyExtraction(idx, notes)

	nodeIDs := make(map[string]bool, len(extraction.Nodes))
	for _, node := range extraction.Nodes {
		nodeIDs[node.ID] = true
	}
	for _, edge := range extraction.Edges {
		assert.True(t, nodeIDs[edge.Source])
		assert.True(t, nodeIDs[edge.Target])
	}
}
