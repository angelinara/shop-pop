#!/bin/sh
# SessionStart hook: show `openspec list` as a systemMessage, with task
# counts coloured by progress.

esc=$(printf '\033')
grey="${esc}[90m"
yellow="${esc}[33m"
green="${esc}[32m"
reset="${esc}[0m"

not_started=' (0/[0-9]+ tasks)'          # e.g. "0/20 tasks"
in_progress=' ([1-9][0-9]*/[0-9]+ tasks)' # e.g. "4/20 tasks"
complete='(✓ Complete)'

openspec list |
  sed -E \
    -e "s|$not_started| ${grey}\1${reset}|" \
    -e "s|$in_progress| ${yellow}\1${reset}|" \
    -e "s|$complete|${green}\1${reset}|" |
  jq -Rs '{systemMessage: .}'
