# imgv

> **Note:** このリポジトリのソースコードおよびドキュメントは AI（Gemini Helium (Medium)）の支援により生成されています（Generated with AI assistance）。

Windows 向けの軽量・省メモリなネイティブイメージビューア（Go + Win32 / WIC / Direct2D / DirectWrite）。

## 特徴

- **単一バイナリ（`.exe`）・WebView2 不要・外部 DLL 不要**
- **対応フォーマット**: JPEG / PNG / BMP / GIF / TIFF / ICO / WebP（アニメーション GIF / WebP 対応）、AVIF（AV1 Video Extension 導入済み環境）、ZIP / CBZ のオンデマンド直接閲覧
- **表示機能**: フィット / 実寸 / カーソル中心ズーム / パン / 90°回転 / 反転 / 透過チェッカー背景 / 補間方式切替 / 全画面 / フィルムストリップ (`T`) / サムネイルグリッド (`G`) / EXIF・メタデータパネル (`I`)
- **ファイル操作**: ゴミ箱へ移動 (`Delete`)、リネーム (`F2`)、別フォルダへコピー/移動 (`C`/`M`)、画像/パスをクリップボードへコピー (`Ctrl+C`/`Ctrl+Shift+C`)、エクスプローラーで表示 (`Ctrl+E`)
- **キーマップ・マウス割り当て変更**: `Ctrl+,` からキーボード・マウスホイール（単体・修飾キー併用）・マウス4/5ボタン・中ボタンを実入力キャプチャで変更可能（`config.json` に保存）

## ビルド

必要なツール:
- Go 1.24+
- MinGW-w64 (`g++`, e.g. `w64devkit`)

```powershell
go test ./internal/...
go build -ldflags="-H=windowsgui -s -w" -o imgv.exe .
go build -ldflags="-H=windowsgui -s -w" -o imgv-edit.exe ./cmd/imgv-edit
```

## 連携編集ツール (`imgv-edit.exe`)

`imgv.exe` で画像を表示中に **`E`** キー（キーマップ設定で変更可能）または右クリックメニュー「トリミング・リサイズ・変換...」を選ぶと、現在の画像・回転・反転状態を引き継いで `imgv-edit.exe` が起動します（保存・終了後は `imgv.exe` が自動でフォルダを再読み込みします）。

- **トリミング**: ドラッグ選択・8点ハンドル・三分割ガイド線・アスペクト比プリセット（フリー / 1:1 / 4:3 / 3:2 / 16:9 / 9:16）
- **リサイズ**: px 指定 / パーセント指定 / 長辺フィット、縦横比維持、補間方式切替
- **回転・反転**: 左90° / 右90° / 水平・垂直反転
- **形式変換**: JPEG / PNG / BMP / TIFF / WebP（品質 1〜100、EXIF 保持 / 削除、Orientation 正規化）
  - ※WIC に WebP エンコーダがない環境では、同じフォルダまたは `PATH` 上の `cwebp.exe` を自動検出して変換します
- **一括バッチ変換**: 複数ファイル・フォルダを追加して一括リサイズ・変換

## MSI インストーラーのビルド (WiX v4/v5)

管理者権限不要（`perUser`: `%LOCALAPPDATA%\Programs\imgv`）の MSI インストーラーを生成できます。

```powershell
# 初回のみ WiX Toolset CLI (v5) と UI 拡張を導入
dotnet tool install --global wix --version 5.0.2
wix extension add -g WixToolset.UI.wixext/5.0.2

# ビルド（VERSION ファイルの番号を自動適用して dist/imgv-<version>-x64.msi と .sha256 を出力）
pwsh -NoProfile -ExecutionPolicy Bypass -File installer\build_msi.ps1
```

バージョンを更新するときはリポジトリルートの [VERSION](VERSION) ファイルを書き換えてからビルドすると、アプリタイトル（`imgv` / `imgv-edit`）・MSI パッケージ・GitHub Actions CI のすべてに一括反映されます。

## バージョニング方針

セマンティックバージョニング（`MAJOR.MINOR.PATCH`）を採用します。

| 桁 | 例 | 対象となる変更 |
|---|---|---|
| **PATCH** | `0.2.0` → `0.2.1` | バグ修正、表示・操作の微調整、文言やアイコン調整など後方互換のある修正 |
| **MINOR** | `0.2.0` → `0.3.0` | 新機能の追加（ズーム機能、対応形式、編集機能の拡張など） |
| **MAJOR** | `0.x.y` → `1.0.0` | 正式安定版リリース、設定ファイル形式や操作体系など互換性を壊す大きな変更 |

- アプリやインストーラーを変更してビルド／配布するたびに `VERSION` を更新し、`imgv.exe` / `imgv-edit.exe` / `imgv-<version>-x64.msi` の番号を揃えます（MSI の `MajorUpgrade` で確実にアップグレード認識させるため）。
- ビルドを伴わない変更（ドキュメント・テスト・CI 設定のみ）は原則据え置きとします。
- キリの良いバージョンでは `v<MAJOR>.<MINOR>.<PATCH>` の Git タグを付与します。

