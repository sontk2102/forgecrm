@echo off
chcp 65001 >nul
setlocal
cd /d "%~dp0"
echo ============================================
echo   ForgeCRM - chay local bang Docker
echo ============================================
echo.
where docker >nul 2>nul
if errorlevel 1 (
  echo [LOI] Chua cai Docker Desktop. Cai tai https://www.docker.com/products/docker-desktop/
  echo       Cai xong mo Docker Desktop, doi icon ca voi dung yen roi chay lai file nay.
  pause
  exit /b 1
)
docker info >nul 2>nul
if errorlevel 1 (
  echo [LOI] Docker Desktop chua chay. Mo Docker Desktop truoc roi chay lai file nay.
  pause
  exit /b 1
)
echo Dang build va khoi dong ForgeCRM (lan dau co the mat vai phut)...
docker compose up --build -d
if errorlevel 1 (
  echo [LOI] docker compose that bai. Xem log bang lenh: docker compose logs
  pause
  exit /b 1
)
echo Dang cho API san sang...
set /a tries=0
:waitloop
set /a tries+=1
curl -s http://localhost:8080/healthz >nul 2>nul
if not errorlevel 1 goto ready
if %tries% GEQ 60 (
  echo [CANH BAO] API chua san sang sau 60 lan thu. Kiem tra: docker compose logs api
  goto open
)
timeout /t 2 /nobreak >nul
goto waitloop
:ready
echo API da san sang.
:open
echo.
echo ForgeCRM dang chay tai http://localhost:5173
echo Tai khoan demo: admin@forgecrm.vn / Forge@123
echo De dung: chay DUNG-FORGECRM.bat hoac lenh docker compose down
start http://localhost:5173
pause
