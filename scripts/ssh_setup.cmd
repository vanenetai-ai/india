@echo off
setlocal
set DST=%TEMP%\india_ssh
if not exist "%DST%" mkdir "%DST%"
set KEY=%DST%\id_india
copy /Y "e:\code\india\private" "%KEY%" >nul
icacls "%KEY%" /inheritance:r >nul
icacls "%KEY%" /grant:r "%USERNAME%":F >nul
ssh-keygen -p -P "Fw874653357." -N "" -f "%KEY%"
echo OK key=%KEY%
endlocal
