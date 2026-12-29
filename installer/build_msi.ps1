# Generated with AI assistance (Gemini Helium (Medium)).
param(
    [string]$Version = "",
    [switch]$SkipTests,
    [switch]$SkipGoBuild
)

$ErrorActionPreference = "Stop"

$repoRoot = Split-Path -Parent $PSScriptRoot
if ([string]::IsNullOrWhiteSpace($Version)) {
    $verFile = Join-Path $repoRoot "VERSION"
    if (-not (Test-Path $verFile)) { throw "VERSION file not found: $verFile" }
    $Version = (Get-Content -Path $verFile -Raw).Trim()
}
if ([string]::IsNullOrWhiteSpace($Version)) { throw "Version is empty." }

$distDir = Join-Path $repoRoot "dist"
New-Item -ItemType Directory -Force -Path $distDir | Out-Null

$msiName = "imgv-$Version-x64.msi"
$msiPath = Join-Path $distDir $msiName
$shaPath = "$msiPath.sha256"

Push-Location $repoRoot
try {
    if (-not $SkipTests) {
        Write-Host "[1/4] Running unit tests..."
        go test -count=1 ./internal/... ./tests/...
        if ($LASTEXITCODE -ne 0) { throw "Tests failed." }
    }

    if (-not $SkipGoBuild) {
        Write-Host "[2/4] Building imgv.exe and imgv-edit.exe (v$Version)..."
        $ldflags = "-H=windowsgui -s -w -X imgv/internal/version.Version=$Version"
        & go build "-ldflags=$ldflags" -o (Join-Path $repoRoot "imgv.exe") .
        if ($LASTEXITCODE -ne 0) { throw "Failed to build imgv.exe" }
        & go build "-ldflags=$ldflags" -o (Join-Path $repoRoot "imgv-edit.exe") ./cmd/imgv-edit
        if ($LASTEXITCODE -ne 0) { throw "Failed to build imgv-edit.exe" }
    }

    Write-Host "[3/4] Checking WiX CLI..."
    $wixCmd = Get-Command wix -ErrorAction SilentlyContinue
    $wixExe = if ($wixCmd) { $wixCmd.Source } elseif (Test-Path (Join-Path $env:USERPROFILE ".dotnet\tools\wix.exe")) { Join-Path $env:USERPROFILE ".dotnet\tools\wix.exe" } else { $null }
    if (-not $wixExe) {
        Write-Error "WiX Toolset CLI ('wix') not found. Install with:`n  dotnet tool install --global wix --version 5.0.2`n  wix extension add -g WixToolset.UI.wixext/5.0.2"
        exit 1
    }

    Write-Host "[4/4] Building MSI: $msiPath"
    & $wixExe build `
        -arch x64 `
        -ext WixToolset.UI.wixext `
        -culture ja-JP `
        -loc (Join-Path $PSScriptRoot "ja-JP.wxl") `
        -d "ProductVersion=$Version" `
        -d "RepoRoot=$repoRoot" `
        -o $msiPath `
        (Join-Path $PSScriptRoot "imgv.wxs")

    if ($LASTEXITCODE -ne 0) { throw "wix build failed." }

    $hash = (Get-FileHash -Path $msiPath -Algorithm SHA256).Hash.ToLower()
    [System.IO.File]::WriteAllText($shaPath, "$hash  $msiName`n", (New-Object System.Text.UTF8Encoding($false)))

    $item = Get-Item $msiPath
    Write-Host ""
    Write-Host "MSI created successfully!"
    Write-Host "  File   : $($item.FullName) ($([math]::Round($item.Length / 1MB, 2)) MB)"
    Write-Host "  SHA256 : $hash"
}
finally {
    Pop-Location
}
