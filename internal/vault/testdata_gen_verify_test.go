package vault_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yuanyu90221/obsidian-agent-brain/internal/vault"
)

func TestGenerateSyntheticVault_ProducesExactNoteCount(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, generateSyntheticVault(dir, 50))

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, entries, 50)
}

func TestGenerateSyntheticVault_IsDeterministicAcrossRuns(t *testing.T) {
	dirA := t.TempDir()
	dirB := t.TempDir()

	require.NoError(t, generateSyntheticVault(dirA, 30))
	require.NoError(t, generateSyntheticVault(dirB, 30))

	entriesA, err := os.ReadDir(dirA)
	require.NoError(t, err)
	entriesB, err := os.ReadDir(dirB)
	require.NoError(t, err)
	require.Len(t, entriesB, len(entriesA))

	for _, entry := range entriesA {
		contentA, err := os.ReadFile(filepath.Join(dirA, entry.Name()))
		require.NoError(t, err)
		contentB, err := os.ReadFile(filepath.Join(dirB, entry.Name()))
		require.NoError(t, err)
		assert.Equal(t, contentA, contentB, "檔案 %s 在兩次產生結果中內容應相同", entry.Name())
	}
}

func TestGenerateSyntheticVault_AllNotesParseableByScan(t *testing.T) {
	dir := t.TempDir()

	require.NoError(t, generateSyntheticVault(dir, 50))

	notes, scanErrors, err := vault.Scan(dir)
	require.NoError(t, err)

	assert.Empty(t, scanErrors)
	assert.Len(t, notes, 50)
}
