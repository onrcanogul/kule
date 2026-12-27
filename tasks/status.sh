#!/bin/sh
# Prints the status of every task found in tasks/phase-*.md.
# Usage: sh tasks/status.sh
cd "$(dirname "$0")" || exit 1
awk '
  /^### /                 { title = substr($0, 5) }
  /^- \*\*Status:\*\*/    {
    status = $0
    sub(/^- \*\*Status:\*\* */, "", status)
    key = status
    sub(/ .*/, "", key)
    count[key]++
    total++
    printf "%-12s %s\n", key, title
  }
  END {
    printf "\n%d tasks: %d done, %d in progress, %d pending\n",
      total, count["done"], count["in-progress"], count["pending"]
  }
' phase-*.md
