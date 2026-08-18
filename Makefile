.PHONY: help init tidy build run scan health test bench fmt vet check clean

BINARY := brain
CMD := ./cmd/brain

help: ## 顯示可用指令
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

init: ## 下載依賴（初次 clone 後執行）
	go mod download

tidy: ## 整理 go.mod/go.sum（新增或移除 import 後手動執行；會清掉尚未被引用的預裝套件，非上線前必要步驟不要隨意跑）
	go mod tidy

build: ## 編譯 brain CLI 至 bin/
	go build -o bin/$(BINARY) $(CMD)

run: ## 執行 brain CLI（額外參數用 ARGS="..."）
	go run $(CMD) $(ARGS)

scan: ## 掃描 vault 目錄下所有筆記並輸出清單與統計
	go run $(CMD) scan

health: ## 偵測 vault 中的孤立筆記與斷鏈
	go run $(CMD) health

test: ## 執行所有測試
	go test ./...

bench: ## 執行全庫分析（Scan+BuildIndex+RunHealthCheck）效能 benchmark，不影響 test 目標的預設測試套件
	go test -run=^$$ -bench=. -benchmem ./internal/vault/...

fmt: ## 檢查程式碼格式（gofmt）
	gofmt -l .

vet: ## 執行靜態檢查（go vet）
	go vet ./...

check: fmt vet test ## 一次執行 fmt + vet + test

clean: ## 移除建置產物
	rm -rf bin/
