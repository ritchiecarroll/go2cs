# conv.sh new|old NAME DIR : converts the module in DIR, and the modules it needs, to $PROBES_WORK/out-STATE/NAME
. "$(dirname "$0")/env.sh"; use $1; cd "$3" || exit 9; mkdir -p "$H/out-$1"
"$CV" -recurse=nuget -nuget-map off . "$H/out-$1/$2" > "$H/log/$2.$1.conv" 2>&1; echo "$1 $2 convert=$?"
