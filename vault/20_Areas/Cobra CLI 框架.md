---
id: 20260815-093000
title: Cobra CLI 框架
date: 2026-08-15
type: atomic-note
status: growing
tags: ["golang", "cli"]
related: ["[[PARA 筆記法]]"]
aliases: ["spf13/cobra"]
---

# Cobra CLI 框架

`github.com/spf13/cobra` 是 Go 生態中最廣泛採用的 CLI 框架，提供子指令樹、flag 解析與自動產生 `--help` / usage 說明。

## 為什麼在骨架階段就導入

一開始只有一個 root command 時，手刻 `os.Args` 判斷式看起來更省事；但子指令數量一旦開始疊加（`capture`、`scan`、`health`……），遲早要重構成框架。及早導入可以讓每次新增子指令的邊際成本維持穩定，而不是隨著指令變多而遞增。

## 基本用法

```go
rootCmd := &cobra.Command{
	Use:   "brain",
	Short: "obsidian-agent-brain 的核心 CLI",
}
rootCmd.Execute()
```

## Related

- [[Cobra flag 綁定筆記 說明如何用 cobra.Command 的 Flags().Stri]]
- [[Cobra 子指令樹筆記 整理 cobra.Command 底下 AddCommand 建立子指令樹]]
- [[選用 Cobra 作為 CLI 框架]]
- [[brain graph 子指令與 Cobra、Graphify 的交集]]
- [[brain scan 大型 vault 執行逾時]]
- [[設定檔案讀取失敗因權限被限制]]
