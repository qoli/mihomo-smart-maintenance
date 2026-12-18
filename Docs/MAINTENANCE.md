# Mihomo Smart 維護 SOP

狀態：Active。Owner：此獨立維護目錄。

## 取自 SyncnextHybrid 的原則

參考固定版本的 [維護 SOP](https://github.com/qoli/SyncnextHybrid/blob/4bf3974ad8a82e7622146da2032c012c34555091/Docs/HYBRID_MAINTENANCE_SOP.md)
與 [Patch runner](https://github.com/qoli/SyncnextHybrid/blob/4bf3974ad8a82e7622146da2032c012c34555091/Scripts/apply-patches.sh)。
採用完整 pin、唯一 series、bytes manifest、兩次重播、行為審查及上游等價取代後退役。
其原始 runner 會 reset／clean submodule；本工具改用裸物件快取、獨立 index 及全新 source snapshot。
任何既有 checkout 都只是明確指定的唯讀輸入，不建立或切換產品分支／worktree。

有三點不能機械照搬：Aether 預設追正式 release，Smart 的直接上游則是 Alpha 分支，
所以每次先把分支解析為完整 SHA，再以候選驗證；Mihomo 的私有選路狀態沒有可直接搬到
外層 wrapper 的公開介面，因此仍需要明確 Patch；本目錄不繼承 Hybrid 每次都重新批准
既有相容適配的流程，保留既有契約的維護可正常執行，改變產品行為才需提出具體決策。

## 責任及權威

- 直接上游只認 `https://github.com/vernesong/mihomo.git` 的 `Alpha`。
  MetaCubeX 是其傳遞來源，不另做第二條定期 merge 線。緊急修正若尚未進入直接上游，
  以具名臨時 Patch 記錄來源、必要性與退出條件。
- 此目錄擁有上游 pin、必要 Smart 行為補丁、契約測試、來源重現及未來的分發政策。
- localClash 擁有訂閱、配置生成、節點池、核心選擇及 runtime；LuCI 擁有 OpenWrt 接管。
  不把網站名單、池準備、fw4／nft／uci／ip rule 或產品 UI 放進核心 Patch。
- `Upstream.lock.json` 的 upstream 是目前可重播 pin，不表示 router 正在使用該提交。
  reproduction 的 reference_commit 保存遷移來源；expected_tree 是此 pin 加現行 Patch、
  root-owned 測試後的完整 tree 證據。migration_candidate 是觀測快照，fetch 不會改它。
- `series` 是套用順序的唯一來源；registry 只記責任、契約、來源及退出條件。
  manifest 綁定 pin、series、Patch、契約及測試輸入；不是數位簽章。
- `Tests/Contracts` 擁有行為回歸，從 Patch 中分離。來源快照只在驗證時注入這些測試。
  退役 Patch 不自動移除測試；上游改變內部介面時，可適配 test access，保留行為斷言。

root 是唯一活躍的維護來源。階段性 `Candidates/alpha` 已完成來源適配並移至 root，
歷史基準及各階段輸入由 Git 與原始 run 保存，不長期維護兩套 stack。
scope 將契約分成 included／pending，兩者不可重疊或遺漏；Patch 不得超出 included。
verify、重播及測試報告均保存 scope；來源採用不提升 pending 的完整分發或產品驗收。
`distribution_reference: null` 明確排除舊分發政策；省略欄位則仍要求
歷史 `Distribution/legacy-build.yml`。這是明確設定，不是讀檔失敗後的替代行為。
分發由根目錄 [Distribution](../Distribution/README.md) 擁有，另以 recipe hash
綁定 root 的 manifest、build source tree、CA 與工具鏈；來源 manifest 不混入舊 workflow。

`Tests/Contracts` 的全部輸入必須列於 overlays。普通 overlay 只允許 `_test.go`；
`kind: fixture` 必須從該目錄的 `testdata/` 注入上游 `testdata/`，同樣受 manifest、
路徑及碰撞檢查保護，不可藉此覆蓋 production Go source。這讓跨專案消費測試的
runner／測試 fixture 也納入相同重播 tree，沒有另一套未校驗的測試輸入。

## 本機空間管理

日常 replay、測試與分發共用 `go env GOCACHE` 指向的編譯快取。本機使用
`/Volumes/ColdStorage/Cache/go-build`，先以 `df -h "$(go env GOCACHE)"` 確認掛載。
不要為每次 run 設定新的 `.runtime/.../go-cache`。需要冷快取對照時，在快取卷上使用
獨立臨時目錄，記錄實驗條件並於結束後只清理該目錄。不要清空共用快取。

`build` 與 `source` 使用完 Go SDK 後自動清理，保留封存檔與報告。
多個 suite 如需固定 SDK，可共用一次 `tool` 的輸出。調查空間時先檢查
`du -hd 1 .runtime | sort -h`，保留失敗證據、手工實驗、發佈產物及正在使用的目錄。

## 日常變更

一般產品需求先判斷 owning layer。真正必須改 Smart 的需求，先界定可觀察行為、失敗語意、
必要 hook 及上游退出條件，再修改 Patch。不要先改生成目錄，最後才決定保留哪些差異。

每份 Patch 承擔同一責任，允許有依賴。初始 14 份是凍結的歷史導入，升級後應按目前責任
合併、縮小或退役，不永久維持舊 commit 形狀。沒有任意的 Patch 數量或行數上限。
拆分依據是獨立退役、共享狀態與測試責任，不是為了讓 Git 顯示比較少衝突。

修改完成後同步 registry／必要契約與測試，人工檢查 diff，再明確執行：

```sh
python3 Scripts/maintain.py refresh-manifest
python3 Scripts/maintain.py verify
python3 -m unittest discover -s Tests -p 'test_*.py' -v
```

`verify` 不會自動重算 hash，避免把未知 bytes 變成合法輸入。

## 原始意圖追溯

[Patch 意圖索引](PATCH_INTENTS.md) 關聯每個歷史／候選 series 項目、原始任務與 owning contract；
[來源登記](PATCH_INTENT_SOURCES.md) 保存精簡的使用者要求、接受設計、後續修正及取證引用。
兩者是活的設計依據，不另定 pin、套用順序、測試結果或發布歷史，也不是新的可執行 registry。
歷史重現與現行來源是兩個範圍，歷史 Patch 連結固定至當時 Git 提交；不能把同號檔案當成同一目的。

新增 Patch 前，先記原始症狀、使用者要解決的問題與可觀察行為，再記上游缺少甚麼、
為何需要此層修改及退出條件。把證據分清楚：使用者明示、使用者接受的 Codex 提案、
當年實作選擇／上游繼承、未證假設／來源缺口。任務標題、assistant 自述、代理派送的新任務
input、現行函式與 helper 測試通過，不能單獨證明使用者逐項提出或接受了某個設計。

來源至少能回查 thread UUID、來源標題、時間與時區、cwd、所有相關 rollout 分段的路徑及
JSONL 行號、完整關聯提交與直接提交工具輸出。後續使用者修正優先；代理派送須回查父
thread 的實際使用者要求。壓縮 logs 以原始 `.jsonl.zst` 路徑及解壓後行號引用，並記可讀 shadow
與實際覆蓋範圍；scanner 未讀壓縮檔或缺分段時，不可宣稱任務不存在。找不到就保留缺口，
不用現行程式倒推需求。原始對話、工具輸出與完整取證留在本機 Codex 資料目錄，Git 僅保存
必要的設計摘要與引用，避免複製私密 runtime、設定及整批 logs。

合併、拆分或重構時維持「Patch ↔ 原始任務 ↔ 契約」多對多關係，保留後續決定，不永久
維持舊 commit 形狀。registry 的單一 origin 只是線索，不能取代這個關係。上游等價審查以
原始目的、可觀察行為與失敗語意為準；可更換 helper、快取表示或測試存取方式，不為了
保持當年的實作而重造一套上游算法。既有授權行為的相容適配沿用正常維護流程，不重設
逐項批准 gate。若需求確實改變，記錄使用者對具體替代方案的決定，再同步意圖、契約與
實作；上游等價退役則保留獨立行為測試及必要外部證據。文件不能單獨宣告退役或驗收。

## 上游候選

```sh
python3 Scripts/maintain.py fetch
# 從 fetch 回傳的 head 取完整 SHA，以下以 <SHA> 表示。
python3 Scripts/maintain.py compare --commit <SHA> --output .runtime/review-001
python3 Scripts/maintain.py replay --commit <SHA> --output .runtime/candidate-001
```

fetch 只從直接上游取得目前 pin 與最新 Alpha 物件；網路失敗就回報失敗，不改用舊結果。
離線匯入必須明確使用 `fetch --source-repo PATH`，不把該匯入聲稱為本輪遠端核對。
裸快取沒有工作分支，replay 不執行 merge、reset、clean、切換既有 checkout 或建立 patched commit。
快取用 `refs/maintenance/*` 保護 pin、觀測提交及重播 tree，支援增量 fetch 與 Git GC；
這些是物件快取索引，不是 `refs/heads` 分支，也不代表已採用候選。

compare 保留完整 diff、提交列表、所有變更路徑及每份 Patch 的共享依賴審查範圍。
路徑不重疊仍不代表安全。replay 從乾淨 pin 依序執行嚴格的 `git apply --index --check`
及 apply，兩個全新快照必須得到同一 tree。鎖定基準另要求與 expected_tree 相同。
輸出目錄已存在就拒絕覆寫；第一個失敗 Patch、原始 Git 錯誤和部分快照保留，後續不執行。
不使用 three-way、fuzz、忽略 whitespace、跳過 Patch 或退回舊 binary 掩蓋失敗。

每個受影響契約都記錄以下一種處置，附實際證據：

| 處置 | 必須證明的事 |
|---|---|
| 保留 | 上游尚未等價提供，既有必要責任仍成立 |
| 上游等價取代 | 同一行為斷言與必要外部驗證在無該 Patch 時仍成立 |
| 適配 | 只調整介面或整合位置，既有行為及失敗語意保留 |
| 明確退役 | 功能需求確實改變，取得具體決定，不以測試刪除代替 |

上游觀測只生成 `needs-review`，不猜測等價性、不更新 pin，也不自動開 PR／推送。
所有 CI 都由手動啟動；`Release pinned Smart` 的 dispatch 明確執行完整建置與發布，入口及產物由
[分發流程](../Distribution/README.md#手動發布) 擁有。

## Patch 失效及退役

保留原失敗 run，在新的輸出目錄調查。先讀 upstream diff 及原契約，分清文字衝突、
介面改動與行為衝突。例：新 winner 關閉舊串流、新 response probe 封鎖 403，都是
行為差異；不能用成功套用或改測試期待值來接受。

從候選乾淨快照重建最小 Patch，正式保存 `.patch` 及 metadata。生成目錄中的手工實驗
只有取證用途，不是交付物。再次從乾淨 pin 重播並測試；不要在 dirty source 上繼續疊改。
現有已授權行為的相容適配不必反覆詢問。若只能透過改變契約才能前進，整理實際替代方案、
成本及驗證缺口，保留上一個 pin，讓使用者對具體結果作決定。

上游已取代時先移除該 Patch 的候選副本，保留 root-owned 契約測試，證明仍通過後才退役。
修改 series、registry、manifest 與相關狀態；歷史由 Git 保存，不建立另一份累積 changelog。

## 驗證與採用

| 層次 | 現有入口 | 能支持的聲明 |
|---|---|---|
| 維護工具 | Python unittest、verify | hash、順序、衝突、不可覆寫及報告流程 |
| 重現 | replay 的兩個 source tree | 同 pin／輸入可重現，初始基準與舊 fork Go tree 相同 |
| 本機回歸 | test --suite focused / race | 明列的選舉、冷卻、快取、模型排程與目的 IP 回歸 |
| 消費介面 | test --suite consumer | 實際 Smart JSON 交給固定 localClash commit 的消費函式 |
| 完整套件 | test --suite full | 一般與 with_gvisor 的 Go 套件結果，保留 skip 與失敗 |
| 建置 | test --suite build、Scripts/distribute.py | 鎖定 SDK、核心、封裝及對應 source／checksums |
| 產品驗收 | localClash／LuCI 的選測流程 | 指定版本、環境與外部 oracle 的實際行為 |

```sh
python3 Scripts/maintain.py test --workspace .runtime/candidate-001 --suite focused
python3 Scripts/maintain.py test --workspace .runtime/candidate-001 --suite race
python3 Scripts/maintain.py test --workspace .runtime/candidate-001 --suite full
python3 Scripts/maintain.py test --workspace .runtime/candidate-001 --suite build
```

命令、環境設定與 suite 名稱由所選 profile 的 `Tests/commands.json` 定義。
分發矩陣原本標記 test 的三個 Linux 目標另由 root recipe 執行兩種完整 build gate；
這是舊分發責任的遷移，失敗不降級成只編譯。另提供 full-native／full-gvisor，
使首個完整 suite 失敗時，仍可用獨立輸出取得第二種 tags 的結果。
每個 suite 使用新的輸出目錄並保存首次失敗，沒有自動重試；重試用新的 replay run。
結果記錄上游 SHA、manifest、tree、runner SHA、Go toolchain、原始命令及日誌。
binary 版本由上游 SHA 與 manifest hash 組成，建置結果另記資產 SHA-256。
Go 命令明確使用 `-buildvcs=false`，避免把外層維護 repo 的 VCS 狀態誤當成生成核心的來源；
實際來源由上述 pin、manifest 及 tree 識別。

來源更新的依賴判斷以 Patch 責任與差分回歸為準：先將直接上游 HEAD 解析為完整 SHA，
完成必要適配／等價審查、嚴格雙重播、受影響契約及共享依賴測試與基本建置，再採用 pin。
責任包含 Patch 與上游的互動，不以「失敗檔案未被 Patch 修改」判定無關；尚未歸因的失敗
也不能直接當作 Patch 外問題。先取得足以判定來源採用的對照證據，保留未解部分及其範圍。
已證明屬上游、環境或其他產品層的問題獨立追蹤，不要求先修好它們才同步來源。
完整分發矩陣、特定平台產品驗收及發布有各自的 gate；其未完成狀態不自動阻擋來源 pin，
來源 pin 更新也不代表這些 gate 通過。

失敗的歸因與 suite 的退出狀態分開記錄。相同 pin、工具鏈與命令下，已在未套 Patch 上游
重現的同類失敗按上游／環境基線追蹤，保留 FAILED，不單憑這項基線要求新增修復 Patch
或阻擋候選採用。這個分類只適用於實際對照的範圍；失敗子案例集合不同時明記差異，
候選新增或可重現惡化的行為另行調查。產品行為及發布平台是否可接受仍由相應驗收判定，
不因「上游也失敗」就將產品驗收改記通過，亦不以 skip 或放寬 assertion 處理基線。

現行來源已加入 SC-06 的 50 候選 loopback 契約，以及 SC-01 的受控 CONNECT／tracker／逐塊串流、
SC-04 的實際 UDP 封包／採樣時鐘及 producer → localClash 消費測試。
正式 router／真實長時間串流、實際 HTTP/3、CI-01 的完整包裝／UPX／rolling 仍需要獨立證據。
consumer suite 使用 Python 3.12+（CI 使用 3.14），以固定 commit 的 archive 驗證，
其 reference SHA 由 `Tests/commands.json` 擁有；不操作既有 localClash checkout。
預設從 GitHub 取得該 commit；可明確設定 `MIHOMO_LOCALCLASH_SOURCE` 匯入本機物件。
網路／匯入失敗會終止 suite，沒有替代來源重試。Go 版本、來源 tree、fixture hash、
實際消費命令與結果保存於 suite 的 `localclash/report.json`；這不是 router 驗收。
涉及 iStoreOS 時，從 localClash 的 `.codex/skills/localclash-istoreos-test/SKILL.md`
選測，使用可拋棄 QEMU、正式入口與獨立外部 oracle；不操作正式 router 補做驗收。

只有候選適配、行為審查及適用驗證完成後，才在同一維護變更更新 upstream commit/tree、
expected_tree、Patch、測試及 evidence。若來源／驗證範圍改變，同時更新 reproduction 的
status／meaning，保留 reference_commit 作為初始遷移的歷史來源。不得把候選 tree 的 hash
抄進 lock 就宣稱驗收完成。尚未通過的項目繼續明示，採用決定與測試結果分開。

發布、推送、安裝及切換 localClash runtime 是另外的操作，不由 pin 更新隱含授權。
目前使用 main checkout，origin 已設定。workflow 由根目錄維護；本輪本機修改及驗證
不等於已推送、執行 hosted CI 或完成公開發布。
