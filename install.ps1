#Requires -Version 5.1
[CmdletBinding()]
param(
    [string]$Repo = "molong2822/claude-saver",
    [string]$InstallDir = "$env:LOCALAPPDATA\ClaudeSaver",
    [string]$ProxyUrl = "http://127.0.0.1:4949",
    [switch]$NoStartup,
    [switch]$SkipEnv
)

$ErrorActionPreference = "Stop"
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

function Write-Step($msg) {
    Write-Host "[claude-saver] $msg" -ForegroundColor Cyan
}

Write-Step "Fetching latest release info for $Repo..."
$apiUrl = "https://api.github.com/repos/$Repo/releases/latest"
$headers = @{ "User-Agent" = "claude-saver-installer" }
$release = Invoke-RestMethod -Uri $apiUrl -Headers $headers

$exeAsset = $release.assets | Where-Object { $_.name -eq "claude-saver.exe" } | Select-Object -First 1
$extAsset = $release.assets | Where-Object { $_.name -eq "claude-saver-extension.zip" } | Select-Object -First 1
$sumAsset = $release.assets | Where-Object { $_.name -eq "SHA256SUMS.txt" } | Select-Object -First 1

if (-not $exeAsset) {
    throw "Could not find 'claude-saver.exe' in release $($release.tag_name)."
}

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
$tmpDir = Join-Path $env:TEMP ("claude-saver-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Force -Path $tmpDir | Out-Null

try {
    $exeTmp = Join-Path $tmpDir "claude-saver.exe"
    Write-Step "Downloading $($exeAsset.name) ($($release.tag_name)^)..."
    Invoke-WebRequest -Uri $exeAsset.browser_download_url -OutFile $exeTmp -Headers $headers

    $extTmp = $null
    if ($extAsset) {
        $extTmp = Join-Path $tmpDir "claude-saver-extension.zip"
        Write-Step "Downloading $($extAsset.name)..."
        Invoke-WebRequest -Uri $extAsset.browser_download_url -OutFile $extTmp -Headers $headers
    }

    if ($sumAsset) {
        $sumTmp = Join-Path $tmpDir "SHA256SUMS.txt"
        Invoke-WebRequest -Uri $sumAsset.browser_download_url -OutFile $sumTmp -Headers $headers
        $expectedLines = Get-Content $sumTmp

        foreach ($file in @($exeTmp, $extTmp) | Where-Object { $_ -and (Test-Path $_) }) {
            $fileName = Split-Path $file -Leaf
            $match = $expectedLines | Where-Object { $_ -match "\s+$fileName$" }
            if ($match) {
                $expectedHash = ($match -split "\s+")[0].ToLower()
                $actualHash = (Get-FileHash -Path $file -Algorithm SHA256).Hash.ToLower()
                if ($expectedHash -ne $actualHash) {
                    throw "SHA-256 mismatch for $fileName! Expected $expectedHash, got $actualHash."
                }
                Write-Step "Verified SHA-256 for $fileName."
            }
        }
    }

    $exeDest = Join-Path $InstallDir "claude-saver.exe"
    Move-Item -Path $exeTmp -Destination $exeDest -Force

    if ($extTmp -and (Test-Path $extTmp)) {
        $extDestDir = Join-Path $InstallDir "extension"
        if (Test-Path $extDestDir) {
            Remove-Item -Path $extDestDir -Recurse -Force
        }
        Expand-Archive -Path $extTmp -DestinationPath $extDestDir -Force
        Write-Step "Extracted browser extension to $extDestDir."
    }

    if (-not $SkipEnv) {
        [Environment]::SetEnvironmentVariable("ANTHROPIC_BASE_URL", $ProxyUrl, "User")
        $env:ANTHROPIC_BASE_URL = $ProxyUrl
        Write-Step "Set user environment variable ANTHROPIC_BASE_URL=$ProxyUrl."
    }

    $startupDir = [Environment]::GetFolderPath("Startup")
    $shortcutPath = Join-Path $startupDir "ClaudeSaver.lnk"

    if (-not $NoStartup) {
        $wsh = New-Object -ComObject WScript.Shell
        $shortcut = $wsh.CreateShortcut($shortcutPath)
        $shortcut.TargetPath = $exeDest
        $shortcut.WorkingDirectory = $InstallDir
        $shortcut.Description = "Claude Saver local background daemon"
        $shortcut.Save()
        Write-Step "Added Windows Startup shortcut at $shortcutPath."
    } elseif (Test-Path $shortcutPath) {
        Remove-Item -Path $shortcutPath -Force
        Write-Step "Removed existing Startup shortcut (-NoStartup specified)."
    }

    Write-Step "Starting claude-saver.exe..."
    Start-Process -FilePath $exeDest -WorkingDirectory $InstallDir

    Write-Host ""
    Write-Host "Installation complete! Dashboard/proxy: $ProxyUrl" -ForegroundColor Green
    Write-Host "Note: Open a new terminal window for ANTHROPIC_BASE_URL to apply in existing shells." -ForegroundColor Yellow
}
finally {
    if (Test-Path $tmpDir) {
        Remove-Item -Path $tmpDir -Recurse -Force -ErrorAction SilentlyContinue
    }
}
