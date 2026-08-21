---
id: 20260820-090100
title: Graphify 資料模型與 brain-cli 索引對應關係
date: "2026-08-20"
type: atomic-note
status: growing
tags: ["graphify"]
related: []
aliases: []
---

# Graphify 資料模型與 brain-cli 索引對應關係

沒有明確的截止日期，但這是隨著 `brain-cli` 全庫索引邏輯（`internal/vault.BuildIndex`）持續演進，需要長期主動維護、持續更新的技術領域：每次索引欄位或雙向連結演算法調整，都要回頭確認 Graphify 這邊的資料模型對應關係是否仍然成立。

## Related

- [[Graphify 匯出格式規劃]]
- [[brain graph 子指令與 Cobra、Graphify 的交集]]
