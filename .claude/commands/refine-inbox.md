---
description: 把 vault/00_Inbox/ 下的草稿筆記依 CLAUDE.md 規則分類、補齊 Frontmatter，並搬移到對應 PARA 資料夾
---

# /refine-inbox

把 `vault/00_Inbox/` 下的草稿筆記（`type: inbox-draft`）整理成符合 `note-metadata-schema` 的結構化筆記，並依 `CLAUDE.md` 的 PARA 分類判斷規則搬移到正確資料夾。這個指令不新增任何 `brain-cli` Go 子指令，所有分類判斷、Frontmatter 修正、檔案搬移都由你（Agent）依下列步驟直接執行。

參數：`$ARGUMENTS`（選填，筆記標題，不含 `.md`）

## 執行步驟

### 1. 讀取草稿筆記

- 若 `$ARGUMENTS` 有值：只讀取 `vault/00_Inbox/$ARGUMENTS.md` 這一篇筆記。若該檔案不存在，回報錯誤並停止，不處理其他筆記。
- 若 `$ARGUMENTS` 為空：讀取 `vault/00_Inbox/` 下所有 Frontmatter `type: inbox-draft` 的筆記，依檔名排序逐篇處理。

### 2. 依 PARA 分類判斷規則決定歸屬

對每篇筆記，依 `CLAUDE.md` 「PARA 分類判斷規則」的 4 條判斷問題，依 1→4 順序逐條檢查該筆記正文內容是否命中：

1. 有明確截止日期或完成狀態 → `10_Projects`
2. 沒有截止日期，但需要長期主動維護、持續更新 → `20_Areas`
3. 被動查閱的參考資料，不需要主動維護 → `30_Resources`
4. 對應專案或任務已結束、或內容已過期 → `40_Archives`

若同時命中多條，依 `CLAUDE.md` 規則以較後面的條件（`40_Archives`）優先。

**結論必須附帶依據**：得出目標資料夾後，記錄「命中第幾條判斷問題、判斷問題的內容為何」，供最終摘要引用。不可只給資料夾結論而不附判斷問題依據。

**內容不足以判斷時的處理**：若逐條檢查後,四條判斷問題都無法明確命中（例如正文只有大綱、尚未展開具體內容），**不可強行歸類**。將這篇筆記標記為「內容不足以判斷歸屬」，保留在 `00_Inbox` 不搬移，跳過步驟 3～6，直接進入步驟 7 為這篇筆記記錄結果。

### 3. 補齊或修正 Frontmatter

僅對步驟 2 判定為可搬移的筆記執行本步驟。依 `note-metadata-schema`（`CLAUDE.md` 「Frontmatter 規範摘要」）：

- **不可變更** `id`、`date`、`title` 三個欄位的值。
- 依內容成熟度，將 `type` 從 `inbox-draft` 更新為受控詞彙中合適的值（`atomic-note`／`adr`／`hub-note` 之一）。
- 將 `status` 更新為受控詞彙中合適的值（`seed`／`growing`／`evergreen`）。
- 檢查其餘必填欄位齊全、選填欄位（`tags`/`related`/`aliases`）格式正確；缺席的選填欄位視為空陣列，不需補值。
- 記錄本步驟實際修正了哪些欄位，供最終摘要引用。

### 4. 搬移前執行 `brain scan`

執行 `brain scan`，確認：

- 目標 PARA 資料夾（`10_Projects`/`20_Areas`/`30_Resources`/`40_Archives`）存在。
- 目標資料夾下不存在與待搬移筆記同名的檔案。

若目的檔名已存在同名筆記：**中止這篇筆記的搬移**，不可覆寫既有檔案，標記衝突原因，跳到步驟 7 記錄結果，繼續處理下一篇筆記。

### 5. 搬移筆記並更新 Frontmatter

確認無衝突後：

1. 依步驟 3 的結果更新筆記檔案的 Frontmatter。
2. 將檔案從 `vault/00_Inbox/` 移動到步驟 2 決定的目標資料夾，檔名不變。

### 6. 搬移後執行 `brain health`

每完成一篇筆記的搬移與 Frontmatter 更新後，執行 `brain health`，記錄本次結果中的孤立筆記數與斷鏈數。若發現新增的斷鏈，明確標記。

### 7. 輸出整理結果摘要

處理完所有筆記後，針對**每一篇**被讀取到的筆記（包含未搬移的），輸出：

- 原路徑
- 新路徑；若未搬移，標示原因（「內容不足以判斷歸屬」或「目的檔名衝突」）
- 修正的 Frontmatter 欄位清單（若未搬移則為空）
- 對應的 `brain health` 檢查結果（孤立筆記數、斷鏈數）；若未搬移則不需執行 `brain health`
- 分類結論的判斷依據（命中第幾條 PARA 判斷問題、問題內容）；若未搬移則標示「無——內容不足以判斷」
