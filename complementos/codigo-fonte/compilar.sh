#!/bin/sh
# Compila o RadarConcursos.exe (Windows) e gera o pacote de atualização, a partir de Linux ou macOS.
# Uso: ./compilar.sh   (dentro de complementos/codigo-fonte)
set -e
cd "$(dirname "$0")"
go run ./ferramentas/empacotar
