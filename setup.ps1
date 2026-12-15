$ErrorActionPreference = "Stop"
if (-not (Get-Command go -ErrorAction SilentlyContinue)) { throw "Go 1.25+ required. Install Go and reopen PowerShell." }
$dest = Join-Path $HOME ".waddle\bin"
New-Item -ItemType Directory -Force -Path $dest | Out-Null
$exe = Join-Path $dest "waddle.exe"
Push-Location $PSScriptRoot
try {
    go build -o $exe .
    if ($LASTEXITCODE -ne 0) { throw "Build failed. If Waddle is running, finish your tasks and close it before upgrading." }
    $chat = Join-Path $dest "WaddleChat.exe"
    go build -ldflags "-H=windowsgui -X main.entry=web" -o $chat .
    if ($LASTEXITCODE -ne 0) { throw "Could not build WaddleChat." }
    $desktop = [Environment]::GetFolderPath('DesktopDirectory')
    $link = (New-Object -ComObject WScript.Shell).CreateShortcut((Join-Path $desktop "Waddle.lnk"))
    $link.TargetPath = $chat
    $link.WorkingDirectory = $dest
    $link.Save()
    Write-Host "Double-click Waddle on the desktop to chat."
} finally { Pop-Location }
$env:Path = "$dest;$env:Path"
& $exe init
Write-Host 'Ready in this window. For future windows, add the following directory to your user PATH:'
Write-Host $dest
