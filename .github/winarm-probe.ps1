$ErrorActionPreference = 'Continue'
$W = Join-Path $env:RUNNER_TEMP 'arm'; New-Item -ItemType Directory -Force "$W/hello" | Out-Null; Set-Location "$W/hello"
"PROBE os $([Runtime.InteropServices.RuntimeInformation]::OSArchitecture) dotnet $(dotnet --version) go $(go version)"
@'
package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

type rec struct {
	Name string  `json:"name"`
	N    int64   `json:"n"`
	F    float64 `json:"f"`
}

type hdr struct {
	A uint8
	B uint64
	C uint16
}

func rec1() (s string) {
	defer func() { s = fmt.Sprint(recover()) }()
	var a []int
	return fmt.Sprint(a[len(os.Args)+4])
}

func main() {
	fmt.Println("01", runtime.GOOS, runtime.GOARCH, runtime.Version())
	var wg sync.WaitGroup
	var mu sync.Mutex
	var n atomic.Int64
	m := map[int]int{}
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := 0; k < 2000; k++ {
				n.Add(1)
				mu.Lock()
				m[k%17]++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	fmt.Println("02", n.Load(), len(m), m[3])
	b, err := json.Marshal([]rec{{"a", 1 << 60, 0.1}, {"b", -7, math.Pi}})
	fmt.Println("03", string(b), err)
	fmt.Printf("04 %x\n", sha256.Sum256(b))
	var z bytes.Buffer
	w := gzip.NewWriter(&z)
	w.Write(bytes.Repeat(b, 100))
	w.Close()
	r, _ := gzip.NewReader(&z)
	u, _ := io.ReadAll(r)
	fmt.Println("05", len(u))
	f := filepath.Join(os.TempDir(), "go2cs-arm-probe.txt")
	fmt.Println("06", os.WriteFile(f, u, 0o600))
	st, err := os.Stat(f)
	fmt.Println("07", st.Size(), err, os.Remove(f))
	_, err = os.Open(f)
	fmt.Println("08", errors.Is(err, os.ErrNotExist))
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "hi ", r.URL.Path) }))
	resp, err := http.Get(s.URL + "/x")
	if err != nil {
		fmt.Println("09", err)
	} else {
		t, _ := io.ReadAll(resp.Body)
		fmt.Println("09", string(t), resp.StatusCode)
	}
	s.Close()
	out, err := exec.Command("go", "env", "GOOS").Output()
	fmt.Println("10", strings.TrimSpace(string(out)), err)
	fmt.Println("11", math.Sqrt(2), math.FMA(0.1, 10, -1), float32(0.1)*3, math.Float64bits(math.Exp(1)))
	x := new(big.Int).Exp(big.NewInt(3), big.NewInt(500), nil)
	fmt.Println("12", x.BitLen(), x.String()[:20])
	fmt.Println("13", unsafe.Sizeof(hdr{}), unsafe.Offsetof(hdr{}.B), unsafe.Offsetof(hdr{}.C))
	k := []string{"b", "a", "c"}
	sort.Strings(k)
	fmt.Println("14", k, regexp.MustCompile(`(\w+)@(\w+)`).FindStringSubmatch("me@home"))
	fmt.Println("15", syscall.Getpid() == os.Getpid())
	t0 := time.Now()
	time.Sleep(20 * time.Millisecond)
	fmt.Println("16", time.Since(t0) >= 20*time.Millisecond)
	fmt.Println("17", rec1())
	neg := -1.5
	fmt.Println("18", int64(neg), 1<<uint(len(k)), -7/2, -7%3)
}
'@ | Set-Content -Encoding utf8NoBOM main.go
"module example.com/hello`n`ngo 1.26`n" | Set-Content -Encoding utf8NoBOM go.mod
go run . > ../go.txt 2> ../go.err; "PROBE go run exit $LASTEXITCODE"; Get-Content ../go.txt, ../go.err
dotnet tool install -g go2cs --version 1.26.12.2 | Select-Object -Last 1; $env:PATH = "$HOME/.dotnet/tools;$env:PATH"
go2cs -version | Select-Object -First 6
go2cs -recurse=nuget . ../out 2>&1 | Select-Object -Last 6; "PROBE convert exit $LASTEXITCODE"
Set-Location ../out
$p = Get-ChildItem -Recurse -Filter *.csproj | Where-Object { (Get-Content $_ -Raw) -match '<OutputType>Exe' } | Select-Object -First 1; "PROBE project $($p.Name)"
function Arm($label, $dir) {
    $exe = if ($IsWindows) { Get-ChildItem $dir -Recurse -Filter *.exe | Where-Object Name -ne 'createdump.exe' | Select-Object -First 1 } else { Get-Item "$dir/$($p.BaseName)", "$dir/hello" -ErrorAction SilentlyContinue | Select-Object -First 1 }
    Remove-Item ../cs.txt, ../cs.err -ErrorAction SilentlyContinue
    if (-not $exe) { "PROBE RESULT $label NO EXECUTABLE"; Get-ChildItem $dir | Select-Object -First 12 | ForEach-Object { "PROBE   $($_.Name)" }; return }
    & $exe.FullName > ../cs.txt 2> ../cs.err; $x = $LASTEXITCODE
    $d = Compare-Object (Get-Content ../go.txt) (Get-Content ../cs.txt)
    "PROBE RESULT $label exit $x lines $((Get-Content ../cs.txt).Count) differ $(@($d).Count) bytes $($exe.Length)"
    $d | ForEach-Object { "PROBE   $($_.SideIndicator) $($_.InputObject)" }; Get-Content ../cs.err | Select-Object -First 8
}
$rid = if ($IsWindows) { "win-arm64" } elseif ($IsMacOS) { "osx-arm64" } else { "linux-arm64" }
function Native($label, $proj, $out, $more) {
    $log = dotnet publish $proj -c Release -r $rid -p:PublishAot=true @more -o $out 2>&1 | ForEach-Object { "$_" }
    "PROBE native $label publish exit $LASTEXITCODE"
    $log | Select-String 'reloc|truncated|LNK2013|undefined|ld: |collect2' | ForEach-Object { "$_".Trim() } | Select-Object -First 4 | ForEach-Object { "PROBE   $($_.Substring(0, [Math]::Min(300, $_.Length)))" }
    $n = [IO.Path]::GetFileNameWithoutExtension($proj)
    $exe = Get-ChildItem $out -File -ErrorAction SilentlyContinue | Where-Object { $_.Extension -in '', '.exe' } | Sort-Object Length -Descending | Select-Object -First 1
    if ($exe) { $o = & $exe.FullName 2>&1 | Select-Object -First 3; "PROBE   $label ran exit $LASTEXITCODE size $($exe.Length): $($o -join ' | ')"; if ($IsWindows) {
            $b = [IO.File]::ReadAllBytes($exe.FullName); $pe = [BitConverter]::ToInt32($b, 0x3c); $ns = [BitConverter]::ToUInt16($b, $pe + 6); $so = $pe + 24 + [BitConverter]::ToUInt16($b, $pe + 20)
            for ($k = 0; $k -lt $ns; $k++) { $o1 = $so + 40 * $k; "PROBE   section $([Text.Encoding]::ASCII.GetString($b, $o1, 8).Trim([char]0)) at $([BitConverter]::ToUInt32($b, $o1 + 12)) size $([BitConverter]::ToUInt32($b, $o1 + 8)) = $([Math]::Round([BitConverter]::ToUInt32($b, $o1 + 8) / 1MB, 1)) MiB" }
        }
        if ($IsLinux) { readelf -SW $exe.FullName | Select-String ' __managedcode|\.text' | ForEach-Object { "PROBE   $("$_".Trim())" } } } else { "PROBE   $label NO EXECUTABLE" }
}
if ($IsMacOS) { Native 'large full trim' $p.FullName ../l2 @('-p:TrimMode=full'); Get-ChildItem ../l2 -File | Where-Object { $_.Extension -eq '' } | ForEach-Object { size -m $_.FullName | Select-String 'Section|Segment' | Select-Object -First 14 | ForEach-Object { "PROBE   $("$_".Trim())" } }; exit 0 }
New-Item -ItemType Directory -Force "$W/small" | Out-Null; Set-Location "$W/small"
"package main`n`nimport (`n`t`"fmt`"`n`t`"strings`"`n)`n`nfunc main() { fmt.Println(strings.ToUpper(`"small`"), 42) }`n" | Set-Content -Encoding utf8NoBOM main.go
"module example.com/small`n`ngo 1.26`n" | Set-Content -Encoding utf8NoBOM go.mod
go2cs -recurse=nuget . ../outs 2>&1 | Select-Object -Last 1
$q = Get-ChildItem ../outs -Recurse -Filter *.csproj | Where-Object { (Get-Content $_ -Raw) -match '<OutputType>Exe' } | Select-Object -First 1
Native 'small whole' $q.FullName ../s1 @()
Native 'small full trim' $q.FullName ../s2 @('-p:TrimMode=full')
if ($IsLinux) { Native 'large full trim' $p.FullName ../l2 @('-p:TrimMode=full') }
exit 0
