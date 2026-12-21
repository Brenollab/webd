# webd installer for Windows.
#   One line, from the internet:  irm https://raw.githubusercontent.com/Brenollab/download-WEB/main/instalar.ps1 | iex
#   From a downloaded copy:       powershell -ExecutionPolicy Bypass -File instalar.ps1
#   Uninstall:                    powershell -ExecutionPolicy Bypass -File "<Downloads>\webd\instalar.ps1" -Remover
# Everything lives in one folder, Downloads\webd (no admin): the app, its tools (yt-dlp, ffmpeg,
# gallery-dl, deno), settings, history, log and caches. Uninstalling deletes that folder and the
# PATH entry; downloaded videos and music stay in Downloads. Nothing runs in the background.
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
$zip = 'https://github.com/Brenollab/download-WEB/archive/refs/heads/main.zip'

function Achar-Python {
    # the Microsoft Store "python" stub exists without Python: ask for a real answer
    foreach ($c in @(@('py', '-3'), @('python'))) {
        try {
            $saida = & $c[0] @($c[1..9] | ? { $_ }) -c 'import sys; print(sys.version_info >= (3, 8))' 2>$null
            if ($saida -eq 'True') { return , $c }
        } catch { }
    }
    return $null
}

function Versao-Atual($pasta) {
    # webd.cmd says which version folder is the current one: set "WEBD=%~dp01.15\webd.py"
    $linha = Select-String -Path (Join-Path $pasta 'webd.cmd') -Pattern 'set "WEBD=%~dp0(.+?)\\webd.py"'
    return $linha.Matches[0].Groups[1].Value
}

$py = Achar-Python

if ($Remover) {
    if (-not (Test-Path $destino)) { Write-Host '  webd nao esta instalado.'; exit 0 }
    $versao = Versao-Atual $destino
    if ($py) { & $py[0] @($py[1..9] | ? { $_ }) (Join-Path $destino "$versao\webd.py") path --tirar }
    Set-Location $env:TEMP
    Remove-Item $destino -Recurse -Force
    Write-Host '  webd removido: pasta, ferramentas, ajustes, historico, caches e PATH.'
    Write-Host '  (o que voce baixou continua em Downloads)'
    exit 0
}

Write-Host ''
Write-Host '  instalando webd em' $destino

if (-not $py) {
    Write-Host '  falta o Python 3.8 ou mais novo.'
    if (Get-Command winget -ErrorAction SilentlyContinue) {
        $r = Read-Host '  instalar o Python 3.12 agora pelo winget? [S/n]'
        if ($r -in @('', 's', 'S', 'sim', 'y')) {
            winget install -e --id Python.Python.3.12 --scope user
            $env:Path = [Environment]::GetEnvironmentVariable('Path', 'User') + ';' +
                        [Environment]::GetEnvironmentVariable('Path', 'Machine')
            $py = Achar-Python
        }
    }
    if (-not $py) {
        Write-Host '  instale pelo https://www.python.org/downloads/ e rode este instalador de novo.'
        exit 1
    }
}

# files: this folder when run from a copy, otherwise the zip from GitHub
$origem = $PSScriptRoot
$temp = $null
# run from the installed copy itself (to update): take the new one from GitHub, never copy onto itself
$mesma = $origem -and (Test-Path $destino) -and
         ((Get-Item $origem).FullName.TrimEnd('\') -eq (Get-Item $destino).FullName.TrimEnd('\'))
if (-not $origem -or $mesma -or -not (Test-Path (Join-Path $origem 'webd.cmd'))) {
    $temp = Join-Path $env:TEMP ("webd-" + [guid]::NewGuid())
    New-Item -ItemType Directory $temp | Out-Null
    Write-Host '  baixando do GitHub...'
    Invoke-WebRequest $zip -OutFile "$temp\webd.zip" -UseBasicParsing
    Expand-Archive "$temp\webd.zip" $temp
    $origem = (Get-ChildItem $temp -Directory | Select-Object -First 1).FullName
}

$versao = Versao-Atual $origem
New-Item -ItemType Directory $destino -Force | Out-Null
# an update keeps bin\, config.json and webd.log; old version folders go away
Get-ChildItem $destino -Directory | ? { $_.Name -match '^\d+\.\d+$' } | Remove-Item -Recurse -Force
Copy-Item (Join-Path $origem $versao) (Join-Path $destino $versao) -Recurse -Force
foreach ($f in 'webd.cmd', 'instalar.ps1', 'README.md') {
    Copy-Item (Join-Path $origem $f) $destino -Force
}
Get-ChildItem $destino -Recurse -Directory -Filter '__pycache__' | Remove-Item -Recurse -Force
if ($temp) { Remove-Item $temp -Recurse -Force }

$webd = Join-Path $destino "$versao\webd.py"
$args_py = @($py[1..9] | ? { $_ })
& $py[0] @args_py $webd instalar
& $py[0] @args_py $webd path
Write-Host ''
Write-Host '  pronto: abra um terminal novo e digite  webd'
