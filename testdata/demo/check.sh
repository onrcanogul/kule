#!/bin/sh
# usage: sh check.sh <file> <line>  (succeeds if the file has exactly that line)
grep -qxF "$2" "$1" && echo "ok: $1" || { echo "missing: no line \"$2\" in $1" >&2; exit 1; }
