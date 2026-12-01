# Patch 價值與留存審查

狀態：Active（拆分前評分快照，附現行責任對照）。Owner：Smart 來源維護。
審查日期：2026-12-01。維護 repo 基準：`6fa1850`。

建議保留目前候選的必要行為，優先縮小選舉策略分歧，對影片自動處置及 DoH 備援設定具體的
驗收責任。沒有足夠證據支持現在直接刪除某一整份候選 Patch；也沒有理由把歷史 commit 的
形狀永久搬進新維護線。本報告原先評估 8 份候選及 14 份歷史 Patch；其後已按意圖拆分
0007，現行候選有 14 份。下表分數與改動量保留原審查基準，不能直接套到每一份拆出 Patch。

## 審查範圍與評分

目前執行範圍以候選的 [lock](../Candidates/alpha/Upstream.lock.json)、
[series](../Candidates/alpha/Patches/Mihomo/series)、
[registry](../Candidates/alpha/Patches/registry.json) 及
[contracts](../Candidates/alpha/Contracts/contracts.json) 為準。
原審查透過 [GitHub Alpha 分支介面](https://api.github.com/repos/vernesong/mihomo/branches/Alpha)
核對，遠端 head 與候選 pin 相同。以下上游連結固定至這次核對的來源，不另立 pin 表。
MetaCubeX 是傳遞上游，本輪沒有另行合併 Meta。

分數是維護判斷，不是測得的成功率、效能提升或可發布程度，各列不能相加。

| 維度 | 定義 |
|---|---|
| 價值，0–10 | 刪除該責任會失去多少正確性、可用性、產品能力或診斷能力。10 表示核心正確性；7–9 表示明確但有適用範圍的收益；4–6 表示收益仍需補證。 |
| 留存，0–10 | 在目前直接上游與證據下，未來同步時繼續承擔這份差異的建議強度。8–10：保留；5–7：條件保留、優先縮小或驗證；0–4：優先退役或替代。分數不自動授權改變契約。 |
| 維護成本，1–5 | 由修改位置、共享狀態、上游策略分歧及資源生命週期判斷。5 最高。行數只是輔助，並非評分公式。 |

`A` 表示候選 Patch，`H` 表示歷史 Patch，數字沿用檔名。兩份 series 的相同數字不表示同一份實作。
歷史表的留存分數針對「責任是否延續到新版」，不是建議將舊檔再套用到 Alpha。
歷史 14 份仍負責 root 基準重現；在該責任有效期間應維持凍結。

## 0007 拆分後的使用方式

拆分已將選舉正確性、舊 winner 政策、原預算、倍率回升及三項資格／隔離目的分開。
完整目的、來源與退出條件見 [意圖索引](PATCH_INTENTS.md)，實作與新驗證見
[拆分紀錄](PATCH_SPLIT_0007.md)。重組後 production tree 未變，沒有新增可用性或效能收益證據。

| 現行責任 | 如何承接原 A07 評語 |
|---|---|
| A07：成功選舉與結果身分 | 保留原正確性判斷；mutex／表示及整合形狀仍可縮小 |
| A13：舊 winner scope／ASN 別名 | 原「舊 key／別名策略留存 6」的審查對象；下一步優先比較上游，不能當成已證明必要的需求 |
| A14：原預算與錯誤分類 | 保留已確認的可用撥號與總期限目的，具體競速機制可替換 |
| A15：高倍率恢復後重新比選 | 保留已接受的回升目的；具體層代表／先發算法獨立審查 |
| A16：UDP 能力 | 承接 H09 的資格正確性判斷 |
| A17：協定 flight 隔離 | 承接 H10；與 A13 的持久 winner 政策分開 |
| A18：地址家族 flight 隔離 | 承接 H12；保留實際並發 caller 與邊界斷言 |

原 A07 整包的留存 8／成本 5 不自動成為七份的新評分；拆分也不宣告核心已足夠小。
以下原評分及詳細分析是拆分前快照，歷史表的「新版處置」則已更新至目前責任對照。

## 拆分前候選 8 份評分

改動量為每份 Patch 的 `git apply --numstat` 新增／刪除行數，排除測試及 diff context。
這是依序套用的量，同檔後續修改會重複計數。A07、A10、A12 合計約佔 91% 的改動量；
這三份也是維護成本集中的位置，不能只看 Patch 數量已從 14 份變成 8 份。

| Patch | 價值 | 留存 | 成本 | 改動量 | 建議 |
|---|---:|---:|---:|---:|---|
| [A04：保留 DNS 映射目的 IP](../Candidates/alpha/Patches/Mihomo/0004-preserve-dns-mapped-tcp-destination.patch) | 10 | **10** | 1 | +3 / −1 | 必留，優先爭取上游等價修正。 |
| [A06：模型更新排程](../Candidates/alpha/Patches/Mihomo/0006-keep-model-updates-scheduled.patch) | 8 | **9** | 1 | +25 / −21 | 必留，範圍小且退出條件明確。 |
| [A07：拆分前成功選舉與快取](PATCH_SPLIT_0007.md) | 10 | **8** | 5 | +931 / −351 | 保留正確性責任，將舊策略與選舉協調分開審查。 |
| [A08：既有串流保留](../Candidates/alpha/Patches/Mihomo/0008-retain-active-streams.patch) | 10 | **9** | 2 | +12 / −40 | 必留，未來可縮小已無 production caller 的整合部分。 |
| [A09：根路徑探測政策](../Candidates/alpha/Patches/Mihomo/0009-preserve-root-probe-policy.patch) | 7 | **7** | 1 | +10 / −10 | 保留現有政策；它是策略差異，不是通用 HTTP 正確性修補。 |
| [A10：觀測與限定範圍冷卻](../Candidates/alpha/Patches/Mihomo/0010-monitor-and-cool-scoped-exits.patch) | 8 | **6** | 5 | +702 / −41 | 條件保留；影片自動關閉是優先驗證／取捨的部分。 |
| [A11：連線分階段診斷](../Candidates/alpha/Patches/Mihomo/0011-observe-connection-phases.patch) | 7 | **8** | 2 | +124 / −6 | 保留薄整合，持續使用上游 callback 與 relay 能力。 |
| [A12：同筆 DoH 備援](../Candidates/alpha/Patches/Mihomo/0012-recover-query-scoped-smart-doh.patch) | 9 | **7** | 5 | +513 / −25 | 有明確收益，保留並補實際出口與資源生命週期驗收。 |

### A04：少量差異，修補實際目的地語意

路由仍可用域名，但 DNSMapping／DNSHosts 已知的真實 IP 必須進入 TCP 撥號。
這不是 Smart 排名調校；換成其他核心策略仍需要正確的目的地。
差異集中在 `handleTCPConn` 的 `metadata.Pure()`，沿用上游既有 metadata 語意。
上游的 [TCP 撥號入口](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/tunnel/tunnel.go#L573)
尚未等價提供此行為。

[契約測試](../Candidates/alpha/Tests/Contracts/tunnel/tcp_destination_test.go) 經實際 tunnel、
域名規則及 SOCKS wire 核對 IPv4／IPv6 的目的地，並保留無 IP、顯式域名與 Fake-IP 對照。
未改 production code 的同 pin 上游在四個映射／hosts 案例失敗。
這是本組中收益與成本最清楚的一份；上游採納後保留測試即可退役 Patch。

### A06：避免一次啟動失敗終止整個更新工作

上游 [RegisterLgbmUpdater](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/component/updater/update_lgbm.go#L128)
在啟動更新失敗後直接離開 goroutine。此 Patch 只保留原排程下個 tick，沒有新增來源或密集重試。
既有模型下載／驗證／替換責任仍交給上游，沒有另做模型管理器。

[測試](../Candidates/alpha/Tests/Contracts/component/updater/update_lgbm_test.go) 涵蓋短回應與無效模型，
核對舊檔案、已載入模型預測、下個 tick 與有效模型替換。前置對照保留原 return，
只抽出可注入 tick 的測試入口，所以不能稱為完全未改 source 的對照。
留存不代表已驗證所有檔案錯誤；取得模型時間失敗等其他 return 仍在範圍之外。

### A07：核心價值最高，也最接近再次維護一套選擇器

應持續保留成功撥號才發佈結果、晚到 follower 不覆寫新選舉、快取身分、錯誤原因、
協定／地址家族等待鍵、UDP 能力及原期限內預算。這些關係直接決定並發請求是否互相污染。
既有 ranker／LightGBM 仍來自上游，這點應繼續維持。

但 Patch 也替換上游 `UnwrapMap` 及選擇入口，增加共用 cache mutex，並移除其他背景寫入／清除路徑。
修改不是局部加鎖；未來上游新增 cache writer、ExitWatcher 或選擇路徑時，都要重新審查身分及資格。
目前沒有 hot-path contention 的效能測量，不能把全域 mutex 評為零成本。

有三項應另外評估的策略分歧：

- 候選一般 winner 保留 TCP／UDP 共用，只有進行中選舉及影片 winner 分協定；
  上游 [unwrapKey](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/adapter/outboundgroup/smart.go#L488)
  已使用協定範圍。共用是否更適合現有產品，尚無真實工作負載的比較證據。
- 候選保留 ASN 別名及自己的 CDN ASN 排除表；上游已改成
  [SmartTarget 重映射及規則歸屬](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/adapter/outboundgroup/smart.go#L908)。
  候選沒有採用該重映射。這是已記錄的策略選擇，不能把舊結果測試通過當成新策略較差的證明。
  `prefer-asn` 設定仍存在且影響其他路徑；其選擇語意不能直接按新版上游解讀。
- 倍率層代表與 soft head start 是可重做的撥號方法。原始任務追溯已確認，
  2026-11-15 的「高權重出口過早被放棄、長期黏在低權重」問題，以及保留完整撥號預算、
  恢復後重新比選的方案，經使用者明確接受。因此回升與不過早取消是要保留的目的，
  不能只因方法是自訂的就視為可刪能力。

因此將正確性責任評為價值 10，整份現形留存評為 8。前述策略留存 6 的建議，
收窄至舊 key／別名及具體演算法的承擔方式，不包括刪除已確認的倍率回升或撥號預算目的。
後續重整應讓選舉協調與結果身分保持同一責任，將回升、撥號預算及 key 整合分別審查，
透過內部 module 的小 interface 接回上游，避免再複製另一套完整 Smart 引擎。

本輪另在 `.runtime/0007-intent-check/` 以相同 bytes 的行為測試對照未修改 production 的
上游與現行完整候選：高倍率恢復後的下一筆請求、42ms 握手歷史變為 1 秒但仍在原 2.5 秒
期限內可用，兩例上游均失敗、候選均通過。factory 只注入健康與歷史狀態，斷言經實際
`DialContext`、loopback CONNECT、出口 chain 與 echo；不綁新 winner 型別或 ASN 別名。
這支持兩項目的仍有缺口，不證明其他 0007 責任都已完成上游對照，也不是正式出口驗收。

證據包括 [並發選舉](../Candidates/alpha/Tests/Contracts/adapter/outboundgroup/smart_election_test.go)、
[協定／預算／倍率](../Candidates/alpha/Tests/Contracts/adapter/outboundgroup/smart_selection_test.go)、
[地址家族](../Candidates/alpha/Tests/Contracts/adapter/outboundgroup/smart_selection_family_test.go)、
[撥號期限](../Candidates/alpha/Tests/Contracts/adapter/outboundgroup/smart_dial_test.go) 及
[快取身分](../Candidates/alpha/Tests/Contracts/component/smart/unwrap_cache_test.go)。
部分是 private interface 的精確回歸，不代表已逐項在原版上游完成等價 A/B 或效能比較。

### A08：保留已有連線，是與換線策略分開的產品責任

新 winner、品質變化或 key 調整，不應讓已成功建立的普通 TLS 串流被批次關閉。
A07 已移除成功選舉時的關閉；A08 另外保護清理路徑，兩者一起構成 SC-01。
明確手動封鎖及已確認的單一影片 tracker 處置，仍有各自語意。

[逐塊串流測試](../Candidates/alpha/Tests/Contracts/adapter/outboundgroup/smart_stream_test.go)
使用實際 CONNECT／tracker／echo，原版上游對照可重現連線被關閉。
但目前 A07 已讓 `recordSiteKey` 不再有 production caller，測試仍直接呼叫此 helper；
該段修改的價值主要是保護未來重新接線，不能算成目前另一條正在執行的修復。
下次縮小差異時應連同失去 caller 的舊 helper 一起審查，保留實際關閉入口的斷言。

### A09：合理的保守政策，應避免擴張成另一套探測引擎

此 Patch 維持根路徑、403／405 代表可達、503 異常及取消不算失敗的既有政策。
根路徑能回覆拒絕狀態，可以證明該次傳輸到達 HTTP 端點；它不能證明使用者真正的 URL、
帳號或內容可用。因此這份 Patch 的價值是避免錯誤擴大節點處罰，不是完整網站可用性判定。

上游 [ProbeURL／ClassifyResponse](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/component/smart/response.go)
改用 robots 路徑及回應內容分類，本候選不採用該政策。
[入口測試](../Candidates/alpha/Tests/Contracts/adapter/outboundgroup/smart_stream_test.go)
會核對送給 prober 的 URL、回傳狀態與取消；prober 是受控替身，沒有證明真實網站的內容識別效果。
若上游可選政策已滿足同一斷言，應改用其設定並退役此薄 Patch，避免擴充自有判定清單。

### A10：機制有證據，收益與誤判仍需產品驗收

這份包含三種不同責任，不能給同樣的長期承諾：

| 子責任 | 留存 | 原因 |
|---|---:|---|
| tracker 觀測、處置原因及 consumer 介面 | 8 | 提供可定位的證據，localClash 已實際消費影片狀態；資料產生仍需核心 hook。 |
| UDP/443 零回包否決後續出口 | 7 | 對 association 建立成功但無回包提供後續資格判斷，保留已交付 association；仍是依流量推斷的政策。 |
| googlevideo 持續低吞吐後關閉單一 tracker | 5 | 可促使播放器重建，但固定門檻能否改善播放、是否誤判，尚無真實播放對照。 |

原有門檻與範圍已被精確保留：128 bytes 上傳、UDP 零回包觀測達 5 秒，或影片連續慢速
達 2.5 秒且滿足資料量／速率條件，冷卻 5 分鐘。影片採樣要求持續有慢速 payload，
暫停／零下載會重設慢速視窗。這些保護降低誤判面，並沒有把固定門檻變成品質定理。
單一連線的證據仍會影響同 node／wildcard／協定的後續選擇，這是需要驗收的實際影響範圍。

測試覆蓋 [影片及普通 TLS](../Candidates/alpha/Tests/Contracts/adapter/outboundgroup/smart_active_monitor_test.go)、
[真實 UDP 封包與遲來回包](../Candidates/alpha/Tests/Contracts/adapter/outboundgroup/smart_udp_no_response_test.go)、
[交付前重選](../Candidates/alpha/Tests/Contracts/adapter/outboundgroup/smart_udp_reselection_test.go)，
以及 [producer JSON](../Candidates/alpha/Tests/Contracts/adapter/outboundgroup/smart_consumer_test.go)
送入實際 localClash consumer。採樣時鐘由測試推進；JSON 消費不是播放改善或正式池重建的證據。
移除 monitor hook 的對照會失去 UDP 否決，證明接線有效，不能證明真實出口應被否決。

建議保留觀測及明確的否決／交付一致性，優先驗證影片自動關閉。
應以同環境的處置前後影片結果、正常低碼率／暫停對照、重建與重新選路的實際結果判斷政策價值。
如果產品決定移除自動關閉，需同時更新 SC-04、狀態產生與 consumer；單純刪除 Patch 會連帶失去
UDP 冷卻資格及交付前重選。節點池重建、評分聚合及 UI 仍由 localClash 擁有。

### A11：保留能定位故障的最小差異

`proxy-connect`、stream-ready、first-write-to-read、close trace 與 tracker ID
可以區分撥號慢、上層握手慢及流量階段問題，對高成本 Patch 的日後維護有直接價值。
候選沿用上游的 midstream error callback、first-write CloseOnce、TCP loss windows，
沒有為相同責任再複製 common/net 或 callback。

[測試](../Candidates/alpha/Tests/Contracts/adapter/outboundgroup/smart_observability_test.go)
核對 timing、實際 callback log 與 ID；first-write 缺少時保持 unobserved，沒有改寫原 latency 定義。
relay 解包另有原生 TCP 斷言，尚未涵蓋所有協定快路徑，也沒有量化每連線觀測開銷。
若上游提供同等事件與關聯資訊，應退役此 Patch 並保留診斷測試。

### A12：值得留下的可用性修補，也是資源管理責任最重的一份

同 pin 的未改 production 上游，在冷 TLS 與重用 DoH 靜默案例會耗盡原查詢期限；
候選可在同筆查詢內得到另一出口的有效答案。這比「換個來源再試」更具體：
DNS 端點不變，原路仍可贏，只有符合條件的答案才可能替換 HTTP client。

[wire 測試](../Candidates/alpha/Tests/Contracts/dns/doh_smart_test.go) 建立 50 個實際 loopback
HTTP 代理成員，覆蓋冷／快取 TLS、HTTP/1.1／2、舊並行請求、selector／固定成員變動及取消。
50 是池成員數，不代表一次競速全部成員。靜默 CONNECT 尚未取得實際 route 時，保留 deadline
失敗；也未涵蓋 RULES／其他 group 的備援或 HTTP/3 wire。

成本在於 DNS → HTTP transport → tunnel → Smart → tracker 的生命週期耦合。
查詢取消前後，握手 socket、共享 HTTP/2 連線、舊 client、背景結果及品質統計的責任都不同。
第三階段首次移植曾出現「答案成功但 TLS socket 超出期限」及 DNS ID／背景 Pack race，
現版已修正並保留原始失敗。這些是移植缺陷，不能宣稱為原版上游缺陷或仍未修復的問題。

留存 7 是對長期成本與部署證據的保留，不是否認已證實的受控可用性收益。
建議維持現有明確適用範圍，補實際出口、並行查詢與資源釋放驗收；HTTP transport／TLS
版本變動時，重驗 GotConn 前後的擁有權。真正要退役時，原版同查詢與舊並行 stream
斷言必須仍成立，不能只證明另一個 DNS 查詢後來成功。

## 歷史 14 份的責任留存

下表已包含所有 root series 項目。它們是可重現的來源證據，不是另一組要疊在候選上的 Patch。
分數評估最終需要的責任，不替早期 commit 已被後續修正的所有細節背書。

| 歷史 Patch | 價值 | 責任留存 | 新版處置與理由 |
|---|---:|---:|---|
| [H01：保留既有連線](../Patches/Mihomo/0001-preserve-active-connections.patch) | 10 | 10 | 由 A07 成功選舉及 A08 清理保護承接。舊檔只保留歷史重現用途。 |
| [H02：成功選舉協調](../Patches/Mihomo/0002-coordinate-successful-elections.patch) | 10 | 9 | 協調／錯誤責任入 A07，探測政策入 A09；後續的快取身分及協定修正必須一起保留。 |
| [H03：監測與 timing](../Patches/Mihomo/0003-monitor-and-trace-connections.patch) | 7 | 7 | 分入 A10／A11；一般低吞吐自動處罰的早期形狀不復活，既有上游 observer 繼續共用。 |
| [H04：DNS 映射目的 IP](../Patches/Mihomo/0004-preserve-dns-mapped-tcp-destination.patch) | 10 | 10 | A04 已縮成單一 TCP 入口差異，去除舊檔尾格式修改。 |
| [H05：同筆 DoH 恢復](../Patches/Mihomo/0005-recover-stalled-smart-doh.patch) | 9 | 7 | 由 A12 重新適配，新增查詢擁有權與 request copy 修正；不用舊檔取代現版。selector 已有的上游同步實作直接共用。 |
| [H06：更新排程存續](../Patches/Mihomo/0006-keep-model-updates-scheduled.patch) | 8 | 9 | A06 承接，繼續是小而可獨立退役的修補。 |
| [H07：影片持續慢速重選](../Patches/Mihomo/0007-reselect-sustained-slow-video.patch) | 7 | 5 | A10 中的影片動作條件保留；機制已驗證，實播收益仍待對照。協定隔離與單一 tracker 範圍不能隨意丟失。 |
| [H08：倍率與串流](../Patches/Mihomo/0008-preserve-priority-and-streams.patch) | 9 | 7 | 拆至 A07／A08／A10／A13／A14／A15。串流保留很強；倍率算法／key 策略應另評，這份跨多責任的大 commit 不再作日常維護單位。 |
| [H09：UDP 能力](../Patches/Mihomo/0009-require-udp-capability.patch) | 9 | 10 | A16 保留所有自動候選與 follower 的 UDP 資格；不能因放寬健康條件就選 TCP-only 成員。 |
| [H10：TCP／UDP 選舉隔離](../Patches/Mihomo/0010-separate-tcp-udp-elections.patch) | 9 | 10 | A17 的等待鍵承接；協定不同不應繼承同一進行中選舉的結果或錯誤。這與是否共用持久 winner 是兩項決策。 |
| [H11：UDP 撥號預算](../Patches/Mihomo/0011-budget-udp-candidate-dials.patch) | 9 | 9 | A14 承接；原 deadline 內給其他候選機會，不延長請求，不把自行取消誤記成節點失敗。 |
| [H12：地址家族隔離](../Patches/Mihomo/0012-isolate-destination-families.patch) | 9 | 9 | A18 承接；保留 IPv4／IPv6／域名等待範圍及 mapped IPv4 語意，避免不同解析路徑互相阻塞。 |
| [H13：UDP 零回包否決](../Patches/Mihomo/0013-veto-unanswered-udp-exits.patch) | 8 | 7 | A10 承接；保留 association 與 TCP winner 是強約束，固定門檻否決則需實際工作負載支持。 |
| [H14：交付前失效重選](../Patches/Mihomo/0014-reselect-udp-cooled-before-delivery.patch) | 9 | 9 | A10 承接。只要保留 UDP 冷卻，這項一致性修補就必須保留，否則可能自等未完成 flight 或交付已失效出口。 |

## 建議的維護順序

1. 將 A04、A06、SC-01 串流保留及選舉正確性列為穩定責任。它們的退役優先靠上游等價取代，
   不因重播衝突或長期成本直接撤掉保護。最適合先準備上游化的獨立修正是 A04、A06。
2. 責任拆分已完成，優先比較 A13 的現有共用／ASN 別名與上游協定化 winner／SmartTarget，
   再獨立評估 A15 的倍率先發算法。以可觀察的流量結果決定是否改契約，同時審查 A08 中
   失去 caller 的舊 helper，讓後續同步實際減少需承擔的差異。
3. 對 A10 補影片及 UDP 產品證據。若自動關閉沒有可重現收益，提出縮成觀測＋後續選擇的具體方案，
   由產品決定改 SC-04；localClash 保留池／排程責任。不可在評分後直接刪測試或弱化門檻。
4. 對 A12 優先驗證真實 TCP DoH 與並行資源生命週期；目前沒有把它擴展到所有 group／傳輸的證據。
   A11 提供定位工具，維持薄 hook 即可。
5. 按 [MIGRATION.md](MIGRATION.md) 第四階段補完整套件歸因、分發與產品驗收，再作候選採用決定。
   這次評分沒有提升 root pin，也沒有執行上述策略變更。

Patch 間確有依賴：A08 與 A07 共同保護串流；A10 接入完整選舉、資格／cache 及完成介面；
A12 使用 A07 的 fresh selection、A14 的 race 及 tracker 的取消原因。
拆分後 A13 提供 scope／分類 helper，A15 的回升則接在 A07／A14 上，見拆分紀錄。
因此「移除一份後其他 hunk 無法套用／private test 無法編譯」只證明整合相依，不能證明功能值得保留。
未來退役需從乾淨上游重建剩餘最小整合，必要時適配測試入口，保留同一行為斷言後再判等價。
任一建議均沒有 Patch 數量／行數上限；退出條件仍由各 registry 與契約擁有。

## 證據及限制

本報告檢查 Patch diff、上游 production source、候選整合及測試，並核對前三階段的原始報告。
上游 callback 的 [first-write／close 實作](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/common/callback/callback.go)、
[midstream error observer](https://github.com/vernesong/mihomo/blob/d7c67333617e162f698a1339bb0b7fc9aa7547d6/common/callback/error_callback.go)
與 [TCP loss sampler](https://github.com/vernesong/mihomo/tree/d7c67333617e162f698a1339bb0b7fc9aa7547d6/component/smart/tcpstats)
已供候選共用。這些等價責任應繼續吸收上游，不再增加自有副本。

本地 `.runtime/` 證據不入 Git。此輪提交前重新執行的命令及結果：

```sh
python3 -m unittest discover -s Tests -p 'test_*.py'
python3 Scripts/maintain.py verify
python3 Scripts/maintain.py --root Candidates/alpha verify
python3 Scripts/maintain.py --root Candidates/alpha replay --output .runtime/stage-3/precommit-candidate
```

25 項工具測試、root／候選 manifest 校驗及兩次候選重播通過。提交後在相同輸入重跑
`test --workspace .runtime/stage-3/precommit-candidate --suite focused` 通過。
完整命令、tree、manifest、scope 及 toolchain 見該 run 的 `report.json`、`tests-focused/report.json`。

既有對照與較大範圍驗證的證據位置如下；此輪沒有重跑完整套件：

| 證據 | 位置與解讀 |
|---|---|
| 目的地與排程的前置對照 | `.runtime/stage-1/before-tests.json`、`controls.json` 及原始 logs；排程對照含可注入 tick 的 seam。 |
| 上游串流與探測政策對照 | `.runtime/stage-2/upstream-control.json`／log；production 未修改，探測用受控 prober。 |
| 第三階段來源與 suite | `.runtime/stage-3/candidate-002/report.json`、`tests-*/report.json`；focused、shared、race、shared-gvisor、consumer 通過。 |
| UDP／握手 hook 移除對照 | `.runtime/stage-3/controls.json` 及對應 logs；這是刻意移除 hook 的候選，不是原版上游。 |
| 原版 DoH 靜默對照 | `.runtime/stage-3/upstream-doh-final-control/`；production 未修改，冷 TLS／重用 DoH 耗盡查詢期限。 |
| 移植缺陷的首次失敗 | `.runtime/stage-3/doh-tests-002.log`、`candidate-001/tests-race/1.log`；現版修復，原始錯誤保留。 |
| 實際 consumer | `.runtime/stage-3/candidate-002/tests-consumer/localclash/report.json`；固定來源與測試 fixture，沒有操作正式 runtime。 |

第三階段一般完整 suite 仍失敗於 `listener/inbound` 的 14 個頂層項目。與先前同 pin 原版對照
有重疊，失敗集合不完全相同，未逐項歸因；完整 with_gvisor 因前一命令失敗而未執行。
巢狀 Docker 互通、hosted CI、router／真實服務／長時間播放、HTTP/3 wire 及分發尚未完成。
因此分數支持維護優先序，不能作為發布驗收通過或所有 Patch 無缺陷的聲明。
