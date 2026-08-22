---
id: 20260819-223000
title: 選用 Cobra 作為 CLI 框架
date: "2026-08-19"
type: adr
status: evergreen
tags: ["golang", "cli"]
related: []
aliases: []
---

# 選用 Cobra 作為 CLI 框架

## 背景

`brain-cli` 需要支援多個子指令（`scan`、`capture`、`health`），且預期未來會持續新增子指令與旗標。手刻 `os.Args`／標準庫 `flag` 套件在只有一個 root command 時看起來更省事，但子指令數量一旦開始疊加，遲早要重構成框架，因此在骨架階段就需要決定是否導入現成的 CLI 框架。

## 決策

選用 `github.com/spf13/cobra` 作為 `brain-cli` 的 CLI 框架。它是 Go 生態中最廣泛採用的 CLI 框架，提供成熟的子指令樹（`AddCommand`）與 flag 綁定機制（`PersistentFlags` 與一般 `Flags` 的作用範圍區分），並已經在專案中實際採用。

## 後果

優點：每次新增子指令的邊際成本維持穩定，不會隨著指令變多而遞增；flag 綁定與作用範圍區分清晰，減少重複邏輯。取捨：引入外部依賴，且要求貢獻者遵循 Cobra 的 `Use`/`Short`/`RunE` 慣例，而非自訂的隨意結構。

## Related

- [[Cobra CLI 框架]]
- [[Cobra flag 綁定筆記 說明如何用 cobra.Command 的 Flags().Stri]]
- [[Cobra 子指令樹筆記 整理 cobra.Command 底下 AddCommand 建立子指令樹]]
- [[brain graph 子指令與 Cobra、Graphify 的交集]]
- [[brain scan 大型 vault 執行逾時]]
- [[設定檔案讀取失敗因權限被限制]]
