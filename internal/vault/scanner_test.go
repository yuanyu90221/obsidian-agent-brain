package vault_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yuanyu90221/obsidian-agent-brain/internal/vault"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func fmtNote(id, title string) string {
	return "---\nid: " + id + "\ntitle: " + title + "\ndate: 2026-08-16\ntype: inbox-draft\nstatus: seed\n---\n\nBody.\n"
}

func TestScan(t *testing.T) {
	root := t.TempDir()

	writeFile(t, filepath.Join(root, "00_Inbox", "note-a.md"),
		fmtNote("20260816-100000", "Note A"))
	writeFile(t, filepath.Join(root, "20_Areas", "note-b.md"),
		fmtNote("20260816-110000", "Note B"))
	writeFile(t, filepath.Join(root, "10_Projects", ".gitkeep"), "")
	writeFile(t, filepath.Join(root, ".git", "config"), "should be skipped")
	writeFile(t, filepath.Join(root, ".git", "note-in-hidden.md"),
		fmtNote("20260816-999999", "Should not be scanned"))
	writeFile(t, filepath.Join(root, "README.md"), "# No frontmatter\n")

	notes, scanErrors, err := vault.Scan(root)
	require.NoError(t, err)

	assert.Len(t, notes, 2)
	ids := []string{notes[0].Frontmatter.ID, notes[1].Frontmatter.ID}
	assert.ElementsMatch(t, []string{"20260816-100000", "20260816-110000"}, ids)

	assert.Len(t, scanErrors, 1)
	assert.Equal(t, filepath.Join(root, "README.md"), scanErrors[0].FilePath)

	for _, note := range notes {
		assert.NotContains(t, note.FilePath, ".git")
	}
}

func TestScan_SkipsHiddenDirectories(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".obsidian", "workspace.md"),
		fmtNote("20260816-100000", "Should not be scanned"))

	notes, scanErrors, err := vault.Scan(root)
	require.NoError(t, err)
	assert.Empty(t, notes)
	assert.Empty(t, scanErrors)
}

func TestScan_SkipsNonMarkdownFiles(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "30_Resources", ".gitkeep"), "")

	notes, scanErrors, err := vault.Scan(root)
	require.NoError(t, err)
	assert.Empty(t, notes)
	assert.Empty(t, scanErrors)
}

func TestScan_SingleFileFailureDoesNotStopScan(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "00_Inbox", "good.md"),
		fmtNote("20260816-100000", "Good Note"))
	writeFile(t, filepath.Join(root, "00_Inbox", "bad.md"), "No frontmatter\n")

	notes, scanErrors, err := vault.Scan(root)
	require.NoError(t, err)

	assert.Len(t, notes, 1)
	assert.Equal(t, "20260816-100000", notes[0].Frontmatter.ID)

	assert.Len(t, scanErrors, 1)
	assert.Equal(t, filepath.Join(root, "00_Inbox", "bad.md"), scanErrors[0].FilePath)
}
