@echo off
rem Launcher: runs the current version. Double-click opens interactive mode.
set "WEBD=%~dp01.15\webd.py"
where py >nul 2>nul || goto python
py -3 "%WEBD%" %*
exit /b %errorlevel%
:python
python "%WEBD%" %*
