$ErrorActionPreference = "Stop"
if (-not (Get-Command go -ErrorAction SilentlyContinue)) { throw "Go 1.22+ required. Install Go and reopen PowerShell." }
$dest = Join-Path $HOME ".waddle\bin"
New-Item -ItemType Directory -Force -Path $dest | Out-Null
$exe = Join-Path $dest "waddle.exe"
Push-Location $PSScriptRoot
try {
    go build -o $exe .
    if ($LASTEXITCODE -ne 0) { throw "Build failed. If Waddle is running, finish your tasks and close it before upgrading." }
} finally { Pop-Location }
$env:Path = "$dest;$env:Path"
& $exe init
Write-Host 'Ready in this window. For future windows, add the following directory to your user PATH:'
Write-Host $dest
