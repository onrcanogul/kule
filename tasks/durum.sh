#!/bin/sh
# Prints the status of every task found in tasks/faz-*.md.
# Usage: sh tasks/durum.sh
cd "$(dirname "$0")" || exit 1
awk '
  /^### /                 { title = substr($0, 5) }
  /^- \*\*Durum:\*\*/     {
    status = $0
    sub(/^- \*\*Durum:\*\* */, "", status)
    key = status
    sub(/ .*/, "", key)
    count[key]++
    total++
    printf "%-10s %s\n", key, title
  }
  END {
    printf "\n%d görev: %d bitti, %d sürüyor, %d bekliyor\n",
      total, count["bitti"], count["sürüyor"], count["bekliyor"]
  }
' faz-*.md
