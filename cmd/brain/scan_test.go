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

func writeScanFixtureNote(t *testing.T, dir, name, id, title, noteType, status, body string) {
	t.Helper()
	content := "---\nid: " + id + "\ntitle: " + title + "\ntype: " + noteType + "\nstatus: " + status + "\n---\n" + body
	err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644)
	require.NoError(t, err)
}

func TestScanCmd_JSONOutput_ValidJSONAndMatchesPlainText(t *testing.T) {
	dir := t.TempDir()
	writeScanFixtureNote(t, dir, "note1.md", "20260101-000000", "Note One", "atomic-note", "seed", "內文一")
	writeScanFixtureNote(t, dir, "note2.md", "20260101-000001", "Note Two", "adr", "evergreen", "內文二")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "broken.md"), []byte("沒有 frontmatter"), 0o644))

	jsonCmd := newScanCmd(dir)
	require.NoError(t, jsonCmd.Flags().Set("json", "true"))
	var jsonOut bytes.Buffer
	jsonCmd.SetOut(&jsonOut)
	require.NoError(t, jsonCmd.RunE(jsonCmd, nil))

	var parsed scanJSONOutput
	require.NoError(t, json.Unmarshal(jsonOut.Bytes(), &parsed), "輸出應為合法 JSON，且 stdout 不應混雜其他文字")

	textCmd := newScanCmd(dir)
	var textOut bytes.Buffer
	textCmd.SetOut(&textOut)
	require.NoError(t, textCmd.RunE(textCmd, nil))
	textOutput := textOut.String()

	assert.Equal(t, 2, parsed.NoteCount)
	assert.Equal(t, 1, parsed.ErrorCount)
	assert.Len(t, parsed.Notes, 2)
	assert.Len(t, parsed.Errors, 1)

	var noteOne, noteTwo *scanJSONNote
	for i := range parsed.Notes {
		switch parsed.Notes[i].ID {
		case "20260101-000000":
			noteOne = &parsed.Notes[i]
		case "20260101-000001":
			noteTwo = &parsed.Notes[i]
		}
	}
	require.NotNil(t, noteOne)
	require.NotNil(t, noteTwo)

	assert.Equal(t, "Note One", noteOne.Title)
	assert.Equal(t, "atomic-note", noteOne.Type)
	assert.Equal(t, "seed", noteOne.Status)
	assert.Equal(t, filepath.Join(dir, "note1.md"), noteOne.Path)
	assert.Contains(t, textOutput, "- [20260101-000000] Note One (atomic-note/seed)")

	assert.Equal(t, "Note Two", noteTwo.Title)
	assert.Equal(t, "adr", noteTwo.Type)
	assert.Equal(t, "evergreen", noteTwo.Status)
	assert.Contains(t, textOutput, "- [20260101-000001] Note Two (adr/evergreen)")

	assert.Contains(t, parsed.Errors[0].Path, "broken.md")
	assert.NotEmpty(t, parsed.Errors[0].Message)

	assert.Contains(t, textOutput, "共 2 篇筆記，1 筆解析失敗")
}

func TestScanCmd_PlainTextOutput_Unchanged(t *testing.T) {
	dir := t.TempDir()
	writeScanFixtureNote(t, dir, "note1.md", "20260101-000000", "Note One", "atomic-note", "seed", "內文一")

	cmd := newScanCmd(dir)
	var out bytes.Buffer
	cmd.SetOut(&out)
	require.NoError(t, cmd.RunE(cmd, nil))

	assert.Equal(t, "- [20260101-000000] Note One (atomic-note/seed)\n共 1 篇筆記，0 筆解析失敗\n", out.String())
}
