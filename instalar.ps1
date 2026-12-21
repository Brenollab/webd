# webd installer for Windows. No Python, no admin: webd is one exe.
#   One line, from the internet:  irm https://raw.githubusercontent.com/Brenollab/download-WEB/main/instalar.ps1 | iex
#   From a downloaded copy:       powershell -ExecutionPolicy Bypass -File instalar.ps1
#   Uninstall:                    powershell -ExecutionPolicy Bypass -File "<Downloads>\webd\instalar.ps1" -Remover
# Everything lives in one folder, Downloads\webd: webd.exe, its tools (yt-dlp, ffmpeg, gallery-dl,
# deno), settings, history, log and caches. Uninstalling deletes that folder and the PATH entry;
# downloaded videos and music stay in Downloads. Nothing runs in the background.
param([switch]$Remover)
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'  # Invoke-WebRequest is very slow with the progress bar
function Pasta-Downloads {
    # the real Downloads folder, even when it was moved (another drive, OneDrive)
    try { $p = (New-Object -ComObject Shell.Application).NameSpace('shell:Downloads').Self.Path } catch { }
    if ($p -and (Test-Path $p)) { return $p }
    return Join-Path $env:USERPROFILE 'Downloads'
}
$destino = Join-Path (Pasta-Downloads) 'webd'
$exe = Join-Path $destino 'webd.exe'
$zip = 'https://github.com/Brenollab/download-WEB/archive/refs/heads/main.zip'

if ($Remover) {
    if (-not (Test-Path $destino)) { Write-Host '  webd nao esta instalado.'; exit 0 }
    # never delete a folder that only happens to be called webd
    if (-not ((Test-Path $exe) -or (Test-Path (Join-Path $destino 'webd.cmd')))) {
        Write-Host '  a pasta' $destino 'nao parece ser do webd: nada foi apagado.'
        exit 1
    }
    if (Test-Path $exe) { & $exe path --tirar }
    Set-Location $env:TEMP
    Remove-Item $destino -Recurse -Force
    Write-Host '  webd removido: pasta, ferramentas, ajustes, historico, caches e PATH.'
    Write-Host '  (o que voce baixou continua em Downloads)'
    exit 0
}

Write-Host ''
Write-Host '  instalando webd em' $destino

# files: this folder when run from a copy, otherwise the zip from GitHub
$origem = $PSScriptRoot
$temp = $null
# run from the installed copy itself (to update): take the new one from GitHub, never copy onto itself
$mesma = $origem -and (Test-Path $destino) -and
         ((Get-Item $origem).FullName.TrimEnd('\') -eq (Get-Item $destino).FullName.TrimEnd('\'))
if (-not $origem -or $mesma -or -not (Test-Path (Join-Path $origem 'go\webd.exe'))) {
    $temp = Join-Path $env:TEMP ("webd-" + [guid]::NewGuid())
    New-Item -ItemType Directory $temp | Out-Null
    Write-Host '  baixando do GitHub...'
    Invoke-WebRequest $zip -OutFile "$temp\webd.zip" -UseBasicParsing
    Expand-Archive "$temp\webd.zip" $temp
    $origem = (Get-ChildItem $temp -Directory | Select-Object -First 1).FullName
}

New-Item -ItemType Directory $destino -Force | Out-Null
# an update keeps bin\, config.json, historico.json and webd.log; the old Python version goes away
if (Test-Path (Join-Path $destino 'webd.cmd')) {
    Get-ChildItem $destino -Directory | ? { $_.Name -match '^\d+\.\d+$' } | Remove-Item -Recurse -Force
    Remove-Item (Join-Path $destino 'webd.cmd') -Force
}
try {
    Copy-Item (Join-Path $origem 'go\webd.exe') $exe -Force
} catch {
    Write-Host '  feche o webd que esta aberto e rode o instalador de novo.'
    exit 1
}
foreach ($f in 'instalar.ps1', 'README.md') {
    Copy-Item (Join-Path $origem $f) $destino -Force
}
if ($temp) { Remove-Item $temp -Recurse -Force }

& $exe instalar
& $exe path  # prints: open a new terminal and type webd
