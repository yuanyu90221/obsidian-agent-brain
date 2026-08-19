package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeFixtureNote(t *testing.T, dir, name, title, body string) {
	t.Helper()
	content := "---\ntitle: " + title + "\n---\n" + body
	err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644)
	assert.NoError(t, err)
}

func TestHealthCmd_BrokenLinkExitsNonZero(t *testing.T) {
	dir := t.TempDir()
	writeFixtureNote(t, dir, "source.md", "Source Note", "參考 [[Missing Note]]。\n")

	cmd := newHealthCmd(dir)
	var out bytes.Buffer
	cmd.SetOut(&out)

	err := cmd.RunE(cmd, nil)

	assert.Error(t, err)
}

func TestHealthCmd_NoBrokenLinksExitsZeroEvenWithOrphan(t *testing.T) {
	dir := t.TempDir()
	writeFixtureNote(t, dir, "lonely.md", "Lonely Note", "")

	cmd := newHealthCmd(dir)
	var out bytes.Buffer
	cmd.SetOut(&out)

	err := cmd.RunE(cmd, nil)

	assert.NoError(t, err)
	assert.Contains(t, out.String(), "Lonely Note")
}

func TestHealthCmd_JSONOutput_MatchesPlainText(t *testing.T) {
	dir := t.TempDir()
	writeFixtureNote(t, dir, "lonely.md", "Lonely Note", "")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "invalid.md"), []byte("沒有 frontmatter"), 0o644))

	jsonCmd := newHealthCmd(dir)
	require.NoError(t, jsonCmd.Flags().Set("json", "true"))
	var jsonOut bytes.Buffer
	jsonCmd.SetOut(&jsonOut)
	err := jsonCmd.RunE(jsonCmd, nil)
	require.NoError(t, err)

	var parsed healthJSONOutput
	require.NoError(t, json.Unmarshal(jsonOut.Bytes(), &parsed), "輸出應為合法 JSON，且 stdout 不應混雜其他文字")

	textCmd := newHealthCmd(dir)
	var textOut bytes.Buffer
	textCmd.SetOut(&textOut)
	require.NoError(t, textCmd.RunE(textCmd, nil))
	textOutput := textOut.String()

	assert.Equal(t, 1, parsed.OrphanCount)
	assert.Equal(t, 0, parsed.BrokenLinkCount)
	require.Len(t, parsed.OrphanNotes, 1)
	assert.Equal(t, "Lonely Note", parsed.OrphanNotes[0].Title)
	assert.Equal(t, filepath.Join(dir, "lonely.md"), parsed.OrphanNotes[0].Path)
	assert.Empty(t, parsed.BrokenLinks)
	require.Len(t, parsed.Errors, 1)
	assert.Contains(t, parsed.Errors[0].Path, "invalid.md")

	assert.Contains(t, textOutput, "Lonely Note")
	assert.Contains(t, textOutput, "共 1 篇孤立筆記，0 筆斷鏈")
}

func TestHealthCmd_JSONOutput_BrokenLinkStillExitsNonZero(t *testing.T) {
	dir := t.TempDir()
	writeFixtureNote(t, dir, "source.md", "Source Note", "參考 [[Missing Note]]。\n")

	cmd := newHealthCmd(dir)
	require.NoError(t, cmd.Flags().Set("json", "true"))
	var out bytes.Buffer
	cmd.SetOut(&out)

	err := cmd.RunE(cmd, nil)

	assert.Error(t, err)

	var parsed healthJSONOutput
	require.NoError(t, json.Unmarshal(out.Bytes(), &parsed))
	assert.Equal(t, 1, parsed.BrokenLinkCount)
	require.Len(t, parsed.BrokenLinks, 1)
	assert.Equal(t, "Source Note", parsed.BrokenLinks[0].Source)
	assert.Equal(t, "Missing Note", parsed.BrokenLinks[0].Target)
}
