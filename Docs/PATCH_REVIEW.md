# Patch 價值與留存審查

狀態：Active（現行 14 份 Patch 重新審查）。Owner：Smart 來源維護。
審查日期：2026-12-02。維護 checkout 基準：`d62ebfb`；實作已包含發布提交 `0b8cbaa`。

本輪以現行 Patch 重新評分，取代拆分前 8 份的評分作為維護優先序。
0007 已按意圖拆分，一般 key／ASN 政策也已跟隨直接上游；不能再以舊整包的策略分歧評價它。
目前建議保留 14 項行為責任；0010、0012 條件保留並優先補產品證據，0007、0015 繼續縮小實作。
0017 的明確協定欄位在一般路徑已與上游 scope 重疊，列為可優先驗證退役的實作。
沒有足夠證據支持直接刪掉某一整份現行 Patch。

## 審查依據與評分

可執行範圍由 [lock](../Upstream.lock.json)、[series](../Patches/Mihomo/series)、
[registry](../Patches/registry.json) 及 [contracts](../Contracts/contracts.json) 擁有。
本輪再經 [Alpha 分支介面](https://api.github.com/repos/vernesong/mihomo/branches/Alpha) 核對，
遠端 head 仍與 lock 相同；固定上游連結只供比較，不另立 pin 或套用順序。
MetaCubeX 是傳遞上游，本輪沒有另行合併 Meta。

目的、原始 Codex 任務及使用者後續決定沿用 [意圖索引](PATCH_INTENTS.md) 與
[來源登記](PATCH_INTENT_SOURCES.md)。原始目的、已接受的策略與可替換的實作分開評估。
本輪核對全部 Patch diff、整合後 caller、上游對應程式、契約及實測報告；不是只將舊分數搬到新檔名。

| 維度 | 定義 |
|---|---|
| 價值，0–10 | 刪除該責任會失去多少正確性、可用性、產品能力或診斷能力。10 表示核心正確性；7–9 表示明確但有適用範圍的收益；4–6 表示收益仍需補證。 |
| 留存，0–10 | 在目前直接上游與證據下，繼續承擔這份差異的建議強度。8–10：保留；5–7：條件保留、優先縮小或驗證；0–4：優先退役或替代。不自動授權改變既有契約。 |
| 維護成本，1–5 | 依共享狀態、上游策略分歧、整合位置及資源生命週期判斷，5 最高。行數只作輔助。 |

分數不是成功率、效能提升或發布資格，各列不能相加。`A` 表示現行 Alpha 適配責任，
`H` 表示歷史責任；相同數字不代表同一實作。下表按編號閱讀，實際順序以 series 為準。
改動量由目前各 Patch 的 `git apply --numstat` 取得，排除測試與 diff context；
依序修改同檔會重複計數，不能相加當成相對上游的淨差異，也不能以拆分後的 Patch 數量衡量負擔。

## 現行 14 份評分

| Patch／目的 | 價值 | 留存 | 成本 | 改動量 | 本輪判斷 |
|---|---:|---:|---:|---:|---|
| [A04：DNS 映射目的 IP](../Patches/Mihomo/0004-preserve-dns-mapped-tcp-destination.patch) | 10 | **10** | 1 | +3 / −1 | 保留；最適合先準備上游等價修正。 |
| [A06：模型更新排程](../Patches/Mihomo/0006-keep-model-updates-scheduled.patch) | 8 | **9** | 1 | +25 / −21 | 保留；沿用上游下載與模型管理。 |
| [A07：成功選舉與結果身分](../Patches/Mihomo/0007-coordinate-successful-elections.patch) | 10 | **9** | 4 | +595 / −349 | 保留正確性；快取 writer、mutex 與選擇入口仍是主要整合成本。 |
| [A08：既有串流保留](../Patches/Mihomo/0008-retain-active-streams.patch) | 10 | **9** | 2 | +12 / −40 | 保留；站點換 key 現有實際 caller，不能按舊文當成死碼。 |
| [A09：根路徑探測政策](../Patches/Mihomo/0009-preserve-root-probe-policy.patch) | 7 | **7** | 1 | +10 / −10 | 條件保留既有可達性政策；可由上游等價入口替代。 |
| [A10：觀測、影片處置與 UDP 冷卻](../Patches/Mihomo/0010-monitor-and-cool-scoped-exits.patch) | 8 | **6** | 5 | +702 / −41 | 條件保留；三種責任分別驗收，影片自動關閉最需補證。 |
| [A11：連線階段診斷](../Patches/Mihomo/0011-observe-connection-phases.patch) | 7 | **8** | 2 | +124 / −6 | 保留薄接線；不複製上游 callback／relay／loss sampler。 |
| [A12：同筆 Smart DoH 備援](../Patches/Mihomo/0012-recover-query-scoped-smart-doh.patch) | 9 | **7** | 5 | +514 / −25 | 條件保留；相容修復已完成，真實 DoH 與並行資源驗收仍不足。 |
| [A13：影片 winner scope](../Patches/Mihomo/0013-preserve-video-winner-scope.patch) | 8 | **8** | 1 | +19 / −0 | 保留薄整合；舊一般共用／ASN 別名已退役。 |
| [A14：原請求預算與錯誤分類](../Patches/Mihomo/0014-preserve-request-dial-budget.patch) | 9 | **9** | 3 | +184 / −66 | 保留；歷史延遲不能變成原請求內可用連線的硬取消。 |
| [A15：高優先層恢復後比選](../Patches/Mihomo/0015-reconsider-recovered-priority.patch) | 9 | **8** | 4 | +188 / −42 | 保留已接受的回升目的；層代表與先發算法仍可替換。 |
| [A16：UDP 能力資格](../Patches/Mihomo/0016-require-udp-capability.patch) | 9 | **10** | 1 | +5 / −2 | 保留；放寬健康條件不應放寬協定能力。 |
| [A17：協定選舉隔離](../Patches/Mihomo/0017-separate-transport-elections.patch) | 9 | **7** | 1 | +2 / −1 | 條件保留；一般路徑已由上游 scope 隔離，可優先驗證欄位退役。 |
| [A18：地址家族選舉隔離](../Patches/Mihomo/0018-isolate-destination-family-elections.patch) | 9 | **9** | 1 | +7 / −2 | 保留；限定進行中選舉，不另改解析與持久 winner 政策。 |

A07 的留存由舊整包的 8 調為 9、成本由 5 調為 4，是因舊 key／ASN 分歧已退役，
且預算、回升、能力與等待範圍已有獨立責任；不是把拆分當成效能改善。
A10、A12 的高成本仍在，完整系統的共享狀態與生命週期負擔也沒有因檔案變多而消失。

## 個別審查

### A04：目的地正確性，收益與成本最清楚

[原始目的](PATCH_INTENTS.md#a04)：路由可以使用域名，DNSMapping／DNSHosts 已知的真實 IP
仍須進入 TCP 撥號。現形重用上游 `metadata.Pure()`，只在
[TCP 入口](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/tunnel/tunnel.go#L573)
分開路由與撥號 metadata，不涉及 Smart 排名或 UDP。

[契約](../Tests/Contracts/tunnel/tcp_destination_test.go) 經 tunnel、域名規則及 SOCKS wire
核對 IPv4／IPv6，包含無 IP、顯式域名與 Fake-IP 對照。先前實際 b399 核心的隔離 wire
診斷也顯示候選 4/4、零 Patch 上游兩個映射案例失敗；該證據屬舊 binary 的受控整合，
不是本次 8071 發布核心重新做過相同產品輸入。

留存 10／成本 1：責任獨立、改動小，優先準備上游化。上游同一實際撥號 wire 契約通過，
即可退役 Patch 並保留測試；不需要永久維護這三行。

### A06：保持原排程，不另做模型管理器

[原始目的](PATCH_INTENTS.md#a06)：一次啟動下載失敗，不能讓後續模型更新永遠停止。
上游 [RegisterLgbmUpdater](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/component/updater/update_lgbm.go#L128)
在該錯誤後離開 goroutine；Patch 保留原 tick，下載、驗證與替換仍由上游擁有。

[測試](../Tests/Contracts/component/updater/update_lgbm_test.go) 涵蓋短回應、無效模型、
舊檔／已載入模型及下一 tick 的有效替換。前置對照含可注入 tick 的 seam，不能稱為
完全未修改 production 的對照；router 的自然下載失敗與排程恢復尚未實測。

留存 9／成本 1：範圍值得保留。取得模型更新時間失敗等其他早退仍未涵蓋，
不能描述成修好所有 updater 故障。上游啟動失敗、舊模型存續及下個排程等價即可退役。

### A07：正確性值得留，整合仍不小

[原始目的](PATCH_INTENTS.md#a07)：實際撥號成功才發佈 winner，follower 取得可用成員名稱後
各自建連；失敗／取消及晚到結果不能污染下一次選舉或續期新快取。
現形分開 rank singleflight 與成功結果協調，使用不可變 `UnwrapResult`、結果身分比對及
`unwrapCacheMu`。上游 ranker／LightGBM 繼續共用，沒有保留第二套一般 ASN key 引擎。

[選舉契約](../Tests/Contracts/adapter/outboundgroup/smart_election_test.go) 與
[快取契約](../Tests/Contracts/component/smart/unwrap_cache_test.go) 涵蓋冷選舉、多等待者、
失敗／取消、已移出 provider、晚到結果及替換後 touch/delete。
部分斷言依賴私有介面；CI 通過不代表逐項已在未修改上游完成等價 A/B，也沒有 mutex 競爭成本測量。

UDP 的成功在此指 `ListenPacketContext` 建立 association／承載連線，尚未證明目的端回包；
直接上游亦如此。正式路由器的 UDP/53 診斷已顯示，這種成功不能當成出口 UDP 可用性驗收。

留存 9／成本 4：責任比拆分前集中，但仍跨六個 production 檔案，
改寫選擇入口、cache writer 與背景清理，不能稱為小補丁。
優先縮小結果存取／發佈介面，審查退役別名後仍傳遞的 `asnNumber/cacheASN` 相容參數；
這不包括刪除上游仍使用的 ASN 主 key 判定。上游實際 caller、身分及串流契約等價才退役，
不能用 private 型別相同或編譯失敗判斷價值。

### A08：站點換 key 的保護現在正在使用

[原始目的](PATCH_INTENTS.md#a08)：新 winner、key 或品質變化主要影響新請求；
一般既有 TLS 串流保留，明確封鎖仍有關閉語意。A07 移除成功選舉時的關閉，
A08 保護 `recordSiteKey` 與 `closeSameConnection`，A10 則另有影片單 tracker 處置。

舊審查所寫「`recordSiteKey` 沒有 production caller」已不適用。M02 採用上游一般 key 政策後，
`selectProxiesWithState` 在共用／未知 ASN 分支重新呼叫它；直接吸收上游
[站點記錄的批次 close](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/adapter/outboundgroup/smart.go#L1171)
會重新引入中斷。
[逐塊串流](../Tests/Contracts/adapter/outboundgroup/smart_stream_test.go) 與
[站點換 key](../Tests/Contracts/adapter/outboundgroup/smart_target_policy_test.go) 已走實際 caller／CONNECT／tracker。

留存 9／成本 2：保護有當前執行價值。舊 VM 的固定成員切換後 10 秒串流續傳，
僅證明那次切換的連續性，沒有證明 A08 的全部分支。
上游在 winner、key、品質及倍率回升後均保留實際串流，才可用等價機制替代。

### A09：可達性策略，不能當成完整網站品質

[原始目的](PATCH_INTENTS.md#a09)：保留根路徑探測及 403／405 可達、503 異常、
取消不記失敗的語意。上游 [ProbeURL／ClassifyResponse](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/component/smart/response.go)
使用 robots 路徑及內容分類；兩者是不同政策，不宣告等價或普遍優劣。
根路徑來自舊上游相容選擇，沒有找到使用者要求永久禁用 robots.txt 的獨立證據。

[實際入口測試](../Tests/Contracts/adapter/outboundgroup/smart_stream_test.go) 核對傳給 prober 的
URL、狀態及取消，prober 為受控替身。HTTP 根路徑的拒絕回應不能保證帳號、地區、
真正 URL 或內容可用。

留存 7／成本 1：條件保留，避免增加自有內容分類清單。若上游可選政策在真正 Smart probe
入口通過相同路徑與狀態／取消契約，可直接替代；僅分類 helper 相同不足以退役。
改採其他封鎖政策則須記錄具體產品決定。

### A10：最大產品不確定性，三項責任分開處理

[原始目的](PATCH_INTENTS.md#a10) 橫跨觀測、影片持續劣化、UDP 無回包與交付前失效重選，
不應對整包作同一長期承諾。

| 子責任 | 留存 | 證據與取捨 |
|---|---:|---|
| tracker 觀測、處置原因及 consumer 介面 | 8 | producer → 固定 localClash consumer 已驗證；不是播放改善證據。 |
| UDP/443 零回包後否決後續出口、交付前重選 | 7 | 有實際 UDP 封包／遲回包、候選否決與重選契約；採樣時鐘由測試推進。既有 association 仍可收包，不污染 TCP winner／共用 host-failure。 |
| googlevideo 持續低吞吐後關閉單一 tracker | 5 | 可促使重建，但固定門檻的播放收益、誤判與重選結果尚未由真實影片對照證實。 |

現形沿用 128 bytes 上傳、UDP 無回包 5 秒、影片連續慢速 2.5 秒與資料量／速率條件，
冷卻 5 分鐘。影片停播／零下載會重設慢速視窗；這些保護有界定作用，沒有證明門檻普遍適合。
影片一次符合條件的觀測即可標記冷卻，並影響同 node／wildcard／協定的後續選擇；
不能將程式中的「confirmed」寫成多來源獨立證實。

[影片／普通 TLS](../Tests/Contracts/adapter/outboundgroup/smart_active_monitor_test.go)、
[UDP 遲回包](../Tests/Contracts/adapter/outboundgroup/smart_udp_no_response_test.go)、
[交付前重選](../Tests/Contracts/adapter/outboundgroup/smart_udp_reselection_test.go) 與
[producer](../Tests/Contracts/adapter/outboundgroup/smart_consumer_test.go) 有來源契約。
**UDP monitor 只包裝非 INNER、帶 wildcard 的 UDP/443**。目前 iStoreOS UDP/53 DNS 超時
不能用來證明此分支應否決而未否決，也不能證明此分支造成超時；其他共享路徑仍須個別歸因。

留存 6／成本 5：條件保留，優先補自然時鐘下的影片低碼率／暫停對照、播放恢復與 UDP 後續選點。
若重做，讓觀測介面、UDP 否決、影片自動關閉可分別驗收／退役。
移除影片關閉須同步處理 SC-04 與 consumer，不能連帶刪除 UDP 資格及原 context 內重選。
池重建、評分聚合及 UI 仍屬 localClash。

### A11：有實際診斷價值，維持薄接線

[原始目的](PATCH_INTENTS.md#a11)：以相同 trace／tracker ID 區分 proxy-connect、
stream-ready、first-write、first-read 與 close，保留原 latency 意義。
沿用上游 [callbacks](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/common/callback/callback.go)、
[error observer](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/common/callback/error_callback.go)
及 [loss sampler](https://github.com/vernesong/mihomo/tree/d7c67333617e162f698a1339bb0b7fc9aa7547d6/component/smart/tcpstats)，
不另外維護通用傳輸 wrapper。

[契約](../Tests/Contracts/adapter/outboundgroup/smart_observability_test.go) 覆蓋真實 callback 接線、
缺失／重複 first-write 及原生 relay 解包。舊 VM 的真實 VLESS 串流已觀察到同 trace 的寫／讀／關閉
與 tracker 關聯；未窮盡所有傳輸。first-write 只在 NeedHandshake 分支觀測，
缺失時仍須顯示 `unobserved`，不能補成零或聲稱測到應用層完整 TTFB。

留存 8／成本 2：對 A07、A10、A12 的維護有直接價值，但沒有全面零效能成本證據。
上游同時提供等價事件、關聯與 wrapper／relay 行為即可退役自有 timing 接線。

### A12：同筆查詢的可用性修補，生命週期成本最高之一

[原始目的](PATCH_INTENTS.md#a12)：TCP DoH 靜默時，在同一筆原期限內試另一個合資格 Smart
出口；有效 DNS 回覆才換 client，舊 HTTP/2 活動請求繼續。
現形在原剩餘期限的一半後評估備援，保留主路成功機會；限制在明確 Smart／selector 路徑，
尊重固定成員與選路變更，HTTP/3 不走這個 TCP 備援分支。

[DoH 契約](../Tests/Contracts/dns/doh_contract_exports_test.go) 包含 50 個 loopback HTTP
代理候選的冷／快取 TLS、重用 HTTP/1.1／2、主路較慢可成功、並行舊請求、
取消與 GotConn 前握手釋放。原版上游靜默對照會耗盡期限；其中握手資源歸屬是移植時
修正的缺陷，不能倒寫成原始使用者逐項要求或直接上游同樣有錯。

第一輪 CI 的全部 12 個 Go120 目標曾因本 Patch 使用 `context.AfterFunc` 而編譯失敗，
責任確實在 Patch。現已改用未修改的上游 `common/contextutils.AfterFunc`，
補握手生命週期契約，重跑後 12 個及完整 90 目標均成功；原失敗保留。
這是沿用上游相容能力，沒有新增自有 backport，也沒有證明真實 WAN 備援收益。

留存 7／成本 5：已有清楚的受控收益，仍跨 DNS transport、Smart 選點與 tracker 取消統計。
優先補真實 TCP DoH、舊並行請求及取消後資源觀察，避免擴展到更多 group／傳輸。
未套此 Patch 的上游通過相同實際查詢及生命週期契約，即可替代；不能僅靠一個快取 client 成功。

### A13：已完成一般政策收斂，只審影片差異

[原始目的與 M02 決定](PATCH_INTENTS.md#a13)：一般 key／ASN 跟隨上游；
googlevideo 的 wildcard、協定範圍及影片／普通 TLS 分類另留薄整合。
現形只在 `smart_choice.go` 增加 19 行，沒有自有 `CdnASNs` 表或 ASN winner 別名，
上游 `SmartTargetKey`、`SharedASNs`、claimed rule、site key 與 `NetScopedTarget` 已直接共用。

[主 key／站點重映射測試](../Tests/Contracts/adapter/outboundgroup/smart_target_policy_test.go)、
[winner scope](../Tests/Contracts/adapter/outboundgroup/smart_election_test.go) 及
[快取獨立性](../Tests/Contracts/component/smart/unwrap_cache_test.go) 支持新政策接線；
M02 的 A/B、實際 CONNECT／逐塊串流與舊政策失敗記錄保留於[歷史採用記錄](#a13-upstream-review)。
未測出影片播放改善或跨協定同出口產品收益。

留存 8／成本 1：舊版一般 key／ASN 的低留存理由已解除，不能再據此建議重寫本 Patch。
影片 scope 仍供 A08／A10 使用；上游在實際分類、影片／普通目標與協定隔離、
tracker 入口均等價後可退役，無須恢復舊別名。

### A14：原總期限是約束，歷史延遲只是提示

[原始目的](PATCH_INTENTS.md#a14)：歷史握手時間很短，不應硬取消原請求期限內仍可成功的連線；
UDP 首候選靜默也不能吃掉後續候選全部機會。內部競速取消、原請求取消／期限、
單次嘗試期限與真實 transport failure 分開，未採用連線須關閉。

[撥號](../Tests/Contracts/adapter/outboundgroup/smart_dial_test.go) 與
[UDP 預算](../Tests/Contracts/adapter/outboundgroup/smart_selection_test.go) 契約覆蓋原 deadline、
候選分配、取消分類及 late result 釋放。先前同 bytes 對照中，42ms 握手歷史變成 1 秒、
仍在原 2.5 秒內可用的 CONNECT 案例，上游失敗、候選成功；
這是受控可用性證據，不是 WAN 效能測量。

留存 9／成本 3：保留總期限及可用候選機會，具體 hedge／排程機制可替換。
UDP 的分配也不是證明所有遠端 UDP relay 會回包。上游同一撥號、原因分類、
期限與釋放契約等價即可退役；A15 的先發策略不應混入本責任。

### A15：回升目的已接受，算法仍可縮小

[原始目的](PATCH_INTENTS.md#a15) 來自 T06 的明確接受：低層已有 winner，高倍率成員恢復後，
新請求可重新比選，既有串流繼續。不是單憑舊分數或後來遷移 prompt 發明的新需求。

現形區分 `SelectedAt` 與快取 touch，記錄原先合資格高層，檢查資格恢復／定期重查，
保留各倍率層代表並給偏好層有界先發；較低層開始不會提前取消仍在原期限內的高層。
固定成員繞過此策略，上游排名繼續作為輸入。
[倍率契約](../Tests/Contracts/adapter/outboundgroup/smart_selection_test.go) 與先前 loopback
CONNECT／echo 對照支持恢復後下一筆回升；尚無真實訂閱池的長時間吞吐、誤選率或先發成本比較。

留存 8／成本 4：目的應保留，具體層代表、窗口、資格欄位與重查算法不必永久照搬。
優先找上游候選／健康／撥號接點縮小，而不是另複製 ranker。
上游同筆完整預算、恢復後比選及舊串流契約等價，或使用者接受具體產品策略改變，才可退役。

### A16：能力條件不應被健康放寬繞過

[原始目的](PATCH_INTENTS.md#a16)：正常、放寬／不健康候選與 follower 都不能為 UDP
選到 TCP-only 成員。現形只補候選分支及 follower 的 `SupportUDP` 資格檢查。
[契約](../Tests/Contracts/adapter/outboundgroup/smart_selection_test.go) 包含實際
`ListenPacketContext` 選擇入口及候選分支，代理為測試替身。

留存 10／成本 1：可獨立上游化的資格一致性修補。
宣告支援 UDP 不代表節點或遠端 relay 一定回包，本 Patch 不能解釋或修好當前所有 UDP 超時。
上游所有候選及 follower 分支等價才退役，不以主路已檢查能力代替。

### A17：winner scope 與進行中隔離仍分開判斷

[原始目的](PATCH_INTENTS.md#a17)：不同協定的進行中結果／失敗不互相污染，同協定仍去重。
一般 winner 現已沿用上游 `NetScopedTarget`，因此普通相同 target 的 TCP／UDP
在進入 flight 前通常已有不同 cacheTarget。這讓原有測試通過本身不足以證明額外欄位不可缺。

本輪從目前完整來源 tree 建立兩個新隔離快照，只在反事實快照移除 flight key 的明確協定欄位，
保留 network-scoped cacheTarget、地址家族及相同測試 bytes：

| 案例 | 現形 | 只移除明確協定欄位 |
|---|---|---|
| 原有 `TestSmartConcurrentSelectionSeparatesTCPAndUDP`，一般相同 target | PASS | PASS |
| 合成邊界：TCP target=`udp|X`，UDP target=`X`，相同 host／家族 | PASS | FAIL：UDP 等到 TCP 選舉，再拒絕 TCP-only winner |

另補跑包含第一列在內的六項既有協定、主 key／影片、UDP association 與地址家族契約，
兩個快照均為 6/6 通過。這些是來源契約，不是實際產品入口的完整驗收。

第二項走 `prepareDialSelection` 與同協定 follower，但使用代理替身及合成 target。
目前找到的 tunnel 指派是 `RuleType [Payload]`，後續主 key 來自規則、ASN、站點或影片整合；
尚未找到正式設定會產生這組 `udp|X` target 的路徑。它只顯示任意字串的前綴命名空間可碰撞，
不能將合成邊界升格為已知產品故障，也不能拿它永久阻止等價退役。
原始失敗 log、相同診斷測試 bytes、改動前後檔案 hash、完整 argv／toolchain
存於 `.runtime/patch-review-20261202-001/`。

留存 7／成本 1：協定隔離目的仍為價值 9，但這個額外欄位的獨立產品必要性已降低。
下一步從合法 target 的真正 tunnel／DNS 與影片入口確認無欄位候選的協定隔離及同協定去重；
若等價，可讓上游 scope 承擔目的，退役 A17 並重生 A18 接線，保留行為契約。
退出不要求支援產品不會產生的任意合成 target。此反事實不是未修改上游對照，
本輪不改任何維護輸入，也未將診斷用例直接加入正式 overlay。

### A18：只隔離等待結果，不另做 DNS 策略

[原始目的](PATCH_INTENTS.md#a18)：IPv6 的進行中失敗不能讓可用 IPv4 提前失敗；
同家族請求仍可協調。現形在 flight key 加 `AddrType`，遵守 Host 優先，
將 mapped IPv4 歸回 IPv4，不改解析順序或持久 winner scope。

[地址家族契約](../Tests/Contracts/adapter/outboundgroup/smart_selection_family_test.go)
包含 IPv6 失敗／IPv4 成功的實際並發撥號、hostname 邊界、mapped IPv4 與同家族等待。
端點及代理為受控本機情境；未做路由器真實雙棧產品驗收。

留存 9／成本 1：局部隔離直接保護可用性，不與 A17 的協定欄位互相取代。
上游相同 caller、失敗隔離及邊界等價即可退役，不能只比較 key 字串不同。

## 證據狀態與限制

目前實作以發布提交 `0b8cbaa9f773f31be06188635422c7cfa51ed917` 為比對基礎：
Patch manifest 為 `fa7dbdd0b2c03c90e108df35ee9cdb9382dc464a3abd449f18bf09dcc05e1e7c`，
含 20 份測試／fixture overlay 的來源 tree 為 `fff686068b3f2b734e5f6b186e626ba1381767ee`。
分發另注入固定 CA，發布 source tree 為 `8f4a73e31a73904057cbcc5f488a09998599bae3`；
兩者不是同一階段的 tree，不能混用。

| 證據層 | 目前可支持的結論 | 不支持的推論 |
|---|---|---|
| 來源／契約 | root 已採用；嚴格雙重 replay、受影響契約及必要建置有對應報告；修復輪 51 項 Python 工具測試通過。 | 所有 Patch 已有真實產品因果證明，或所有原版上游逐項 A/B 已完成。 |
| 完整分發 | [CI 46701689330](https://github.com/qoli/mihomo-smart-maintenance/actions/runs/46701689330) 95/95 jobs、90/90 builds，含 12 Go120；完整 native／gVisor／race 與固定 consumer 通過。 | 所有架構已在實機跑過，或影片／UDP／DoH 的產品收益已成立。 |
| 公開發布 | [smart-0b8cbaa9f773](https://github.com/qoli/mihomo-smart-maintenance/releases/tag/smart-0b8cbaa9f773) 為公開 prerelease，134 assets，含完整原 Alpha 類型與來源／校驗；四平台 GHCR 及 consumer 的 amd64／arm64 實際 bytes 有驗證。 | 更新到該 release 即等同產品驗收 PASS。 |
| 先前 iStoreOS VM 消費端 | 8071 發布 binary 版本為 `smart-ud7c67333617e-pfa7dbdd0b2c0`；既有工作區的停止後更新、重複更新、隔離 config-test 與啟停／重啟已實測，三輪 Smart TCP 各為 200／200／204。 | 首次安裝、LuCI 一鍵更新、非空自訂網站保留、ARM runtime 或逐 Patch 功能都已驗收。 |
| 該次 VM 的 UDP 失敗 | 三個運行轉移的 Smart UDP/53 DNS 均超時；可歸屬的 SS WAN 出站有封包、未見匹配回包，根因未明，整體 **PARTIAL**。 | 因來源／doctor／LAN direct 正常，或另一個正式路由器案例已歸因，就可倒填這三筆根因或把 UDP 寫成通過。 |
| 本次正式路由器 UDP/53 | ARM64 發布核心已由實際 PID／SHA 核對；一組 VLESS 節點失敗可在零 Patch 與獨立 Xray 的同一固定端點重現，同節點 TCP 及另一節點 UDP 成功。 | 所有舊 VM 失敗均同因、某項服務端設定已查明，或 UDP/443／全部 Patch 已完成產品驗收。 |
| 舊 VM 的局部 Patch 證據 | b399 binary 的 A04 隔離 wire、A11 真實 trace，固定切換的舊串流，以及五個來源測試執行檔的 61 頂層／107 子案例各有原始結果。 | 舊 binary 的局部觀察直接等於新 binary 同場景重測，或含 stub／時鐘測試等於產品 PASS。 |
| macOS 並發基線 | 同 pin 零 Patch 上游亦重現 VLESS 並發 reset 問題族；候選與上游失敗 leaf 集合不同，失敗保留。 | 歷史 14 項 inbound 失敗已逐項找到同一根因，或所有未釐清失敗可由「上游一直如此」排除。 |

lock 的 `scope.pending_contracts`／來源採用時的 distribution-pending 欄位是當時的來源快照；
其 CI-01 pending 不能取代後來已成功的發布報告。本次文件審查不改 source manifest 或 lock，
也不將產品 PARTIAL 改為 PASS。CI 的 consumer 固定來源為 `1d1beddb0375783c544309a602ab3e16944b1d8b`，
不等於目前 localClash 發布版本的完整 runtime 驗收。

上述 VM 的 8071 binary SHA-256 為
`8071df1f851410e42a7942b6d53c31aa031594428f2757f78a9ba392e3ccf5a0`。
產品場景實際從未發布候選 b399 升至 8071；不能描述成已覆蓋「舊正式 Smart → 新正式 Smart」。
上述 VM 結果沿用原實測版本；本次另增正式路由器診斷，沒有重跑 VM 或完整 CI。

本機證據位於忽略的 `.runtime/`，不提交訂閱、配置、封包或 binary：

| 證據 | 位置與範圍 |
|---|---|
| 最新來源與 Go120 修復 | `.runtime/ci-go120-fix-001/verification.json`、`final-replay/`、`final-race-replay/`；首次失敗與修復後結果分開保存。 |
| hosted 發布與獨立核對 | `.runtime/ci-release-002/report.md`、`report.json`、`completed-scopes-audit/verification.json`；本輪再核對 GitHub run success、release 非 draft 與 134 assets。 |
| 新版消費端產品驗收 | `/Volumes/Data/Github/localClash/.runtime/istoreos-acceptance/20261202-smart-release-consumer-001/report.md` 與 `report.json`；實測 binary、首個 UDP 失敗及 NOT_RUN。 |
| 舊 binary Patch 覆蓋 | `/Volumes/Data/Github/localClash/.runtime/istoreos-acceptance/20261201-root-c480758-001/report.md`、維護庫 `.runtime/vm-acceptance-001/`；版本與產品／來源契約分開。 |
| macOS 基線重分類 | `.runtime/stage-4/macos-baseline-review-001/report.json`；只重分類已比較的問題族，沒有倒改失敗 log。 |
| 原始目的與預算／回升 A/B | `.runtime/0007-intent-check/`；相同測試 bytes、原版 production 上游與候選的 loopback CONNECT／echo。 |
| M02 key／ASN 採用 | `.runtime/0013-key-review-001/`、`.runtime/0013-adoption-001/`；新舊政策不同、使用者決定及新契約，不宣告舊政策等價。 |
| 本次 A17 反事實 | `.runtime/patch-review-20261202-001/report.json`、`setup.json`、各快照原始 log；固定 MetaCubeX Go 1.26.11，兩個診斷案例及六項既有 scope／家族契約的兩份來源對照，保留預期的合成邊界失敗。 |
| 正式路由器 UDP/53 歸因 | localClash `.runtime/istoreos-acceptance/20261202-formal-router-smart-udp-001/report.md`、`report.json`、`probes/matrix.json`、`independent-verification.json`；15 筆 oracle、實際 socket peer、首個失敗與收尾。零 Patch 構建在維護庫 `.runtime/formal-router-udp-001/build.json`。 |

<a id="formal-router-udp-review"></a>
### 正式路由器 UDP/53 的責任邊界（2026-12-02）

正式 OpenWrt ARM64 的執行中 binary SHA 為
`f3c38a246886f4ab2741ecd9e5d51526763e18e8fe4b23bcb33f36dc7b7d45f7`，
版本與上述發布相同。LAN 第一筆 UDP/53 經 Smart 選中 VLESS／Reality／Vision 節點 A 後超時；
另一筆經同 Smart 的節點 B 有有效回覆。後續繞過 Smart、保留原節點定義比較：
A 對 1.1.1.1 與 8.8.8.8 的 UDP 都超時，同 A 的 TCP DNS 成功，B 對 1.1.1.1 的 UDP 成功。
發布核心與同 pin 零 Patch 核心呈相同模式。

上游 `packetConn.RemoteDestination()` 只回報配置中的 server hostname，不能用 UDP controller
欄位宣稱已固定實際 WAN peer。因此另在私有診斷配置固定 A 的 IP、保留 SNI／驗證參數，
由 PID 所有的 socket inode 與 `/proc/net/tcp{,6}` 取得實際 IP／port 的匿名 hash：

| 固定相同 A 端點 → 1.1.1.1 UDP/53 | 結果 | 實際 socket peer |
|---|---|---|
| 發布 Mihomo | 25.020 秒超時 | 相同 IP／port |
| 同 pin 零 Patch Mihomo | 25.021 秒超時 | 相同 IP／port |
| 獨立 [Xray v26.11.9](https://github.com/XTLS/Xray-core/releases/tag/v26.11.9) | 25.022 秒超時 | 相同 IP／port |

Xray 也通過同 A 的 TCP DNS及 B 的 UDP DNS正控制。這組重現不需要任何維護 Patch，
也沒有證據指向 Mihomo 獨有的回歸；責任已收斂到該節點／端點的 UDP／XUDP 轉發或回程路徑。
未取得遠端設定或服務端封包證據，不能斷言是哪個 ACL、NAT、關閉 UDP 的設定或網路段。

`udp: true` 是能力聲明；[上游 UDP 選點](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/adapter/outboundgroup/smart.go#L307)
在 PacketConn 建立後採用 winner，尚未確認目的端回包。localClash 自動池驗證的是 HTTPS／DoH，
不是一般 UDP/53 資料報；因此「已進合格池」與 TCP 可用不能保證這筆 UDP 可用。
0010 的 UDP monitor 又限定 UDP/443，不能以本次 UDP/53 未冷卻判為該 Patch 失效。
後續重點是 UDP 回包觀測與明確的資格／選點政策，不是重寫 0007 或回退一般 key／ASN。

本次共 15 筆 oracle，7 筆有效 DNS 回覆、8 筆超時；首次失敗未被控制組成功覆蓋。
這不重分類舊 VM 的 SS／SOCKS 失敗，也不推論 A 的所有 UDP／QUIC 均不可用。
診斷程序已停止，正式 PID、配置及已核對輸入／選擇狀態保持基線；產品驗收仍為 PARTIAL。

## 建議的維護順序與退役方式

1. A04、A06、A16 優先準備獨立上游等價修正；接受後由同一行為契約判斷退役，
   不把本地實作或歷史 commit 形狀當成永久要求。
2. A07 的結果身分／發佈與 A15 的恢復比選是主要程式縮小目標。
   維持上游 ranker、一般 key／ASN 與模型，不恢復已退役的別名；
   A14 保留原期限，A08 的站點換 key 保護保留實際接線。
3. A10 優先補影片處置收益與誤判、自然 UDP/443 後續選點證據。
   本次正式路由器 UDP/53 已收斂到特定出口路徑；舊 VM 失敗仍依原證據追查，不能借它宣判 A10。
   若提出縮成觀測或拆開處置，需列明 SC-04／consumer 的具體行為取捨再決定。
4. A12 優先補真實 TCP DoH、主路較慢仍成功與舊 HTTP/2 請求的產品證據，
   同時保持上游相容工具與取消資源契約；A11 提供必要診斷。
5. A17 優先驗證合法產品 key 下可否由上游 scope 取代，證據等價時退役額外欄位，保留協定隔離目的。
   A09 遇到上游等價設定時縮小；A13、A18 按實際分類／並發 caller 等價退役，無須為減少 Patch 數量合併目的。

整合相依不等於功能價值：A08 與 A07 共同保護串流；A13 提供影片分類；
A15 接在 A07／A14；A10 接入選舉、資格與 tracker；A12 重用選點、競速與取消原因。
移除一份後其餘 hunk 無法套用或 private test 無法編譯，只證明整合相依。
退役要從乾淨上游重建剩餘最小接線，必要時調整測試存取入口，保留相同外部行為斷言。
退出條件仍由 registry／契約擁有；本審查不增加 Patch 數量、行數或同步週期上限。

本次文件核對包含 `python3 Scripts/maintain.py verify`、`git diff --check`、
series 的 14 份評分／個別審查覆蓋、numstat、64 個本機 Markdown 連結／anchor，
以及來源輸入修改前後 hash。A17 診斷保留合成邊界的反事實失敗，不把它算成現形測試失敗；
其餘既有六項 scope／家族契約在兩個快照均通過。
核對結果另存 `.runtime/patch-review-20261202-001/document-checks.json`。

## 歷史評分快照

以下只供追溯，不是現行 14 份的分數。完整舊分析、歷史 H01–H14 對照及原始限制保存在
[發布時的舊審查](https://github.com/qoli/mihomo-smart-maintenance/blob/0b8cbaa9f773f31be06188635422c7cfa51ed917/Docs/PATCH_REVIEW.md)；
目前目的與責任對照由意圖索引擁有。

| 2026-12-01 拆分前責任 | 價值 | 留存 | 成本 | 當時改動量 |
|---|---:|---:|---:|---:|
| A04 | 10 | 10 | 1 | +3 / −1 |
| A06 | 8 | 9 | 1 | +25 / −21 |
| A07 整包 | 10 | 8 | 5 | +931 / −351 |
| A08 | 10 | 9 | 2 | +12 / −40 |
| A09 | 7 | 7 | 1 | +10 / −10 |
| A10 | 8 | 6 | 5 | +702 / −41 |
| A11 | 7 | 8 | 2 | +124 / −6 |
| A12（Go120 修復前） | 9 | 7 | 5 | +513 / −25 |


<a id="a13-upstream-review"></a>
## 歷史採用記錄：0013 舊 key／ASN 與上游比較（2026-12-01）

本節保留政策採用當時的比較與測試結果。「候選」、「本輪」及尚未執行的範圍均指當時；
現行來源、發布及產品驗收以本文前半部為準，不把後來結果倒填到歷史實驗。

狀態：已依 [M02 使用者決定](PATCH_INTENT_SOURCES.md#m02) 套入正式來源候選；驗證範圍見下文。
拆分提交為 `b473814`。比較階段網路 fetch 的 Alpha head 與候選 pin 相同；採用沒有改上游 pin。
上游仍使用 ASN，但把它放進服務 key 的判定；採用前 0013 保留舊版「原 target＋ASN 別名」政策。
下表是採用前後的決策比較，現行 0013 已改名為 `0013-preserve-video-winner-scope.patch`。

| 決策 | 採用前（b473814） | 採用的上游一般政策 |
|---|---|---|
| 基本 target | 保留規則提供的 SmartTarget；未提供則使用站點 wildcard | `prefer-asn` 關閉時保留 target；啟用時先判斷規則是否代表單一服務 |
| ASN 的位置 | target 未命中時，借用同 group／config 中第一個尚有效的 ASN winner；target 與別名指向同一結果 | 不另建 ASN winner 別名；寬泛 target 可改為 ASN，窄服務規則仍保留規則 key |
| 寬泛／提供者規則 | winner policy 不用上游的規則規模、ASN 多樣性及 service claim 判定 | 已知集合、足夠大的規則或足夠多不同網路可按 ASN／站點分開；可靠 service claim 可歸回服務規則 |
| 共用網路／未知 ASN | 原 target 繼續存在；只有舊 CDN 排除表限制別名 | 共用或未知網路使用站點 key，已記為站點的目標保持站點 scope；歧義 claim 不採用 |
| `prefer-asn: false` | 不主動查 ASN；若 metadata 已帶 ASN，仍可能讀寫別名 | 即使 metadata 已帶 ASN，key 政策仍遵從開關，不按 ASN 合併 |
| 一般 TCP／UDP winner | 共用持久 winner；進行中選舉已另由 0017 分協定 | UDP winner 加協定 scope，TCP／UDP 可以有不同出口 |
| 共享網路表 | 自有 `CdnASNs`，31 個項目 | `SharedASNs`，52 個項目；集合包含舊表，再多 21 個項目 |
| 影片 scope | googlevideo 保持專用 wildcard、協定及無別名範圍 | 通用 key 設計沒有這個完整影片例外；原型保留薄整合 |

程式依據：上游的 [SmartTarget 判定](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/component/smart/target.go#L209)、
[實際選擇入口](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/adapter/outboundgroup/smart.go#L910)、
[協定 scope](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/adapter/outboundgroup/smart.go#L488)
與 [單 key 快取](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/component/smart/cache.go#L194)。
兩份 ASN 表的比較是程式集合差異，不是對所有網路實際服務歸屬的外部驗證。
例如 14061、24940、31898 位於上游共享表而不在舊表；舊別名可把這些網路上不同服務的
winner 合併。localClash 的來源設定預設啟用 prefer-asn，該判定與產品有直接關係；
本輪沒有讀取正式 runtime 設定或操作 router。

### 實際影響的受控對照

在完整候選的兩個全新 source snapshot 中，使用相同測試 bytes；原型只在選擇 key 與 cache
別名兩處改用上游政策，保留選舉身分、原請求預算、倍率回升、影片隔離與不關閉串流的 hook。
這是「上游 key 政策接回現有候選」的實驗，不是未修改原版上游的完整驗收。

| 場景 | 舊政策觀察 | 上游政策原型觀察 |
|---|---|---|
| 兩個不同服務規則帶同一 ASN 14061；第一筆只有 A 可用，第二筆 B 已可用且較快 | 第二個服務仍走 A；B 撥號數為 0，metadata 已帶 ASN 時開關 true／false 都可重現 | 第二個服務重新比選並走 B；A 原有 CONNECT／tracker 串流仍完成 echo |
| 同站點在寬泛規則下由專用網路轉共用網路，再回到另一專用網路 | target 一直是原規則，三筆都走 A | target 由 ASN 轉為站點並保持站點 scope；三筆依次 A／B／B，A 原串流持續完成 echo |
| TCP 已有 winner 後準備 UDP | 準備階段直接讀到同一 winner | UDP key 未命中，可自行選舉；此項是選擇準備觀察，不是外部 QUIC 驗收 |
| 服務／寬泛／共用／未知／已認領與歧義 claim／影片 | 11 組狀態矩陣保留原 target，符合條件時傳入 ASN 別名 | 服務規則保留，寬泛專用網路用 ASN，共用／未知用站點，可靠 claim 用服務規則，影片專用 scope 保留 |

上游的 [recordSiteKey](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/adapter/outboundgroup/smart.go#L1171)
首次記錄站點時會關閉仍按網路 key 的既有連線。採用其 key 判定時必須繼續保留 0008 的
「只記站點、保留串流」修補；不能連同這個 close 行為一起吸收。原型已走過此分支並交換資料。

證據位於 root `.runtime/0013-key-review-001/`：`upstream-fetch.json`、`experiment.json`、
兩組 `key-review-report.json`／JSONL、`existing-contracts-report.json` 與 `comparison.json`。
每組有 15 個選擇觀察，另執行相同的倍率回升／可用慢撥號目的測試。
這些 CONNECT 端點是 loopback 替身，不是 ChatGPT／Pinterest 實際出口或播放效益測量。

### 已採用的縮小方式

使用者明確同意後，正式候選採用上游的一套 key 判定，0013 縮為影片範圍薄補丁：

1. 一般 winner 使用上游的 SmartTarget 判定及 `NetScopedTarget`，刪除額外 ASN 別名與自有
   `CdnASNs` 表，讓排名、統計與 winner 沿用同一主 target。
2. 保留影片 wildcard／協定的必要差異，以及 0008 的站點換 key 不關閉既有串流修補。
   0007 的成功選舉／身分、0014 的原預算、0015 的恢復後比選仍各自維護。
3. 已以新政策的實際 caller／資料交換測試替換「必須一般共用／必須存在 ASN 別名」的舊政策
   斷言；保留晚到結果、期限、取消與串流斷言，並更新 SC-02 的已知範圍及意圖記錄。

比較階段的原型 `proposed-video-bridge.patch` 為 48 行，採用前 0013 為 189 行；正式檔
增加意圖／決定來源標頭後為 49 行，只修改 `smart_choice.go`，不再修改 cache.go。
這是責任縮小的結果，沒有行數目標。
完整實驗 series 需要重生 0015／0010 的上下文，其功能修改保持原樣；嚴格套用 14 份後，
包含原 19 份 overlay 的 tree 等於已測原型。首次 0015 context 衝突保留在
`replacement-replay-001/report.json`；適配後見 `replacement-replay-002/report.json`，沒有 fuzz／跳過。

現有 focused 來源契約對照：舊政策 55 個頂層測試通過；原型 53 通過、2 失敗。
失敗為 `TestSmartWinnerScopeRetainsGeneralSharingAndVideoIsolation` 的一般共用分支，及
`TestUnwrapCacheASNAliasRetainsElectionAndExpiry`。這兩項證明已記錄政策確實改變，不能把
它們直接刪除後宣稱上游等價。以上數字屬比較階段的舊契約原型，不是正式採用後的測試結果。

取捨是一般 TCP／UDP 可以分別選出口、不同服務不再因舊 ASN 別名共用 winner，部分排名／
統計改用上游 target，可能需要重新累積。它可能改變依賴同出口假設的工作負載，尚無實際
Pinterest／跨協定產品對照。原始任務要求穩定與串流保留，不能單憑未找到「必須共用」的
prompt 就把兩套政策宣告等價。M02 已記錄使用者對上述具體方案的接受；本次按此決定更新
候選 Patch、契約、manifest 與 expected tree；該次 M02 採用尚未改 root 歷史基準。

### 正式來源與新契約

正式 production tree 與已審查的 key 政策原型相同。0015／0010 只重生上下文，0008 的
站點記錄仍保留串流，沒有吸收上游的批次關閉動作。上游 target.go／SharedASNs 與
NetScopedTarget 直接共用，不另複製一份規則判定。

`winner-scope` suite 有六組頂層契約：快取 target 獨立、一般協定／影片 scope、11 案主 key
判定矩陣、不同服務的真實 CONNECT 比選與同服務跨 ASN 保留、站點換 key 的逐塊串流，
以及不沿用 TCP winner 的 UDP association。舊政策在同一組新測試全部失敗，採用後全部通過；
取消、期限、晚到結果與原有倍率／串流斷言另外保留。新增案例使用取消 gate，避免以短延遲
競賽判斷第二個服務能否比選。UDP association 案例使用受控 PacketConn，未聲稱為外部 QUIC。

本輪證據在 `.runtime/0013-adoption-001/`：`authorization-source.json`、
`old-policy-control-001/policy-tests-report.json`、`pre-lock-source-001/report.json` 與
`policy-tests-report.json`，以及正式 `final-replay/report.json`／`tests-*/report.json`。
六組新契約先通過後才更新 expected tree；正式 replay 再從乾淨 pin 執行兩次，測試命令、
manifest、scope、toolchain 與來源 tree 由相應 report 擁有。完整 suite 與產品驗收的限制
仍須依實際結果解讀，不能由 pin／tree 校驗取代。

正式驗證結果：25 項 Python 工具測試、root／候選 verify、兩次全新重播及 61 項 focused
頂層測試通過；winner-scope、election、dial-budget、priority、udp-capability、protocol、
address-family、shared、race、shared-gvisor、consumer 同樣通過。輸入與來源核對見
`final-input-verification.json`，suite 彙整見 `final-replay/suite-summary.json`。

一般完整 suite 唯一失敗 package 為 `listener/inbound`，共 14 個頂層項目，原始 log 保留。
與第三階段先前失敗集合重疊 8 項，其餘 6 項另用舊政策來源作 subset 對照：2 項亦失敗、
4 項通過。兩份來源的 inbound subtree 相同；觀察到的錯誤包含 concurrent loopback HTTP
連線被 reset，但尚未逐項歸因，不能將 14 項全數宣稱為既有問題或本次回歸。
詳見 `full-suite-comparison.json`、`old-policy-inbound-control-report.json` 與原始 JSONL。
完整 with_gvisor 因 native 命令失敗未執行；shared-gvisor 的通過不取代它。
router、實際服務、長時間串流、HTTP/3 與分發仍待第四階段，不由本次政策採用提升。
