# 0026 提前一批 Smart 恢復探測

此目錄保存以 0025 維護提交 `4ff529b2317b083dd121af37bc660ad5500b540b` 為基線的實驗候選。外層的 `profile.patch` 記錄候選所需的維護設定，`Patches/Mihomo/` 與 `Tests/Contracts/` 保存實際核心補丁與回歸測試。

iStoreOS VM 的 20 組固定配對均取得完整回應，P95 從 15.150 秒降至 10.160 秒，兩版各用 380 次健康探測。在另外兩組晚恢復案例中，唯一可用出口在首次逾時後約 2.5 秒恢復。0025 在 5.074／5.101 秒送達。0026 提早測到拒絕，30 秒內均未送達。全壞快拒時兩版均在 30 秒內發出 60 個探測，單秒峰值由 10 增至 20。兩個目的交錯撥號的對照中，探測總量由 20 增至 30。完整實驗保存在本機 `.runtime/smart-recovery-cadence-0026-001/report.md`。

## 重現候選

從維護倉庫根目錄執行以下命令，將候選還原至新的暫存目錄。以該目錄作為 `Scripts/maintain.py --root` 的輸入，即可使用既有的重播及測試流程。

```sh
base=4ff529b2317b083dd121af37bc660ad5500b540b
candidate_dir="$PWD/Candidates/0026-recovery-cadence"
snapshot=$(mktemp -d)
git archive "$base" | tar -xf - -C "$snapshot"
(
  cd "$snapshot" || exit 1
  export GIT_CEILING_DIRECTORIES="$(dirname "$snapshot")"
  git apply --check "$candidate_dir/profile.patch" && git apply "$candidate_dir/profile.patch"
) &&
cp -R "$candidate_dir/Patches/." "$snapshot/Patches/" &&
cp -R "$candidate_dir/Tests/." "$snapshot/Tests/" &&
python3 Scripts/maintain.py --root "$snapshot" verify
```

受測候選的 manifest SHA-256 為 `948b275cbcf88528629697778f5101b60540411ce4bc86ca35855d93055a5ae9`，產品來源樹為 `58074f3bac9f9758b8928a08348e2c73c4a9b4a5`。
