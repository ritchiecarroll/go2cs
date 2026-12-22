# time.sh <out file> <reps> <arm=exe>... : every case in a process of its own, the arms interleaved, on CPUs 0 to 3 (Git Bash on Windows).
# Each arm's exe is the converted, published bench program. Run one without arguments first: it prints the case names.
out=$1; reps=$2; shift 2
powershell -NoProfile -Command "(Get-Process -Id $(cat /proc/$$/winpid)).ProcessorAffinity = 15"
first=${1#*=}; "$first" 2>&1 | tr -d '\r' | sed -n 's/^NAME //p' > names.txt; : > "$out"
for r in $(seq 1 "$reps"); do while IFS= read -r n; do for a in "$@"; do
  "${a#*=}" "$n" 2>&1 < /dev/null | tr -d '\r' | sed -n "s#^T #${a%%=*} #p" >> "$out"
done; done < names.txt; done
# A line is "<arm> <case> <picoseconds per operation>", the best of 9 blocks in that process. The tables quote the median over the reps.
