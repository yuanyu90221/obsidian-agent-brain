package capture_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yuanyu90221/obsidian-agent-brain/internal/capture"
	"github.com/yuanyu90221/obsidian-agent-brain/internal/vault"
)

func TestDeriveTitle_ShortContentNotTruncated(t *testing.T) {
	got := capture.DeriveTitle("學到 goroutine 用法")

	assert.Equal(t, "學到 goroutine 用法", got)
}

func TestDeriveTitle_LongContentTruncatedTo50Runes(t *testing.T) {
	content := strings.Repeat("字", 80)

	got := capture.DeriveTitle(content)

	assert.Equal(t, strings.Repeat("字", 50), got)
	assert.LessOrEqual(t, len([]rune(got)), 50)
}

func TestDeriveTitle_UnsafeCharsReplaced(t *testing.T) {
	got := capture.DeriveTitle(`a/b\c:d*e?f"g<h>i|j`)

	assert.Equal(t, "a-b-c-d-e-f-g-h-i-j", got)
}

func TestDeriveTitle_TrimsLeadingAndTrailingWhitespace(t *testing.T) {
	got := capture.DeriveTitle("  今天學到一件事  ")

	assert.Equal(t, "今天學到一件事", got)
}

func TestBuildNote_Success(t *testing.T) {
	now := time.Date(2026, 8, 16, 10, 30, 0, 0, time.UTC)

	note, err := capture.BuildNote("今天 學到 goroutine 用法", now)

	require.NoError(t, err)
	assert.Equal(t, "20260816-103000", note.Frontmatter.ID)
	assert.Equal(t, "2026-08-16", note.Frontmatter.Date)
	assert.Equal(t, "inbox-draft", note.Frontmatter.Type)
	assert.Equal(t, "seed", note.Frontmatter.Status)
	assert.Equal(t, "今天 學到 goroutine 用法", note.Frontmatter.Title)
	assert.Equal(t, []string{}, note.Frontmatter.Tags)
	assert.Equal(t, []string{}, note.Frontmatter.Related)
	assert.Equal(t, []string{}, note.Frontmatter.Aliases)
	assert.Equal(t, "今天 學到 goroutine 用法", note.Body)
	assert.Equal(t, "今天 學到 goroutine 用法.md", note.FilePath)
}

func TestBuildNote_Error(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{name: "empty string", content: ""},
		{name: "whitespace only", content: "   \n\t  "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			note, err := capture.BuildNote(tt.content, time.Now())

			assert.Error(t, err)
			assert.Nil(t, note)
		})
	}
}

func TestWrite_CreatesNewFile(t *testing.T) {
	tmpDir := t.TempDir()
	now := time.Date(2026, 8, 16, 10, 30, 0, 0, time.UTC)

	note, err := capture.BuildNote("測試寫入筆記", now)
	require.NoError(t, err)

	path, err := capture.Write(tmpDir, note)

	require.NoError(t, err)
	assert.Equal(t, filepath.Join(tmpDir, "00_Inbox", "測試寫入筆記.md"), path)

	written, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(written), "id: 20260816-103000")
	assert.Contains(t, string(written), "# 測試寫入筆記")
	assert.Contains(t, string(written), "測試寫入筆記")
}

func TestWrite_RejectsExistingFile(t *testing.T) {
	tmpDir := t.TempDir()
	now := time.Date(2026, 8, 16, 10, 30, 0, 0, time.UTC)

	note, err := capture.BuildNote("重複寫入測試", now)
	require.NoError(t, err)

	firstPath, err := capture.Write(tmpDir, note)
	require.NoError(t, err)

	original, err := os.ReadFile(firstPath)
	require.NoError(t, err)

	secondNote, err := capture.BuildNote("重複寫入測試", now)
	require.NoError(t, err)

	_, err = capture.Write(tmpDir, secondNote)
	assert.Error(t, err)

	after, err := os.ReadFile(firstPath)
	require.NoError(t, err)
	assert.Equal(t, original, after)
}

func TestWrite_ResultParsesBackWithVaultScan(t *testing.T) {
	tmpDir := t.TempDir()
	now := time.Date(2026, 8, 16, 10, 30, 0, 0, time.UTC)

	note, err := capture.BuildNote("可被掃描解析的筆記", now)
	require.NoError(t, err)

	path, err := capture.Write(tmpDir, note)
	require.NoError(t, err)

	rawContent, err := os.ReadFile(path)
	require.NoError(t, err)

	parsed, err := vault.ParseRawNote(path, rawContent)
	require.NoError(t, err)
	assert.Equal(t, note.Frontmatter.ID, parsed.Frontmatter.ID)
	assert.Equal(t, note.Frontmatter.Title, parsed.Frontmatter.Title)
}
