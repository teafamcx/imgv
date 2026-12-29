# 検証記録レポート (imgv / imgv-edit)

> **Note:** このレポートは `tests/run_tests.ps1` により自動生成されました（Generated with AI assistance (Gemini Helium (Medium))）。

## 実行環境・サマリー

| 項目 | 値 |
|---|---|
| 実行日時 | 2026-12-29 21:56:23 +09:00 |
| Go バージョン | `go version go1.27.5 windows/amd64` |
| OS | Microsoft Windows NT 10.0.26300.0 |
| 総合結果 | **PASS** |
| テスト件数 | PASS: **31** / FAIL: **0** |
| バイナリ (ビューア) | `imgv.exe` (3.59 MB / 3760640 bytes) |
| バイナリ (編集ツール) | `imgv-edit.exe` (2.7 MB / 2833920 bytes) |
| 生ログ | [go_test_output.txt](./go_test_output.txt) |

## テストケース結果一覧

| テストケース | 結果 | 所要時間 |
|---|---|---:|
| `TestCanvasRect` | **PASS** | 0.00s |
| `TestEffectiveZoomAndRotation` | **PASS** | 0.00s |
| `TestEffectiveZoomFitModes` | **PASS** | 0.00s |
| `TestZoomAtAndClamping` | **PASS** | 0.00s |
| `TestFilmstripScrollAndHitTest` | **PASS** | 0.00s |
| `TestGridLayoutAndHitTest` | **PASS** | 0.00s |
| `TestFormatBytesAndResetTransform` | **PASS** | 0.00s |
| `TestWrapToFirstConfirmation` | **PASS** | 0.00s |
| `TestNormalizeTrigger` | **PASS** | 0.00s |
| `TestResolveAndConflicts` | **PASS** | 0.00s |
| `TestSaveAndLoad` | **PASS** | 0.00s |
| `TestComputeResizeDimensions` | **PASS** | 0.00s |
| `TestComputeOutputPath` | **PASS** | 0.00s |
| `TestJPEGExifStripAndInject` | **PASS** | 0.00s |
| `TestNaturalLess` | **PASS** | 0.00s |
| `TestOpenArchiveOnDemand` | **PASS** | 0.00s |
| `TestLRUCacheEviction` | **PASS** | 0.00s |
| `TestConfigNormalizeAndAliases` | **PASS** | 0.00s |
| `TestConfigFormatVKTrigger` | **PASS** | 0.00s |
| `TestConfigDisplayAndDefaultEditorBinding` | **PASS** | 0.00s |
| `TestConfigReplaceAndCorruptFallback` | **PASS** | 0.01s |
| `TestEditorResizeAndAspectRatio` | **PASS** | 0.00s |
| `TestEditorOutputPathRules` | **PASS** | 0.00s |
| `TestEditorExifPreserveStripAndBigEndianReset` | **PASS** | 0.00s |
| `TestMediaFormatsAndNaturalSort` | **PASS** | 0.00s |
| `TestMediaSourceFolderResortAndRefresh` | **PASS** | 0.01s |
| `TestMediaSourceArchiveAndErrors` | **PASS** | 0.01s |
| `TestMediaLRUCacheOperations` | **PASS** | 0.00s |
| `TestMediaParseExifEndiannessAndInvalid` | **PASS** | 0.00s |
| `TestPipelineTransformAndFormatConversion` | **PASS** | 0.17s |
| `TestPipelineRunBatchAndCancel` | **PASS** | 0.04s |