# imgv プロジェクト規約 (AGENTS.md)

このファイルは `d:\imgv` リポジトリで作業する際のプロジェクト固有ルールです。

## 1. バージョニング・ビルド・配布
- リポジトリルートの `VERSION` を単一情報源として扱う（SemVer: `MAJOR.MINOR.PATCH`）。
  - **PATCH**: バグ修正・微調整・アイコン/文言修正など後方互換のある修正
  - **MINOR**: 新機能の追加
  - **MAJOR**: 正式安定版リリース・互換性を壊す大きな変更
- アプリやインストーラーを変更してビルド／配布するたびに `VERSION` を更新し、`installer\build_msi.ps1` で `imgv.exe` / `imgv-edit.exe` / `imgv-<version>-x64.msi` の番号を揃える（WiX `MajorUpgrade` 対策）。
- ビルドを伴わない変更（ドキュメント・テスト・CI のみ）は原則 `VERSION` を据え置く。
- キリの良いリリースでは annotated Git タグ `v<MAJOR>.<MINOR>.<PATCH>` を作成してプッシュする。
- 共有フォルダへの配布先は `\\saturn3.internal\tea\imgv\`（`imgv.exe`, `imgv-edit.exe`, `imgv-<version>-x64.msi`, `.sha256`）。

## 2. コード品質・クレジット記載
- 新規作成するソースファイル（`.go`, `.h`, `.cpp`, `.ps1`, `.wxs`, `.wxl`, `.yml`）の先頭に `Generated with AI assistance (<モデル名>).` のコメントを入れる。
- テスト実行と検証記録（`tests/records/`）の更新は `pwsh -NoProfile -ExecutionPolicy Bypass -File tests\run_tests.ps1` を使用する。

## 3. Git / GitHub Actions 制約
- リポジトリローカルの `user.name` / `user.email` 設定を上書きしない（必要時は初回コミット前に確認する）。
- このリポジトリは **SHA-256** 形式（`object-format=sha256`）のため、CI のチェックアウトは `actions/checkout@v4` に頼らず `git init --object-format=sha256` + `fetch` を維持する。

## 4. Windows ネイティブビルド・再発防止
- **MinGW ランタイム静的リンク**: `#cgo LDFLAGS:` には `-static -static-libstdc++ -static-libgcc` を含め、`libwinpthread-1.dll` 等が動的リンクに残らないようにする。ビルド検証の PowerShell `-match` で `"libstdc++"` を扱う場合は `[regex]::Escape()` を使用する。
- **Direct2D DPI**: `SetProcessDPIAware()` 有効時の座標ズレ防止のため、`CreateHwndRenderTarget` の `D2D1::RenderTargetProperties` には DPI `96.0f, 96.0f` を明示する。
- **WiX Toolset**: v7（OSMF EULA 必須）は使わず、**WiX v5.0.2** と `WixToolset.UI.wixext/5.0.2` を使用する。`Feature` 要素では `Absent="disallow"` を使わず `AllowAbsent="no"` を使用する。
