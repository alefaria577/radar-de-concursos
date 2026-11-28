@echo off
chcp 65001 >nul
rem Compila o RadarConcursos.exe (Windows 64 bits) em codigo-fonte\saida\
cd /d "%~dp0"
where go >nul 2>nul || (echo Instale o Go: https://go.dev/dl/ & pause & exit /b 1)
if not exist saida mkdir saida
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -trimpath -ldflags "-H windowsgui -s -w" -o saida\RadarConcursos.exe .
if errorlevel 1 (echo ERRO ao compilar. & pause & exit /b 1)
echo.
echo Pronto: saida\RadarConcursos.exe
echo Para gerar o pacote de atualizacao (.zip) use gerar-atualizacao.bat
pause
