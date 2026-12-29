# Patch 原始任務與來源登記

狀態：Active（來源登記；證據限制逐項保留）。Owner：Smart 來源維護。
取證日期：2026-12-01；下列時間全部為 Asia/Shanghai（UTC+08:00）。

Patch 對應採維護 repo `6fa1850992c65fe360204b7a2e29b8eeef36a4fd` 的 14＋8 取證基準；
原對話後續 A07 拆分的工作目錄變更不列為本次已完成的追溯範圍。

目的與可觀察行為的維護入口是 [PATCH_INTENTS](PATCH_INTENTS.md)。本文件只保存必要摘要、
精確來源及證據層次；完整對話與工具輸出留在本機 Codex 資料目錄。它不是發布紀錄，
也不以歷史測試聲稱目前的候選、正式 router 或真實服務已驗收。

## 引用方法與本機證據

`Rnn:行` 是下表原始 rollout 的 source_ref。壓縮檔的行號指逐行解壓後 JSONL 的原始行號；
每個行號連結開啟逐行相同的可讀 shadow（未壓縮原檔則直接開原檔）。分段檔名尾端的第二個
UUID 是分段身分，thread 以 `session_meta.id` 為準。來源標題以 Codex App metadata 核對，
標題只用來定位，不是需求或完成證據。平台注入的 workspace 規則、heartbeat、delegation
input 與實際使用者訊息分開標示。

| 來源 | 原始 rollout 絕對路徑 | 可讀入口 |
|---|---|---|
| R01 | `/Users/ronnie/.codex/sessions/2026/09/01/rollout-2026-09-01T14-30-14-01a05ba9-40ee-7ce3-9633-e7ed9a186428.jsonl.zst` | [原文](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T14-30-14-01a05ba9-40ee-7ce3-9633-e7ed9a186428.jsonl:1) |
| R02 | `/Users/ronnie/.codex/sessions/2026/09/01/rollout-2026-09-01T18-57-48-01a05ba9-40ee-7ce3-9633-e7ed9a186428_01a05c9e-3b12-7152-81e6-7a7b782309c6.jsonl.zst` | [原文](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T18-57-48-01a05ba9-40ee-7ce3-9633-e7ed9a186428_01a05c9e-3b12-7152-81e6-7a7b782309c6.jsonl:1) |
| R03 | `/Users/ronnie/.codex/sessions/2026/09/03/rollout-2026-09-03T00-33-09-01a05ba9-40ee-7ce3-9633-e7ed9a186428_01a062f7-9ae4-74d2-b485-d60dd7cdb899.jsonl.zst` | [原文](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/03/rollout-2026-09-03T00-33-09-01a05ba9-40ee-7ce3-9633-e7ed9a186428_01a062f7-9ae4-74d2-b485-d60dd7cdb899.jsonl:1) |
| R04 | `/Users/ronnie/.codex/sessions/2026/10/25/rollout-2026-10-25T17-40-28-01a1726e-d65b-7820-b6b1-1c0bf5d67b8a.jsonl.zst` | [原文](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/10/25/rollout-2026-10-25T17-40-28-01a1726e-d65b-7820-b6b1-1c0bf5d67b8a.jsonl:1) |
| R05 | `/Users/ronnie/.codex/sessions/2026/11/11/rollout-2026-11-11T09-49-21-01a1c84b-9ec2-7473-85d4-328aca0b2557.jsonl.zst` | [原文](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/11/rollout-2026-11-11T09-49-21-01a1c84b-9ec2-7473-85d4-328aca0b2557.jsonl:1) |
| R06 | `/Users/ronnie/.codex/sessions/2026/11/11/rollout-2026-11-11T10-57-31-01a1c84b-9ec2-7473-85d4-328aca0b2557_01a1c88a-06d4-79b0-ab09-6e3a63450e1b.jsonl.zst` | [原文](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/11/rollout-2026-11-11T10-57-31-01a1c84b-9ec2-7473-85d4-328aca0b2557_01a1c88a-06d4-79b0-ab09-6e3a63450e1b.jsonl:1) |
| R07 | `/Users/ronnie/.codex/sessions/2026/11/12/rollout-2026-11-12T17-04-02-01a1ceff-f0cf-7932-85d1-ac87f5d0514a.jsonl` | [原文](/Users/ronnie/.codex/sessions/2026/11/12/rollout-2026-11-12T17-04-02-01a1ceff-f0cf-7932-85d1-ac87f5d0514a.jsonl:1) |
| R08 | `/Users/ronnie/.codex/sessions/2026/11/14/rollout-2026-11-14T20-29-52-01a1da09-0da6-7422-b7c8-272d66b66c7e.jsonl.zst` | [原文](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/14/rollout-2026-11-14T20-29-52-01a1da09-0da6-7422-b7c8-272d66b66c7e.jsonl:1) |
| R09 | `/Users/ronnie/.codex/sessions/2026/11/14/rollout-2026-11-14T21-14-21-01a1da31-d736-71e3-aade-ded61a851c43.jsonl.zst` | [原文](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/14/rollout-2026-11-14T21-14-21-01a1da31-d736-71e3-aade-ded61a851c43.jsonl:1) |
| R10 | `/Users/ronnie/.codex/sessions/2026/11/15/rollout-2026-11-15T11-55-03-01a1da31-d736-71e3-aade-ded61a851c43_01a1dd58-255f-7da3-aab7-eb780ae8b842.jsonl.zst` | [原文](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/15/rollout-2026-11-15T11-55-03-01a1da31-d736-71e3-aade-ded61a851c43_01a1dd58-255f-7da3-aab7-eb780ae8b842.jsonl:1) |
| R11 | `/Users/ronnie/.codex/sessions/2026/11/16/rollout-2026-11-16T18-49-22-01a1e3f9-d03e-7cd1-bc63-a5e28f29d27a.jsonl.zst` | [原文](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/16/rollout-2026-11-16T18-49-22-01a1e3f9-d03e-7cd1-bc63-a5e28f29d27a.jsonl:1) |
| R12 | `/Users/ronnie/.codex/sessions/2026/11/17/rollout-2026-11-17T04-17-06-01a1e601-98f1-7c61-8865-ff19678b9cd6.jsonl.zst` | [原文](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/17/rollout-2026-11-17T04-17-06-01a1e601-98f1-7c61-8865-ff19678b9cd6.jsonl:1) |
| R13 | `/Users/ronnie/.codex/sessions/2026/11/18/rollout-2026-11-18T16-07-43-01a1edb2-8c48-7b62-a691-dfde46f3b7f0.jsonl.zst` | [原文](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/18/rollout-2026-11-18T16-07-43-01a1edb2-8c48-7b62-a691-dfde46f3b7f0.jsonl:1) |
| R14 | `/Users/ronnie/.codex/sessions/2026/11/25/rollout-2026-11-25T01-38-57-01a20ea3-adb8-7f41-8e29-828c54fc83eb.jsonl` | [原文](/Users/ronnie/.codex/sessions/2026/11/25/rollout-2026-11-25T01-38-57-01a20ea3-adb8-7f41-8e29-828c54fc83eb.jsonl:1) |
| R15 | `/Users/ronnie/.codex/sessions/2026/11/26/rollout-2026-11-26T00-43-23-01a21397-2a2e-7f33-aa61-82d6d57b9a91.jsonl` | [原文](/Users/ronnie/.codex/sessions/2026/11/26/rollout-2026-11-26T00-43-23-01a21397-2a2e-7f33-aa61-82d6d57b9a91.jsonl:1) |
| R16 | `/Users/ronnie/.codex/sessions/2026/11/28/rollout-2026-11-28T16-39-36-01a2214f-5419-7603-b634-0b1cf901ab68.jsonl` | [原文](/Users/ronnie/.codex/sessions/2026/11/28/rollout-2026-11-28T16-39-36-01a2214f-5419-7603-b634-0b1cf901ab68.jsonl:1) |
| R17 | `/Users/ronnie/.codex/sessions/2026/12/01/rollout-2026-12-01T02-23-59-01a22db3-0e2b-74a1-9259-ddaeba28fefd.jsonl` | [原文](/Users/ronnie/.codex/sessions/2026/12/01/rollout-2026-12-01T02-23-59-01a22db3-0e2b-74a1-9259-ddaeba28fefd.jsonl:1) |


## 原始任務

<a id="t01"></a>
### T01：Pinterest 不穩、並發選舉與持續品質觀測

Thread：`01a05ba9-40ee-7ce3-9633-e7ed9a186428`，標題「調查 Pinterest QUIC 命中問題」。
Cwd：`/Volumes/Data/Github/localClash`；實作：`/Volumes/Data/Github/mihomo-Alpha`。
相關時間：2026-09-01 14:31 至 2026-09-03；來源 R01／R02／R03。對應 H01／H02／H03，
候選 A07／A08／A09／A10／A11。

- **明示問題與第一個修正：** 9/1 14:31 使用者描述 Pinterest 大量 QUIC 與不穩（[R01:9](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T14-30-14-01a05ba9-40ee-7ce3-9633-e7ed9a186428.jsonl:9)），
  15:15 指定本地 fork 修改後放入 iStore 重測（[R01:660](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T14-30-14-01a05ba9-40ee-7ce3-9633-e7ed9a186428.jsonl:660)）；15:49 更正嚴重性為破壞 Smart
  特性、快速輪換（[R01:1149](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T14-30-14-01a05ba9-40ee-7ce3-9633-e7ed9a186428.jsonl:1149)）。移除成功撥號關閉舊線的具體呼叫是 Codex 修法，
  `efe02b91` 的 amend 提交輸出見 [R01:1177](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T14-30-14-01a05ba9-40ee-7ce3-9633-e7ed9a186428.jsonl:1177)，不是以最後答覆代替提交證明。
- **接受並發協調：** 使用者 16:17 指出第一個修正仍非全部問題，並補充是混合問題
  （[R01:1479](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T14-30-14-01a05ba9-40ee-7ce3-9633-e7ed9a186428.jsonl:1479)、[R01:1481](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T14-30-14-01a05ba9-40ee-7ce3-9633-e7ed9a186428.jsonl:1481)）。Codex 在 16:26 提議單一 leader、刷新沿用舊 winner、
  成功再發布（[R01:1599](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T14-30-14-01a05ba9-40ee-7ce3-9633-e7ed9a186428.jsonl:1599)），使用者 16:28 授權修改及交互驗收（[R01:1605](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T14-30-14-01a05ba9-40ee-7ce3-9633-e7ed9a186428.jsonl:1605)）。
  完整實作說明包括 cache 身分、取消分類與 403／405（[R01:2953](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T14-30-14-01a05ba9-40ee-7ce3-9633-e7ed9a186428.jsonl:2953)），隨後使用者要求
  commit（[R01:2959](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T14-30-14-01a05ba9-40ee-7ce3-9633-e7ed9a186428.jsonl:2959)），工具輸出 `5f29934a`（[R01:2994](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T14-30-14-01a05ba9-40ee-7ce3-9633-e7ed9a186428.jsonl:2994)）。分類細節屬接受的實作，
  不是使用者起初逐項開出的規格。
- **後續診斷與持續監測：** 18:58 使用者要求拆開 DNS／握手成本，並更正日常使用 Safari
  （[R02:5](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T18-57-48-01a05ba9-40ee-7ce3-9633-e7ed9a186428_01a05c9e-3b12-7152-81e6-7a7b782309c6.jsonl:5)）。19:43 Codex 提議按持續低吞吐證據、單一 tracker 與冷卻處置，避免整組
  輪換（[R02:805](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T18-57-48-01a05ba9-40ee-7ce3-9633-e7ed9a186428_01a05c9e-3b12-7152-81e6-7a7b782309c6.jsonl:805)）；19:44 使用者明確同意修改及驗收（[R02:811](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T18-57-48-01a05ba9-40ee-7ce3-9633-e7ed9a186428_01a05c9e-3b12-7152-81e6-7a7b782309c6.jsonl:811)）。最終說明把
  no-response 留為觀測、兩條獨立慢連線確認才處置（[R02:1856](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T18-57-48-01a05ba9-40ee-7ce3-9633-e7ed9a186428_01a05c9e-3b12-7152-81e6-7a7b782309c6.jsonl:1856)），使用者 20:45 要求
  commit（[R02:1862](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T18-57-48-01a05ba9-40ee-7ce3-9633-e7ed9a186428_01a05c9e-3b12-7152-81e6-7a7b782309c6.jsonl:1862)），工具記錄 `48e6b0c3`（[R02:1895](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T18-57-48-01a05ba9-40ee-7ce3-9633-e7ed9a186428_01a05c9e-3b12-7152-81e6-7a7b782309c6.jsonl:1895)）。H03 的初期品質處置
  後來由 T06 收斂為一般互動串流保留，不能只引用早期提案。
- **診斷邊界與 owner：** 同一 trace 的階段與加密代理邊界說明見 [R02:211](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T18-57-48-01a05ba9-40ee-7ce3-9633-e7ed9a186428_01a05c9e-3b12-7152-81e6-7a7b782309c6.jsonl:211)；核心 first-read
  不能直接當作 HTTP 首包。使用者要求部署時串行、避免單獨 STOP 切斷家網
  （[R02:1495](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T18-57-48-01a05ba9-40ee-7ce3-9633-e7ed9a186428_01a05c9e-3b12-7152-81e6-7a7b782309c6.jsonl:1495)）是 runtime 操作要求，不把它下沉成 Smart 選舉責任。
- **沿用與未證部分：** ASN 別名／一般 TCP、UDP 共用 winner 由舊上游繼承，見下方 Git
  歸因；9/1 沒有使用者新創這兩項策略的原文。9/1 晚間的 1.25…1.0 倍率授權是產品配置
  調整（[R02:1915](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T18-57-48-01a05ba9-40ee-7ce3-9633-e7ed9a186428_01a05c9e-3b12-7152-81e6-7a7b782309c6.jsonl:1915)、[R02:2006](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T18-57-48-01a05ba9-40ee-7ce3-9633-e7ed9a186428_01a05c9e-3b12-7152-81e6-7a7b782309c6.jsonl:2006)、[R02:2017](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T18-57-48-01a05ba9-40ee-7ce3-9633-e7ed9a186428_01a05c9e-3b12-7152-81e6-7a7b782309c6.jsonl:2017)），不是 T06 算法的直接提交。9/3
  後續要求比較已部署 Alpha 與 Meta（[R03:48](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/03/rollout-2026-09-03T00-33-09-01a05ba9-40ee-7ce3-9633-e7ed9a186428_01a062f7-9ae4-74d2-b485-d60dd7cdb899.jsonl:48)），未在已讀三段撤回串流／選舉目的。
  當年的局部網路結果不能證明所有 QUIC、慢頁面或節點品質都由同一缺陷造成。

<a id="t02"></a>
### T02：ViuTV CDN 403 與 DNS 映射目的 IP

Thread：`01a1726e-d65b-7820-b6b1-1c0bf5d67b8a`，來源標題「央视频全频道直播 v9.5」。
Cwd：`/Volumes/Data/Github/macOSAgentBot`；跨 repo 修法在 `mihomo-Alpha`，不是以標題推定的
另一個 Smart 任務。相關時間：2026-10-25 20:12 修復要求、21:20 提交；來源 R04。
對應 H04／A04。

**使用者明示：** 繼續排查 CDN 403，先看 headers／body，確認出口 IP 或播放 URL 簽名，
修好後用 Safari 實測（[R04:2638](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/10/25/rollout-2026-10-25T17-40-28-01a1726e-d65b-7820-b6b1-1c0bf5d67b8a.jsonl:2638)）。這是具體播放故障的廣義修復授權，並未逐項要求
`metadata.Pure()`、DNSHosts 或 SOCKS 測試形狀。Codex 的定位與修法把規則 metadata 和
TCP 撥號 metadata 分開，保留已知真實目的 IP；實際 `ab654584` 提交見 [R04:3893](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/10/25/rollout-2026-10-25T17-40-28-01a1726e-d65b-7820-b6b1-1c0bf5d67b8a.jsonl:3893)。
當年 Codex 的定位／對照見 [R04:3092](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/10/25/rollout-2026-10-25T17-40-28-01a1726e-d65b-7820-b6b1-1c0bf5d67b8a.jsonl:3092)、[R04:3324](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/10/25/rollout-2026-10-25T17-40-28-01a1726e-d65b-7820-b6b1-1c0bf5d67b8a.jsonl:3324)、[R04:3469](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/10/25/rollout-2026-10-25T17-40-28-01a1726e-d65b-7820-b6b1-1c0bf5d67b8a.jsonl:3469)：TCP 重新交由出口
解析域名，API 簽入的 IP 與 CDN 所見出口不一致。[R04:3889](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/10/25/rollout-2026-10-25T17-40-28-01a1726e-d65b-7820-b6b1-1c0bf5d67b8a.jsonl:3889) 記錄同設定對照由 403 變
清單／variant 200；本次沒有重驗此現場敘述，也不以 HTTP 200 代替 DRM／實播驗收。
使用者後續仍問 403 原因（[R04:5452](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/10/25/rollout-2026-10-25T17-40-28-01a1726e-d65b-7820-b6b1-1c0bf5d67b8a.jsonl:5452)），不應將當年的根因說明／驗收自述擴大成一律能
修所有 CDN 403。具體 Pure 呼叫、格式變化與新測試屬實作；來源未見使用者逐項確認這些
內部選擇。ViuTV 路由、香港池及 Safari／DRM 整合由其他 owner 負責，不屬此 Core Patch。

<a id="t03"></a>
### T03：DNS 靜默恢復要算進同一筆查詢

Thread：`01a1c84b-9ec2-7473-85d4-328aca0b2557`，標題「DNS 性能改善」。
Cwd：`/Volumes/Data/Github/localClash`；實作 `mihomo-Alpha`。2026-11-11；R05／R06。
對應 H05／A12。

**明示問題與修正：** 使用者先指出更新前後訂閱從兩條變三條，已恢復相似狀態要求重測
（[R05:7](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/11/rollout-2026-11-11T09-49-21-01a1c84b-9ec2-7473-85d4-328aca0b2557.jsonl:7)）；後續指出測量應包含自動選擇失敗到找到有效節點的時間（[R06:10](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/11/rollout-2026-11-11T10-57-31-01a1c84b-9ec2-7473-85d4-328aca0b2557_01a1c88a-06d4-79b0-ab09-6e3a63450e1b.jsonl:10)），
11:27 指定五十線路池、分記失敗判定／重選／撥號／DoH 回覆，並說不用 A/B
（[R06:286](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/11/rollout-2026-11-11T10-57-31-01a1c84b-9ec2-7473-85d4-328aca0b2557_01a1c88a-06d4-79b0-ab09-6e3a63450e1b.jsonl:286)）。同 thread 的線路池開關修正（[R06:709](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/11/rollout-2026-11-11T10-57-31-01a1c84b-9ec2-7473-85d4-328aca0b2557_01a1c88a-06d4-79b0-ab09-6e3a63450e1b.jsonl:709)）屬 localClash，不能併入本 Patch。
15:32 使用者將優化責任移至 Mihomo，先建 macOS 核心與離線基線（[R06:1707](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/11/rollout-2026-11-11T10-57-31-01a1c84b-9ec2-7473-85d4-328aca0b2557_01a1c88a-06d4-79b0-ab09-6e3a63450e1b.jsonl:1707)）；
16:03 明確要求 CONNECT 成功後 TLS／DoH 靜默時，同一筆 DNS 在逾時前切可用備援、
用相同 macOS 五十線路基線重測並分記階段時間（[R06:2030](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/11/rollout-2026-11-11T10-57-31-01a1c84b-9ec2-7473-85d4-328aca0b2557_01a1c88a-06d4-79b0-ab09-6e3a63450e1b.jsonl:2030)）。16:26 要求 commit
（[R06:2355](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/11/rollout-2026-11-11T10-57-31-01a1c84b-9ec2-7473-85d4-328aca0b2557_01a1c88a-06d4-79b0-ab09-6e3a63450e1b.jsonl:2355)），`fd988888` 直接輸出 [R06:2372](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/11/rollout-2026-11-11T10-57-31-01a1c84b-9ec2-7473-85d4-328aca0b2557_01a1c88a-06d4-79b0-ab09-6e3a63450e1b.jsonl:2372)。

同筆原期限與階段時間是使用者明示；備援競速、client 置換條件、舊 HTTP/2 請求存續與各層
hook 是 Codex 具體實作與後續契約邊界（[R06:2046](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/11/rollout-2026-11-11T10-57-31-01a1c84b-9ec2-7473-85d4-328aca0b2557_01a1c88a-06d4-79b0-ab09-6e3a63450e1b.jsonl:2046)、[R06:2317](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/11/rollout-2026-11-11T10-57-31-01a1c84b-9ec2-7473-85d4-328aca0b2557_01a1c88a-06d4-79b0-ab09-6e3a63450e1b.jsonl:2317)、[R06:2348](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/11/rollout-2026-11-11T10-57-31-01a1c84b-9ec2-7473-85d4-328aca0b2557_01a1c88a-06d4-79b0-ab09-6e3a63450e1b.jsonl:2348)），
不把每項內部做法冒稱原始逐項需求。五十線路是
當次驗證基線，沒有證明產品只能處理五十候選。當年的離線結果、池能力與正式 router DNS
感受分開；M01 的握手歸屬／DNS request 複製修正另屬移植缺陷。

<a id="t04"></a>
### T04：啟動模型更新失敗後保留舊模型與下個週期

Thread：`01a1ceff-f0cf-7932-85d1-ac87f5d0514a`，標題「檢查 localClash 運行報告」。
Cwd：`/Volumes/Data/Github/localClash`；實作 `mihomo-Alpha`。2026-11-13 09:24–09:38；R07。
對應 H06／A06。

使用者明確要求「啟動時下載失敗就繼續用舊模型，下一個週期再重試」，並跑相關測試
（[R07:786](/Users/ronnie/.codex/sessions/2026/11/12/rollout-2026-11-12T17-04-02-01a1ceff-f0cf-7932-85d1-ac87f5d0514a.jsonl:786)）；09:37 要求 commit／push、看 CI（[R07:1048](/Users/ronnie/.codex/sessions/2026/11/12/rollout-2026-11-12T17-04-02-01a1ceff-f0cf-7932-85d1-ac87f5d0514a.jsonl:1048)），工具輸出
`70b29c87` 與完整 SHA（[R07:1080](/Users/ronnie/.codex/sessions/2026/11/12/rollout-2026-11-12T17-04-02-01a1ceff-f0cf-7932-85d1-ac87f5d0514a.jsonl:1080)）。這支持排程存續與舊模型服務；改 `return`、
抽函式、HTTP 測試服務與 tick 注入是實作選擇。沒有授權忽略模型格式、新增鏡像、提高重試
頻率，也未藉此證明 feature order 或模型品質。該長期 thread 其他監測／UDP 任務另列。

<a id="t05"></a>
### T05：YouTube 播放仍差，低吞吐被黏住且未被池識別

Thread：`01a1da09-0da6-7422-b7c8-272d66b66c7e`，標題「檢查路由器日誌評估網路質量」。
Cwd：`/Volumes/Data/Github/localClash`；實作 `mihomo-Alpha`。2026-11-14 20:47–21:42；R08。
對應 H07／A10；一般串流的後續修正另見 T06。

使用者先問增強篩選後網路質量（[R08:13](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/14/rollout-2026-11-14T20-29-52-01a1da09-0da6-7422-b7c8-272d66b66c7e.jsonl:13)），再指出 YouTube 仍不流暢（[R08:172](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/14/rollout-2026-11-14T20-29-52-01a1da09-0da6-7422-b7c8-272d66b66c7e.jsonl:172)），
20:51 明說低吞吐在 Smart「膠水一樣黏著」、也未被增強篩選識別（[R08:258](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/14/rollout-2026-11-14T20-29-52-01a1da09-0da6-7422-b7c8-272d66b66c7e.jsonl:258)）。
Codex 實作影片 TCP／UDP 的持續低吞吐監測、受影響 tracker 與協定冷卻、controller 證據。
使用者在結果後要求 commit（[R08:1130](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/14/rollout-2026-11-14T20-29-52-01a1da09-0da6-7422-b7c8-272d66b66c7e.jsonl:1130)），工具記錄 `f2eb0e6d`（[R08:1156](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/14/rollout-2026-11-14T20-29-52-01a1da09-0da6-7422-b7c8-272d66b66c7e.jsonl:1156)）。
這是接受具體實作的紀錄；使用者沒有逐項指定 CDN pattern、採樣常數或 controller JSON
欄位。閉環是否改善真實播放、慢速閾值的誤判成本仍要外部證據；不能用當年的 helper
測試宣稱收益。最終說明含暫停時重置採樣、localClash 下輪仍能看到上一輪後的新確認證據，
並承認現場 9.2→2.9 Mbps 波動高於處置門檻、播放體感仍待實播（[R08:1123](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/14/rollout-2026-11-14T20-29-52-01a1da09-0da6-7422-b7c8-272d66b66c7e.jsonl:1123)）。
T06 後續對一般低吞吐串流的保留優先，影片例外不可外推全部 TLS。

<a id="t06"></a>
### T06：ChatGPT 高倍率節點過早失去機會、低倍率 winner 長期黏著

Thread：`01a1da31-d736-71e3-aade-ded61a851c43`，標題「調查 Smart 鏈式節點判斷」。
Cwd：`/Volumes/Data/Github/localClash`；實作 `mihomo-Alpha`。2026-11-14–15；R09／R10。
對應 H08；候選 A07／A08／A10。

11/14 使用者要求以 Statsig 實測的 ChatGPT 落地國家加權、鏈式節點以真正落地為準
（[R09:350](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/14/rollout-2026-11-14T21-14-21-01a1da31-d736-71e3-aade-ded61a851c43.jsonl:350)），這是 localClash 池／配置背景。11/15 11:35 問為何一直 NL，要求驗收
Smart 是否過早放棄高權重可用節點（[R09:3080](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/14/rollout-2026-11-14T21-14-21-01a1da31-d736-71e3-aade-ded61a851c43.jsonl:3080)、[R09:3117](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/14/rollout-2026-11-14T21-14-21-01a1da31-d736-71e3-aade-ded61a851c43.jsonl:3117)、[R09:3160](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/14/rollout-2026-11-14T21-14-21-01a1da31-d736-71e3-aade-ded61a851c43.jsonl:3160)）。
11:45 又更正剛才整批換節點可能是 localClash 更新，而非低吞吐斷開（[R09:3305](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/14/rollout-2026-11-14T21-14-21-01a1da31-d736-71e3-aade-ded61a851c43.jsonl:3305)）。
11:55 使用者把扣分／fallback 黏著明稱為推論，要求五輪觀察及設計（[R10:15](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/15/rollout-2026-11-15T11-55-03-01a1da31-d736-71e3-aade-ded61a851c43_01a1dd58-255f-7da3-aab7-eb780ae8b842.jsonl:15)）；
12:47 縮為三輪（[R10:385](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/15/rollout-2026-11-15T11-55-03-01a1da31-d736-71e3-aade-ded61a851c43_01a1dd58-255f-7da3-aab7-eb780ae8b842.jsonl:385)）。

12:53 Codex 提議保留互動串流、歷史握手只決定備選啟動時機而不過早取消可用慢握手、
低倍率 winner 一般命中只續閒置期限、較高倍率健康恢復／到重選時間時給有界先發
（[R10:460](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/15/rollout-2026-11-15T11-55-03-01a1da31-d736-71e3-aade-ded61a851c43_01a1dd58-255f-7da3-aab7-eb780ae8b842.jsonl:460)）；12:58 使用者明確「按你的建議重構」（[R10:467](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/15/rollout-2026-11-15T11-55-03-01a1da31-d736-71e3-aade-ded61a851c43_01a1dd58-255f-7da3-aab7-eb780ae8b842.jsonl:467)）。13:33 授權提交
（[R10:1156](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/15/rollout-2026-11-15T11-55-03-01a1da31-d736-71e3-aade-ded61a851c43_01a1dd58-255f-7da3-aab7-eb780ae8b842.jsonl:1156)），工具直接輸出 `003382c9` 及完整 SHA（[R10:1202](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/15/rollout-2026-11-15T11-55-03-01a1da31-d736-71e3-aade-ded61a851c43_01a1dd58-255f-7da3-aab7-eb780ae8b842.jsonl:1202)）。

因此這組目的屬使用者接受的提案，不是原先逐行給定算法。先發窗口、cache 時戳與常數
是實作；扣分尚非已證根因。後續觀測最後仍承認時段與線路池不同，無法單獨量化重構貢獻，
欠逐次首字節／失敗率資料（[R10:2303](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/15/rollout-2026-11-15T11-55-03-01a1da31-d736-71e3-aade-ded61a851c43_01a1dd58-255f-7da3-aab7-eb780ae8b842.jsonl:2303)）。已讀兩段未見撤回該方案，不概括全歷史。

<a id="t07"></a>
### T07：UDP 備選不能選不支援 UDP 的節點

父 thread 為 T04 的 `01a1ceff-f0cf-7932-85d1-ac87f5d0514a`；修復 thread
`01a1e3f9-d03e-7cd1-bc63-a5e28f29d27a`，標題「修復 Mihomo Alpha 的 Smart UDP 選路」。
兩者 cwd 均為 `/Volumes/Data/Github/localClash`；實作 `mihomo-Alpha`。
2026-11-16 18:46 授權、19:27 提交；R07／R11。對應 H09／A07。

使用者直接要求依建議修正兩段備選，讓所有 UDP 流量排除不支援 UDP 節點，從原裝置重測
兩網域，另開新對話（[R07:4428](/Users/ronnie/.codex/sessions/2026/11/12/rollout-2026-11-12T17-04-02-01a1ceff-f0cf-7932-85d1-ac87f5d0514a.jsonl:4428)）。新 thread 的 351 筆 no-support／網域細節在代理派送
input（[R11:13](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/16/rollout-2026-11-16T18-49-22-01a1e3f9-d03e-7cd1-bc63-a5e28f29d27a.jsonl:13)），不能當成另一段使用者逐項要求。`70dcb22d` 直接提交 [R11:1012](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/16/rollout-2026-11-16T18-49-22-01a1e3f9-d03e-7cd1-bc63-a5e28f29d27a.jsonl:1012)。
目的為所有自動 UDP 分支的能力一致，具體 filter 寫法可換；不藉此重定義一般 cache。

<a id="t08"></a>
### T08：跨協定的進行中選路等待污染

父 thread 同 T04；修復 thread `01a1e601-98f1-7c61-8865-ff19678b9cd6`，
標題「修復 Smart 的 TCP 與 UDP 共用選路」。Cwd 均 `/Volumes/Data/Github/localClash`；
實作 `mihomo-Alpha`。2026-11-17 04:15 授權、11:51 提交；R07／R12。對應 H10／A07。

使用者選取 37 筆 UDP 得到不支援 UDP winner 的說明，接受分 TCP／UDP 等待鍵的建議，
要求新對話修復（[R07:5003](/Users/ronnie/.codex/sessions/2026/11/12/rollout-2026-11-12T17-04-02-01a1ceff-f0cf-7932-85d1-ac87f5d0514a.jsonl:5003)）。R12 的 input（[R12:13](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/17/rollout-2026-11-17T04-17-06-01a1e601-98f1-7c61-8865-ff19678b9cd6.jsonl:13)）為代理任務化內容；
`2aa4c057` 工具提交 [R12:545](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/17/rollout-2026-11-17T04-17-06-01a1e601-98f1-7c61-8865-ff19678b9cd6.jsonl:545)。進行中 flight 分協定、同協定去重是接受設計；
不能推成使用者要求所有 winner cache 也拆協定，或已決定一般 winner 必須永遠共用。

<a id="t09"></a>
### T09：UDP 首候選耗盡原請求預算

接續源為 T04 長期 thread；修復 thread `01a1edb2-8c48-7b62-a691-dfde46f3b7f0`，
標題「修復 Smart UDP 選路失敗」。Cwd 均 `/Volumes/Data/Github/localClash`；實作
`mihomo-Alpha`。2026-11-18 16:07 新任務、16:41 接受提交、16:54 提交；R07／R13。
對應 H11／A07。

**起始授權缺口：** 父 thread 的 [R07:5566](/Users/ronnie/.codex/sessions/2026/11/12/rollout-2026-11-12T17-04-02-01a1ceff-f0cf-7932-85d1-ac87f5d0514a.jsonl:5566) 是採集／建議範圍的 automation heartbeat，
[R07:5571](/Users/ronnie/.codex/sessions/2026/11/12/rollout-2026-11-12T17-04-02-01a1ceff-f0cf-7932-85d1-ac87f5d0514a.jsonl:5571) 由 assistant 自行說要開修復對話，[R07:5604](/Users/ronnie/.codex/sessions/2026/11/12/rollout-2026-11-12T17-04-02-01a1ceff-f0cf-7932-85d1-ac87f5d0514a.jsonl:5604)／[R07:5606](/Users/ronnie/.codex/sessions/2026/11/12/rollout-2026-11-12T17-04-02-01a1ceff-f0cf-7932-85d1-ac87f5d0514a.jsonl:5606) 為實際派送。
未找到當時使用者直接要求派送這次修復的訊息。[R13:13](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/18/rollout-2026-11-18T16-07-43-01a1edb2-8c48-7b62-a691-dfde46f3b7f0.jsonl:13) 是代理建立的任務 input，
其中 1,278 筆 Reddit 錯誤及逐項追查要求不能冒稱使用者原始規格。

**後續接受有證據：** 16:40 Codex 說明首候選耗盡整筆時間、按剩餘候選分配原預算、
後續候選及等待者取得 winner（[R13:376](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/18/rollout-2026-11-18T16-07-43-01a1edb2-8c48-7b62-a691-dfde46f3b7f0.jsonl:376)）；16:41 使用者要求「git commit 和 push 後，
監視 CI 的完整進度」（[R13:385](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/18/rollout-2026-11-18T16-07-43-01a1edb2-8c48-7b62-a691-dfde46f3b7f0.jsonl:385)）；直接提交 `a1c312ed` 見 [R13:417](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/18/rollout-2026-11-18T16-07-43-01a1edb2-8c48-7b62-a691-dfde46f3b7f0.jsonl:417)。
可記為使用者在具體結果後接受提交；不可倒寫為其最初逐項提出時間公式。這個修法不證明
所有 TCP timeout／UDP 無回包都由同一原因造成，亦不授權延長原請求期限。

<a id="t10"></a>
### T10：IPv6 選舉錯誤不應連帶令 IPv4 提前失敗

父 thread 同 T04；修復 thread `01a20ea3-adb8-7f41-8e29-828c54fc83eb`，
標題「修復 Mihomo Alpha Smart 跨 IPv4／IPv6 共用選路」。Cwd 均
`/Volumes/Data/Github/localClash`；實作 `mihomo-Alpha`。2026-11-25 01:36 授權、01:57 提交；
R07／R14。對應 H12／A07。

使用者選取 Telegram 的 IPv6 錯誤被共用、五筆 IPv4 因而提前失敗的說明，要求另開新對話
修復（[R07:10968](/Users/ronnie/.codex/sessions/2026/11/12/rollout-2026-11-12T17-04-02-01a1ceff-f0cf-7932-85d1-ac87f5d0514a.jsonl:10968)）。[R14:13](/Users/ronnie/.codex/sessions/2026/11/25/rollout-2026-11-25T01-38-57-01a20ea3-adb8-7f41-8e29-828c54fc83eb.jsonl:13) 是代理 input，補充按目的家族拆 flight、同類仍去重；
這是把問題任務化的邊界。後續使用者提交要求 [R14:233](/Users/ronnie/.codex/sessions/2026/11/25/rollout-2026-11-25T01-38-57-01a20ea3-adb8-7f41-8e29-828c54fc83eb.jsonl:233)，工具輸出 `739ecb57`
（[R14:278](/Users/ronnie/.codex/sessions/2026/11/25/rollout-2026-11-25T01-38-57-01a20ea3-adb8-7f41-8e29-828c54fc83eb.jsonl:278)）。目的限於進行中等待隔離；沒有從這次要求推導出永久拆分所有 winner
cache、另改 DNS 或承諾所有 IPv6 出口可達的授權。

<a id="t11"></a>
### T11：改用 UDP 否決，撤回首回包才確認 winner 的方向

Thread：`01a21397-2a2e-7f33-aa61-82d6d57b9a91`，標題「確認路由器 YT 優選現狀」。
Cwd：`/Volumes/Data/Github/localClash`；實作 `mihomo-Alpha`。2026-11-26 00:43–01:45；R15。
對應 H13／A10。

使用者先指出 YT 大流量池效果差、零下載仍保留選擇（[R15:12](/Users/ronnie/.codex/sessions/2026/11/26/rollout-2026-11-26T00-43-23-01a21397-2a2e-7f33-aa61-82d6d57b9a91.jsonl:12)、[R15:184](/Users/ronnie/.codex/sessions/2026/11/26/rollout-2026-11-26T00-43-23-01a21397-2a2e-7f33-aa61-82d6d57b9a91.jsonl:184)），
01:16 曾要求「需要回報才判斷 winner」（[R15:247](/Users/ronnie/.codex/sessions/2026/11/26/rollout-2026-11-26T00-43-23-01a21397-2a2e-7f33-aa61-82d6d57b9a91.jsonl:247)）；01:21 隨即更正，認為改生命週期
是大問題、先確認 winner 否決（[R15:328](/Users/ronnie/.codex/sessions/2026/11/26/rollout-2026-11-26T00-43-23-01a21397-2a2e-7f33-aa61-82d6d57b9a91.jsonl:328)）。Codex 說明只刪 cache 仍會再選同節點，
一般 TCP／UDP 的共用狀態又可能擴大影響（[R15:381](/Users/ronnie/.codex/sessions/2026/11/26/rollout-2026-11-26T00-43-23-01a21397-2a2e-7f33-aa61-82d6d57b9a91.jsonl:381)）。01:28 使用者接受新方向：
把無 UDP 回包視為更差證據，更快否決該 UDP 出口，避免打斷後又連回舊 UDP
（[R15:388](/Users/ronnie/.codex/sessions/2026/11/26/rollout-2026-11-26T00-43-23-01a21397-2a2e-7f33-aa61-82d6d57b9a91.jsonl:388)）。01:44 要求 commit／push（[R15:623](/Users/ronnie/.codex/sessions/2026/11/26/rollout-2026-11-26T00-43-23-01a21397-2a2e-7f33-aa61-82d6d57b9a91.jsonl:623)），`3efcc30c` 提交 [R15:662](/Users/ronnie/.codex/sessions/2026/11/26/rollout-2026-11-26T00-43-23-01a21397-2a2e-7f33-aa61-82d6d57b9a91.jsonl:662)。

最終目的為後續自動 UDP 候選的專屬否決與保留已交付 association，不能只引用 :247。
128 bytes／5 秒／五分鐘與具體狀態欄位是實作／沿用門檻，未找到使用者逐項指定數值。
無回包為負面證據，不是證明該節點所有 UDP 協定永久不可用。九月撤銷的首回包選舉實驗
可由 Git `dc902107` 核對；本次沒有以新否決要求恢復那個生命週期。

<a id="t12"></a>
### T12：交付前冷卻失效，在原時限內重選

Thread：`01a2214f-5419-7603-b634-0b1cf901ab68`，標題「分析 Mihomo Smart 的 UDP 冷卻問題」。
Cwd：`/Volumes/Data/Github/localClash`；實作 `mihomo-Alpha`。分析源自 2026-11-28 的 Grok
冷卻錯誤，11/29 03:40 授權修補；Git 提交是 11/30 23:49。R16。對應 H14／A10（與 A07 整合）。

父 thread T04 的使用者先要求另開對話詳細分析冷卻（[R07:13795](/Users/ronnie/.codex/sessions/2026/11/12/rollout-2026-11-12T17-04-02-01a1ceff-f0cf-7932-85d1-ac87f5d0514a.jsonl:13795)），[R16:13](/Users/ronnie/.codex/sessions/2026/11/28/rollout-2026-11-28T16-39-36-01a2214f-5419-7603-b634-0b1cf901ab68.jsonl:13) 是代理
形成的分析 prompt；其中逐項走讀清單不能冒稱全部由使用者本人原創。初期分析說明
0.961 秒只是 warning 間隔，不能當撥號耗時；warning 不能獨立證明外層請求最終失敗，
現場沒有 debug 也無法辨認 cache／follower／leader 來源（[R16:195](/Users/ronnie/.codex/sessions/2026/11/28/rollout-2026-11-28T16-39-36-01a2214f-5419-7603-b634-0b1cf901ab68.jsonl:195)）。

使用者 11/29 01:20 重申曾採無回應冷卻以避免複雜生命週期（[R16:204](/Users/ronnie/.codex/sessions/2026/11/28/rollout-2026-11-28T16-39-36-01a2214f-5419-7603-b634-0b1cf901ab68.jsonl:204)），03:36 問在現有
生命週期下如何補救（[R16:230](/Users/ronnie/.codex/sessions/2026/11/28/rollout-2026-11-28T16-39-36-01a2214f-5419-7603-b634-0b1cf901ab68.jsonl:230)）。03:38 Codex 提議撥號前／後資格檢查、只辨識冷卻錯誤、
先完成原 flight 再在原 context 重選（[R16:259](/Users/ronnie/.codex/sessions/2026/11/28/rollout-2026-11-28T16-39-36-01a2214f-5419-7603-b634-0b1cf901ab68.jsonl:259)）；03:40 使用者明確要求只修新 association
交付前、原時限重選、保留既有生命週期，補回歸與驗證（[R16:266](/Users/ronnie/.codex/sessions/2026/11/28/rollout-2026-11-28T16-39-36-01a2214f-5419-7603-b634-0b1cf901ab68.jsonl:266)）。

**提交來源缺口：** 03:50 最後答覆仍明說「修改尚未 commit」（[R16:459](/Users/ronnie/.codex/sessions/2026/11/28/rollout-2026-11-28T16-39-36-01a2214f-5419-7603-b634-0b1cf901ab68.jsonl:459)）；該答覆不證明
已提交。Git 物件 `f8ce6e99` 及其 production diff 與 H14 一致，可證明後來的提交關聯；
目前已查來源未定位到 11/30 最後 commit 的實際工具輸出或接手 thread。故保存原始設計授權
及 Git 直接物件證據，不虛構中間交接。未將此限制概括為全歷史不存在。

<a id="m01"></a>
### M01：獨立維護目錄及候選適配，與原始需求分開

Thread：`01a22db3-0e2b-74a1-9259-ddaeba28fefd`，標題「比較 Meta 與 Smart 上游差異」。
Cwd：`/Volumes/Data/Github/localClash`；實際維護目錄 `mihomo-smart-maintenance`。
2026-12-01 02:38–05:01 的遷移；R17。這是候選 A04／A06／A07／A08／A09／A10／A11／A12
的適配來源，不能取代 T01 至 T12 的使用者原始目的。

使用者要求參考 SyncnextHybrid 的 Patch／Aether 辦法，建立可同步直接上游的獨立目錄
（[R17:219](/Users/ronnie/.codex/sessions/2026/12/01/rollout-2026-12-01T02-23-59-01a22db3-0e2b-74a1-9259-ddaeba28fefd.jsonl:219)），選定位置（[R17:260](/Users/ronnie/.codex/sessions/2026/12/01/rollout-2026-12-01T02-23-59-01a22db3-0e2b-74a1-9259-ddaeba28fefd.jsonl:260)），依遷移計畫開始第一階段（[R17:677](/Users/ronnie/.codex/sessions/2026/12/01/rollout-2026-12-01T02-23-59-01a22db3-0e2b-74a1-9259-ddaeba28fefd.jsonl:677)）、
先提交再做第二階段（[R17:1106](/Users/ronnie/.codex/sessions/2026/12/01/rollout-2026-12-01T02-23-59-01a22db3-0e2b-74a1-9259-ddaeba28fefd.jsonl:1106)）、先提交再做第三階段（[R17:1652](/Users/ronnie/.codex/sessions/2026/12/01/rollout-2026-12-01T02-23-59-01a22db3-0e2b-74a1-9259-ddaeba28fefd.jsonl:1652)）。
具體候選拆法與整合 hook 為 Codex 遷移方案。使用者 04:58 要求提交及 Patch 價值審查
（[R17:2383](/Users/ronnie/.codex/sessions/2026/12/01/rollout-2026-12-01T02-23-59-01a22db3-0e2b-74a1-9259-ddaeba28fefd.jsonl:2383)）；後來另要求本次每份 Patch 回查原始意圖（[R17:2919](/Users/ronnie/.codex/sessions/2026/12/01/rollout-2026-12-01T02-23-59-01a22db3-0e2b-74a1-9259-ddaeba28fefd.jsonl:2919)）。

| 候選關聯 | 維護 repo 完整提交 | 直接提交輸出 |
|---|---|---|
| A04、A06 | `08cafcd9ffee39197a250b437064dc9b89033b95` | [R17:1164](/Users/ronnie/.codex/sessions/2026/12/01/rollout-2026-12-01T02-23-59-01a22db3-0e2b-74a1-9259-ddaeba28fefd.jsonl:1164)，03:41 |
| A07、A08、A09 | `0064fb2d650ba5b1e25b12f5c2237f8b51706e1f` | [R17:1684](/Users/ronnie/.codex/sessions/2026/12/01/rollout-2026-12-01T02-23-59-01a22db3-0e2b-74a1-9259-ddaeba28fefd.jsonl:1684)，04:06 |
| A10、A11、A12 | `6fa1850992c65fe360204b7a2e29b8eeef36a4fd` | [R17:2438](/Users/ronnie/.codex/sessions/2026/12/01/rollout-2026-12-01T02-23-59-01a22db3-0e2b-74a1-9259-ddaeba28fefd.jsonl:2438)，05:01 |

M01 接受的是依計畫維護既有行為；未找到使用者逐項新指定 ASN 別名、一般跨協定 cache、
robots.txt 禁用或某個測試 helper。A09 根路徑相容與 A12 GotConn／複製 request 等適配決策
需保留歸因，不能改寫為十一月最初的使用者要求。

<a id="m02"></a>
### M02：一般 key／ASN 判定跟隨直接上游

Thread：`01a22db3-0e2b-74a1-9259-ddaeba28fefd`，標題「比較 Meta 與 Smart 上游差異」。
Cwd：`/Volumes/Data/Github/localClash`；實際修改 `mihomo-smart-maintenance`。
2026-12-01 19:53:02，Asia/Shanghai。直接使用者訊息：
[R17:3743](/Users/ronnie/.codex/sessions/2026/12/01/rollout-2026-12-01T02-23-59-01a22db3-0e2b-74a1-9259-ddaeba28fefd.jsonl:3743)，
message ID `msg_01a23173-803a-7972-9e84-276f039ac089`。

在拆分提交 `b473814d150a4792bd2eaada1efc4b284ac3eeaf` 及
[0013 比較／原型](PATCH_REVIEW.md#a13-upstream-review) 後，使用者明示：
「同意你的建議『建議一般 key／ASN 判定跟隨上游』」，並要求尚未完成就完成它。
前置建議已明列一般 TCP／UDP 分協定、不再借用額外 ASN winner、移除自有排除表，
保留影片 scope、站點換 key 不關閉串流、成功選舉、完整預算與倍率回升。

這是新的產品政策決定，取代候選對舊 target／ASN 別名及一般跨協定共用 winner 的維持；
不是宣稱兩套政策等價，也不倒寫成 T01／T06 當年的原始規格。該次 M02 採用未改 root 歷史基準；
第四階段才將 Alpha 來源移至 root，歷史重現輸入由 Git 保存。
一般判定使用上游現有 SmartTargetKey／NetScopedTarget；A13 縮為影片範圍與分類 hook，
A07／A08／A14／A15 各自保留選舉、身分、串流、預算及恢復後比選責任。
當前實作由 root 的 registry／series／契約與獨立測試擁有；該次採用結果由
`.runtime/0013-adoption-001/` 的重播、正反對照及 suite 報告擁有。

## 14 個原始提交的直接證據

本機 Git 來源為 `/Volumes/Data/Github/mihomo-Alpha`。逐份核對完整 origin 物件及 production
Go diff；移除 Patch 的來源標頭後，14 份均與 `git diff --full-index <SHA>^ <SHA>` 的 production
Go 部分相同（排除 tests／docs）。這證明來源實作關聯，不證明使用者原先逐項要求其全部內容。
表內時間為 Git CommitDate；efe02b91 的 AuthorDate 另為 15:29:21，工具 :1177 為 amend 後結果。

| 歷史 Patch | 完整 origin commit | CommitDate（2026 年） | 原始提交工具證據 |
|---|---|---|---|
| H01 | `efe02b912675b426d31e80967f8d03be09acc03c` | 09-01 15:51:30 | [R01:1177](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T14-30-14-01a05ba9-40ee-7ce3-9633-e7ed9a186428.jsonl:1177) |
| H02 | `5f29934a07ff4589fc9d821dd6699d137e30bd6e` | 09-01 18:09:03 | [R01:2994](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T14-30-14-01a05ba9-40ee-7ce3-9633-e7ed9a186428.jsonl:2994) |
| H03 | `48e6b0c316f4ca32f94cd68fdc2235fd0238db12` | 09-01 20:49:38 | [R02:1895](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/09/01/rollout-2026-09-01T18-57-48-01a05ba9-40ee-7ce3-9633-e7ed9a186428_01a05c9e-3b12-7152-81e6-7a7b782309c6.jsonl:1895) |
| H04 | `ab65458476de55da11da87e86586de9fee579cc8` | 10-25 21:20:51 | [R04:3893](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/10/25/rollout-2026-10-25T17-40-28-01a1726e-d65b-7820-b6b1-1c0bf5d67b8a.jsonl:3893) |
| H05 | `fd98888897dea82a8aa97436cb0de170e4f8c71e` | 11-11 16:27:10 | [R06:2372](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/11/rollout-2026-11-11T10-57-31-01a1c84b-9ec2-7473-85d4-328aca0b2557_01a1c88a-06d4-79b0-ab09-6e3a63450e1b.jsonl:2372) |
| H06 | `70b29c87fa7a4ef18378039b5c6568917ebe60a0` | 11-13 09:38:49 | [R07:1080](/Users/ronnie/.codex/sessions/2026/11/12/rollout-2026-11-12T17-04-02-01a1ceff-f0cf-7932-85d1-ac87f5d0514a.jsonl:1080) |
| H07 | `f2eb0e6d9c8c4b4406a6b4b106f1295d144c2ef7` | 11-14 21:41:58 | [R08:1156](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201/shadow/sessions/2026/11/14/rollout-2026-11-14T20-29-52-01a1da09-0da6-7422-b7c8-272d66b66c7e.jsonl:1156) |
| H08 | `003382c9882a5babd176bb6b36981f7c13a931ce` | 11-15 13:35:05 | [R10:1202](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/15/rollout-2026-11-15T11-55-03-01a1da31-d736-71e3-aade-ded61a851c43_01a1dd58-255f-7da3-aab7-eb780ae8b842.jsonl:1202) |
| H09 | `70dcb22d14d614442d20815515c5b47f6eff3593` | 11-16 19:27:29 | [R11:1012](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/16/rollout-2026-11-16T18-49-22-01a1e3f9-d03e-7cd1-bc63-a5e28f29d27a.jsonl:1012) |
| H10 | `2aa4c057fe8527e2d3554ae1abf40ff5b112e76c` | 11-17 11:51:59 | [R12:545](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/17/rollout-2026-11-17T04-17-06-01a1e601-98f1-7c61-8865-ff19678b9cd6.jsonl:545) |
| H11 | `a1c312edc5896b944a85bb30ccf684177bb1ba70` | 11-18 16:54:54 | [R13:417](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/shadow/sessions/2026/11/18/rollout-2026-11-18T16-07-43-01a1edb2-8c48-7b62-a691-dfde46f3b7f0.jsonl:417) |
| H12 | `739ecb57e023d994d57c2b7b6840687800c8e81a` | 11-25 01:57:50 | [R14:278](/Users/ronnie/.codex/sessions/2026/11/25/rollout-2026-11-25T01-38-57-01a20ea3-adb8-7f41-8e29-828c54fc83eb.jsonl:278) |
| H13 | `3efcc30ca710fca2a9c432ac499f5d28ea7d7ef7` | 11-26 01:45:27 | [R15:662](/Users/ronnie/.codex/sessions/2026/11/26/rollout-2026-11-26T00-43-23-01a21397-2a2e-7f33-aa61-82d6d57b9a91.jsonl:662) |
| H14 | `f8ce6e99286387496fc58f5b792f2cc9e2fc20d6` | 11-30 23:49:08 | Git 物件／diff；工具輸出缺口見 T12 |


輔助 Git 歸因：`a9f9f0bea21781bee085f50eceae70f9943e920e` 的
`component/smart/memory.go` 已使用無協定的 config／group／target unwrap key、非 CDN ASN
別名及 first-writer-wins；`83f6444bc68e87a9e63cc0284c92636243a902c5` 為更早的 ASN／穩定選點
沿革（該版尚帶協定，不能說它已等同後來的共用）。
`86ece76999099381aaee80cb1410e0a8ecd2eeac` 的 `Smart.StatusTest` 已探測 host 根路徑；
`5f29934a` 才補 403／405 分類。`dc902107302505db81477f624eb864a36f14098a` 是九月 UDP
實驗的實際撤銷。以上為 Git 歸因，不代表另有使用者新提出相同策略。

## 覆蓋範圍與限制

重用 [0007 原取證報告](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/REPORT.md)、
[key-evidence](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/key-evidence.json)、
[relevant-user-evidence](/Users/ronnie/.codex/tmp/smart-election-origin-20261201/relevant-user-evidence.json)
與其 shadow；九月三段、11/14–15 兩段及已知 UDP 修補不重做全面搜尋。
本輪新增原文與工具輸出位於
[本機取證目錄](/Users/ronnie/.codex/tmp/smart-patch-intents-20261201)，包括 metadata、shadow
manifest、逐項訊息、提交工具輸出、Git diff 比對與來源覆蓋表；不加入 Git。

搜尋 worker 固定 `[2026-08-01T00:00:00+08:00, 2026-12-02T00:00:00+08:00)`、Asia/Shanghai、
limit 0；排除原回顧 `01a22db3-0e2b-74a1-9259-ddaeba28fefd` 與本任務
`01a22e6c-4604-7512-b5c5-68f0547c72ca`，M01 再由主代理按已知 UUID 單獨取證。
初始 scanner 只讀未壓縮 `.jsonl`，232 files／96 roots、truncated_sessions=0；該結果有
`.jsonl.zst` 缺口，不能用來宣稱舊任務不存在。先重用 active／archived history metadata
定位，再僅對相關 root 建 shadow。T02 額外以 10/25–26 的 89 個壓縮候選檔按提交 hash
定位，才找到非 localClash cwd 的來源；沒有解壓全部歷史。

精確初掃為 discovered=232、parsed=110、skipped_subagents=76；App history 重用 1,606
entries。本輪選定 scope 為 8 roots／11 完整分段，discovered／parsed=11、
truncated_sessions=0；其餘關聯由原取證補齊。新建五個 shadow，其中「顯示當前版本號」
候選與來源無直接關聯，未引用；也未用另一個已排除的候選補出需求。

本登記實際引用 R01 至 R16 的 12 個原始 root、16 個分段，另加 M01 一個已知 root／分段；
完整分段身分與必要後續使用者修正已納入已讀來源。長期診斷 thread 的 heartbeat、
代理建立任務及使用者本人訊息分別取證，沒有把 automation prompt 變成原始要求。
「已讀來源未見撤回」只限這些分段與取樣時點，不能泛稱所有歷史／未來沒有修正。

兩個主要缺口繼續有效：T09 最初的使用者派送修復原文未定位，但有完成說明後接受提交；
T12 原設計授權與 Git 實作關聯成立，最後 commit 的工具輸出／接手 thread 未定位。
此外 ASN／一般跨協定 winner、root probe 與各種數值門檻的獨立使用者優劣決策未獲證實。
這些應在未來重構時帶著證據重新評估，不用現行測試倒推成永久需求。


<a id="t13"></a>
### T13：明確啟用 DIRECT 乾淨 DNS，失敗才查既有 DIRECT DNS

Thread：`01a23401-159c-7c50-a767-3975e2ec1815`，來源標題「調查新增乾淨 DNS Key 方案」。
Cwd：`/Volumes/Data/Github/localClash`。維護 owner：`mihomo-smart-maintenance`。
本次完整關聯 rollout：
`/Users/ronnie/.codex/sessions/2026/12/02/rollout-2026-12-02T07-46-56-01a23401-159c-7c50-a767-3975e2ec1815.jsonl`。

- **使用者明示與接受設計：** 2026-12-02 07:56:22（Asia/Shanghai）貼出兩個經 DNSProxy 的
  DoH 與 ECS override、既有 AliDNS direct-nameserver、follow-policy: true，並表示
  「這是符合我期待的direct-nameserver-clean設計。我接受你的建議行為表達。」
  [原文第 183 行](/Users/ronnie/.codex/sessions/2026/12/02/rollout-2026-12-02T07-46-56-01a23401-159c-7c50-a767-3975e2ec1815.jsonl:183)。
- **接受的提案範圍：** 07:53:54 的 [提案第 174 行](/Users/ronnie/.codex/sessions/2026/12/02/rollout-2026-12-02T07-46-56-01a23401-159c-7c50-a767-3975e2ec1815.jsonl:174)
  包含未設定不改舊行為、policy 保有結果／錯誤、兩階段查詢、服務失敗才備援、有效
  NXDOMAIN／NODATA 與取消不回退、保留實際來源／兩邊錯誤，及為 redir-host 加上實際
  DIRECT 才重新解析 DNSMapping 的例外；代理、明確 hosts、純 IP 繼續保留目的地。
- **原始問題證據：** 使用者要求先讀另一任務 `01a1ceff-f0cf-7932-85d1-ac87f5d0514a`
  的最新回答，再完成代碼現狀調查。該任務 07:32 的回答見原 rollout 第 18039 行；
  本輪現況實驗留在 `.runtime/dns-clean-research-20261202-001/`。
  名單缺口、DNS 回覆分歧與固定 IP 後的 TLS reset 是分開的觀測，不能宣稱新 DNS Key
  已處理後者，也不能把當時實機狀態當成本輪產品驗收。
- **實作選擇與限制：** 在各來源內沿用 DNS client 競速，來源快取分離並每次優先查乾淨
  來源；沿用原請求／DNS 時限並為第二階段保留時間。這些是本次實作，不是使用者逐項
  指定的 helper、時間公式或數值。完整取證與驗證留在 `.runtime/direct-clean-001/`。
  首次實作時沒有提交、發布、安裝或修改正式 router 的授權；registry 的 origin_task 追溯至此
  任務，不冒用上游或維護基準 SHA 當作尚未存在的功能提交。
- **後續授權：** 2026-12-02 08:19:47 使用者要求「git commit 後，在 IStore 環境驗收核心」
  （[原文第 575 行](/Users/ronnie/.codex/sessions/2026/12/02/rollout-2026-12-02T07-46-56-01a23401-159c-7c50-a767-3975e2ec1815.jsonl:575)）。
  本輪提交限於此功能，驗收使用可拋棄 iStoreOS QEMU 與正式產品入口；發布與正式 router
  安裝不由此指令隱含授權。提交及驗收結果由直接 Git 輸出與本輪 run evidence 擁有。

- **驗收發現的契約修復：** 同任務 iStoreOS QEMU 以 HTTP CONNECT 明確指定已映射 IP，
  首次實作仍將它改到乾淨 DNS 的另一位址，與已接受的純 IP 保留不符。修復限制重新解析
  於 REDIR／TPROXY／TUN 透明入站；HTTP／SOCKS 等顯式代理請求即使已有 DNSMapping
  仍保留所指定 IP。這是既有承諾的修復，沒有新增使用者要求。透明入站僅見目的 IP，
  無法區分共用同 IP 的字面輸入與先前 DNS 查詢，此時仍按既有映射處理。
  首次失敗與回驗由 localClash 的 `20261202-direct-clean-a546c31-001` run evidence 保存。

<a id="t14"></a>
### T14：修復 TCP 失敗後 winner 留存

Thread：`01a23cb4-45f3-7a21-afc3-2d4922534fdf`，來源標題「優化 mihomo 大規模出口性能」。
Cwd：`/Volumes/Data/Github/localClash`。維護 owner：`mihomo-smart-maintenance`。
本次 rollout：
`/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T00-19-37-01a23cb4-45f3-7a21-afc3-2d4922534fdf.jsonl`。

- **使用者明示：** 2026-12-04 00:36:36（Asia/Shanghai）指出「這個失敗後 winner 留存問題，
  是一個Bug」，並要求「你建立 patch 去修復它。」
  [原文第 177 行](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T00-19-37-01a23cb4-45f3-7a21-afc3-2d4922534fdf.jsonl:177)。
  首次授權是建立與驗證修復 Patch；Git refs 與發布的後續授權見下段，正式 router 切換未包含。
- **症狀與因果證據：** 前置實驗 thread `01a23bf4-1a73-72e0-948f-de82b2a4e111` 的
  2026-12-03 22:39:09 結果在第二段 rollout 第 455 行；路徑為
  `/Users/ronnie/.codex/sessions/2026/12/03/rollout-2026-12-03T21-54-40-01a23bf4-1a73-72e0-948f-de82b2a4e111_01a23c2f-9286-7740-8071-bfd4c4623d04.jsonl`。
  50／2377 候選各有四次約 5 秒的 cached CONNECT 逾時，未重新競選；另以 500 ms budget
  做失敗後清 cache 的隔離對照，成功由 0/60 變 57/60。原始 run 留在 localClash 的
  `.runtime/smart-selection-scaling/failures-20261203-native-v2/` 與 `failures-20261203-diagnostic/`。
  CONNECT 靜默是受控故障，不證明某條正式出口無回應的網路原因。
- **歸因限制：** 使用者描述上游一直未修；本輪核對同一鎖定 pin 的直接上游，發現 TCP
  `tryDial` 已在失敗後呼叫 `DeleteUnwrapResult`。本次修的是 A07／A14 的維護整合耦合，
  不把它倒寫成上游已證實的缺陷，也不宣稱其他上游版本或正式網路現象已驗證。
- **實作與契約：** winner 是否仍可重用與節點失敗是否可記帳分開，TCP deadline 後條件
  失效本次 winner；取消、policy、原總期限及新結果身分保留。範圍限 TCP 建連失敗，
  UDP 交付與 flood 學習另有責任。A20 關聯 SC-01／02／03，獨立測試與執行結果由本輪
  `.runtime/winner-timeout-20261204-*` run evidence 保存，未捏造尚未建立的 origin commit。
- **後續授權：** 2026-12-04 01:11:16（Asia/Shanghai）使用者要求 Git commit／push 後，
  安排子代理發布新的 Mihomo 核心並監視 CI
  （[原文第 518 行](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T00-19-37-01a23cb4-45f3-7a21-afc3-2d4922534fdf.jsonl:518)）。
  沿用本 repo 的手動 Release pinned Smart、固定維護 commit tag 與 Alpha prerelease／GHCR alpha
  流程；發布與 CI 證據由對應 Actions run／Release 擁有，不因此提高正式 router 驗收結果。

<a id="t15"></a>

### T15 大規模出口的 iStoreOS VM 優化

在「優化 mihomo 大規模出口性能」對話中，使用者於 2026-12-04 02:22 +08:00 接受三項實驗建議，指定使用 iStoreOS VM 優化和測試。原始訊息位於 [對話第 1868 行](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T00-19-37-01a23cb4-45f3-7a21-afc3-2d4922534fdf.jsonl:1868)，cwd 為 localClash。基線為維護提交 `55556ba508d8d1a0c281963501bd0e66d7d8fe25`。A21–A23 的資料結構、HTTP 錯誤型別及候選確認流程由本次實驗選定。

<a id="t16"></a>

### T16 提交大規模出口優化後繼續驗證恢復路徑

2026-12-04 02:55（Asia/Shanghai），使用者要求「git commit 後，你繼續優化。」維護提交 `84a188f5db155f984f92543ae266e8c519853f59` 保存 A21–A23。前一輪 iStoreOS VM 將 winner 逾時與其他成員的過期負面健康記錄分別重現，故本輪在同一來源上開發 A24。原始要求見[對話第 2963 行](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T00-19-37-01a23cb4-45f3-7a21-afc3-2d4922534fdf.jsonl:2963)。本輪資料與報告由 `.runtime/istore-health-recovery-20261204-001/` 及 localClash 的 `.runtime/istoreos-acceptance/smart-recovery-20261204/`、`.runtime/istoreos-acceptance/smart-recovery-v2-20261204/` 保存。

<a id="t17"></a>

### T17 夜間網路品質樣本與恢復目標

在對話 `01a23cb4-45f3-7a21-afc3-2d4922534fdf` 中，使用者同意以 0024 為基線，在相同探測預算下驗證稀疏恢復的首批排序。夜間樣本及選測設計見 `.runtime/night-recovery-objective-20261204/objective.md`，候選源自基線 `1f61499`。

2026-12-04 04:34（Asia/Shanghai），使用者看過 iStoreOS VM 對照後明確要求採用 0025，接受 P95 改善未達原訂 5 秒的結果。主組 8 案在 30 秒內恢復的數量由 3 增至 6，另 20 組配對的 P50 由 10.134 秒降至 2.570 秒，P95 由 15.219 秒降至 15.174 秒。唯一恢復者沒有同 URL 歷史時，兩種規模的對照均多等約 5.04 秒。兩組暖機 P95 也略超出基線重跑的比較範圍。原實驗保留其預設門檻及量測結果，此次決定採用該版來源。[使用者採用決定](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T04-34-25-01a23cb4-45f3-7a21-afc3-2d4922534fdf_01a23d9d-8dff-7242-beb3-006a7d2b990e.jsonl:8)

受測基線為 `1f6149906947095db4c03ca3e1e103c5419e5b85`，實驗與逐案紀錄見 `.runtime/smart-recovery-prior-20261204-001/report.md` 及 localClash 的 `.runtime/istoreos-acceptance/smart-prior-20261204/oracle/report.md`。本次根目錄來源重播及建置證據保存在 `.runtime/smart-prior-adoption-20261204-001/`。

<a id="t19"></a>

### T19 以 0025 為基線，在 iStoreOS 檢查 0027 的晚恢復出口

2026-12-04（Asia/Shanghai），使用者同意依 `.runtime/smart-recovery-0027-objective/objective.md` 實作與配對。首要條件是試探時曾拒絕的出口稍後恢復時，仍能在原普通批交付。基線維護提交為 `4ff529b2317b083dd121af37bc660ad5500b540b`，0026 的配對及診斷見 `.runtime/smart-recovery-cadence-0026-001/report.md`。

2026-12-04 07:01（Asia/Shanghai），使用者在「優化 mihomo 大規模出口性能」對話中確認採用 0027 作為新的來源基線。100 與 2,377 成員的配對均驗證，試探遭拒後才恢復的出口仍於原普通批交付。固定 20 案兩版全部送達，P95 從 15.166 秒降至 12.639 秒，後續 502 由 18 次降至 12 次，自動健康 CONNECT 則由 380 增至 440 次。受測 Linux amd64-v1 核心的 SHA-256 為 `d3335d65fdab6274fd8202786d5089fab1e66a756c4580a65b5675d69a12088d`。[使用者採用決定](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T04-34-25-01a23cb4-45f3-7a21-afc3-2d4922534fdf_01a23d9d-8dff-7242-beb3-006a7d2b990e.jsonl:2783) · [iStoreOS VM 配對報告](/Volumes/Data/Github/localClash/.runtime/istoreos-acceptance/smart-cadence-0027-001/report.md)

<a id="t20"></a>

### T20 以 0027 為基線減少額外健康 CONNECT

2026-12-04（Asia/Shanghai），使用者同意依據 0027 配對結果實作下一候選，以 iStoreOS VM 核對恢復延遲、晚恢復出口在普通批的交付及健康流量。設計及事前判準保存於 `.runtime/smart-recovery-0028-objective/objective.md`。基線維護提交為 `54d44806df94626409e82a9fb9190e443b22469d`。

2026-12-04 08:35（Asia/Shanghai），使用者依 iStoreOS 配對結果採用 0028 為正式 Patch。固定 20 案兩版均全部送達，健康 CONNECT 由 440 降至 386，業務 CONNECT 各 72 次。十二組晚恢復配對均在原普通批交付。逐案紀錄見 `.runtime/smart-recovery-0028-001/report.md`。[使用者採用決定](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T07-08-32-01a23cb4-45f3-7a21-afc3-2d4922534fdf_01a23e2a-a7b2-7b33-9104-0414665ad21f.jsonl:1172)

<a id="t21"></a>

### T21：以傳輸行為與重連白名單加速淘汰低帶寬 winner

Thread：`01a23f8b-df5a-7881-a237-d7e628ee51f2`。來源標題「我認為 Twitch 流量很有 mihomo 核心的優化價值。你先做當前流量的分析。」；cwd 為 localClash，維護 owner 為本 repo。原始 rollout：
`/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T13-34-21-01a23f8b-df5a-7881-a237-d7e628ee51f2.jsonl`。

- **使用者明示：** 2026-12-04 13:46:57（Asia/Shanghai）指出 Twitch 的目的是「加速否定 winner 以取得更好的出口帶寬」，並質疑依賴域名分類；[原文第 234 行](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T13-34-21-01a23f8b-df5a-7881-a237-d7e628ee51f2.jsonl:234)。
- **接受的組合：** 13:51:11 認同傳輸行為識別，同時參考 0013 的白名單，白名單內促使 TCP 重連；[原文第 280 行](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T13-34-21-01a23f8b-df5a-7881-a237-d7e628ee51f2.jsonl:280)。白名單只授權主動重連，傳輸劣化仍是觸發條件；目前透明 TLS 無法取得 MIME，實作不引入解密代理。
- **後續取捨優先：** 14:17:59 接受舊 A 劣化可能清除新 B winner 的快取成本，條件是取消 winner 不會讓白名單外既有連線重連；[原文第 703 行](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T13-34-21-01a23f8b-df5a-7881-a237-d7e628ee51f2.jsonl:703)。原先條件刪除原型不採用；較新的 winner 快取被取消，並不等於其已建立 TCP 被關閉。
- **首次實作授權：** 14:24:13 明確要求「好，同意，開始建立 Patch」；[原文第 751 行](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T13-34-21-01a23f8b-df5a-7881-a237-d7e628ee51f2.jsonl:751)。首次範圍為建立及驗證來源，後續提交與發布授權見下段。
- **觀測與限制：** Arc 的同一 Twitch 1080p60 影片 TCP 在單次關閉前約 0.25 Mbps，重試後換出口短暫約 8.35 Mbps，稍後再降；播放器未單靠關閉 TCP 恢復，UI 暫停／續播後仍卡頓。這是舊核心的對照，不能算候選自動恢復驗收。原始證據在 localClash 的 `.runtime/observations/twitch-arc-winner-20261204/`；本輪來源與契約證據在 `.runtime/twitch-transfer-001/`。
- **實作選擇：** 下行主導且連續收資料的窗口建立本連線參考速率；連續兩個窗口降至參考的 75% 以下才發訊號，窗口沿用既有觀測時間。暫停／無資料／上傳主導重置參考，冷啟動平坦慢速不由相對下滑推知所需碼率。比例、窗口法及目標白名單是本次實作，不宣稱使用者逐項指定；白名單外只觀測，固定出口保留，YouTube 舊絕對門檻與 UDP 契約保持。
- **後續授權：** 14:50:47 使用者要求 Git commit 與 push 後，安排 GPT-6.1 Terra High 呼叫 CI 發布新版本；[原文第 1148 行](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T13-34-21-01a23f8b-df5a-7881-a237-d7e628ee51f2.jsonl:1148)。依本倉庫 Release pinned Smart 的手動工作、不可變維護 commit tag 與 Alpha prerelease 流程執行；發布結果由確切 Actions run／Release 擁有，不包含正式 router 安裝或切換。


<a id="t15"></a>
### T15：localClash 週期讀取日誌，建立有時效語意的外部觀測表

Thread：`01a23f74-fd46-7fb1-9b73-cb8a2e4e2484`，cwd `/Volumes/Data/Github/localClash`。
2026-12-05 06:14–06:16（Asia/Shanghai）。使用者先要求完成支持未來 Smart 權重的外部表，
保留幾天觀察再決定下一步，指出資料時效；隨後明確要求由 localClash 週期讀取 Mihomo
日誌，若不足可 patch 核心補輸出。

原始使用者訊息：[時效與第一階段](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T13-09-21-01a23f74-fd46-7fb1-9b73-cb8a2e4e2484.jsonl:375)、[開始實作與條件性核心觀測授權](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T13-09-21-01a23f74-fd46-7fb1-9b73-cb8a2e4e2484.jsonl:393)。

localClash 擁有外部表、原始／接收時間、去重、版本與時間查詢、資料缺口；本階段不產生
或套用權重。核心現有 UDP 告警無 flow_id，且冷卻中零下載的 close 可能略過原統計，
所以 A30 只補結構化 UDP 生命週期觀測，不改 winner 成功條件、冷卻、現有通道或統計
記帳。輸出 schema、私有 flow_id、debug stream 與一次性事件數是實作選擇，並非使用者
逐項指定。觀測來源 stream 無序號，不能聲稱全部嘗試已涵蓋；產品驗收另記實測版本。

<a id="t22"></a>
### T22：擴充外部表的帶寬與低速觀測

Thread `01a23f74-fd46-7fb1-9b73-cb8a2e4e2484`，cwd `/Volumes/Data/Github/localClash`。
2026-12-05 12:35:32（Asia/Shanghai），使用者明示日誌除了 UDP，也應觀察 YouTube
及其他下載內容的低速度。[原始使用者訊息](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T13-09-21-01a23f74-fd46-7fb1-9b73-cb8a2e4e2484.jsonl:3202)。
此要求延伸 T15 的外部表及必要核心日誌授權，未授權新權重、選路、關閉或正式 router 變更。

缺口：既有 SmartMonitor 低吞吐訊息沒有穩定 flow_id／版本／完整協定，localClash 原觀測表
只消費 UDP 生命週期與冷卻；既有 active monitor 僅涵蓋 443。A31 以現有 tracker 及 tick
補跨端口訊號／關閉摘要，LocalClash 消費與查詢歸 Core。另以 30 秒有傳輸活動窗口
保留長連線的平坦速率，獨立標記保留舊 UDP 消費者相容；此週期／輸出形狀亦屬實作選擇。沿用低速門檻、相對下降算法、
無下行重置、正下行主導資格及量測欄位屬實作選擇，不倒推為使用者逐項指定。被動流量
不能測出可用容量、播放器碼率或應用卡頓；未收齊的資料及正式部署狀態必須分開記錄。

<a id="t23"></a>

### T23：Figma 突發載入的跨連線觀測

Thread `01a23f74-fd46-7fb1-9b73-cb8a2e4e2484`，cwd `/Volumes/Data/Github/localClash`。2026-12-05 16:38:29（Asia/Shanghai），使用者明確要求 LocalClash 記錄同一裝置、同一服務多條連線的短時間合計速率、峰值和停頓時間，先累積資料、不改選路或權重；Mihomo 日誌不足可補輸出。[原始使用者訊息](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T13-09-21-01a23f74-fd46-7fb1-9b73-cb8a2e4e2484.jsonl:5245)。

使用者觀察到 Figma 瞬間約 20 MB/s，截圖未保留該瞬間；這是使用者現場觀察，不把截圖中的累計 MB 反推為否定，也不把單次峰值當成應用固定最低需求。已發布的 A31 每流 30 秒窗口／lifetime peak 無法重建同時跨 flow 峰值，且完整 host 可能只剩 wildcard。A32 僅補 raw host／source／common clock 位元組窗口及可辨識漏輸出的 batch，服務分類與外部表由 LocalClash 擁有。約一秒、30 秒封裝及 part 格式為實作選擇，未授權本次公開發布、改權重或額外自動斷線。

<a id="t24"></a>
### T24：高帶寬正向獎勵的期限與週期寫入（先觀察）

Thread `01a23f74-fd46-7fb1-9b73-cb8a2e4e2484`，cwd `/Volumes/Data/Github/localClash`。本 repo 擁有必要的核心消費介面，LocalClash 擁有公式、服務分類、增量計算及發布。

- 2026-12-08 13:44:02（Asia/Shanghai），使用者要求依新採集資料設計高帶寬加分的時效性及避免劣化後 winner 黏住，明示先不套用權重或改選路。[原始訊息](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T13-09-21-01a23f74-fd46-7fb1-9b73-cb8a2e4e2484.jsonl:9726)。
- 13:56:41 同意先用提出的公式，詢問 Smart 權重的寫入與定時更新。[原始訊息](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T13-09-21-01a23f74-fd46-7fb1-9b73-cb8a2e4e2484.jsonl:9865)。提案為 LocalClash 合計單窗與同結束時間十窗，2 分鐘半衰期、5 分鐘有效期，核心只消費帶期限加分；說明現有 GET 權重不足、需要核心接入補丁，先以 observe 驗證。
- 14:02:08 回覆「同意，按照你的開始」，授權依上項接入設計實作。[原始訊息](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T13-09-21-01a23f74-fd46-7fb1-9b73-cb8a2e4e2484.jsonl:9918)。未授權這次公開發布、正式 router 安裝或生效權重。

使用者接受的是上述公式與接入分工；具體 GET／PUT schema、精確 host matcher、CAS revision、配置世代、provider 失效、30 秒發布節奏、撤銷索引與保留原生排名，屬本次實作選擇。`observe` 介面不等於實作生效的權重合成或 winner 重評；兩者保持明確未啟用。原始細節與當次證據保存在本地 `.runtime/external-rewards-20261208` 及 LocalClash 對應驗收目錄，不複製秘密或整批原始日誌進 Git。

T24 首次 VM 正向驗證另外發現 a03 撤銷掛點位於普通採樣，產生假的 confirmed-download-degradation 外部證據；這是本次實作缺陷，並非原生核心確認或使用者出口品質。a04 把掛點收斂至 recordActiveDegradationEvidence 的成功確認分支，保留普通採樣無撤銷、原生白名單確認仍處置的獨立回歸；a02／a03 的原始錯誤觀測保留於驗收證據，不拿來支持品質評分或重寫首次結果。

<a id="t25"></a>
### T25：相對帶寬參與新連線選路

Thread `01a23f74-fd46-7fb1-9b73-cb8a2e4e2484`，cwd `/Volumes/Data/Github/localClash`。2026-12-08 22:10:35（Asia/Shanghai）使用者指出只獎勵有流量的出口會排擠未知出口，並要求地區偏好至少縮減八成。22:12:44 回覆「好，同意，按照新設計實現。」[原始修正](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T13-09-21-01a23f74-fd46-7fb1-9b73-cb8a2e4e2484.jsonl:12362)；[接受設計](/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T13-09-21-01a23f74-fd46-7fb1-9b73-cb8a2e4e2484.jsonl:12392)。

接受的設計以可比下載的相對優勢提供有界加分，每十次符合條件的新請求留一次試用，劣化撤回加分。LocalClash 擁有公式與模板。核心提供帶期限的候選偏好、真實試用、連線序號及選中回執。兩次獨立交付、保守速率區間、相對差公式及確認試用的實作細節由本次實作選定。

<a id="t26"></a>
### T26 觀察加分對 winner 的影響

Thread `01a23f74-fd46-7fb1-9b73-cb8a2e4e2484`，cwd `/Volumes/Data/Github/localClash`。2026-12-09（Asia/Shanghai）使用者詢問十筆正式連線中加分真正改變了幾次 winner，並將變更限定在日誌層。先前回執僅能證實加分參與選路。A35 保存決策當時可取得的對照，以新回執支援前瞻核對。

<a id="t27"></a>
### T27 由 LuCI 管理 applied

Thread `01a23f74-fd46-7fb1-9b73-cb8a2e4e2484`，2026-12-09。使用者明確要求在 LuCI 新增開關管理 applied 布林，並要求第一版測試的啟用權獨立於採集器啟動。

### T25 後續修正：評分 Host 不限制權重使用者

同 thread `01a23f74-fd46-7fb1-9b73-cb8a2e4e2484`，cwd `/Volumes/Data/Github/localClash`。
原始 rollout `/Users/ronnie/.codex/sessions/2026/12/04/rollout-2026-12-04T13-09-21-01a23f74-fd46-7fb1-9b73-cb8a2e4e2484.jsonl`：
2026-12-11 Asia/Shanghai（UTC+8）08:40:40.827 行 23839，使用者明示既有權重 API、
已知 Host 取證裁判、評分結果回寫出口權重三步流程；08:41:49.147 行 23862 明示
「出口權重根本不關心 Host」；08:42:40.878 行 23876 以員工制服與顧客比喻指出
評分資格誤套到使用者；08:43:51.833 行 23900 要求撤回擴張修改後修復。

此修正優先於 T25 原本精確範圍的錯誤實作解讀。修既有取分函式，沿用 API、模型、
JSON、既有評分公式、時效、倍率及 applied；不另建新快照或新選路分支。多份 Host
證據歸同一出口時取最佳有效證據是避免把日誌數當獎勵次數的實作選擇。
輪試沿用原比例，計數按 Smart 群組及協定，使換 Host 不重置計數；原生目的地快取
仍保持原來的 request key。Host 角色與速率如何產生評分屬 LocalClash，本次不重定公式。

<a id="t28"></a>
### T28 按請求用途縮放頻寬獎勵

Thread `01a267f5-0d7e-7dd2-8ace-699e89edd0b6`「優化 Smart 評分算法」，
cwd `/Volumes/Data/Github/localClash`。原始 rollout
`/Users/ronnie/.codex/sessions/2026/12/12/rollout-2026-12-12T09-54-02-01a267f5-0d7e-7dd2-8ace-699e89edd0b6.jsonl`，
2026-12-12 Asia/Shanghai（UTC+8）。第 1389 行 16:39:54 使用者要求檢查新算法的價值，
第 1793 行 16:49:13 提案指出相同的下載實績使多次通訊選線改變排名，建議依用途縮放。
第 1802 行 18:08:57 使用者同意並要求先用正式日誌離線回放，再執行優化。

沿用 T25 的出口及協定共享，不以取證 Host 限制消費者。請求分類、倍率、可選群組限定及協議協商
是本次實作選擇。既有排名紀錄缺少每個候選的原生權重，不能推算改用新倍率後的實際勝者。

<a id="t29"></a>
### T29 探索回退原因、耗時及協定分離

Thread `01a267f5-0d7e-7dd2-8ace-699e89edd0b6`「優化 Smart 評分算法」，
cwd `/Volumes/Data/Github/localClash`。2026-12-12 21:54:16（Asia/Shanghai）
正式 router 的比較回報 TCP 有 64／693 筆選擇替補，UDP 有 28／85 筆，提出記錄回退原因及耗時，
並分開評估 TCP、UDP 探索可靠性。22:13:20 使用者同意繼續。
[觀測與提案](/Users/ronnie/.codex/sessions/2026/12/12/rollout-2026-12-12T09-54-02-01a267f5-0d7e-7dd2-8ace-699e89edd0b6.jsonl:3757)、
[使用者決定](/Users/ronnie/.codex/sessions/2026/12/12/rollout-2026-12-12T09-54-02-01a267f5-0d7e-7dd2-8ace-699e89edd0b6.jsonl:3764)。

回執欄位、將同次替補成功用於佐證、兩次錯誤門檻、時間窗口及記憶體上限是此次實作的選擇。
本輪授權以程式修改和離線驗證為範圍。

<a id="t30"></a>
### T30 未分類加分範圍與普通回退診斷

Thread `01a267f5-0d7e-7dd2-8ace-699e89edd0b6`「優化 Smart 評分算法」，
cwd `/Volumes/Data/Github/localClash`。2026-12-13（Asia/Shanghai）
[09:29:23 的觀測與建議](/Users/ronnie/.codex/sessions/2026/12/12/rollout-2026-12-12T09-54-02-01a267f5-0d7e-7dd2-8ace-699e89edd0b6.jsonl:5593)
指出未分類加分跨主機及 TCP 探索後備等待過長，
[09:30:41 使用者要求完成 P0、P1](/Users/ronnie/.codex/sessions/2026/12/12/rollout-2026-12-12T09-54-02-01a267f5-0d7e-7dd2-8ace-699e89edd0b6.jsonl:5600)。
兩項均不匹配時採提案範圍下限 0，欄位及能力協商為本輪實作選擇。

<a id="t31"></a>
### T31 跨配置 UDP 探索超時

Thread `01a267f5-0d7e-7dd2-8ace-699e89edd0b6`，2026-12-13（Asia/Shanghai）。
正式機回放發現跨配置的同名出口多次 UDP 超時。使用者同意兩小時內連續三次超時降低探索優先度、
按穩定訂閱端點分組、成功清除並先離線驗證。舊回執只有名稱，不足以證明端點相同。
記憶體上限、程序內代號與保留唯一候選是本輪實作選擇。

<a id="t32"></a>
### T32 普通請求的頻寬證據與 UDP 探索歸因

Thread `01a267f5-0d7e-7dd2-8ace-699e89edd0b6`，2026-12-14（Asia/Shanghai）。
使用者同意先用正式機日誌離線驗證，再完成 P0 與 P1。兩段日誌共有 21 筆已分類頻寬加分
用於不同來源且不同主機的 general 請求。14 筆改變排名，9 筆可觀測，30 秒交付共 34,339 bytes。
比較 0、0.25、0.5 後選用保留部分證據的 0.25，缺少完整權重，無法推論替代排名或最佳倍率。
UDP 另記降序前後首位，慢速成功只作離線觀察，保留兩小時三次超時規則。

<a id="t33"></a>
### T33 自動選擇的主池與全量 Smart 備援

Thread `01a273c4-1b79-74e2-9833-4f22c44603c8`，2026-12-14 16:57–17:07（Asia/Shanghai），cwd `/Volumes/Data/Github/localClash`。
本機 `~/.codex/sessions/2026/12/14/rollout-2026-12-14T16-56-01-01a273c4-1b79-74e2-9833-4f22c44603c8.jsonl`
第 16、104 行提出縮小主集合、保留全量組，第 170 行提案，第 179 行使用者接受
`fallback-group` 與 `fallback-on` 並要求建立核心 Patch。原始標題與提交記錄未提供。
200 是產品主池規模的例子。使用者接受一輪失敗後備援，不要求逐條撥號。

<a id="t34"></a>
### T34 未分類頻寬重用與 TCP 探索等待

「優化 Smart 評分算法」 `01a267f5-0d7e-7dd2-8ace-699e89edd0b6`，2026-12-15 19:34–19:50（Asia/Shanghai），cwd `/Volumes/Data/Github/localClash`。
本機 `~/.codex/sessions/2026/12/12/rollout-2026-12-12T09-54-02-01a267f5-0d7e-7dd2-8ace-699e89edd0b6.jsonl`
第 9993 行要求查正式機日誌，第 10614 行提案，第 10624 行使用者接受 P0、P1 並要求先離線回放。
一份未分類證據對應 320 次改選，按同範圍相鄰不足 30 秒合併後只有 21 組。
TCP 探索 783 次首選競速落敗，全面提早 500 ms 會讓 372 次原成功首選也提早競速。
使用者接受重用折扣比較、權重與排名觀測、自適應等待及分組統計。
門檻與狀態範圍是本輪回放後的實作選擇。舊日誌無從還原替代勝者或實際節省。
本輪原始資料與回放留在 iMac 驗證區的 `smart-value-20261215-1935` 與 `smart-repeat-20261215-1951`，尚未提交。

<a id="t35"></a>
### T35 以出口身分保存 Smart 評分

「優化 Smart 評分算法」 `01a267f5-0d7e-7dd2-8ace-699e89edd0b6`，2026-12-16 17:25–17:31（Asia/Shanghai），cwd `/Volumes/Data/Github/localClash`。
本機 `~/.codex/sessions/2026/12/12/rollout-2026-12-12T09-54-02-01a267f5-0d7e-7dd2-8ace-699e89edd0b6.jsonl`
第 16105 行提出每個代理出口有自己的 ID、歷史不依賴快照與池數，第 16142 行提案，第 16153 行要求開始重構。
使用者接受持久識別、跨池及重啟沿用有效歷史、同步保留版本和按實際成功保留健康候選。
識別演算法、保留名額和資料保存方式是工程選擇。主池排序與大小歸 localClash。
正式機舊版觀測（iMac `smart-pool-value-20261216-1644`）中 1,102 次主池刷新後均重設配置。
Provider 回傳的是來源順序，舊版截斷實驗無法代表健康名次。尚未提交或發布。

<a id="t36"></a>
### T36 追查自動主池單一出口回退

「優化 Smart 評分算法」 `01a267f5-0d7e-7dd2-8ace-699e89edd0b6`，2026-12-16 21:45–22:18（Asia/Shanghai），cwd `/Volumes/Data/Github/localClash`。
本機 `~/.codex/sessions/2026/12/12/rollout-2026-12-12T09-54-02-01a267f5-0d7e-7dd2-8ace-699e89edd0b6.jsonl`
第 22939 行要求分析縮池與評分。第 24114 行指出一次尖峰的 208 筆主池回退只見一個去重出口，
提出補足協定、原因、候選數與請求關聯。第 24123 行接受提案，要求先以正式機日誌離線回放。
同秒有 UDP 短連線只提供調查線索。區分共用選舉、個別啟動數、備援結果與首個回應是工程選擇。
受控重複請求重現了交付前 UDP 逾時後沿用快取。以短期識別區分同一快取與重新選出同一出口，
可在未來實際日誌檢查出現頻率，不從舊的同秒紀錄推斷個別請求。
縮池對照和採集器成本屬 localClash。這次沒有要求調整線上重試、健康門檻或評分。

<a id="t37"></a>
### T37 授權有限的 UDP 快取重選

「優化 Smart 評分算法」 `01a267f5-0d7e-7dd2-8ace-699e89edd0b6`，2026-12-16 23:48（Asia/Shanghai），cwd `/Volumes/Data/Github/localClash`。
本機 `~/.codex/sessions/2026/12/12/rollout-2026-12-12T09-54-02-01a267f5-0d7e-7dd2-8ace-699e89edd0b6.jsonl`
第 28037 行確認納入有限修正，保留現有評分、重試次數和期限。
受控實驗顯示，逾時後若仍沿用同一快取發布，多個請求可反覆交接全量池。
決定在已確認交接時，以原發布指標作條件刪除，下一個請求正常重選。沒有更新正式機的要求。
舊版日誌尚不足以歸因每一次主池回退，保留 T36 的跨階段診斷。

<a id="t38"></a>
### T38 先回放再改善輪試

「優化 Smart 評分算法」 `01a267f5-0d7e-7dd2-8ace-699e89edd0b6`，2026-12-18（Asia/Shanghai）。
使用者同意 P0、P1、P2，先以正式路由器日誌離線驗證。九小時樣本中，
跨服務兩小時兩次逾時比三次涵蓋更多重複逾時。回放只辨認歷史暴露，無法證明改選結果。

<a id="t39"></a>
### T39 讓主池 TCP 試跑能持續學習

「優化 Smart 評分算法」 `01a267f5-0d7e-7dd2-8ace-699e89edd0b6`，2026-12-30（Asia/Shanghai）。
使用者要求重查路由器日誌，核對評分有效期的影響。47 小時內 3,117 次自動選擇
TCP 試跑的最長先行時間為 1,249 毫秒，沒有一次達到兩秒。使用者同意處理預算不匹配、
稀疏樣本、已驗證出口利用與離線縮池比較，維持現有權重、有效期及試跑比例。
時間區間、比例門檻和單次提早是離線回放後選定的實作參數。回放無法證明延遲已改善。
