---
id: 20260822-090000
title: brain graph 子指令與 Cobra、Graphify 的交集
date: "2026-08-22"
type: atomic-note
status: growing
tags: ["golang", "cli", "graphify"]
related: []
aliases: []
---

# brain graph 子指令與 Cobra、Graphify 的交集

`brain graph` 這個子指令本身就是兩條技術脈絡的交會點，值得單獨記一篇筆記持續追蹤，而不是散落在各自的筆記裡。

一方面，它是用 Cobra 建立的子指令樹的一員：`cmd/brain/main.go` 底下透過 `rootCmd.AddCommand()` 把 `graph` 掛進既有的 Cobra 命令樹，沿用與 `scan`、`health` 相同的旗標綁定與執行慣例（`cobra.Command` + `Flags().StringVar` 這類寫法）。這件事本身完全屬於 Cobra CLI 框架的既有慣例，沒有引入任何新的旗標解析方式。

另一方面，`brain graph --json` 輸出的內容完全遵循 Graphify 的資料模型定義：`{"nodes":[{"id","label"}],"edges":[{"source","target"}],"nodeCount","edgeCount"}`，與 `brain-cli` 索引對應關係裡定義的節點/邊結構一致，沒有任何欄位是 `graph` 子指令自創的。

隨著之後可能新增更多以圖形資料為基礎的子指令（例如未來的樞紐排名輸出、斷點偵測輸出），這篇筆記需要持續追蹤「哪些子指令同時橫跨 Cobra 指令樹掛載方式與 Graphify 資料模型輸出格式」，屬於需要長期主動維護、持續更新的技術對應關係，而不是一次性寫完就不會再變動的參考資料。

## Related

- [[Cobra CLI 框架]]
- [[Cobra flag 綁定筆記 說明如何用 cobra.Command 的 Flags().Stri]]
- [[Cobra 子指令樹筆記 整理 cobra.Command 底下 AddCommand 建立子指令樹]]
- [[Graphify 匯出格式規劃]]
- [[Graphify 資料模型與 brain-cli 索引對應關係]]
- [[選用 Cobra 作為 CLI 框架]]
- [[brain scan 大型 vault 執行逾時]]
- [[設定檔案讀取失敗因權限被限制]]
