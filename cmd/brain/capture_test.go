package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCaptureCmd_JSONOutput_MatchesWrittenFile(t *testing.T) {
	dir := t.TempDir()
	cmd := newCaptureCmd(dir)
	require.NoError(t, cmd.Flags().Set("json", "true"))
	var out bytes.Buffer
	cmd.SetOut(&out)

	err := cmd.RunE(cmd, []string{"測試", "捕捉", "內容"})
	require.NoError(t, err)

	var parsed captureJSONOutput
	require.NoError(t, json.Unmarshal(out.Bytes(), &parsed), "輸出應為合法 JSON，且 stdout 不應混雜其他文字")

	assert.Equal(t, filepath.Join(dir, "00_Inbox", "測試 捕捉 內容.md"), parsed.Path)
	assert.NotEmpty(t, parsed.ID)

	written, err := os.ReadFile(parsed.Path)
	require.NoError(t, err)
	assert.Contains(t, string(written), "id: "+parsed.ID)
}

func TestCaptureCmd_PlainTextOutput_Unchanged(t *testing.T) {
	dir := t.TempDir()
	cmd := newCaptureCmd(dir)
	var out bytes.Buffer
	cmd.SetOut(&out)

	err := cmd.RunE(cmd, []string{"純文字模式捕捉內容"})
	require.NoError(t, err)

	path := filepath.Join(dir, "00_Inbox", "純文字模式捕捉內容.md")
	assert.FileExists(t, path)
	assert.Regexp(t, regexp.MustCompile(`^已捕捉筆記：.*（id: \d{8}-\d{6}）\n$`), out.String())
}

func TestCaptureCmd_JSONOutput_EmptyContentErrorsWithoutCreatingFile(t *testing.T) {
	dir := t.TempDir()
	cmd := newCaptureCmd(dir)
	require.NoError(t, cmd.Flags().Set("json", "true"))
	var out bytes.Buffer
	cmd.SetOut(&out)

	err := cmd.RunE(cmd, []string{"   "})

	assert.Error(t, err)
	assert.Empty(t, out.String())

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Empty(t, entries)
}
