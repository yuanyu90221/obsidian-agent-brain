package vault_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yuanyu90221/obsidian-agent-brain/internal/capture"
	"github.com/yuanyu90221/obsidian-agent-brain/internal/vault"
)

// TestCaptureScanHealth_UnlinkedNewNoteIsOrphan 驗證 capture/scan/health 三個指令背後邏輯的串接行為：
// capture 寫入的新筆記能被 scan 掃到，且在未與任何筆記建立連結的情況下被 health 判定為孤立筆記。
// 本測試不重複驗證各指令內部已由既有測試涵蓋的邏輯（例如 capture 的標題衍生規則、health 的排序邏輯）。
func TestCaptureScanHealth_UnlinkedNewNoteIsOrphan(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2026, 8, 18, 10, 0, 0, 0, time.UTC)

	note, err := capture.BuildNote("尚未與任何筆記建立連結的新想法", now)
	require.NoError(t, err)

	writtenPath, err := capture.Write(root, note)
	require.NoError(t, err)

	notes, scanErrors, err := vault.Scan(root)
	require.NoError(t, err)
	require.Empty(t, scanErrors)

	var captured *vault.Note
	for _, n := range notes {
		if n.FilePath == writtenPath {
			captured = n
		}
	}
	require.NotNil(t, captured, "capture 寫入的筆記應該出現在 scan 結果中")

	idx := vault.BuildIndex(notes)
	report := vault.RunHealthCheck(idx)

	assert.Contains(t, report.OrphanNotes, captured)
}
