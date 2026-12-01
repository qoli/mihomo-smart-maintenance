# 從歷史 fork 遷移至 Patch 維護

狀態：Partial。第一至第三階段的來源適配已納入獨立候選，涵蓋 DT-01 與 SC-01 至 SC-07。
冷卻、timing、同筆 DoH 備援及 localClash 消費介面已有本機契約。
原候選 0007 已按原始目的拆成七份，重組後的 production／測試 tree 不變，詳見
[拆分紀錄](PATCH_SPLIT_0007.md)；這不是第四階段採用或策略等價退役。
其後已依 [M02 決定](PATCH_INTENT_SOURCES.md#m02) 將一般 key／ASN 判定接回上游，
0013 僅保留影片薄整合，來源／測試 tree 隨這項明確政策變更更新。
完整套件問題、分發與產品驗收仍待第四階段；root 整體 pin 尚未提升。
本輪一般 key／ASN 的驗證及完整入站套件對照，見 [0013 採用記錄](PATCH_REVIEW.md#a13-upstream-review)。

## 已建立的基線

實際 SHA 與方法參考由 `Upstream.lock.json` 擁有，不在本計畫重抄另一份版本表。
初始 pin 是舊 fork 與 vernesong 的共同祖先；這是重現起點，不是建議長期停留的版本。
從目前 fork 提取 14 份 production Go Patch，排除已撤銷的 UDP 選舉實驗。
10 份新增回歸檔案移至 root-owned test overlays；沒有重新實作或改變 Smart 行為。

舊 README、AGENTS、fork-intent 文件及 GitHub build workflow 不注入 upstream source。
完整排除清單在 lock；舊 workflow bytes 保存於 `Distribution/legacy-build.yml`。
因此 expected_tree 表示「舊 fork 的全部 Go source／tests，加上共同祖先的其他檔案」，
不是宣稱與舊 fork 的完整 repo 或公開 binary 相同。

初次重播的 index stat cache 問題保留於 `.runtime/bootstrap-v1/report.json`；工具修正後的
重現及驗證使用新 run。此工具開發失敗不記作上游或 Smart 產品失敗。
實際候選的 `.runtime/candidate-d7c67333-replay/report.json` 在第一份保留長連線 Patch
即出現原始 Git 衝突。這證明不能直接沿用歷史 patch stack，不代表該行為應該退役。

## 遷移順序

| 階段 | 工作 | 完成條件 |
|---|---|---|
| 0 | 保存現版、重現工具、獨立測試與候選失敗證據 | 已建立；精確命令與結果以 run evidence 為準 |
| 1 | 以最新 vernesong 為乾淨起點，先適配 DT-01、SC-07 | 已完成兩項、共享依賴與 race 回歸；完整套件失敗另列，整體 pin 未提升 |
| 2 | 重建 SC-01／02／03 的整合點與選舉責任 | 已建立；跨階段接線由階段 3 補齊 |
| 3 | 適配 SC-04／05／06；利用上游等價觀測，刪除重複實作 | 已加入 UDP／影片冷卻、DoH 靜默、timing 及實際 localClash 消費契約；驗證範圍與失敗另列 |
| 4 | root-owned 分發、完整驗證及候選採用 | 來源可追溯、適用 suite 及產品選測有證據，才更新 pin |

階段 1 至 3 在獨立候選執行，階段 4 仍是後續計畫。不要先將歷史差異機械重放，再用剩下的
測試修整。以最新直接上游為新乾淨基底，只重建仍必要的契約，每次縮小維護面。
工具要求所選維護副本的全部 Patch 都成功，才可執行 suite。階段性副本的 pin、series、
契約處置、included／pending scope 及 manifest 一起保存，不能暫時刪 Patch 冒充完整通過。

## 第一階段結果

實作及重跑入口位於 [Candidates/alpha](../Candidates/alpha/README.md)。該副本鎖定本輪從
直接上游核對的 SHA，只納入 DT-01／SC-07。root 只更新候選狀態與副本位置，
其 upstream pin、expected_tree、14 份歷史 Patch 與 10 份測試未改。

- DT-01 仍需要保留。舊 Patch 雖可套用，已從候選重新產生只修改 TCP 撥號入口的最小差異，
  移除歷史檔尾格式變更。未修正版在 DNSMapping／DNSHosts 的 IPv4／IPv6 四例送出域名；
  修正後八個 SOCKS wire／echo 案例全數通過，無有效 IP、顯式域名與 Fake-IP 維持域名語意。
- SC-07 仍需要適配。舊 Patch 因上游格式清理失效；重新產生時只保留原已授權的排程行為。
  對照版在短回應及無效模型後退出，修正版均保留下一個 tick，舊檔案／載入模型持續有效，
  合法新模型才寫入並 reload。對照為上游加可注入 ticks 的測試入口，沒有先修復其 return。
- 兩次乾淨重播得到同一 tree；focused、共享依賴、race，以及 `with_gvisor` 的共享套件通過。
  維護工具 22 項測試通過，原歷史基準用新工具仍重現相同 tree。
- 一般 `go test ./...` 未通過：`listener/inbound` 的多項併發／互通案例出現 connection reset
  等錯誤。首輪失敗保留；單獨 VLESS 子案例對照通過，未改 production code 的同版上游
  整包亦失敗，有八個相同的頂層項目與相同的 connection reset 類型。兩次失敗清單不完全
  一致，其餘差異未逐項歸因；不將完整套件改記成功。一般套件先失敗，因此 suite 中第二個
  完整 `with_gvisor` 命令未執行。

原始證據位於 root `.runtime/stage-1/`：`before-tests.json`、`controls.json`、
`candidate-001/report.json`、`candidate-001/tests-*/report.json`、`shared-gvisor.json`、
`legacy-final/report.json`、`tool-tests.log` 及 `inbound-upstream-package.json`。
全套件通過、Docker 互通、正式 router、CI hosted run 與其他 pending 契約都不由本輪局部結果補齊。

## 第二階段結果

實作範圍及介面選擇見候選 [README](../Candidates/alpha/README.md#第二階段基礎整合)，
實際輸入由候選 lock／series／manifest 擁有。本階段沿用同一直接上游 pin，root 歷史基準未變。

選舉協調、不可變 winner 身分、倍率恢復、TCP 先發競速及 UDP 預算已重新接上新版入口；
沿用新版排名、Store 持久化與 metric/error wrappers，沒有覆蓋全部舊引擎。
第二階段當時保留一般 TCP／UDP winner 共享及規則 SmartTarget，未採用上游新 key 重映射；
進行中等待鍵另分協定與地址類型，ASN 別名不延長原選舉的選定時間或閒置期限。
後續 M02 已明確同意並完成一般 key／ASN 跟隨上游；此處原階段證據與當時輸入仍保留。

對同版未修改 production code 的上游，獨立回歸重現 TCP／UDP 換 winner、普通 TLS 品質清理
及 site-key 變化中斷既有 tracker，並確認實際 probe 使用 robots.txt、403 被記錄為封鎖。
候選改用成功 leader 發佈、統一的串流保留責任及根路徑 StatusTest。
回歸包含真正 HTTP CONNECT 的逐塊資料交換，以及高倍率恢復接新請求時原串流持續完整。

第二階段當時將 SC-02／03 標記 `base-adapted-pending-stage-3-integration`。影片／UDP 冷卻資格、
交付前否決／原 context 重選及其專屬錯誤分類，必須在階段 3 與 SC-04 一起接線；
完整 first-write／first-read／close 關聯由 SC-05 擁有。本階段沒有退役這些契約。

- 嚴格雙重播得到相同 tree，focused、共享套件、race 及 `with_gvisor` 共享套件全部通過。
  維護工具 22 項測試通過，root 歷史基準仍重現原 tree。
- 一般完整套件仍未通過，失敗套件為 `listener/inbound`，共 11 個頂層項目，包含
  connection reset、context deadline exceeded。與第一階段保存的同 pin、未改 production code
  上游整包對照有四個共同頂層項目，但失敗集合不同，不能把其餘差異一概歸為同一原因。
  原始失敗未覆寫；suite 在第一個命令停止，因此完整 `with_gvisor` 未執行。
- 本機逐塊 echo 證明受控串流跨過換線／倍率回升後仍可傳輸，不等於正式 router、真實服務
  或長時間播放驗收。Docker 互通、CI hosted run、分發與正式環境均未執行。

本輪原始證據位於 root `.runtime/stage-2/`：`upstream-control.json`／log、
`candidate-001/report.json`、`candidate-001/tests-*/report.json`／log、
`legacy-compatibility/report.json`、`tool-tests.log` 及彙整 `summary.json`。
所有 suite 報告包含 pin、manifest、tree、scope、toolchain 與原始命令；局部通過不提升 root pin。

## 第三階段結果

新增責任與操作入口見候選 [README](../Candidates/alpha/README.md#第三階段整合)，
pin／series／契約狀態與來源 tree 由候選 metadata 擁有。本階段未改 root 歷史基準。

SC-04 保留原門檻與 node／wildcard／協定範圍，回接至新版 wrapper、Store 與選舉。
實際 loopback UDP 測試涵蓋否決後遲來回包、自然下一筆流量換出口、候選耗盡、手動成員、
TCP winner 保留及交付前否決／原 context 重選。影片 TCP／UDP 用 tracker 差分及推進採樣時鐘
驗證連續慢速確認、單一 tracker 的原子關閉原因與消費狀態；不是牆鐘長時間實播。

SC-05 沿用新版中途錯誤 observer、first-write CloseOnce 及 TCP loss windows，僅補 timing 關聯。
已有實際 first-write／first-read／close callback log、同一 trace／tracker ID、未觀測／重複 first-write
及原生 TCP relay 解包斷言；未宣稱窮盡所有協定快路徑。

SC-06 已將原 50 候選離線情境改為 checked-in loopback 契約，使用實際 Smart／selector、
HTTP CONNECT 代理及 HTTP/1.1／2 TLS DNS 端點。包含 client 續用、原路較慢仍勝出、
兩路靜默、固定／中途切換成員、舊並行請求存續、CONNECT 靜默與取消。
未改 production code 的同 pin 直接上游在冷 TLS 與重用 DoH 靜默情境皆耗盡查詢期限。

首次移植雖可拿到備援答案，原 TLS socket 仍超過查詢預算；保留該失敗後補上握手生命週期，
只在 GotConn 前由查詢擁有，取消時釋放且不寫入節點失敗／假成功。正式首輪 race 又抓到
逾時還原 DNS ID 與背景 Pack 的競爭；主／備援改為啟動前各自複製訊息。
這兩項是移植適配缺陷，不能寫成已證明的直接上游缺陷。

consumer suite 以真實 Smart JSON 驅動固定 localClash commit 的消費函式，核對有效冷卻、
上一輪後的影片證據與 UDP 專屬否決分離。Go 測試與明確 `kind: fixture` 的 runner 都納入
manifest／重播 tree；非 Go fixture 限制在 testdata，不能覆蓋 production source。
套件起初的 Go-only overlay 拒絕已保留，工具增補 fixture 宣告與 3 項回歸後才重新驗證。

- 嚴格雙重播得到同一 tree；focused、shared、race、`with_gvisor` shared 及 producer →
  實際 localClash consumer 全部通過。維護工具 25 項測試通過，root 歷史基準仍重現原 tree。
- 移除 UDP monitor hook 及移除 DoH 握手清理 hook 的獨立快照，分別以缺少否決、原 TLS
  socket 超過查詢預算失敗；未改 production code 的直接上游在相同冷 TLS／重用 DoH 案例
  以 query deadline 失敗。這些控制失敗與正式成功分開記錄，沒有覆寫初次 race 報告。
- 一般完整套件仍未通過，只有 `listener/inbound` 套件失敗，共 14 個頂層項目，包含
  connection reset、context deadline exceeded。原版整包對照先前也有重疊項目與相同類型，
  但失敗集合並不相同，其餘差異未逐項歸因。未設定 inbound concurrent／interop 的跳過旗標；
  第一個完整命令失敗，因此完整 `with_gvisor` 未執行。
- Router、真實出口／播放、巢狀 Docker 協定互通、hosted CI、正式打包／UPX／rolling
  都未由本輪局部結果補齊。第三階段結果是來源與本機契約適配，第四階段仍需驗收及採用決定。

原始證據位於 root `.runtime/stage-3/`：`candidate-002/report.json` 及 `tests-*/report.json`／log、
`candidate-002/tests-consumer/localclash/report.json`／`consumer.log`、`controls.json` 及各控制 log、
`candidate-001/tests-race/1.log`、`tool-fixture-rejection.txt`、`tool-tests.log`、
`legacy-compatibility/report.json` 與彙整 `summary.json`。
完整 SHA、manifest、tree、runner、toolchain、消費端來源及命令以這些報告與 metadata 為準。

## 已知需要決策或適配的地方

- 上游 `adoptUnwrapWinner()` 及 `recordSiteKey()` 的連線關閉已由候選處理；
  後續同步仍需檢查上游新增的清理路徑，普通 TLS 保留責任不能只存在成功路徑。
- 新版 target、Store、cache 及 LightGBM 已重構。不要覆蓋整份 `smart.go`；把必要 hook
  縮到成功勝者發佈、候選資格、錯誤分類、觀測／關閉責任的位置。
- 候選已依 M02 採用上游的一般 SmartTarget／ASN 與協定 scope，額外 ASN 別名已退役；
  等待鍵另隔離地址類型，影片範圍及站點換 key 的串流保護保留。上游自動地區封鎖仍未採用。
- 中途讀寫 error callback、first-write CloseOnce 與丟包增量視窗已沿用上游，相關部分沒有另存重複 Patch。
  後續仍需核對取消／期限分類及實際協定的 relay 快路徑。
- DoH hook 已保留上游 dial／TLS timeout，並將主／備援綁至原查詢期限；查詢取消的未採用握手
  由專屬旗標排除節點品質統計。正式出口及 HTTP/3 wire 仍待產品選測。
- `videoDegradations`／`udpNoResponses` 分離已經過實際 producer → localClash consumer 契約；
  影片實播與正式池重建仍不是本機 JSON／封包測試的覆蓋範圍。
- 舊分發政策含獨立 rolling、checksums、完整 build gate、限定平台的 UPX。root build
  現在只有 host binary 與來源版本；不能稱為原 90 組分發已遷移。

## 建議保留的長期規則

定期觀測直接上游，每次只推進一個完整 SHA；偵測、候選適配、採用及發布分開。
對上游等價實作優先退役 Patch，測試仍留在 root。只有實際同一責任才建立外層 adapter，
不為了消除 diff 另建第二套 Smart 引擎或複製全部上游 API。
不新增任意 patch 數量／行數限制，也不把未知錯誤變成 fallback。

目前已初始化為本地 Git repo，初始分支為 main；尚未設定遠端、推送或部署。
後續由使用者決定公開 repository 名稱與遠端；舊 fork 及現有發布入口維持原狀。
