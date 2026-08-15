# brain-cli 框架設計

本文件記錄 `obsidian-agent-brain` 的 CLI 框架、專案佈局與建置工具的決策依據。對應規劃 repo 內的 openspec change：`day-05-demo-repo-bootstrap`（[design.md](https://github.com/yuanyu90221/ithome_30_ai_agent/blob/main/openspec/changes/day-05-demo-repo-bootstrap/design.md)）。

## 專案佈局：`cmd/` + `internal/`

- `cmd/brain/`：CLI 進入點，只放 `main.go` 與未來的子指令註冊程式碼，不放商業邏輯本身。
- `internal/`：核心邏輯的落腳處（vault 掃描、Frontmatter 解析、索引建立等）。Go 編譯器會強制 `internal/` 底下的套件無法被此模組之外的專案 import，天生適合放「不希望被外部依賴」的核心邏輯。

沒有採用常見的 `pkg/`，因為目前沒有任何套件需要開放給外部專案 import；等真的出現這種需求時，再把對應套件搬到 `pkg/` 也不遲。

## CLI 框架：Cobra

`brain-cli` 採用 [Cobra](https://github.com/spf13/cobra)（`github.com/spf13/cobra`）作為長期骨幹，而不是手刻 `os.Args` 判斷字串：

- 子指令會逐步疊加：`capture`（Day 07）、`scan` / `health`（Day 08-11）、未來的 Graphify 匯出（Day 21）等。
- Cobra 提供子指令樹、flag 解析、自動產生 `--help` / usage、一致的錯誤處理慣例。
- 及早引入可以避免「先用 `if os.Args[1] == "scan"` 手刻，等指令變多再回頭重構成框架」的搬遷成本。

Day 05 骨架只建立一個可執行的 root command（`Use: "brain"`），不掛任何子指令邏輯：

```go
rootCmd := &cobra.Command{
	Use:   "brain",
	Short: "obsidian-agent-brain 的核心 CLI",
}
```

之後每個新指令都會以 `rootCmd.AddCommand(...)` 的方式掛上去，各自獨立成 `cmd/brain/<subcommand>.go`。

## 預先安裝但尚未使用的套件

`go.mod` 目前還列了兩個依賴，Day 05 尚未撰寫任何呼叫它們的程式碼：

- `github.com/yuin/goldmark`：Markdown AST 解析器，Day 08-11 掃描 vault、解析 Wikilink 與標題結構時會用到。
- `gopkg.in/yaml.v3`：YAML 解析器，用來解析筆記的 Frontmatter（`id`、`title`、`type`、`status` 等欄位）。

先安裝、晚使用，是為了讓 `go.mod`／`go.sum` 現在就穩定下來，Day 06 起的實作可以直接進入寫邏輯的階段，不用再處理依賴解析。

## 測試斷言：採用 testify

占位測試（`vault_test.go`，驗證 `vault/` 五個 PARA 資料夾存在）以 table-driven 風格撰寫，斷言採用 [`github.com/stretchr/testify`](https://github.com/stretchr/testify) 的 `assert` 套件，而不是 stdlib `testing` 內建的 `if ... t.Errorf(...)` 手刻判斷：

- testify 是 Go 生態中最廣泛採用的斷言函式庫，`assert.NoError`、`assert.True` 等 API 產生的失敗訊息比手刻判斷更一致、更容易讀。
- 及早採用可以讓 Day 06 起撰寫 `brain-cli` 實際業務邏輯（掃描、Frontmatter 解析）的測試時，直接沿用同一套斷言風格，不需要中途換函式庫或回頭改寫既有測試。
- 這是本次骨架唯一引入的非 stdlib 測試依賴；不影響建置工具鏈的選型（`go build`/`go test`/`gofmt`/`go vet` 仍是唯一的建置與檢查基礎），與「不採用 Pants」的決策無關——testify 只是斷言函式庫，不涉及建置或依賴管理機制。

**注意**：`make tidy`（`go mod tidy`）會清掉目前尚未被任何程式碼引用的套件（例如預先安裝但尚未使用的 `goldmark`），因此 `make init` 只執行 `go mod download`，不會自動跑 `tidy`；真的要整理 `go.mod` 時再手動執行 `make tidy`。

## 建置工具：不採用 Pants，改以 Makefile 封裝 Go 原生工具鏈

評估過 [Pants](https://www.pantsbuild.org/) 這類多語言 monorepo 建置工具，結論是現階段不需要：

- Pants 的價值在於管理「多語言、多套件、需要增量建置與遠端快取」的大型 monorepo。
- `obsidian-agent-brain` 目前是單一 Go module、單一 `cmd/brain` 二進位檔，Go 原生工具鏈（`go build`、`go test`、`gofmt`、`go vet`）本身已內建足夠快的增量編譯與測試快取。
- 導入 Pants 需要額外學習 `BUILD` 檔案語法與 `pants.toml` 設定，還要在開發環境另外安裝 Pants runtime，對目前規模是過度工程。

Day 05 初版曾一併決定「連 Makefile 都不額外包」，理由是四個指令直接下達已經夠簡短。實際操作後修正了這個判斷：讀者複製本專案要重建開發環境時，逐一記憶/輸入四道指令、且容易漏加 `-o bin/` 導致 `go build ./...` 在 repo 根目錄產生 `brain` 二進位檔（先前就發生過這個問題，已加進 `.gitignore` 補救）。因此新增一份 `Makefile`：

```makefile
init:  go mod download && go mod tidy
build: go build -o bin/brain ./cmd/brain
run:   go run ./cmd/brain $(ARGS)
test:  go test ./...
fmt:   gofmt -l .
vet:   go vet ./...
check: fmt vet test
clean: rm -rf bin/
```

這不是重新引入 Pants 或另一套建置系統——每個目標都只是一到兩行、直接呼叫 Go 原生指令的薄封裝，唯一的實質差異是把建置產物統一輸出到 `bin/`，避免污染 repo 根目錄。`go build`/`go test`/`gofmt`/`go vet` 依然是唯一的底層工具鏈。

**重新評估的觸發條件**：如果之後（例如 Day 21 起的 Graphify 整合）真的長出 Python 或 Node.js 端的工具，讓專案演變成真正的多語言 monorepo，屆時由對應的 change 重新評估 Pants 或其他 monorepo 建置工具的必要性。
