#!/bin/bash
# uses.sh <Go's fzf> <the converted fzf> <file with lines> <empty work folder>: fzf's uses without a screen, compared
GO=$1; CS=$2; LIST=$3; W=$4; bad=0
u() {
  local l=$1; shift
  "$GO" "$@" < "$LIST" > "$W/$l.go.txt" 2>&1; local a=$?
  "$CS" "$@" < "$LIST" > "$W/$l.cs.txt" 2>&1; local b=$?
  if [ $a = $b ] && cmp -s <(tr -d '\r' < "$W/$l.go.txt") <(tr -d '\r' < "$W/$l.cs.txt"); then
    echo "equal   $l"
  else
    echo "DIFFERS $l (exit codes $a and $b)"; bad=$((bad + 1))
  fi
}
u version --version; u help --help; u bash --bash; u man --man
u filter --filter "gui ctrl"
u exact -e --filter "'context ^src .cs\$"
u negate --filter "test !integration"
u or --filter "yaml | json"
u case +i --filter README
u literal --literal --filter e
u v1 --algo=v1 --filter cfg
u scheme --scheme=path --filter gui
u nth --delimiter / --nth 2 --filter core
u withnth --with-nth 1 --delimiter . --filter src
u tac --tac --no-sort --filter go
u tiebreak --tiebreak=length,end --filter con
u print0 --print0 --filter yaml
u printq --print-query --filter zzzqqq
u bad --filter x --no-such-flag
exit $bad
