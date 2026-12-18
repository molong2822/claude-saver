param(
  [string]$DaemonSource = "",
  [string]$ExtSource = "",
  [switch]$NoStartup
)

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
$InstallDir = Join-Path $env:LOCALAPPDATA "ClaudeSaver"
$ExtDir = Join-Path $InstallDir "extension"
$StartupDir = [Environment]::GetFolderPath("Startup")

if (-not $DaemonSource) { $DaemonSource = Join-Path $Root "dist\claude-saver.exe" }
if (-not $ExtSource)    { $ExtSource = Join-Path $Root "extension" }

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
New-Item -ItemType Directory -Force -Path $ExtDir | Out-Null

Get-Process -Name "claude-saver" -ErrorAction SilentlyContinue | Stop-Process -Force

if (Test-Path $DaemonSource) {
  Copy-Item -Force $DaemonSource (Join-Path $InstallDir "claude-saver.exe")
} else {
  throw "Missing claude-saver.exe at $DaemonSource"
}

if (Test-Path $ExtSource) {
  Copy-Item -Recurse -Force "$ExtSource\*" $ExtDir
} else {
  throw "Missing extension folder at $ExtSource"
}

$ShortcutPath = Join-Path $StartupDir "ClaudeSaver.lnk"
if (-not $NoStartup) {
  $WshShell = New-Object -ComObject WScript.Shell
  $Shortcut = $WshShell.CreateShortcut($ShortcutPath)
  $Shortcut.TargetPath = Join-Path $InstallDir "claude-saver.exe"
  $Shortcut.WorkingDirectory = $InstallDir
  $Shortcut.Save()
}

Start-Process -FilePath (Join-Path $InstallDir "claude-saver.exe") -WorkingDirectory $InstallDir
Start-Process explorer.exe $ExtDir
Write-Host "Installed to $InstallDir. Load unpacked from: $ExtDir"
