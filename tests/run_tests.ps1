# Generated with AI assistance (Gemini Helium (Medium)).
$ErrorActionPreference = "Stop"

$repoRoot = Split-Path -Parent $PSScriptRoot
$recordsDir = Join-Path $PSScriptRoot "records"
New-Item -ItemType Directory -Force -Path $recordsDir | Out-Null

$rawLogPath = Join-Path $recordsDir "go_test_output.txt"
$reportPath = Join-Path $recordsDir "test_report.md"

Push-Location $repoRoot
try {
    $goVer = (go version)
    $now = Get-Date -Format "yyyy-MM-dd HH:mm:ss zzz"

    Write-Host "Running unit tests..."
    $output = go test -v -count=1 ./internal/... ./tests/... 2>&1
    $exitCode = $LASTEXITCODE
    $outputText = ($output | Out-String)
    [System.IO.File]::WriteAllText($rawLogPath, $outputText, (New-Object System.Text.UTF8Encoding($false)))

    # Parse individual test results
    $rows = @()
    $passCount = 0
    $failCount = 0
    foreach ($line in $output) {
        if ($line -match '^---\s+(PASS|FAIL|SKIP):\s+(\S+)\s+\(([^)]+)\)') {
            $status = $matches[1]
            $name = $matches[2]
            $dur = $matches[3]
            if ($status -eq "PASS") { $passCount++ }
            if ($status -eq "FAIL") { $failCount++ }
            $rows += "| ``$name`` | **$status** | $dur |"
        }
    }

    $overall = if ($exitCode -eq 0 -and $failCount -eq 0) { "PASS" } else { "FAIL" }

    $imgvInfo = if (Test-Path "imgv.exe") {
        $f = Get-Item "imgv.exe"
        "``imgv.exe`` ($([math]::Round($f.Length / 1MB, 2)) MB / $($f.Length) bytes)"
    } else { "未ビルド" }

    $editInfo = if (Test-Path "imgv-edit.exe") {
        $f = Get-Item "imgv-edit.exe"
        "``imgv-edit.exe`` ($([math]::Round($f.Length / 1MB, 2)) MB / $($f.Length) bytes)"
    } else { "未ビルド" }

    $tableRows = ($rows -join "`n")
    $report = @"
# 検証記録レポート (`imgv` / `imgv-edit`)

> **Note:** このレポートは ``tests/run_tests.ps1`` により自動生成されました（Generated with AI assistance (Gemini Helium (Medium))）。

## 実行環境・サマリー

| 項目 | 値 |
|---|---|
| 実行日時 | $now |
| Go バージョン | ``$goVer`` |
| OS | $([System.Environment]::OSVersion.VersionString) |
| 総合結果 | **$overall** |
| テスト件数 | PASS: **$passCount** / FAIL: **$failCount** |
| バイナリ (ビューア) | $imgvInfo |
| バイナリ (編集ツール) | $editInfo |
| 生ログ | [go_test_output.txt](./go_test_output.txt) |

## テストケース結果一覧

| テストケース | 結果 | 所要時間 |
|---|---|---:|
$tableRows
"@

    [System.IO.File]::WriteAllText($reportPath, $report, (New-Object System.Text.UTF8Encoding($false)))
    Write-Host $outputText
    Write-Host "Report saved to: $reportPath"
    exit $exitCode
}
finally {
    Pop-Location
}
