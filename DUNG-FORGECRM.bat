@echo off
chcp 65001 >nul
cd /d "%~dp0"
echo Dang dung ForgeCRM (du lieu van duoc giu trong Docker volume)...
docker compose down
echo Da dung. Chay lai bang CHAY-FORGECRM.bat
pause
