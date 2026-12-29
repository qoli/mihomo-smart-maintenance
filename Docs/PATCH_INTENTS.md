# Patch 原始目的與維護邊界

狀態：Active（意圖索引；來源證據的限制逐項標示）。Owner：Smart 來源維護。
取證日期：2026-12-01；時間使用 Asia/Shanghai。

原始 22 項取證基準為維護 repo `6fa1850992c65fe360204b7a2e29b8eeef36a4fd`。
其後 A07 按意圖拆成七份，現行對照已同步如下；決定與驗證見 [拆分紀錄](PATCH_SPLIT_0007.md)。

本文件回答「為甚麼需要這個行為、哪些做法可以替換、甚麼時候可以退出」。
原始使用者要求、接受設計的上下文、thread 身分與提交證據見
[來源登記](PATCH_INTENT_SOURCES.md)。現行實作以程式與 registry 為準；測試結果以 run evidence
為準。當輪的價值審查與新增上游對照由原對話及其 run evidence 擁有，本索引只維護意圖與
來源。初次追溯只補文件；後續拆分保留行為，沒有重新驗收歷史網路現象或決定退役行為。

## 閱讀與責任

root 的 [series](../Patches/Mihomo/series) 是唯一活躍集合，包含 Alpha 適配與後續明示需求。
初始 14 份歷史 Patch 由 Git 固定提交保存，下表 H 項目連至該歷史版本；不再維護第二套活躍 stack。
以下 H／A 是文件中的身分，A 沿用 Alpha 適配身分並已移至 root；數字沿用各自檔名。
兩份同號 Patch 不必承擔相同責任，現行套用順序只由 root series 決定。

原始任務與 Patch 是多對多：T01 產生 H01／H02／H03；T06 同時影響選舉、串流、觀測；
A07 原先合併數個不同日期的任務，現已拆至 A07、A13 至 A18；
A10 合併監測、影片、串流修正與 UDP 否決。registry 的
`origin_commit` 是來源線索，不能把單一欄位當成完整需求或宣稱其餘責任由同一 prompt 指定。

來源分為四層：**使用者明示**、**使用者接受的 Codex 提案**、**當年實作選擇／上游繼承**、
**未證假設／來源缺口**。提交存在與測試通過只能支持實作／驗證事實，不能單獨升格為第一層。
新對話的代理派送 input 另標身分，必須回查父 thread 的實際使用者訊息。

沿用 [維護 SOP](MAINTENANCE.md) 的 owner：Smart 私有狀態與必要 hook 在此維護，
localClash 擁有訂閱、池準備及 runtime，LuCI 擁有 OpenWrt 接管。需求可以持續存在，
Patch 的算法、檔案、helper、門檻與測試存取方式都可以重新評估。上游等價時優先縮小或退出，
保留真正可觀察的契約；需求改變時記錄具體決定，不用刪測試冒充等價。

## series 項目的關聯索引

來源 T 編號指向原始任務；適配 M01 只說明 2026-12-01 的候選重建，不替代原始需求。
契約的現行行為與限制由 [root](../Contracts/contracts.json) 擁有；
[歷史契約](https://github.com/qoli/mihomo-smart-maintenance/blob/88177c35b615a349d09c828f4ab5f4562587a950/Contracts/contracts.json) 保留當時重現範圍。

| 身分與精確 Patch 路徑 | 原始任務 | 現有契約 | 新版／歷史對應及意圖說明 |
|---|---|---|---|
| [H01：Patches/Mihomo/0001-preserve-active-connections.patch](https://github.com/qoli/mihomo-smart-maintenance/blob/88177c35b615a349d09c828f4ab5f4562587a950/Patches/Mihomo/0001-preserve-active-connections.patch) | [T01](PATCH_INTENT_SOURCES.md#t01) | SC-01 | A07、A08；[連續性](#h01) |
| [H02：Patches/Mihomo/0002-coordinate-successful-elections.patch](https://github.com/qoli/mihomo-smart-maintenance/blob/88177c35b615a349d09c828f4ab5f4562587a950/Patches/Mihomo/0002-coordinate-successful-elections.patch) | [T01](PATCH_INTENT_SOURCES.md#t01) | SC-02、03 | A07、A09；[成功選舉與分類](#h02) |
| [H03：Patches/Mihomo/0003-monitor-and-trace-connections.patch](https://github.com/qoli/mihomo-smart-maintenance/blob/88177c35b615a349d09c828f4ab5f4562587a950/Patches/Mihomo/0003-monitor-and-trace-connections.patch) | [T01](PATCH_INTENT_SOURCES.md#t01) | SC-04、05 | A10、A11；[持續觀測](#h03) |
| [H04：Patches/Mihomo/0004-preserve-dns-mapped-tcp-destination.patch](https://github.com/qoli/mihomo-smart-maintenance/blob/88177c35b615a349d09c828f4ab5f4562587a950/Patches/Mihomo/0004-preserve-dns-mapped-tcp-destination.patch) | [T02](PATCH_INTENT_SOURCES.md#t02) | DT-01 | A04；[目的 IP](#h04) |
| [H05：Patches/Mihomo/0005-recover-stalled-smart-doh.patch](https://github.com/qoli/mihomo-smart-maintenance/blob/88177c35b615a349d09c828f4ab5f4562587a950/Patches/Mihomo/0005-recover-stalled-smart-doh.patch) | [T03](PATCH_INTENT_SOURCES.md#t03) | SC-06 | A12；[同筆 DoH](#h05) |
| [H06：Patches/Mihomo/0006-keep-model-updates-scheduled.patch](https://github.com/qoli/mihomo-smart-maintenance/blob/88177c35b615a349d09c828f4ab5f4562587a950/Patches/Mihomo/0006-keep-model-updates-scheduled.patch) | [T04](PATCH_INTENT_SOURCES.md#t04) | SC-07 | A06；[排程存續](#h06) |
| [H07：Patches/Mihomo/0007-reselect-sustained-slow-video.patch](https://github.com/qoli/mihomo-smart-maintenance/blob/88177c35b615a349d09c828f4ab5f4562587a950/Patches/Mihomo/0007-reselect-sustained-slow-video.patch) | [T05](PATCH_INTENT_SOURCES.md#t05)、[T06](PATCH_INTENT_SOURCES.md#t06) 的後續收斂 | SC-04 | A10；[影片證據](#h07) |
| [H08：Patches/Mihomo/0008-preserve-priority-and-streams.patch](https://github.com/qoli/mihomo-smart-maintenance/blob/88177c35b615a349d09c828f4ab5f4562587a950/Patches/Mihomo/0008-preserve-priority-and-streams.patch) | [T06](PATCH_INTENT_SOURCES.md#t06) | SC-01、02、03、04、05 | A07、A08、A10、A13、A14、A15；[優先層回升](#h08) |
| [H09：Patches/Mihomo/0009-require-udp-capability.patch](https://github.com/qoli/mihomo-smart-maintenance/blob/88177c35b615a349d09c828f4ab5f4562587a950/Patches/Mihomo/0009-require-udp-capability.patch) | [T07](PATCH_INTENT_SOURCES.md#t07) | SC-02、04 | A16；[UDP 能力](#h09) |
| [H10：Patches/Mihomo/0010-separate-tcp-udp-elections.patch](https://github.com/qoli/mihomo-smart-maintenance/blob/88177c35b615a349d09c828f4ab5f4562587a950/Patches/Mihomo/0010-separate-tcp-udp-elections.patch) | [T08](PATCH_INTENT_SOURCES.md#t08) | SC-02 | A17；[協定隔離](#h10) |
| [H11：Patches/Mihomo/0011-budget-udp-candidate-dials.patch](https://github.com/qoli/mihomo-smart-maintenance/blob/88177c35b615a349d09c828f4ab5f4562587a950/Patches/Mihomo/0011-budget-udp-candidate-dials.patch) | [T09](PATCH_INTENT_SOURCES.md#t09) | SC-02、03 | A14；[UDP 時間](#h11) |
| [H12：Patches/Mihomo/0012-isolate-destination-families.patch](https://github.com/qoli/mihomo-smart-maintenance/blob/88177c35b615a349d09c828f4ab5f4562587a950/Patches/Mihomo/0012-isolate-destination-families.patch) | [T10](PATCH_INTENT_SOURCES.md#t10) | SC-02 | A18；[地址家族](#h12) |
| [H13：Patches/Mihomo/0013-veto-unanswered-udp-exits.patch](https://github.com/qoli/mihomo-smart-maintenance/blob/88177c35b615a349d09c828f4ab5f4562587a950/Patches/Mihomo/0013-veto-unanswered-udp-exits.patch) | [T11](PATCH_INTENT_SOURCES.md#t11) | SC-02、04、05 | A10；[UDP 否決](#h13) |
| [H14：Patches/Mihomo/0014-reselect-udp-cooled-before-delivery.patch](https://github.com/qoli/mihomo-smart-maintenance/blob/88177c35b615a349d09c828f4ab5f4562587a950/Patches/Mihomo/0014-reselect-udp-cooled-before-delivery.patch) | [T12](PATCH_INTENT_SOURCES.md#t12) | SC-02、03、04、05 | A10 與 A07 整合；[交付前重選](#h14) |
| [A04：Patches/Mihomo/0004-preserve-dns-mapped-tcp-destination.patch](../Patches/Mihomo/0004-preserve-dns-mapped-tcp-destination.patch) | T02、[M01](PATCH_INTENT_SOURCES.md#m01) | DT-01 | H04；[候選差異](#a04) |
| [A06：Patches/Mihomo/0006-keep-model-updates-scheduled.patch](../Patches/Mihomo/0006-keep-model-updates-scheduled.patch) | T04、M01 | SC-07 | H06；[候選差異](#a06) |
| [A07：Patches/Mihomo/0007-coordinate-successful-elections.patch](../Patches/Mihomo/0007-coordinate-successful-elections.patch) | T01、T06、M01 | SC-01、02、03 | H01、02、08；[成功選舉核心](#a07) |
| [A13：Patches/Mihomo/0013-preserve-video-winner-scope.patch](../Patches/Mihomo/0013-preserve-video-winner-scope.patch) | T05、T06、[M02](PATCH_INTENT_SOURCES.md#m02) | SC-01、02、04 | 一般 key／ASN 跟隨上游，僅保留[影片範圍](#a13) |
| [A14：Patches/Mihomo/0014-preserve-request-dial-budget.patch](../Patches/Mihomo/0014-preserve-request-dial-budget.patch) | T01、T06、T09、M01 | SC-02、03 | H02、08、11；[原請求預算與錯誤](#a14) |
| [A15：Patches/Mihomo/0015-reconsider-recovered-priority.patch](../Patches/Mihomo/0015-reconsider-recovered-priority.patch) | T06、M01 | SC-02、03 | H08；[倍率回升](#a15) |
| [A16：Patches/Mihomo/0016-require-udp-capability.patch](../Patches/Mihomo/0016-require-udp-capability.patch) | T07、M01 | SC-02 | H09；[UDP 能力](#a16) |
| [A17：Patches/Mihomo/0017-separate-transport-elections.patch](../Patches/Mihomo/0017-separate-transport-elections.patch) | T08、M01 | SC-02 | H10；[進行中協定隔離](#a17) |
| [A18：Patches/Mihomo/0018-isolate-destination-family-elections.patch](../Patches/Mihomo/0018-isolate-destination-family-elections.patch) | T10、M01 | SC-02 | H12；[進行中地址家族隔離](#a18) |
| [A08：Patches/Mihomo/0008-retain-active-streams.patch](../Patches/Mihomo/0008-retain-active-streams.patch) | T01、T06、M01 | SC-01 | H01、08；[候選差異](#a08) |
| [A09：Patches/Mihomo/0009-preserve-root-probe-policy.patch](../Patches/Mihomo/0009-preserve-root-probe-policy.patch) | T01、M01 | SC-03 | H02；[候選差異](#a09) |
| [A10：Patches/Mihomo/0010-monitor-and-cool-scoped-exits.patch](../Patches/Mihomo/0010-monitor-and-cool-scoped-exits.patch) | T01、T05、T06、T11、T12、M01 | SC-01、02、03、04、05 | H03、07、08、13、14；[候選差異](#a10) |
| [A11：Patches/Mihomo/0011-observe-connection-phases.patch](../Patches/Mihomo/0011-observe-connection-phases.patch) | T01、M01 | SC-05 | H03；[候選差異](#a11) |
| [A12：Patches/Mihomo/0012-recover-query-scoped-smart-doh.patch](../Patches/Mihomo/0012-recover-query-scoped-smart-doh.patch) | T03、M01 | SC-03、05、06 | H05；[候選差異](#a12) |
| [A19：Patches/Mihomo/0019-prefer-clean-direct-dns.patch](../Patches/Mihomo/0019-prefer-clean-direct-dns.patch) | [T13](PATCH_INTENT_SOURCES.md#t13) | DNS-01、DT-01 | 使用者接受的 [DIRECT 乾淨 DNS 主備](#a19)；明確 opt-in 的目的 IP 例外 |
| [A20：Patches/Mihomo/0020-invalidate-failed-tcp-winners.patch](../Patches/Mihomo/0020-invalidate-failed-tcp-winners.patch) | [T14](PATCH_INTENT_SOURCES.md#t14) | SC-01、02、03 | [TCP 逾時後的 winner 失效](#a20)；快取信任與節點失敗記帳分開 |
| [A21 0021-advance-flooded-tcp-elections.patch](../Patches/Mihomo/0021-advance-flooded-tcp-elections.patch) | [T15](PATCH_INTENT_SOURCES.md#t15) | SC-02, SC-03 | [維護意圖](#a21) |
| [A22 0022-confirm-connect-errors-before-provider-sweep.patch](../Patches/Mihomo/0022-confirm-connect-errors-before-provider-sweep.patch) | [T15](PATCH_INTENT_SOURCES.md#t15) | SC-03 | [維護意圖](#a22) |
| [A23 0023-index-smart-members-and-sort-indices.patch](../Patches/Mihomo/0023-index-smart-members-and-sort-indices.patch) | [T15](PATCH_INTENT_SOURCES.md#t15) | SC-02 | [維護意圖](#a23) |
| [A24 0024-recheck-stale-smart-alternates-after-singleton-timeout.patch](../Patches/Mihomo/0024-recheck-stale-smart-alternates-after-singleton-timeout.patch) | [T16](PATCH_INTENT_SOURCES.md#t16) | SC-02, SC-03 | [維護意圖](#a24) |
| [A25 0025-prefer-prior-url-success-in-first-recovery-cohort.patch](../Patches/Mihomo/0025-prefer-prior-url-success-in-first-recovery-cohort.patch) | [T17](PATCH_INTENT_SOURCES.md#t17) | SC-02, SC-03 | [維護意圖](#a25) |
| [A27 0027-preview-smart-recovery-without-consuming-ordinary-turn.patch](../Patches/Mihomo/0027-preview-smart-recovery-without-consuming-ordinary-turn.patch) | [T19](PATCH_INTENT_SOURCES.md#t19) | SC-02, SC-03 | [維護意圖](#a27) |
| [A28 0028-stage-smart-recovery-preview-by-url-history.patch](../Patches/Mihomo/0028-stage-smart-recovery-preview-by-url-history.patch) | [T20](PATCH_INTENT_SOURCES.md#t20) | SC-02, SC-03 | [維護意圖](#a28) |
| [A29 0029-reselect-degraded-allowlisted-downloads.patch](../Patches/Mihomo/0029-reselect-degraded-allowlisted-downloads.patch) | [T21](PATCH_INTENT_SOURCES.md#t21) | SC-01, SC-02, SC-04, SC-05 | [傳輸下降與白名單重連](#a29) |

## 歷史責任的設計邊界

<a id="h01"></a>
### H01：成功撥號不應破壞既有流量

目的來自 T01 的 Pinterest 不穩與「破壞 Smart 工作特性、變成快速輪換」；
使用者要求修改、重新驗收及補清 commit 說明。`efe02b91` 移除成功 TCP／UDP 路徑的兩個
`closeSameConnection` 呼叫，是當年的最小解法。可觀察行為是新 winner 成功不能成為關閉
其他既有串流的理由；不代表失效連線或明確手動封鎖一律不能關閉。品質處置後來經 T06 收斂。
上游能在換 winner／key／優先層時維持資料交換，並有相應外部串流證據，即可退出差異；
不能只證明 helper 不呼叫 close。當年 EOF 與 QUIC 的混合現象不等於所有 QUIC 都由此造成。

<a id="h02"></a>
### H02：成功結果協調與失敗語意

T01 的後續指出第一個修復仍未解決全部漂移。Codex 提議單一 refresh leader、followers
等待成功 winner，使用者授權修改並在完整說明後要求 commit；`5f29934a` 為直接實作。
成功才發布、無 winner／真正失敗可辨識、競速取消不計節點故障，以及無 transport error 的
403／405 不自動成為節點壞掉，是此提交的接受設計。403／405 只代表探測可達，不能證明
真正業務 URL 或帳號可用。coordinator、十個候選、key 字串與鎖均是實作。
ASN 與一般 TCP／UDP 共用 cache 是舊上游繼承，T08／T10 另限縮進行中等待鍵；不把它們
升格為使用者禁止上游改進的政策。無 Patch 的上游在同等成功／失敗／取消與外部並發情境
仍滿足目的時可退出；僅共享函式或分類 helper 測試通過不夠。

<a id="h03"></a>
### H03：持續觀測與可關聯診斷

目的與接受過程見 T01 的後半段。`48e6b0c3` 同時引入 tracker 差分監測與分階段 timing；
其最初的品質處置不能覆蓋 T06 後來保留一般互動串流的修正。應保留的是既有活動連線的
持續觀測能力，以及建連、首次寫入／讀取、關閉事件的可關聯性；未觀測的 first-write 保持
`unobserved`；核心 first-read 不能直接當作業務 HTTP 首包。掃描週期、tracker 尋址與 wrapper
形狀屬實作，不是使用者指定的介面。
上游提供等效資料、事件關聯與 relay 快路徑時，A10／A11 可各自縮小或退出；不需保存舊
監測器。具體吞吐門檻的合理性與所有傳輸解包路徑都不能由當年的局部驗證概括。

<a id="h04"></a>
### H04：DNS 映射後仍撥向原目的 IP

T02 的原始症狀是 ViuTV 播放 CDN 403，使用者要求查 headers／body、出口 IP／網址簽名並
修復後用 Safari 實播；該 thread 標題與 cwd 均不在 Mihomo，詳見來源卡。`ab654584` 讓路由仍用域名 metadata，
實際 TCP 撥號使用已解析／映射的真實目的 IP，避免出口重新 DNS 改變目的 CDN。
`metadata.Pure()` 是沿用上游介面的實作，不是只接受此 helper 的需求。DNSMapping／DNSHosts
的 IPv4／IPv6 要保留真實 IP；無有效 IP、顯式域名與 Fake-IP 仍須維持其域名語意。
上游在實際 tunnel → SOCKS wire／echo 保持這些正負案例及產品行為，可退出 H04 的候選
差異。不能從現行一行修復倒推出使用者當年逐項指定了這些測試。

<a id="h05"></a>
### H05：靜默 DoH 的同筆查詢備援

T03 的 DNS 延遲／靜默問題促成 `fd988888`。應維持的是 Smart TCP DoH 在同一筆查詢的
原期限內仍有恢復機會，只有有效 DNS 回覆才能採用替代 client；舊 HTTP/2 的活動請求不能
因換 client 被中斷。使用者明確要求用相同 macOS 五十線路離線基線重測，並分記失敗判定、
重選、備援撥號及有效回覆耗時；這是當次驗證要求。Smart／selector／DNS dialer hooks、
競速延遲與候選配置是實作責任，不因此把產品永遠限制為五十候選或固定私有 helper。
取消／期限不得污染節點成敗統計。
上游以等價的查詢內恢復與資源生命週期通過實際 loopback TLS／DoH、client 續用及並行情境，
再補產品所需真實出口證據，可退出差異。離線五十候選結果不代表實際 HTTP/3／正式 router
驗收，也不能證明所有 DNS 慢查詢都屬同一原因。

<a id="h06"></a>
### H06：一次啟動失敗不終止模型更新排程

T04 與 `70b29c87` 對應。應保持啟動下載失敗後舊模型仍可服務，下一個既有排程 tick
繼續更新；有效新模型才寫入與 reload。把初次失敗的 `return` 改成繼續排程是實作，
沒有新增來源、密集重試或忽略格式驗證的授權。取得模型時間等其他早退路徑、模型 feature
order 與整體模型品質不由此修補證明。上游等價保留舊模型與下一次排程，正負回歸通過後
可退出；不需要永遠保留當年的函式拆法或測試時鐘。

<a id="h07"></a>
### H07：影片持續劣化才觸發限定處置

T05 與 `f2eb0e6d` 增加已識別影片 TCP／UDP 的持續低吞吐證據、受影響連線處置及
node＋wildcard＋協定範圍冷卻。T06 隨後明確接受一般低吞吐互動串流繼續服務，不能把
影片例外擴大為所有 TLS 的低速關閉規則。特定 YouTube CDN 判斷、連續採樣與固定門檻
是當年實作／校準，需以原始問題與誤判成本評估，不能以現有測試常數當作使用者政策。
可觀察行為是持續影片證據可供後續選點及 localClash 池資格消費，暫停下載會重置採樣，
處置不越出作用範圍；下輪仍能取得上一輪後的新確認證據，不受短冷卻先到期影響。
真實播放收益、長時間穩定性與誤判率仍需產品證據；上游等價或使用者決定改變影片處置時，
保留消費／觀測責任並縮小或退出實作，不能只刪測試改成永遠不處置。

<a id="h08"></a>
### H08：較高優先層可回升，慢握手仍有機會

T06 使用者觀察 ChatGPT 出口長期落在 NL／低倍率，要求驗收是否過早放棄高權重可用節點。
在三輪觀察後接受「按你的建議重構」：有界先發、在總期限內讓稍慢的可用節點完成、
低倍率 winner 不因不斷命中而永久排除重新比選，較高倍率合格出口恢復後可接新請求，
既有串流繼續傳輸。`003382c9` 實作這組設計。倍率不是永遠選 US 的保證。
先發窗口公式、cache 時戳／閒置期限與具體時間值是實作；扣分主因與重構帶來多少現場改善
仍未定量證實。上游在相同可觀察優先／期限／回升／串流案例等價時，可改用其選擇器，
不必維持舊算法。只讓舊 helper 測試通過不能證明新版排名更差或舊策略較佳。

<a id="h09"></a>
### H09：UDP 的所有自動候選分支都符合能力

T07 父 thread 的明示要求是修正兩段備選，讓所有 UDP 流量排除不支援 UDP 的節點並從
原裝置重測；`70dcb22d` 是實作。能力應在正常、放寬及備選分支都有效，不能在候選不足時
拿 TCP-only 成員充數。`SupportUDP()` 與分支位置是實作；不因此更改一般 winner cache 範圍
或要求所有節點都支援 UDP。上游對所有實際入口及等待者提供等價能力檢查即可退出；
單測一個 filter 函式不能覆蓋這項目的。

<a id="h10"></a>
### H10：TCP 的選舉結果不污染 UDP 的進行中等待

T08 使用者選取「37 筆 UDP 收到不支援 UDP 的 winner」說明，要求另開對話修復；
`2aa4c057` 讓 TCP／UDP 的進行中 flight 分開，同協定保留去重。具體等待鍵加協定是實作；
一般 winner cache 是否分協定是另一個策略問題，不能由此任務推成使用者已決定全部拆開
或永久共用。上游在跨協定並發、同協定去重與候選 UDP 能力上等價，即可退出該差異。
單看兩個 key 不同，不能證明實際 caller／follower 已接線。

<a id="h11"></a>
### H11：後續 UDP 候選仍有原期限內的撥號機會

T09 的新任務由代理在觀測／建議 heartbeat 後自行開出，未找到當時使用者直接派送修復的
原文；後續使用者要求提交實作，兩種證據必須分開。代理 input 中的錯誤數據與逐項要求
不能冒稱使用者原始規格。`a1c312ed` 得到的修正是避免第一個 UDP 候選耗盡所有原請求
預算，後續候選在同一原期限內仍可嘗試。子 deadline 的分配公式與迭代方式是實作，
不是允許延長總期限或吞掉真正失敗。取消／期限與 transport failure 必須分開。
上游在第一候選靜默、後續可用、總期限及取消的實際入口回歸等價時可退出；仍需分開判斷
線路可達性、TCP 的其他問題，不能把一次修補宣稱為全部 Reddit 失敗的根因。

<a id="h12"></a>
### H12：IPv6 的進行中失敗不提前傳給 IPv4

T10 使用者選取 Telegram 的 IPv6 失敗連帶使五筆 IPv4 提前失敗的說明，要求新對話修復。
`739ecb57` 對同 SmartTarget 的進行中等待按 IPv4／IPv6／hostname 隔離，同協定同家族
仍去重。這是避免不相干 caller 共用尚未完成的結果；不是替換 DNS、永久拆分所有
winner cache，或承諾節點的每個地址都可達。key 組合是實作。
上游在 IPv6 失敗與 IPv4 可用的並發 caller、hostname 邊界及同類去重案例等價即可退出；
現有 winner cache 範圍與地址家族 flight 範圍必須分開評估。

<a id="h13"></a>
### H13：無回包是後續 UDP 出口的負面證據

T11 與 `3efcc30c` 對應新的 UDP/443 無回包否決。應保持 association 建立成功即交付，
既有通道可以收遲來的回包，完全無回包的 node＋wildcard 只在後續自動 UDP 選點被否決；
不能刪共用 TCP winner、污染 host-failure 或追溯關閉已交付 association。
128 bytes／5 秒觀測、五分鐘冷卻及 `udpNoResponses` 的具體表示屬實作與繼承校準，
其授權層次見來源卡。沒有應用回應並不等於證明所有 UDP 均不可用。
上游等價處理協定範圍、遲回包、自然下一筆換線與可觀測狀態時可退出。
九月已撤銷的「首個 UDP 回包才完成選舉」實驗不能因這個新任務被重新帶回。

<a id="h14"></a>
### H14：交付前失去資格，仍完成原呼叫

T12 與 `f8ce6e99` 在 T11 的生命週期取捨上，增加候選選中後、association 尚未交付時
冷卻失效的同次重選。原本 Smart 呼叫會回傳冷卻錯誤，現場 warning 不能單獨證明外層
請求最終失敗。應先完成原 flight，再沿原 context／原總期限重選；只有明確的交付前冷卻觸發此路徑，
等待者能辨識包裝後錯誤，取消／期限不算節點 transport failure。錯誤型別及迴圈位置是實作。
不改 H13 的成功交付時機，不重開已交付通道，不為其他錯誤建立隱性重試。
無 Patch 上游在撥號前／後資格失效、leader／follower、取消及原期限情境等價時可退出。
來源卡另區分需求提出、修正實作與最後提交日期，避免用檔名日期推斷授權。

## 新版候選如何承接目的

以下共同適用：原始目的由上面的 H／T 關聯擁有，候選重建證據由 M01 擁有；
不把 M01 的遷移 prompt 視為使用者逐項新創這些算法。A07 拆分沿用原始 T／H 證據，
本輪「按照意圖拆分成多個 Patch」的決定與重播結果見 [拆分紀錄](PATCH_SPLIT_0007.md)。

<a id="a04"></a>
### A04：目的 IP 的最小適配

承接 H04／T02；M01 第一階段提交 `08cafcd9`。只重建 TCP 撥號入口的必要差異，歷史
檔尾格式不屬目的。遵守 H04 的正負行為與退出條件；候選 wire 測試證明範圍見 MIGRATION，
不把新測試寫成當年使用者原文或全平台驗收。

<a id="a06"></a>
### A06：排程存續的適配

承接 H06／T04；M01 第一階段提交 `08cafcd9`。沿用上游模型下載與驗證，抽出 tick
入口供回歸驗證只是可替換的 test access。退出仍以舊模型及下一個排程是否存續判斷。
候選沒有解決所有 updater 早退路徑或證明模型品質，不能擴大此目的。

<a id="a07"></a>
### A07：成功結果、等待者與快取身分

M01 第二階段提交 `0064fb2d` 原先合併 H01／H02／H08 至 H12；本輪將其他目的拆至
A13 至 A18。A07 現在只承擔 T01／T06 的選舉核心：單一 leader 成功才發佈 winner、
排名不能提前寫 winner、等待者保留錯誤／取消、晚到請求不能覆寫或續期新結果，成功換線
不關閉已有串流。新版 Store、metric/error wrappers 與 ranker 繼續共用。
不可變結果、mutex、檔案與 helper 仍是可替換的實作，不能因測試依賴私有表示就永久保留。
退出以 H01／H02 的實際 caller、資料交換及錯誤語意等價為準；選舉核心仍有重構空間。
對應 suite：`election`；串流清理的另一部分仍由 A08 擁有。

<a id="a13"></a>
### A13：上游一般政策與影片範圍的薄整合

拆分時的一般 TCP／UDP 共用 winner、非 CDN ASN 別名與 first-live-writer，源自舊
vernesong 上游 `a9f9f0be`／`83f6444b`；T05／T06 後續涉及影片與別名期限。
[0013 審查](PATCH_REVIEW.md#a13-upstream-review) 證明兩套政策不等價；使用者在
[M02](PATCH_INTENT_SOURCES.md#m02) 明確同意一般 key／ASN 跟隨上游並要求完成。

候選現使用上游的服務規則／ASN／站點主 key 及 TCP／UDP scope，額外 ASN 別名與自有
CDN 排除表已退役。A13 僅保留 googlevideo wildcard、影片協定範圍及 A08／A10 所需的
影片／普通 TLS 分類 helper；不再修改 cache.go。A08 繼續保護站點換 key 時的原有串流。
這是已接受的政策變更，不以舊 helper 斷言或舊共享 cache 表示法阻擋；快取身分與晚到結果
保護仍由 A07 擁有。上游在實際影片／普通目標及協定隔離、tracker 處置入口等價時可退出薄補丁。
對應 suite：`winner-scope`，包含新一般政策與影片隔離的獨立行為測試。

<a id="a14"></a>
### A14：原請求預算與真實失敗分開

承接 T01 的競速錯誤語意、T06 的可用高層不能被短歷史延遲提前取消，以及 T09 的後續 UDP
候選機會。TCP 撥號可在原請求期限內完成；UDP 在同一期限分配候選機會，不能延長總期限。
未採用結果要釋放，競速取消、請求／嘗試期限及 transport failure 分開。
有界延後啟動是機制，A15 才擁有倍率先發策略；上游同一實際撥號／取消／期限斷言等價可退出。
對應 suite：`dial-budget`。

A20 修復本維護組合把快取失效也綁在相同失敗記帳條件的缺口；本段的取消／期限不計
節點故障契約繼續有效。不能以保護節點統計為由持續重用已經建連逾時的 winner。

<a id="a15"></a>
### A15：恢復高優先層後，新請求有重新比選機會

承接 H08／T06。低層已有 winner 時，較高倍率成員恢復資格後，新請求應重新比選，舊串流
仍能交換資料。winner 的選定時間與閒置續期分開，不讓持續流量永久遮蔽回升。
倍率層代表、重查間隔、先發窗口及 cache eligibility 欄位是當年接受方案的實作，可以改用
上游等價機制。依賴 A07 的結果身分及 A14 的完整預算；退出不能變成刪掉回升目的。
對應 suite：`priority`；實際串流連續性另與 A08 的契約整合。

<a id="a16"></a>
### A16：放寬條件仍保留 UDP 能力要求

承接 H09／T07。正常、放寬／不健康候選及 follower 採用結果時，都不能讓 UDP 選到
TCP-only 成員。這是能力資格，與 A10 的無回包冷卻不同。上游所有實際分支等價時可退出。
對應 suite：`udp-capability`。

<a id="a17"></a>
### A17：TCP／UDP 不共用進行中選舉

承接 H10／T08。避免另一協定的未完成結果／失敗污染 caller，同協定仍可去重；
原任務不要求永久 winner 一定分協定；候選現依 M02 跟隨上游的一般 winner scope。
進行中 flight 仍是獨立責任。實際並發 caller 等價時可退出，
不能只檢查字串 key。對應 suite：`protocol`。

<a id="a18"></a>
### A18：不同目的地址家族不互相等待

承接 H12／T10。在 A17 的協定範圍上再分 IPv4／IPv6／domain，保留 mapped IPv4、
Host 優先與同類去重，避免 IPv6 失敗令可用 IPv4 提前失敗。不是改解析或永久 winner 範圍。
上游同一並發 caller 與邊界案例等價即可退出。對應 suite：`address-family`。

<a id="a08"></a>
### A08：把串流生命週期從選舉分開

registry 主要 origin 為 `efe02b91`，完整目的還包含 H08／T06 對一般 TLS 品質處置的後續修正；
M01 第二階段提交 `0064fb2d`。承接 H01／H08，換 winner、站點 key、品質或倍率回升只
改變新請求，普通既有串流繼續；明確手動封鎖仍可關閉。無 caller 的 helper 與舊 cleanup
結構可刪，不必永遠保留空 hook。退出須核對實際 tracker／資料交換及需要的外部串流驗證。

<a id="a09"></a>
### A09：維持可達性政策，不新增地區判斷要求

承接 H02／T01 的 403／405 分類，M01 第二階段提交 `0064fb2d`。host 根路徑 StatusTest
本來就是舊上游入口；改回它以避免新版 robots.txt／內容分類改變已接受的可達性語意，
屬遷移相容決策。未找到使用者獨立要求「永遠不得使用 robots.txt」的原始證據。
`/?z=`、timeout 與 probe API 都是實作；根路徑回應不能保證服務、地區或帳號可用。
上游的實際 Smart probe 入口在 403／405、真正 503、取消／期限等情境等價即可縮小／退出；
若要採用新的封鎖政策，應提出具體產品決定，不以分類 helper 測試代替。

<a id="a10"></a>
### A10：多個觀測與處置任務的整合

M01 第三階段提交 `6fa18509`，合併 H03／H07／H08／H13／H14，對應 T01、T05、T06、
T11、T12。影片劣化、UDP 無回包、一般 TLS 保留、交付前冷卻重選與 localClash 消費
是不同目的，應允許分別退役。沿用新版 Store、wrappers 與 loss windows；不必複製
舊 common/net／callback。候選影片與 UDP 時鐘採樣及 consumer 測試屬驗證，不創建新需求。
退出需各分支在真正選點／tracker／消費入口等價，影片收益與誤判仍待產品證據。
不能以退役影片關閉為由刪除 UDP 否決，也不能用觀測 JSON 存在代替後續選點真的避開出口。

<a id="a11"></a>
### A11：重用上游 callback 的薄診斷層

承接 H03／T01 的分階段診斷；M01 第三階段提交 `6fa18509`。相同 trace／tracker ID、
保留原 latency 意義、缺失 first-write 時標 unobserved，是可觀察責任；新的 timing struct
與 callback 接線可改用上游能力。上游提供等價事件與實際 wrapper／relay 行為時可退出。
未證明所有傳輸協定解包快路徑，不能因單一 callback helper 測試而宣稱全面零成本。

<a id="a12"></a>
### A12：查詢備援與資源歸屬的重建

承接 H05／T03；M01 第三階段提交 `6fa18509`。同筆原期限、有效 DNS 回覆才換 client、
保留舊 HTTP/2 活動請求與取消統計語意，是要守住的行為。GotConn 前的握手歸屬、取消釋放
socket、主／備援各自複製 DNS request，是本次移植缺陷修正，不得倒寫成 11 月使用者原始
逐項要求或宣稱直接上游已有同樣缺陷。退出依 H05 的實際查詢、並行與資源生命週期證據；
本機五十候選與正式出口／HTTP/3 wire／router 驗收分開。

Go 1.20 發布目標也必須保留相同握手歸屬；不能依賴 Go 1.21 才加入的
`context.AfterFunc`。改用直接上游已有的 `common/contextutils.AfterFunc`，沿用其 Go 1.20
相容實作及新版標準函式，保留成功 stop 後的連線及不等待關閉回呼的語意。
這是分發相容適配，並非新的備援政策或原始任務要求。

## Aether 參考如何落在此處

唯讀參考為本機 SyncnextHybrid `34c78345ee8c2824e035292af3cd939b922fa4be` 的
[維護 SOP](/Volumes/Data/Github/SyncnextProjects/SyncnextHybrid/Docs/HYBRID_MAINTENANCE_SOP.md:457)。
其 0008 退役案例區分了「取消確實發生、沒有後續請求」與舊 `sourceOpened` 回呼的內部時序，
改用上游實作並保留獨立行為測試；第 688 行附近另記使用者接受原生 held-source 路徑後，
原本自訂 networking 的需求如何收斂。這些是本機文件的歷史記載，本次未重驗 Aether。

此處對應的做法是：先找原始目的與後續決定，再以實際 caller／資料交換／取消等行為判斷
上游差距，最後決定留下最小差異、重構或退出。A07 的舊 cache／ASN 表示法、A10 的舊
監測器及 A12 的私有 hook，均不能只因原測試依賴它們就永久保留。反之，移除 Patch 也
不能連帶刪除使用者仍需要的串流、UDP 資格或查詢恢復責任。授權與 owner 仍依本 repo SOP。

## 日後更新

新增、合併、拆分或退役時，在此更新 Patch → T／M → 契約關係及可替換部分，來源卡只補
必要原文引用和後續決定。不要累積另一份版本／發布表，也不要將整段對話存入 Git。
實際 stack 改變仍按 [MAINTENANCE](MAINTENANCE.md#原始意圖追溯) 同步可執行 metadata
與適用證據；本索引不是新的執行 registry。


<a id="a19"></a>
### A19：DIRECT 乾淨 DNS 主備與明確啟用的重新解析

T13 起因是非中國網站不一定在 geolocation-!cn 名單內，DIRECT 的本機 DNS 又可能與經代理
核對的解析結果不同。使用者明示新增 direct-nameserver-clean，並接受 policy 優先、乾淨
來源先查、服務不可用才回 direct-nameserver、有效負面答案不回退、取消停止與錯誤可診斷。
乾淨是使用者指定的來源／通道，核心不宣稱自動辨識污染；DNS 改善不承諾修復 TLS reset。

只接解析器不能涵蓋現行 redir-host，因此使用者一併接受 DT-01 的 opt-in 例外：Pure 保留
供實際 DIRECT 使用的映射域名，僅在新 Key 非空、REDIR／TPROXY／TUN 透明入站且最後選到 DIRECT 時恢復重新解析。
代理仍傳原 IP，明確 hosts／純 IP 不因此改址；HTTP／SOCKS 指定的 IP 即使已有 DNSMapping 也保留。透明入站無法分辨同 IP 的字面輸入，仍按既有映射判斷域名。DNS bootstrap 保持獨立，避免自己解析自己。
source 快取、並發執行方式與時間分配是實作選擇；兩階段不能競速、越過 policy、無限延長
原請求，或在取消後開始備援。所有產品設定／模板與核心選擇仍由 localClash 擁有。

來源採任務身分登記，首次登記時尚無功能提交，不捏造 origin_commit；registry 支援具
來源引用的 origin_task。後續提交與 iStoreOS 驗收授權見 T13。上游在相同設定／故障／取消／恢復及真實 TCP／UDP、代理目的地
契約等價時可以退出 Patch；測試獨立保留，不以 helper 名稱或目前快取形狀限制上游改進。

<a id="a20"></a>
### A20：TCP 建連逾時後釋放本次快取信任

T14 明示修復已快取出口 CONNECT 靜默後反覆等待、仍不重新競選的 Bug。診斷證據把
winner 留存定位到 A07／A14 的整合：只有可記帳的節點失敗才刪除 winner，caller／核心／
adapter deadline 因既有分類而一起跳過。相同 pin 的直接上游已有 TCP 失敗後刪除 winner
的路徑；本次不宣稱這個條件耦合是已證實的上游缺陷。

修復只影響本次 TCP 選路結果的快取信任；deadline 不因此計為節點故障，不新增請求內
重試、不延長期限，也不關閉既有串流。明確取消、競速取消、request policy 與尚未開始
撥號的過期請求保留快取。條件刪除沿用 A07 的結果身分，晚到失敗不能刪除另一個新
winner，即使新結果仍是同名節點。其他 target 與 UDP 的 winner 範圍保持獨立。

對應 suite：`winner-failure`。獨立契約從真實 HTTP CONNECT 建立 winner，再令新 CONNECT
靜默，驗證 50／2377 候選在 caller 與核心期限後，下一次請求重新競選且實際回傳 payload；
原串流也持續交換資料。adapter deadline、取消、policy、範圍及晚到結果另有回歸。上游或
整合重構等價提供這些行為後可縮小／退役，保留獨立測試；本機契約不是正式 router 驗收。

<a id="a21"></a>

### A21 洪峰期間的出口探索

既有洪峰保護會停止逐節點的統計工作。TCP 競選中的出口全部撥號失敗時，短暫記住這次實際嘗試的名稱。下一輪對同一競選範圍及目的位址，依原有健康、冷卻和優先層規則，優先取尚未嘗試的候選。所有合資格候選都試過後重新開始一輪。該狀態只保存在本群組記憶體。

若直接上游在啟用洪峰保護時可持續找到可用出口，並通過跨目的隔離、全壞及恢復契約，可退役 A21。

<a id="a22"></a>

### A22 故障觸發的健康檢查

HTTP proxy 對 CONNECT 回 5xx，能確認當次代理有回應，目標可達性仍待判斷。當競選中所有錯誤均屬這種回應，Smart 在原有群組檢查的併發保護內，用設定的健康 URL 驗證此次失敗的出口。只要有一個出口探測失敗，便執行完整 provider 檢查。混合錯誤及傳輸故障沿用原有處理。

若直接上游能同時控制單一目標故障造成的探測量，並在出口健康探測失敗時涵蓋完整 provider，可退役 A22。

<a id="a23"></a>

### A23 大集合的成員索引

依 provider 成員快照記住每個名稱首次出現的位置及最高優先因子。沒有重名的快照可直接進入篩選，有重名時依既有順序去重。每次從當前成員位置讀取 adapter 和動態健康狀態。冷選擇沿用相同比較函式及穩定排序，將排序時搬移的元素縮小為整數索引。

若直接上游在相同候選順序、同名替換、成員更新及優先層恢復契約下提供等價或更低的成本，可退役 A23。三項皆由 `large-group` 與相關選路契約覆蓋。

<a id="a24"></a>

### A24 單一候選逾時後重新發現出口

自動 TCP 建連僅嘗試一個出口且逾時後，若群組仍有其他合資格的健康出口，下一次競選可直接使用它們。其餘可用候選都因健康檢查而被排除時，依現有競選候選數把成員順序分段，每段輪流挑一個成員重測群組設定的健康 URL 與預期 HTTP 狀態。同一群組最多執行一批，與已啟動批次重疊的逾時不再啟動另一批。

若同一目的的下一次競選仍只選到原出口且重測尚在進行，立即開始對原出口撥號。第一個成功的健康探測若先返回，原競選按最新成員與資格重選一次；期間沿用原請求期限，其他等待者共用相同選舉結果。原出口若先成功，直接交付其連線。健康探測在群組取消時結束。手動選定出口、呼叫方明確取消及 UDP 各自沿用現有流程。上游能以同等成本從過期的負面健康記錄恢復，並通過 `health-recovery` 契約後，可退役 A24。

<a id="a25"></a>

### A25 首批恢復人選的同 URL 成功歷史

在單一自動 TCP 候選逾時且沒有健康替代出口時，群組首批重測在交錯分段優先挑同一健康 URL 留有成功紀錄的合資格成員。分成十段時，五段採用歷史偏好，另外五段維持普通輪替。當優先探測的成員排在原游標前方時，下一批從被略過的位置繼續。原目的在此次故障後開始的自動 TCP 撥號成功，或 provider 成員世代改變，才重新啟用首批偏好。

歷史偏好可能讓無紀錄的恢復者多等一批。上游以同等探測預算提供此行為並通過 `recovery-prior` 的同 URL 歷史、故障期間輪替及重啟條件回歸時，可退役 A25。

<a id="a27"></a>

### A27 保留晚恢復出口的普通探測

0026 在試探時拒絕的出口於原普通時機已恢復，兩案都未能在 30 秒內送達。0027 從 0025 取下一普通批的副本，在同一業務撥號的中段檢查。在第 1、3、7… 個普通批有機會試探。正常輪替仍按既有游標與逾時觸發，並優先使用探測資源。只有經業務連線驗證的成功測量才可發布。

<a id="a28"></a>

### A28 減少成功試探批的健康 CONNECT

0027 固定組有六次提前交付。每次交付出口都是該批唯一有同 URL 正延遲歷史的出口。混合批先派有此歷史的成員，前組耗盡或計時到期後，剩餘成員可獨立測量及交付。只有真實業務連線獲接納才能因成功取消其餘試探。保留原有游標與普通時機。

<a id="a29"></a>

### A29 依傳輸下降重連白名單內的下載

T21 要加速否定帶寬不佳的 winner，又要求白名單外既有 TCP 不受快取取消影響。0029 延伸 A13 的分類 hook：傳輸窗口先獨立判斷持續下行的相對下降，A13 主機範圍再決定是否允許主動關閉。保留 YouTube，Twitch 僅納入實際觀測的 hls.ttvnw.net 影片 TCP；playlist、API、聊天室與 Twitch UDP 維持原路徑。

確認劣化後沿用 A10 的目標／協定冷卻、winner 取消及特定 tracker 關閉；新 winner 本身不是關閉其他串流的理由。使用者接受晚到劣化取消較新 winner 的快取成本，不採用條件刪除原型。一般目標仍跟隨上游 key，白名單外已建立連線必須能繼續交換 payload。

downloadDegradations 帶上 target，舊 videoDegradations 保留 YouTube 消費 view，避免 Twitch 證據被舊消費者當成 YouTube 故障。第一段就固定慢、播放器暫停、來源碼率與出口容量之間，仍不能只憑被動 byte counter 判定；本 Patch 不承諾最佳出口或自動恢復所有播放器狀態。

直接上游在相同傳輸下降、白名單、手選、協定與旁路串流條件下提供等價行為，並通過獨立的 download-reconnect、影片／UDP 與 producer-consumer 契約時，可退役差異。


<a id="a30"></a>
### A30：UDP 生命週期觀測供 localClash 建立外部表

[T15](PATCH_INTENT_SOURCES.md#t15) 授權 localClash 維護有時效語意的觀測表，必要時由
核心補日誌。A30 輸出帶核心版本、原始小數秒、flow_id、群組／節點／目標、來源與已知
地址家族的 schema 1 JSON。一次通道記錄建立、首次成功寫出、首次回包與關閉；原有
UDP/443 觀測門檻觸發時另記 no_reply，遲來回包不受阻斷。錯誤讀寫不冒充回包，無
tracker 的關閉保留未知，不補零。

日誌是觀測證據，不是選路成功或應用成功認證；沿用原 winner／冷卻／通道生命週期。
輸出使用原 debug controller stream，不調高正式 stdout level。stream 無序號及丟失
限制由 localClash 顯示，不能以關閉數或告警數假定完整嘗試分母。受控 UDP 封包、
無回包後遲回包、重複關閉與並行首事件由 root-owned 契約驗證。

<a id="a31"></a>
### A31：持續下載低速及傳輸摘要供外部觀測表消費

[T22](PATCH_INTENT_SOURCES.md#t22) 將觀測擴及 YouTube 與其他下載的帶寬表現。
核心只輸出 tracker 實測 payload、原始時間、版本、穩定 flow_id、群組／節點／目的地／
協定，供 localClash 週期消費，不新增選路或關閉行為。沿用現有 monitor tick，對 Smart
非內部 TCP／UDP 連線跨端口採樣；既有主動處置仍限於原先資格，觀測範圍不擴大處置範圍。

連續正下行、下載主導時沿用既有絕對低速門檻及相對下降算法輸出訊號。無下行／上傳主導
重置連續下載判定；連線關閉另輸出實際 byte total、生命週期均速、tracker 峰值、已採樣的
有下行／無下行時長及關閉原因。摘要包含 quiet 時間，不能冒充可用容量或播放器需求。另按外部收集器預設 30 秒
節奏輸出有傳輸活動的差量窗口，使長時間平坦速率仍可觀測；全無 byte 增量的窗口略過。
無 tracker 時不補零；不新增逐秒日誌或額外輪詢器。獨立 `[SmartThroughput]` 標記讓舊
UDP-only 消費者忽略新事件並繼續收集，避免未知事件中斷。必要 hooks 為既有 monitor 的 tracker
採樣及關閉；debug controller stream 的缺口限制沿用 A30。

直接上游提供可關聯、版本化的等價訊號與摘要，並通過跨端口、TCP／UDP、低速／相對下降、
暫停、手選及既有處置範圍不變的契約後，可退役此觀測差異。

<a id="a32"></a>

### A32 共用時鐘的短時間流量窗口

沿用 statistic manager 既有一秒 tick，按來源 IP、實際 host、協定及完整代理鏈輸出位元組差量。只納入對 manager 記帳的外部 tracker；在 Leave 前保存末次計數，短於一秒的連線不因 snapshot 看不到而消失。各 cell 使用同一 sequence、開始／結束時間與實測 duration，30 秒封成多個有 runtime／batch／part 身分的日誌，避免把不同時刻的單連線峰值相加。連線仍在但沒有下行的窗口保留零值；沒有連線不創造停頓。封裝週期、約一秒解析度及 wire 形狀屬本次實作選擇。

LocalClash 擁有服務辨識、跨 host／節點／TCP-UDP 合計、峰值及採樣無下行時長。核心不放應用域名名單、不改 winner／冷卻／斷線／權重，不把 no-download 等同應用失敗。新 marker 讓舊版收集器忽略新增事件。上游提供等價可合計、短連線收尾與缺失可辨識的輸出後，可依獨立契約退役。

<a id="a33"></a>
### A33：外部帶寬獎勵的觀察模式介面

目的與授權見 [T24](PATCH_INTENT_SOURCES.md#t24)。LocalClash 擁有帶寬與服務模型、證據的新鮮度及週期發布；核心僅接收可回讀的短期快照，核對來源／host／協定／地址家族／完整鏈並記錄衰減、到期及撤銷。只支援 observe，不寫學習庫，不重排候選，不因更新加分關閉既有連線，也不宣稱已解決 winner 黏住。

runtime、配置與 provider 輸入更新的世代隔離、不可變快照及 revision 是實作選擇；新配置及同名節點替換不能沿用舊證據。request deadline／no_reply 只暫停對應範圍的獎勵信任，既有失敗記帳與處置不變。晚回包不復活舊峰值；新的全窗口證據才可恢復正向建議。若上游提供等價介面可退出此補丁，外部產品消費與不改路由的獨立契約保留。正式發布、安裝及生效權重仍是分開的操作。

A33 的目的地址家族 unknown 為遠端 DNS 的明確量測範圍，不是萬用 matcher；未知的真實交付不會被一律丟棄，也不轉給已知 IPv4／IPv6。首次 VM 實測在 a02 發現原本空地址家族被全面排除，原始失敗保留；修正及回驗不改寫首次結果。

<a id="a34"></a>
### A34 相對帶寬與真實出口試用

[原始決策 T25](PATCH_INTENT_SOURCES.md#t25)。SC-08 接收 LocalClash 的相對優勢，有明確證據時在合資格候選上乘以 1 + 有效分。Host／來源／地址家族及上層網站群組用於證據歸因與撤銷，不作新請求使用出口權重的條件。相同配置與協定的出口使用最佳當下有效證據，不累加。週期試用越過快取，只影響新請求。模板可明確要求地區倍率僅排序。同一服務多條連線的 TCP/UDP 原始間隔與傳輸序號供外部比較。退役條件為上游提供同等的精確範圍、試用、時效、撤銷與選中回執。

<a id="a35"></a>
### A35 加分前後的選路觀測

[T26](PATCH_INTENT_SOURCES.md#t26) 要求量測帶寬加分對首選的影響。每次既有的選中回執帶上同一時間、同一候選集合的加分前後第一名、輪試與實際首選。原生快取仍可直接沿用且世代一致時，可判定普通加分首選與快取是否相同。需要原生競選時標為未知。使用既有狀態，不另外觸發選舉或撥號。

<a id="a36"></a>
### A36 由使用者控制外部加分

[T27](PATCH_INTENT_SOURCES.md#t27) 指定 LuCI 開關為設定入口。Smart 在配置載入和使用者更新時讀取同一持久布林，預設啟用。停用時，新請求略過外部加分及輪試。快照仍可更新，證據期限照常生效。

<a id="a37"></a>
### A37 新請求依用途使用頻寬獎勵

[T28](PATCH_INTENT_SOURCES.md#t28) 延續 SC-08。單一出口的下載證據可能影響許多通訊請求。
發布快照時尚無請求目的地，只有 Smart 選線時同時可見該次 Host、群組與原生候選。
上游缺少按請求調整外部加分的介面。由 localClash 決定規則，核心僅在協商後依新請求縮放
加分，保留跨 Host 共用、時效、撤銷、原生權重和輪試。無規則的舊快照仍使用全額。
無效策略須在寫入前拒絕。記錄全額與縮放後排名，以便後續核對。上游具備等價的原子策略、
選線與可回查回執後，可獨立退役此補丁。

<a id="a38"></a>
### A38 探索回退原因與耗時回執

[T29](PATCH_INTENT_SOURCES.md#t29) 的正式觀測只看得到首選及實際出口。Smart 在既有
schema 1 選中回執補上當次探索的結果。選擇替補時保留
`winner_recheck=preferred_dial_fallback`。TCP 預留首選時間後仍可繼續競速，替補先成功
而未處理首選結果時記為 `preferred_race_lost`。既有 UDP 冷卻可在建立前略過候選，
也可在 association 建立後拒絕交付，兩者使用 `preferred_cooldown`。可觀測的首選傳輸錯誤、
個別嘗試期限、取消及請求政策錯誤各有獨立原因。

`selection_elapsed_ms` 從選好探索出口後開始撥號起算，到選出可交付代理為止，首選成功也會提供。
`preferred_attempt_ms` 由 TCP 協調器已接收的首選結果或 UDP 已執行的首選嘗試提供。
`fallback_elapsed_ms` 衡量開始撥號至啟動第一個替補的時間，僅在替補成功回執提供。
缺失的嘗試省略欄位，0 表示耗時小於一毫秒。回執保留通道或 association 的選中語意，
其後的應用交付仍由資料面證據判斷。上游支援同等回執後可獨立退役。

<a id="a39"></a>
### A39 依協定暫緩重複失敗的探索出口

同一 Smart 群組及協定內，首選兩次出現明確傳輸錯誤且各次替補均成功，兩次相隔小於兩分鐘時，
從第二次確認起的一分鐘內，探索略過該出口。較新的首選成功可提前清除記錄，保留的較新結果優先。
期限、取消、競速落敗、請求政策錯誤及既有 UDP 冷卻都不提供失敗證據。
每個群組及協定最多保留 64 筆出口結果，配置或 provider 世代切換時重置。
普通原生選線、已知獎勵排序與替補候選不讀取探索避讓。上游提供等價行為後可獨立退役。

<a id="a40"></a>
### A40 未分類帶寬證據的適用範圍

[T30](PATCH_INTENT_SOURCES.md#t30) 收窄未分類實績。控制器以 `supports_evidence_scope`
表明可接收 `evidence_kind`。沿用舊格式及已知帶寬的出口、協議共享。對持續或雙流的未分類證據，
同來源同主機保留全額，僅同主機乘 0.75，僅同來源乘 0.5，兩者均不同為零。
先選同出口最佳有效證據，再套用途倍率。原始時效、撤回及健康限制保留。上游提供同等行為後可退役。

<a id="a41"></a>
### A41 探索等待與普通選線回執

[T30](PATCH_INTENT_SOURCES.md#t30) 將 TCP 探索的先行時間限制在剩餘時間一半與兩秒之內。
首選仍可在後備啟動後勝出。普通 TCP 和 UDP 的排程不變。普通與探索共用 A38 的回執計時，
只有探索結果寫入 A39。回退時頂層仍指向實際出口，preferred_evidence 指向首選，保留證據 ID、
類別、來源與主機是否匹配、範圍倍率及最終有效加分。上游提供等價排程及歸因後可退役。

<a id="a42"></a>
### A42 重複 UDP 超時降低探索優先度

[T31](PATCH_INTENT_SOURCES.md#t31) 為 UDP 探索增加獨立的兩小時記憶。按來源標記、provider、
去除顯示名稱的端點配置產生程序內 HMAC 代號。群組分開計算，重載保留，遲到的舊配置結果不寫入。
三次首選超時且替補交付後，其他合資格候選優先，仍保留最後選擇。成功交付或明確傳輸錯誤中斷
該端點的超時序列。取消、冷卻與政策錯誤不累計。普通選路、TCP、權重與 A39 的短期避讓不變。
回執記錄首選與實際端點代號及降序候選數。上游提供等價行為後可退役。

<a id="a43"></a>
### A43 普通請求跨來源及主機的頻寬加分

[T32](PATCH_INTENT_SOURCES.md#t32) 在 A40 的證據比較階段，僅當 general 請求的來源與主機
均已知且均與 known_bandwidth 證據不同時，範圍倍率取 0.25。下載、媒體等其他用途、
舊格式和未分類規則不變。上游等價支援用途與範圍聯合判斷後可退役。

<a id="a44"></a>
### A44 UDP 探索降序前後首位

[T32](PATCH_INTENT_SOURCES.md#t32) 在 A42 同一次輪選中比較忽略降序與啟用降序的首位。
只預約實際首選。回執以程序內端點代號記錄降序前首位，既有 udp_preferred_id 為降序後首位。
缺少任一代號時變化未知。上游提供等價同次比較後可退役。

<a id="a45"></a>
### A45 Smart 主池失敗後轉交全量 Smart

[T33](PATCH_INTENT_SOURCES.md#t33) 希望縮小日常選路範圍並保留全量出口。
普通巢狀成員能提前競選，empty-fallback 不接受群組，均無法表達一次請求內的有序備援。
SC-02 在核心解析獨立依賴，主池無合資格候選或本輪建連失敗時，依明示條件才轉交。
保留原請求期限、手動固定與取消，備援成功不寫主池 winner。池內容、排序與更新由產品負責。
上游支援相同失敗條件、期限與隔離行為並通過獨立契約後可退役。

啟用範例，假設已有 `qualified` Provider 與 `全量選擇` Smart 群組。

```yaml
- name: ⚡ 自动选择
  type: smart
  use: [qualified]
  fallback-group: 全量選擇
  fallback-on: [no-eligible-candidate, dial-failed]
```

兩欄須一起設定，事件可單選。備援組不列入主池成員，循環依賴會在讀取配置時失敗。
`no-eligible-candidate` 涵蓋空 Provider 與嚴格健康篩選後無候選。實際的 REJECT 成員仍是出口，
產品若用 REJECT 代表空池，接入時須另行處理。`dial-failed` 讓主池最多使用剩餘期限的一半，
失敗後由備援組使用餘下時間。這個比例是實作選擇。自動備援依名稱跳過同一輪已啟動的出口，
包含共用選舉失敗的等待者。TCP 建連與 UDP 通道建立之後的應用失敗不觸發重選。
主池狀態的 `fallbackGroup`、`fallbackOn` 及 debug 日誌 `[Smart] Fallback` 可核對配置與轉交。

<a id="a46"></a>
### A46 限制未分類證據反覆影響同一目的主機

[T34](PATCH_INTENT_SOURCES.md#t34) 的密集連線能反覆沿用同一份已發布證據。
上游無該請求與證據關聯，發布端看不到即時候選、權重與交付。SC-08 協商不可變證據 ID，
只在 general、同來源、不同主機的未分類證據上，對過去 30 秒已交付至少三次的相同目的再乘 0.5。
保留首批與其他目的的證據。加分前後首位、名次、原生權重差與重用前首位由同一候選集合計算。
缺 ID 或舊發送端沿用原計分。普通回退仍記錄原首選證據，探索不消耗次數。
上游具備同等作用域、可核對的觀測及舊格式相容性後可退役。

<a id="a47"></a>
### A47 依 TCP 探索的既往競速結果縮短先行時間

[T34](PATCH_INTENT_SOURCES.md#t34) 指出慢速探索有時長時間等待替補，全面縮短也影響正常探索。
上游缺同次首選及替補交付結果與期限控制。SC-09 在同配置、Smart 群組及節點內，
以 30 分鐘最近 16 筆完整兩秒上限下的交付結果為基準，至少 8 筆後按 40%、60% 落敗率
把上限改為 1750、1500 ms。縮短後不回填基準，三次後回到兩秒重新觀察。
仍取剩餘期限一半與上限之小者。明確錯誤不計競速，競速落敗不算傳輸錯誤。
上游可等價調節探索、隔離錯誤和期限並提供驗證所需回執後可退役。

<a id="a48"></a>
### A48 讓可驗證的出口沿用自己的評分

[T35](PATCH_INTENT_SOURCES.md#t35) 的主池成員替換會重設無關的評分與探索。
上游按名稱和群組存取原生學習資料，沒有跨 Provider 的穩定出口身分或外部證據協商。
由實際連線參數及可辨識的靜態代理鏈產生本機持久識別。歷史仍受目標、協議、期限、
撤回和當下成員資格限制。配置與版本保留於發布和併發檢查。無法驗證的舊資料禁止按同名遷移。
待上游提供相同身分隔離、持久化、再入池及舊版相容性並通過獨立契約後可退役。

<a id="a49"></a>
### A49 區分單一出口、重試與共用選舉

[T36](PATCH_INTENT_SOURCES.md#t36) 的舊回退記錄只含去重後的排除數。單次 TCP、
同一 UDP 出口多次建連及沿用失敗選舉都能得到相同數字。上游未提供這項跨 Smart 群組的診斷。
沿用原本的請求範圍，在首次回退產生隨機識別，以序號區分重試。記錄主池和備援的實際選擇來源、
候選數、啟動數、交付結果、時間及既有的 trace 或 flow 識別。禁止把原始錯誤或目的地址寫入新欄位。
用程序隨機前綴與現有快取鎖內的發布序號組成 `cache_ref`。它只識別同一次選舉發布的結果，
不以出口名稱、用戶、目標或記憶體位址為識別。再次選中同一出口會取得新序號，觸碰只延長期限。
先記回退再記結果，以便辨識缺失。保留原有排除與期限，不用交付成功代替收到回應。
待上游提供等價的跨池診斷、保留重試邊界且通過獨立契約後可退役。

<a id="a50"></a>
### A50 快取 UDP 出口交付前逾時後重選

[T37](PATCH_INTENT_SOURCES.md#t37) 確認只在主池已使用單一快取出口，實際 UDP 建連
於交付前逾時，並通過所有 `dial-failed` 回退檢查時，才移除這次使用的快取發布。
單次嘗試與主池預算的期限都沿用原有判定。下一次請求重新參選，仍可選回同一出口。
同一請求不加撥、不加時、不改備援排除。評分、健康、冷卻及傳輸失敗記帳規則不變。

上游的逾時不屬於節點失敗。沿用既有快取鎖與精確發布身分，一旦已有其他選舉發布，
即使名稱相同也不得移除。取消、固定出口、重試成功、未交接、未使用快取、其他範圍與
已交付的連線均不觸發這項處置。待上游有同等的有限重選和並發保護且通過契約後可退役。

<a id="a51"></a>
### A51 跨服務記憶 UDP 輪試逾時

[T38](PATCH_INTENT_SOURCES.md#t38) 在出口模式下，兩小時內兩次首選嘗試逾時並交付其他出口後，
將該出口的輪試順序延後。較新的勝出通道收到正長度回包才清除共享記憶。
共用既有的排序、容量與檢查點，沿用原服務的三次逾時規則。全數降序仍照常探索。
不改一般權重、健康、重試、期限或輪試比例。上游等效且通過契約後可退役。

<a id="a52"></a>
### A52 主池 TCP 輪試使用實際先行時間

[T39](PATCH_INTENT_SOURCES.md#t39) 的正式機記錄顯示，主池先取得一半總預算，
再分一半給首選。選擇開銷使正常先行時間略短於 1,250 毫秒，無法滿足兩秒的學習條件。
只對啟用撥號失敗回退的主池、經驗證的出口 ID，以及原定 1,200 至 1,250 毫秒的
TCP 輪試另建一組基準。用獨立的固定鍵和出口 ID 跨服務共用最近 30 分鐘最多 16 筆
完整結果，沿用現有 512 筆上限、回寫檢查與檢查點。兩秒的學習規則維持原有範圍。

若最新完整結果為競速落敗且落敗佔至少一半，僅在下一次排程把其他候選的啟動時間
提早到 1,000 毫秒。並行請求在鎖內只可消耗一次機會，直到取得新的完整結果。
取消不返還已排定的機會。提早競速、通訊錯誤和取消不加入基準。先行時間不限制首選
繼續競爭。記錄原定先行時間，保留評分、試跑比例、請求期限及重試上限。
上游支援等效預算分類、出口身分隔離與單次提早機制，並通過獨立契約後可退役。
