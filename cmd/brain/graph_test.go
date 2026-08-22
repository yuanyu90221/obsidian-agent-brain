package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yuanyu90221/obsidian-agent-brain/internal/vault"
)

func writeGraphFixtureNote(t *testing.T, dir, name, id, title, body string) {
	t.Helper()
	content := "---\nid: " + id + "\ntitle: " + title + "\n---\n" + body
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644))
}

func TestGraphCmd_JSONOutput_ValidJSONAndMatchesPlainText(t *testing.T) {
	dir := t.TempDir()
	writeGraphFixtureNote(t, dir, "target.md", "20260101-000000", "Target Note", "")
	writeGraphFixtureNote(t, dir, "source.md", "20260101-000001", "Source Note", "參考 [[Target Note]] 與 [[Missing Note]]。\n")
	writeGraphFixtureNote(t, dir, "lonely.md", "20260101-000002", "Lonely Note", "")

	jsonCmd := newGraphCmd(dir)
	require.NoError(t, jsonCmd.Flags().Set("json", "true"))
	var jsonOut bytes.Buffer
	jsonCmd.SetOut(&jsonOut)
	require.NoError(t, jsonCmd.RunE(jsonCmd, nil))

	var parsed graphJSONOutput
	require.NoError(t, json.Unmarshal(jsonOut.Bytes(), &parsed), "輸出應為合法 JSON，且 stdout 不應混雜其他文字")

	textCmd := newGraphCmd(dir)
	var textOut bytes.Buffer
	textCmd.SetOut(&textOut)
	require.NoError(t, textCmd.RunE(textCmd, nil))
	textOutput := textOut.String()

	assert.Equal(t, 3, parsed.NodeCount)
	assert.Equal(t, 1, parsed.EdgeCount)
	assert.Len(t, parsed.Nodes, 3)
	assert.Len(t, parsed.Edges, 1)

	assert.Equal(t, graphJSONEdge{Source: "20260101-000001", Target: "20260101-000000"}, parsed.Edges[0])

	nodeIDs := make(map[string]string)
	for _, node := range parsed.Nodes {
		nodeIDs[node.ID] = node.Label
	}
	assert.Equal(t, "Target Note", nodeIDs["20260101-000000"])
	assert.Equal(t, "Source Note", nodeIDs["20260101-000001"])
	assert.Equal(t, "Lonely Note", nodeIDs["20260101-000002"])

	assert.Contains(t, textOutput, "[20260101-000000] Target Note")
	assert.Contains(t, textOutput, "[20260101-000002] Lonely Note")
	assert.Contains(t, textOutput, "20260101-000001 -> 20260101-000000")
	assert.Contains(t, textOutput, "共 3 個節點，1 條邊")
}

func TestGraphCmd_EdgesOnlyReferenceExistingNodeIDs(t *testing.T) {
	dir := t.TempDir()
	writeGraphFixtureNote(t, dir, "target.md", "20260101-000000", "Target Note", "")
	writeGraphFixtureNote(t, dir, "source.md", "20260101-000001", "Source Note", "參考 [[Target Note]]。\n")

	cmd := newGraphCmd(dir)
	require.NoError(t, cmd.Flags().Set("json", "true"))
	var out bytes.Buffer
	cmd.SetOut(&out)
	require.NoError(t, cmd.RunE(cmd, nil))

	var parsed graphJSONOutput
	require.NoError(t, json.Unmarshal(out.Bytes(), &parsed))

	nodeIDs := make(map[string]bool)
	for _, node := range parsed.Nodes {
		nodeIDs[node.ID] = true
	}
	for _, edge := range parsed.Edges {
		assert.True(t, nodeIDs[edge.Source])
		assert.True(t, nodeIDs[edge.Target])
	}
}

func TestGraphCmd_GraphifyOutput_ValidJSONMatchesExtractionSchema(t *testing.T) {
	dir := t.TempDir()
	writeGraphFixtureNote(t, dir, "target.md", "20260101-000000", "Target Note", "")
	writeGraphFixtureNote(t, dir, "source.md", "20260101-000001", "Source Note", "參考 [[Target Note]] 與 [[Missing Note]]。\n")

	cmd := newGraphCmd(dir)
	require.NoError(t, cmd.Flags().Set("graphify", "true"))
	var out bytes.Buffer
	cmd.SetOut(&out)
	require.NoError(t, cmd.RunE(cmd, nil))

	var parsed vault.GraphifyExtraction
	require.NoError(t, json.Unmarshal(out.Bytes(), &parsed), "輸出應為合法 JSON，且 stdout 不應混雜其他文字")

	assert.Len(t, parsed.Nodes, 2)
	assert.Len(t, parsed.Edges, 1)
	assert.NotNil(t, parsed.Hyperedges)

	for _, node := range parsed.Nodes {
		assert.Equal(t, "document", node.FileType)
		assert.Regexp(t, `^[a-z0-9_]+$`, node.ID)
	}

	edge := parsed.Edges[0]
	assert.Equal(t, "references", edge.Relation)
	assert.Equal(t, "EXTRACTED", edge.Confidence)
	assert.Equal(t, 1.0, edge.ConfidenceScore)
}

func TestGraphCmd_BrokenLinkStillExitsZero(t *testing.T) {
	dir := t.TempDir()
	writeGraphFixtureNote(t, dir, "source.md", "20260101-000000", "Source Note", "參考 [[Missing Note]]。\n")

	cmd := newGraphCmd(dir)
	var out bytes.Buffer
	cmd.SetOut(&out)

	err := cmd.RunE(cmd, nil)

	assert.NoError(t, err)
	assert.Contains(t, out.String(), "共 1 個節點，0 條邊")
}
