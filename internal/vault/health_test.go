package vault_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yuanyu90221/obsidian-agent-brain/internal/vault"
)

func TestRunHealthCheck_FullyIsolatedNoteIsOrphan(t *testing.T) {
	lonely := newTestNote("lonely.md", "Lonely Note", nil, nil, "")
	idx := vault.BuildIndex([]*vault.Note{lonely})

	report := vault.RunHealthCheck(idx)

	assert.Equal(t, []*vault.Note{lonely}, report.OrphanNotes)
}

func TestRunHealthCheck_OutboundOnlyNoteIsNotOrphan(t *testing.T) {
	target := newTestNote("target.md", "Target Note", nil, nil, "")
	source := newTestNote("source.md", "Source Note", nil, nil, "參考 [[Target Note]]。\n")
	idx := vault.BuildIndex([]*vault.Note{target, source})

	report := vault.RunHealthCheck(idx)

	assert.NotContains(t, report.OrphanNotes, source)
}

func TestRunHealthCheck_InboundOnlyNoteIsNotOrphan(t *testing.T) {
	target := newTestNote("target.md", "Target Note", nil, nil, "")
	source := newTestNote("source.md", "Source Note", nil, nil, "參考 [[Target Note]]。\n")
	idx := vault.BuildIndex([]*vault.Note{target, source})

	report := vault.RunHealthCheck(idx)

	assert.NotContains(t, report.OrphanNotes, target)
}

func TestRunHealthCheck_NoteWithBothDirectionsIsNotOrphan(t *testing.T) {
	target := newTestNote("target.md", "Target Note", nil, nil, "參考 [[Source Note]]。\n")
	source := newTestNote("source.md", "Source Note", nil, nil, "參考 [[Target Note]]。\n")
	idx := vault.BuildIndex([]*vault.Note{target, source})

	report := vault.RunHealthCheck(idx)

	assert.Empty(t, report.OrphanNotes)
}

func TestRunHealthCheck_OrphanNotesSortedByTitle(t *testing.T) {
	b := newTestNote("b.md", "B Orphan", nil, nil, "")
	a := newTestNote("a.md", "A Orphan", nil, nil, "")
	idx := vault.BuildIndex([]*vault.Note{b, a})

	report := vault.RunHealthCheck(idx)

	assert.Equal(t, []*vault.Note{a, b}, report.OrphanNotes)
}

func TestRunHealthCheck_BrokenLinksMatchUnresolved(t *testing.T) {
	source := newTestNote("source.md", "Source Note", nil, nil, "參考 [[Missing Note]]。\n")
	idx := vault.BuildIndex([]*vault.Note{source})

	report := vault.RunHealthCheck(idx)

	assert.Equal(t, idx.Unresolved, report.BrokenLinks)
}

func TestRunHealthCheck_NoUnresolvedYieldsEmptyBrokenLinks(t *testing.T) {
	note := newTestNote("a.md", "A", nil, nil, "")
	idx := vault.BuildIndex([]*vault.Note{note})

	report := vault.RunHealthCheck(idx)

	assert.Empty(t, report.BrokenLinks)
}

func TestRunHealthCheck_BrokenLinksSortedBySourceTitleThenTarget(t *testing.T) {
	sourceB := newTestNote("b.md", "B Source", nil, nil, "參考 [[Missing Z]] 與 [[Missing A]]。\n")
	sourceA := newTestNote("a.md", "A Source", nil, nil, "參考 [[Missing M]]。\n")
	idx := vault.BuildIndex([]*vault.Note{sourceB, sourceA})

	report := vault.RunHealthCheck(idx)

	assert.Equal(t, []vault.UnresolvedLink{
		{Source: sourceA, Target: "Missing M"},
		{Source: sourceB, Target: "Missing A"},
		{Source: sourceB, Target: "Missing Z"},
	}, report.BrokenLinks)
}

func TestHealthReport_HasBrokenLinks(t *testing.T) {
	withBroken := &vault.HealthReport{BrokenLinks: []vault.UnresolvedLink{{Target: "X"}}}
	withoutBroken := &vault.HealthReport{}

	assert.True(t, withBroken.HasBrokenLinks())
	assert.False(t, withoutBroken.HasBrokenLinks())
}

func TestRunHealthCheck_DoesNotMutateIndex(t *testing.T) {
	target := newTestNote("target.md", "Target Note", nil, nil, "")
	source := newTestNote("source.md", "Source Note", nil, nil, "參考 [[Target Note]] 與 [[Missing Note]]。\n")
	idx := vault.BuildIndex([]*vault.Note{target, source})

	beforeOutbound := idx.Outbound[source]
	beforeInbound := idx.Inbound[target]
	beforeUnresolved := append([]vault.UnresolvedLink{}, idx.Unresolved...)

	vault.RunHealthCheck(idx)

	assert.Equal(t, beforeOutbound, idx.Outbound[source])
	assert.Equal(t, beforeInbound, idx.Inbound[target])
	assert.Equal(t, beforeUnresolved, idx.Unresolved)
}
