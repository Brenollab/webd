# webd installer for Windows, in one line:
#   irm https://raw.githubusercontent.com/Brenollab/webd/main/install.ps1 | iex
# It downloads webd-setup.exe from the latest release and runs it: the same as opening it by hand.
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'  # Invoke-WebRequest is very slow with the progress bar
$setup = Join-Path $env:TEMP 'webd-setup.exe'
Invoke-WebRequest 'https://github.com/Brenollab/webd/releases/latest/download/webd-setup.exe' -OutFile $setup -UseBasicParsing
& $setup setup
Remove-Item $setup
