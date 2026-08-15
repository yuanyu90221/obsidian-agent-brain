# vault（暫定範例）

這個目錄是 `obsidian-agent-brain` 的範例 Obsidian vault，用 PARA 方法組織筆記，資料夾採十位數間隔命名：

- `00_Inbox/`：零阻力暫存區，草稿丟進來的地方
- `10_Projects/`：有截止日期的短期任務
- `20_Areas/`：長期維護的技術領域
- `30_Resources/`：靜態參考資料與工具手冊
- `40_Archives/`：已完成專案與過期資料

十位數間隔（`00`、`10`、`20`……）替未來預留了插入空間，例如之後想在 `Projects` 和 `Areas` 之間再插一個分類，可以命名成 `15_xxx` 而不必把後面所有資料夾重新編號。

**重要：這是暫定範例，不是 `vault-structure` 的正式規範。** 正式規範待 iThome 系列 Day 02 的 openspec change 建立四件套後才會定案；若屆時規範與這裡的命名有出入，由該 change 對本次骨架提出 Modified delta 修正。

目前範例筆記皆符合 `note-metadata-schema` 規範（必填 `id`/`title`/`date`/`type`/`status` 五個欄位）：

- `00_Inbox/PARA 筆記法.md`
- `20_Areas/Cobra CLI 框架.md`
