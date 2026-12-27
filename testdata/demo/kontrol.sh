#!/bin/sh
# kullanım: sh kontrol.sh <dosya> <satır>  (satır dosyada aynen varsa başarılı)
grep -qxF "$2" "$1" && echo "tamam: $1" || { echo "eksik: $1 içinde \"$2\" satırı yok" >&2; exit 1; }
