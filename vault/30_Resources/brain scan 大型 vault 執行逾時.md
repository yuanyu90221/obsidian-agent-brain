---
id: 20260822-100000
title: brain scan 大型 vault 執行逾時
date: "2026-08-22"
type: postmortem
status: evergreen
tags: ["golang", "cli"]
related: []
aliases: []
---

# brain scan 大型 vault 執行逾時

## 問題症狀

CI pipeline 執行 `brain scan` 時，在筆記數超過 500 篇的大型 vault 上偶發逾時，CI job 於 30 秒後被判定失敗，但實際上 `scan` 仍在背景執行中，並未真正掛掉或報錯。

## 根本原因

已確認。`brain scan` 逐檔讀取時對每個檔案都個別呼叫一次檔案資訊查詢，在檔案數量大時系統呼叫次數隨筆記數線性增加，疊加 CI runner 本身磁碟 I/O 較慢，總執行時間超過 CI 設定的 30 秒逾時門檻，與程式邏輯錯誤無關，純粹是效能問題。

## 修復方式

已套用並驗證。將逐檔個別查詢改為單次目錄遍歷合併讀取，減少系統呼叫次數；並將 CI 逾時門檻從 30 秒調高到 90 秒。已在 CI 上重跑驗證，500 篇筆記情境下執行時間從原本會逾時降到 12 秒內完成。

## 預防與經驗

之後為 `brain-cli` 效能相關子指令建立 benchmark 基準，在 CI 中新增大型 vault（500+ 篇筆記）的效能迴歸測試，避免類似問題再次等到正式環境才發現。這次排查的經驗是：效能問題不能只看程式邏輯本身，也要同時檢查系統呼叫次數與執行環境的資源差異（本機開發環境磁碟較快，掩蓋了 CI runner 上才會顯現的瓶頸）。

## Related

- [[Cobra CLI 框架]]
- [[Cobra flag 綁定筆記 說明如何用 cobra.Command 的 Flags().Stri]]
- [[Cobra 子指令樹筆記 整理 cobra.Command 底下 AddCommand 建立子指令樹]]
- [[brain graph 子指令與 Cobra、Graphify 的交集]]
- [[選用 Cobra 作為 CLI 框架]]
- [[設定檔案讀取失敗因權限被限制]]
