#!/usr/bin/env bash
# Uso: ~/medir.sh <nombre> "<orden de instalación>" "<orden de check>"
set -u
nombre=$1
instalar=$2
check=$3
ahora() { date +%s.%N; }

echo "== $nombre"
go clean -cache -modcache
inicio=$(ahora)
if ! bash -c "$instalar" > /dev/null 2>&1; then echo "Falló la instalación"; exit 1; fi
fin=$(ahora)
awk -v a="$inicio" -v b="$fin" 'BEGIN { printf "Instalación: %.2f s\n", b - a }'

if ! bash -c "$check" > /dev/null 2>&1; then echo "Falló check"; exit 1; fi
total=0
for i in $(seq 1 10); do
  ini=$(ahora); bash -c "$check" > /dev/null 2>&1; f=$(ahora)
  total=$(awk -v t="$total" -v a="$ini" -v b="$f" 'BEGIN { print t + b - a }')
done
awk -v t="$total" 'BEGIN { printf "check (media de 10): %.4f s\n", t / 10 }'
