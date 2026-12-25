# env.sh: read by every script here. Set before:
#   PROBES_WORK        a directory of your own outside the repository; sources, builds and logs go there (a few GB)
#   GO2CS_NEW          the converter to look at          GO2CS_NEW_VERSION  the version of the packages it goes with
#   GO2CS_OLD          the converter to compare with     GO2CS_OLD_VERSION  its packages (1.26.11.1 in December 2026)
#   PROBES_NUGET       optional: a NuGet.config that names the folder with packages that are not on nuget.org
# go, gofmt, dotnet and python3 are taken from PATH. "new" and "old" are the names of the two states everywhere.
: "${PROBES_WORK:?set PROBES_WORK}"; H=$PROBES_WORK; HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd); mkdir -p "$H/log" "$H/src"
unset GoTargetOS GoTargetArch; export CGO_ENABLED=0 MSBUILDDISABLENODEREUSE=1 NUGET_PACKAGES=${NUGET_PACKAGES:-$H/pkgs}
use() { case $1 in new) CV=${GO2CS_NEW:?}; export GoStdLibVersion=${GO2CS_NEW_VERSION:?};; old) CV=${GO2CS_OLD:?}; export GoStdLibVersion=${GO2CS_OLD_VERSION:?};; *) echo "new or old, not $1"; exit 2;; esac; }
