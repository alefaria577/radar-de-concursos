@echo off
chcp 65001 >nul
rem Roda os leitores de paginas sobre as amostras salvas em .\amostras (nao precisa de internet)
cd /d "%~dp0"
where go >nul 2>nul || (echo Instale o Go: https://go.dev/dl/ & pause & exit /b 1)
go vet ./... && go run . --teste
pause
