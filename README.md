# obsidian-agent-brain

用 Go + Claude Code Agent + Obsidian（未來搭配 Graphify）打造的工程師第二大腦 demo repo。這是 [iThome 2026 鐵人賽系列](https://github.com/yuanyu90221/ithome_30_ai_agent) 的實作專案，本 repo 只放可執行的程式碼與 vault 範例；系列每天的 openspec 規劃與文章放在另一個獨立的規劃 repo（`ithome_30_ai_agent`），兩者刻意分開版控。

## 這個專案在做什麼

`brain-cli`（`cmd/brain`）是核心 CLI 工具，目標是讓 Claude Code Agent 能夠掃描、解析、維護一個以 PARA 方法組織的 Obsidian vault：讀取筆記的 YAML Frontmatter、建立索引、檢查連結健康度，最終可匯出給 Graphify 做知識圖譜視覺化。目前（Day 05）僅完成最小骨架：一個可執行的 Cobra root command，尚無任何掃描或解析邏輯。

## 目錄結構

```
obsidian-agent-brain/
├── go.mod / go.sum
├── .gitignore
├── Makefile               # 封裝 init/tidy/build/run/test/fmt/vet/check/clean 指令
├── README.md
├── CLAUDE.md              # 給 Claude Code Agent 的行為守則
├── vault_test.go          # 占位測試（table-driven，斷言用 testify）
├── docs/
│   └── design.md          # CLI 框架設計與骨架決策紀錄
├── cmd/
│   └── brain/
│       └── main.go        # Cobra root command，尚無子指令邏輯
├── internal/              # 未來核心邏輯（掃描、解析、索引）的落腳處
└── vault/                 # PARA 範例 vault（暫定範例，非正式規範）
    ├── 00_Inbox/
    ├── 10_Projects/
    ├── 20_Areas/
    ├── 30_Resources/
    └── 40_Archives/
```

- `cmd/brain/`：CLI 進入點，使用 [Cobra](https://github.com/spf13/cobra) 框架建立子指令樹。
- `internal/`：核心邏輯（Go 語言強制此目錄不可被外部模組引用），未來會放 vault 掃描、Frontmatter 解析、索引建立等程式碼。
- `vault/`：PARA 方法的範例 vault，資料夾採十位數間隔命名，供 CLI 掃描與 Agent 工作流操作。
- `CLAUDE.md`：Claude Code Agent 讀取的專案設定與行為守則。

CLI 框架與建置工具的選型理由，記錄在 [`docs/design.md`](docs/design.md)。

## 開發指令

透過 `Makefile` 封裝常用指令（初次 clone 建議先執行 `make init`）：

```bash
make init    # 下載依賴
make build   # 編譯 brain CLI 至 bin/brain
make run     # 執行 brain CLI（傳參數用 make run ARGS="--help"）
make test    # go test ./...
make fmt     # gofmt -l .
make vet     # go vet ./...
make check   # fmt + vet + test 一次執行
make clean   # 移除 bin/ 建置產物
```

也可以不透過 Makefile，直接下 Go 原生指令：

```bash
go build -o bin/brain ./cmd/brain
go run ./cmd/brain --help
go test ./...
gofmt -l .
go vet ./...
```

不使用 Pants，僅以 `Makefile` 封裝 Go 原生工具鏈（不引入新的建置語意或外部 runtime），理由見 `docs/design.md`。
