@echo off
chcp 65001 >nul
rem Compila o .exe e gera saida\RadarConcursos-X.Y.Z.zip (com o codigo-fonte dentro de complementos)
rem A versao vem de ..\versao.txt  (aumente antes de gerar uma versao nova)
cd /d "%~dp0"
where go >nul 2>nul || (echo Instale o Go: https://go.dev/dl/ & pause & exit /b 1)
go run ./ferramentas/empacotar
if errorlevel 1 (echo ERRO ao gerar o pacote. & pause & exit /b 1)
set /p VERSAO=<..\versao.txt
copy /y "saida\RadarConcursos-%VERSAO%.zip" "%USERPROFILE%\Downloads\" >nul && echo Copiado para a pasta Downloads: RadarConcursos-%VERSAO%.zip
echo Abra o Radar de Concursos: vai aparecer o botao "Update para a versao %VERSAO%".
pause
