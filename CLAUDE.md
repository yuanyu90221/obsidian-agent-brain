# CLAUDE.md

本檔案提供給 Claude Code Agent（或任何在此 repo 內操作的 AI Agent）閱讀，說明專案背景、目錄用途與必須遵守的行為守則。

## 專案簡介

`obsidian-agent-brain` 是 [iThome 2026 鐵人賽系列](https://github.com/yuanyu90221/ithome_30_ai_agent)「用 Go + Claude Code Agent + Obsidian（未來搭配 Graphify）打造工程師第二大腦」的 demo repo。核心是 `brain-cli`（`cmd/brain`），目標讓 Agent 能掃描、解析、維護一個以 PARA 方法組織的 Obsidian vault：讀取筆記的 YAML Frontmatter、建立索引、檢查連結健康度，最終匯出給 Graphify 做知識圖譜視覺化。

目前（Day 05）僅完成骨架：可執行的 Cobra root command、一組 PARA 範例 vault、一個 table-driven 占位測試。尚未實作任何掃描或解析邏輯，那是 Day 06 起的範疇。

## 目錄結構說明

```
obsidian-agent-brain/
├── go.mod / go.sum        # Go 模組定義
├── Makefile               # init/tidy/build/run/test/fmt/vet/check/clean 指令
├── vault_test.go          # 占位測試
├── cmd/brain/main.go      # CLI 進入點，Cobra root command，尚無子指令邏輯
├── internal/              # 未來核心邏輯（掃描、Frontmatter 解析、索引）的落腳處，Go 編譯器強制不可被外部模組 import
└── vault/                 # PARA 範例 Obsidian vault（暫定範例，正式 vault-structure 規範待 Day 02 change 校正）
    ├── 00_Inbox/          # 零阻力暫存區
    ├── 10_Projects/       # 有截止日期的短期任務
    ├── 20_Areas/          # 長期維護的技術領域
    ├── 30_Resources/      # 靜態參考資料與工具手冊
    └── 40_Archives/       # 已完成專案與過期資料
```

- 每篇 `vault/` 下的筆記都必須符合 `note-metadata-schema` 規範（必填 `id`/`title`/`date`/`type`/`status` 五個 Frontmatter 欄位，規範詳見規劃 repo 的 `openspec/specs/note-metadata-schema/spec.md`）。
- `cmd/`、`internal/` 的分工與 CLI 框架選型理由記錄在 [`docs/design.md`](docs/design.md)。

## 行為守則

1. **不可竄改筆記 Frontmatter 必填欄位**：`id`、`title`、`date`、`type`、`status` 五個欄位一旦寫入，不可未經確認就修改或刪除；`title` 必須與檔名（去除 `.md`）完全一致。若操作目的就是要修正這些欄位，需先向使用者確認意圖，不可自行判斷「順手修正」。
2. **異動筆記前先確認檔案路徑存在**：在對 `vault/` 下任何筆記進行讀取、修改、搬移或刪除之前，先確認該路徑確實存在，避免對不存在的檔案操作或誤建立重複檔案；跨資料夾搬移筆記時，同樣先確認目的路徑的資料夾已存在。

這兩條是本階段最小的行為守則，更完整的整理規範與 slash command 邏輯（例如 `/refine-inbox`、`/new-adr`）留待 Day 14 的 CLAUDE.md 提示詞工程階段補齊。
