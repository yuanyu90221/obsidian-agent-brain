# CLAUDE.md

本檔案提供給 Claude Code Agent（或任何在此 repo 內操作的 AI Agent）閱讀，說明專案背景、目錄用途與必須遵守的行為守則。

## 專案簡介

`obsidian-agent-brain` 是 [iThome 2026 鐵人賽系列](https://github.com/yuanyu90221/ithome_30_ai_agent)「用 Go + Claude Code Agent + Obsidian（未來搭配 Graphify）打造工程師第二大腦」的 demo repo。核心是 `brain-cli`（`cmd/brain`），讓 Agent 能掃描、解析、維護一個以 PARA 方法組織的 Obsidian vault：讀取筆記的 YAML Frontmatter、建立全庫索引（含雙向連結關係）、檢查連結健康度，最終匯出給 Graphify 做知識圖譜視覺化。

## 專案現狀

`brain-cli` 目前已完成三個可直接呼叫的子指令：

- **`brain scan`**：掃描 `vault/` 下所有 `.md` 筆記，逐筆列出 `ID`/`Title`/`Type`/`Status`，並回報解析失敗的檔案。
- **`brain capture`**：將一段文字快速存成 `vault/00_Inbox/` 下的新 inbox 草稿，自動產生 `id`/`date`，固定 `type: inbox-draft`、`status: seed`。
- **`brain health`**：依序執行掃描、建立全庫索引、健康檢查，回報孤立筆記（無任何連結進出）與斷鏈（Wikilink 指向不存在的標題/別名）。

全庫索引（`internal/vault.BuildIndex`）會解析每篇筆記正文中的 `[[Wikilink]]`，依標題或別名建立雙向連結關係；無法解析的連結視為斷鏈，完全沒有連結進出的筆記視為孤立筆記。這些已經是可依賴的既有能力，Agent 不需要再假設「掃描或解析邏輯尚未實作」。

## 目錄結構說明

```
obsidian-agent-brain/
├── go.mod / go.sum        # Go 模組定義
├── Makefile               # init/tidy/build/run/test/fmt/vet/check/clean/bench 指令
├── cmd/brain/main.go      # CLI 進入點，Cobra root command，掛載 scan/capture/health 子指令
├── internal/vault/        # Frontmatter 解析、AST 解析、Wikilink 抽取、全庫索引、健康檢查
├── internal/capture/      # 從捕捉文字建構筆記並寫入 00_Inbox 的邏輯
└── vault/                 # PARA 範例 Obsidian vault
    ├── 00_Inbox/          # 零阻力暫存區
    ├── 10_Projects/       # 有截止日期的短期任務
    ├── 20_Areas/          # 長期維護的技術領域
    ├── 30_Resources/      # 靜態參考資料與工具手冊
    └── 40_Archives/       # 已完成專案與過期資料
```

- `cmd/`、`internal/` 的分工與 CLI 框架選型理由記錄在 [`docs/design.md`](docs/design.md)。

## PARA 分類判斷規則

`00_Inbox` 是暫存區，不需要分類判斷。當一篇筆記要從 `00_Inbox` 移往其他資料夾時，依下列判斷問題決定歸屬：

1. **這篇筆記有沒有明確的截止日期或完成狀態？** 有 → `10_Projects`。
2. **沒有明確截止日期，但屬於需要長期主動維護、持續更新的技術或知識領域？** → `20_Areas`。
3. **內容是被動查閱的參考資料（工具手冊、他人文章摘要），不需要主動維護，只在需要時查閱？** → `30_Resources`。
4. **對應的專案或任務已經結束，或這篇筆記已經過期，之後只作為留存記錄？** → `40_Archives`。

判斷順序建議依上述 1→4 逐條檢查，符合哪一條就歸入對應資料夾；若同時符合多條（例如已結案的專案筆記），以較後面的條件（`40_Archives`）優先。

## Frontmatter 規範摘要

每篇 `vault/` 下的筆記皆須符合 `note-metadata-schema` 規範，完整規則見規劃 repo 的 `openspec/specs/note-metadata-schema/spec.md`，以下為 Agent 判斷筆記是否合法時可直接查用的摘要：

- **五個必填欄位**：`id`（格式 `YYYYMMDD-HHMMSS`）、`title`（須與檔名去除 `.md` 後完全一致）、`date`（格式 `YYYY-MM-DD`）、`type`、`status`。缺任何一個即視為不合法筆記。
- **`type` 受控詞彙**：`inbox-draft`、`atomic-note`、`adr`、`hub-note`，不可使用清單外的值。
- **`status` 受控詞彙**：`seed`、`growing`、`evergreen`，不可使用清單外的值。
- **選填欄位**：`tags`（kebab-case 字串陣列）、`related`（Wikilink 陣列）、`aliases`（字串陣列），缺席時視為空陣列，不視為錯誤。
- **內文排版紀律**：正文只能有一個 H1 且須與 `title` 一致，以 H2 作語意分段，code block 必須宣告語言標籤。

## `brain-cli` 呼叫慣例

依情境判斷該主動執行哪一個指令：

| 情境 | 該執行的指令 |
| --- | --- |
| 想知道 vault 目前有哪些筆記、或要先確認某篇筆記是否已存在 | `brain scan` |
| 使用者想快速記下一段靈感或想法，之後再整理 | `brain capture` |
| 想確認整理動作有沒有製造出孤立筆記或斷鏈、或在大幅編輯後驗證連結完整性 | `brain health` |

各指令的完整輸出格式與內部演算法定義在 `openspec/specs/brain-cli-core/spec.md`，此處只記錄「何時該用哪個指令」，不重複其細節。

`scan`/`capture`/`health` 三個指令都支援 `--json` flag，輸出結構化 JSON 而非純文字。撰寫或修改任何 slash command 時，應優先以 `--json` 呼叫 `brain-cli` 並解析回傳的 JSON 欄位判斷後續動作，不應依賴解析純文字輸出的字串格式做判斷；此規範適用於新撰寫或修改的 slash command，既有（Day15/16/17）已完成、仍解析純文字輸出的 `refine-inbox`、`new-adr` 不需回頭遷移。

### 結束碼判讀規則

Agent 執行任一 `brain-cli` 子指令後，應以該次執行的結束碼判斷操作是否需要人工介入。非零結束碼代表工具回報的異常訊號（例如 `health` 偵測到斷鏈），Agent 應將其明確呈現給使用者；不可因為 stdout 內容看似正常，就自行判斷「應該沒事」而略過不提。

## 行為守則

1. **不可竄改筆記 Frontmatter 必填欄位**：`id`、`title`、`date`、`type`、`status` 五個欄位一旦寫入，不可未經確認就修改或刪除；`title` 必須與檔名（去除 `.md`）完全一致。若操作目的就是要修正這些欄位，需先向使用者確認意圖，不可自行判斷「順手修正」。
2. **異動筆記前先確認檔案路徑存在**：在對 `vault/` 下任何筆記進行讀取、修改、搬移或刪除之前，先確認該路徑確實存在，避免對不存在的檔案操作或誤建立重複檔案；跨資料夾搬移筆記時，同樣先確認目的路徑的資料夾已存在。

這兩條行為守則與上述四個內容區塊互補：分類、格式、指令呼叫慣例決定「該做什麼」，這兩條守則決定「動手前該先確認什麼」。更進一步的 slash command 邏輯（例如 `/refine-inbox`、`/new-adr`）留待後續 change 補齊。
