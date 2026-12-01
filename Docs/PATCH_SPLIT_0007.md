# 0007 按意圖拆分

狀態：Active（已完成的拆分基準）。Owner：Smart 來源維護。日期：2026-12-01，Asia/Shanghai。

下文的來源相等與 19 份 overlay 證據限定於 `b473814` 拆分時。其後 M02 已同意並完成
一般 key／ASN 跟隨上游，現行 0013 僅保留影片 scope，政策與新驗證見
[0013 審查](PATCH_REVIEW.md#a13-upstream-review)。現行完整集合及目的由 series／registry 擁有。

原候選 `0007` 將成功選舉、繼承的 winner 政策、撥號預算、倍率回升及三項資格／隔離修正
混成同一維護單位。本輪依使用者「按照意圖拆分成多個 Patch」的要求，拆成七份。
它們重組後的 production source 與全部測試 source tree 均與拆分前相同。
候選目前有 14 份 Patch；root 的 14 份歷史 Patch 保持凍結，兩者不是疊加套用。

這次建立可分別審查、適配與退役的責任，尚未縮減最終 production 差異或更換選路策略。
上游 pin、候選範圍與 expected tree 仍由候選 [lock](../Candidates/alpha/Upstream.lock.json) 擁有；
套用順序只由 [series](../Candidates/alpha/Patches/Mihomo/series) 擁有，不能按檔名排序套用。

## 意圖與來源

拆分前基準為維護提交 `6fa1850992c65fe360204b7a2e29b8eeef36a4fd`。
原始任務／rollout 證據繼續由 [來源登記](PATCH_INTENT_SOURCES.md) 擁有；
本輪拆分不把接受的 Codex 提案或舊上游實作倒寫成使用者逐項指定的算法。

| 責任與 Patch 身分 | 原始目的及證據 | 測試入口 |
|---|---|---|
| [0007：成功選舉核心](PATCH_INTENTS.md#a07) | T01／T06；成功才發佈、單一 leader、等待與錯誤、不可變身分及晚到結果保護；成功換線不關閉已有串流 | `election` |
| [0013：舊 winner 範圍相容政策](PATCH_INTENTS.md#a13) | 舊 vernesong 的一般協定共用／ASN 別名，T05 影片隔離、T06 別名期限；不是已證明優於新版上游的產品要求 | `winner-scope` |
| [0014：原請求撥號預算與錯誤](PATCH_INTENTS.md#a14) | T01／T06／T09；可用 TCP 不被短歷史延遲取消，UDP 後續候選仍有機會，總期限與取消分類保留 | `dial-budget` |
| [0015：高優先層恢復後比選](PATCH_INTENTS.md#a15) | T06；新請求可回到恢復的高倍率層，已有串流繼續，選定時間不被閒置續期覆蓋 | `priority` |
| [0016：UDP 能力資格](PATCH_INTENTS.md#a16) | T07；放寬健康條件與 follower 路徑也不能選出 TCP-only 節點 | `udp-capability` |
| [0017：進行中協定隔離](PATCH_INTENTS.md#a17) | T08；TCP／UDP 不互相繼承進行中選舉的結果或錯誤 | `protocol` |
| [0018：進行中地址家族隔離](PATCH_INTENTS.md#a18) | T10；IPv6 失敗不令可用 IPv4 提前失敗，保留 domain／mapped IPv4／Host 邊界 | `address-family` |

每份的完整 origin commits、intent／任務引用、契約、watch paths、退出條件及 suite 名稱
保存於候選 [registry](../Candidates/alpha/Patches/registry.json)。suite 命令由
[Tests/commands.json](../Candidates/alpha/Tests/commands.json) 擁有，沿用既有獨立契約測試，
沒有把測試塞回 Patch，也沒有更改現有 19 份 overlay。

## 依賴與可替換邊界

0007 提供選舉／結果身分介面；0013 決定持久 winner 的 scope，0017／0018 決定進行中
flight 的 scope，兩者不能混為同一政策。0014 提供保留原預算的撥號機制；0015 擁有其上
的倍率層、先發窗口與回升資格。0016 的能力資格不包含 0010 的零回包冷卻政策。

既有 0008 至 0012 的 bytes 未改。0008／0010 仍使用 0013 的影片／普通 TLS 分類 helper；
0010 的冷卻與交付前重選、0012 的 fresh selection／競速仍接在完整選舉整合上。
退役某項時可能需要從乾淨 pin 重建剩餘整合與測試存取，不能把直接刪檔後的 hunk 衝突
當作功能必要性的證據。這些依賴沒有新增第二份套用順序或可執行 registry。

拆分前 0007 的 patch 檔有 1,631 行，現在核心仍有 1,226 行，尚有實質維護成本。
分開且可編譯的中間階段會產生更多序列化 diff；不能把拆分稱為總改動量減少或效能改善。
選舉與快取的具體表示、層代表與先發方法都可替換，原始目的及失敗語意才是退出判準。

## 驗證證據

原始日誌、快照與 report 留在被忽略的 root `.runtime/0007-split-002/`，不進 Git。

| 證據 | 結果與位置 |
|---|---|
| 拆分前來源 | `baseline.json`；保存 0007 前後及完整 production tree，原始輸入備份在 `original/` |
| 七份重組與原後續 Patch | `trial-002/report.json`；嚴格套用後 production tree 與基準相同，後續 Patch bytes 相同 |
| 各前綴可編譯 | `trial-002/prefix-compilation.json` 覆蓋前六段；第七段由下列實際測試編譯並執行 |
| 意圖前後對照 | `trial-002/controls-001/intent-controls.json`；13 組執行：核心正向，加上六項拆出責任各自加入前失敗／加入後通過 |
| 正式兩次全新重播 | `final-replay/report.json`；production 及注入全部測試後的 tree 均等於拆分前，lock 未改 |
| 七組正式意圖 suite | `final-replay/tests-{suite}/report.json` 及原始 logs；全部通過 |
| 整合回歸 | 同 run 的 focused、shared、race、shared-gvisor、consumer 全部通過，彙整見 `suite-summary.json` |
| 維護工具與歷史輸入 | 25 項 Python unittest、root／候選 verify 通過；root 歷史輸入未變 |

對照使用各中間 tree 的全新 snapshot 與相同測試 bytes，不是單看 patch 檔名或 key 字串。
其中預算／倍率目的使用真正 loopback CONNECT／echo；這是受控行為證據，不是正式出口
或長時間播放驗收。可變內部測試存取只用於裝入各前綴狀態，沒有改寫 production source。

首次準備的大小寫目錄碰撞、首次前綴的 Go 1.20 語言相容／import 錯誤，以及第一版測試
擷取 fixture 的語法錯誤，均保留在原輸出，不覆寫失敗。它們是拆分工具／測試組裝錯誤，
後續使用新的 trial／controls 目錄；不是上游缺陷。Go toolchain、實際命令、manifest、
來源 tree 與 consumer 的固定 localClash commit 由相應 report 保存。

本輪沒有重跑已知失敗的完整 suite：第三階段 `listener/inbound` 的 14 個頂層失敗仍待逐項
歸因，完整 with_gvisor 未完成；巢狀 Docker、hosted CI、router、真實服務／長時間播放、
HTTP/3 wire 與分發仍未驗收。拆分及局部通過不提升 root pin 或候選採用狀態。

## 下一個縮小目標

0013 的比較與政策採用已依 M02 完成，見 [0013 審查](PATCH_REVIEW.md#a13-upstream-review)。
一般 key／ASN 跟隨上游、0013 縮為影片薄補丁；成功選舉、原請求預算、恢復後比選及
串流連續性的獨立行為斷言保留。這是拆分之後的明確策略變更，不能套用本文件的來源相等結論。
0015 的具體倍率算法與 0007 的整合形狀隨後獨立審查。
