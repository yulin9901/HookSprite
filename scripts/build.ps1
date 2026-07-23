$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $Root
$Version = "1.0.0"

New-Item -ItemType Directory -Force -Path build, cmd/installer/payload | Out-Null

$helperPath = Join-Path $Root "internal/bundle/files/desktop-helper.ps1"
$helperText = [Text.Encoding]::UTF8.GetString([IO.File]::ReadAllBytes($helperPath))
$helperTokens = $null
$helperErrors = $null
[System.Management.Automation.Language.Parser]::ParseInput($helperText, [ref]$helperTokens, [ref]$helperErrors) | Out-Null
if ($helperErrors.Count -gt 0) {
  throw "desktop-helper.ps1 has PowerShell syntax errors: $($helperErrors[0].Message)"
}

go test ./internal/core ./internal/webui

go build -buildvcs=false -trimpath -ldflags='-s -w -H windowsgui' -o build/HookReminder.exe ./cmd/hookreminder
go build -buildvcs=false -trimpath -ldflags='-s -w -H windowsgui' -o build/Uninstall.exe ./cmd/uninstaller

Copy-Item build/HookReminder.exe cmd/installer/payload/HookReminder.exe -Force
Copy-Item build/Uninstall.exe cmd/installer/payload/Uninstall.exe -Force

go build -buildvcs=false -trimpath -ldflags='-s -w -H windowsgui' -o "build/Hook-Reminder-Setup-$Version.exe" ./cmd/installer
Copy-Item build/HookReminder.exe "build/Hook-Reminder-Portable-$Version.exe" -Force

Get-ChildItem build/*.exe | Get-FileHash -Algorithm SHA256 | ForEach-Object {
  "$($_.Hash.ToLower())  $($_.Path | Split-Path -Leaf)"
} | Set-Content build/SHA256SUMS.txt -Encoding ascii

Write-Host "Build complete: $Root\build"
