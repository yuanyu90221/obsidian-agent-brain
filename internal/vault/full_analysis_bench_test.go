package vault_test

import (
	"testing"

	"github.com/yuanyu90221/obsidian-agent-brain/internal/vault"
)

// BenchmarkFullAnalysis 量測 Scan → BuildIndex → RunHealthCheck 全流程在 1000 篇合成筆記規模下的耗時。
// 上限（100 毫秒）以 `make bench` 輸出的 ns/op 人工核對，本函式不做自動化通過/失敗判定，
// 也不會被預設的 `go test ./...`（不帶 -bench）執行到。
func BenchmarkFullAnalysis(b *testing.B) {
	const noteCount = 1000

	dir := b.TempDir()
	if err := generateSyntheticVault(dir, noteCount); err != nil {
		b.Fatalf("產生合成 vault 失敗: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		notes, scanErrors, err := vault.Scan(dir)
		if err != nil {
			b.Fatalf("Scan 失敗: %v", err)
		}
		if len(scanErrors) > 0 {
			b.Fatalf("預期無解析錯誤，實際有 %d 筆: %v", len(scanErrors), scanErrors)
		}

		idx := vault.BuildIndex(notes)
		vault.RunHealthCheck(idx)
	}
}
