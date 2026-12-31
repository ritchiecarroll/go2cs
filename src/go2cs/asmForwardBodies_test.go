// asmForwardBodies_test.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/build"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// Guards asmForwardBodies (sqlite-cs S21): golang.org/x/sys/cpu's cpuid, xgetbv and arm64 registers, assembly in Go, forward
// to golib's GoCpu when their signatures are the table's; any other signature refuses the package
// (GO2CS2011); and an assembly function nothing forwards keeps its stub and is named (GO2CS2012). The
// fixtures are a module named golang.org/x/sys, so the package path is x/sys/cpu's.

const asmForwardCpuGo = `package cpu

func cpuid(eaxArg, ecxArg uint32) (eax, ebx, ecx, edx uint32)

func xgetbv() (eax, edx uint32)

func getisar0() uint64

func getisar1() uint64

func getpfr0() uint64

func getzfr0() uint64

func unlisted() uint32

func Read() uint32 {
	maxID, _, _, _ := cpuid(0, 0)
	xcr0, _ := xgetbv()
	return maxID + xcr0 + unlisted() + uint32(getisar0()+getisar1()+getpfr0()+getzfr0())
}
`

const asmForwardCpuAsm = `#include "textflag.h"

TEXT ·cpuid(SB), NOSPLIT, $0-24
	RET

TEXT ·xgetbv(SB), NOSPLIT, $0-8
	RET

TEXT ·getisar0(SB), NOSPLIT, $0-8
	RET

TEXT ·getisar1(SB), NOSPLIT, $0-8
	RET

TEXT ·getpfr0(SB), NOSPLIT, $0-8
	RET

TEXT ·getzfr0(SB), NOSPLIT, $0-8
	RET

TEXT ·unlisted(SB), NOSPLIT, $0-4
	RET
`

const asmForwardMainGo = `package main

import (
	"fmt"

	"golang.org/x/sys/cpu"
)

func main() { fmt.Println(cpu.Read()) }
`

func TestAsmForwardBodiesEmission(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module golang.org/x/sys\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "main.go"), asmForwardMainGo)
	writeModuleFile(t, filepath.Join(appDir, "cpu", "cpu.go"), asmForwardCpuGo)
	writeModuleFile(t, filepath.Join(appDir, "cpu", "cpu_amd64.s"), asmForwardCpuAsm)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      "windows/amd64",
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	var convertErr error

	stderr := captureStderr(t, func() {
		convertErr = NewModuleConverter(options).ConvertModule(appDir)
	})

	if convertErr != nil {
		t.Fatalf("ConvertModule: %v", convertErr)
	}

	cpuCs := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "golang.org", "x", "sys", "cpu", "cpu.cs")), "\r\n", "\n")

	for name, call := range map[string]string{
		"cpuid":    "global::go.golib.GoCpu.Cpuid(eaxArg, ecxArg)",
		"xgetbv":   "global::go.golib.GoCpu.Xgetbv()",
		"getisar0": "global::go.golib.GoCpu.Getisar0()",
		"getisar1": "global::go.golib.GoCpu.Getisar1()",
		"getpfr0":  "global::go.golib.GoCpu.Getpfr0()",
		"getzfr0":  "global::go.golib.GoCpu.Getzfr0()",
	} {
		if forwarder := emittedFunction(t, cpuCs, name); !strings.Contains(forwarder, call) {
			t.Errorf("%s does not forward to %s:\n%s", name, call, forwarder)
		}
	}

	if !strings.Contains(cpuCs, "internal static partial uint32 unlisted();") {
		t.Errorf("an assembly function the table does not list must keep its partial declaration (its stub):\n%s", cpuCs)
	}

	if !strings.Contains(stderr, "warning GO2CS2012: golang.org/x/sys/cpu.unlisted has no Go body") {
		t.Errorf("the stub left for an unlisted assembly function must be named as GO2CS2012:\n%s", stderr)
	}

	for _, name := range []string{"cpuid", "xgetbv", "getisar0", "getisar1", "getpfr0", "getzfr0"} {
		if strings.Contains(stderr, "golang.org/x/sys/cpu."+name+" has no Go body") {
			t.Errorf("%s is forwarded, so it must not be named as a stub:\n%s", name, stderr)
		}
	}
}

// A module's own copy of the CPUID and XGETBV functions forwards by what its assembly is, under any name, while a body
// that does more keeps its stub. Its portable file lacks an exported name, so the module keeps its assembly otherwise.
func TestAsmCpuInstructionForwards(t *testing.T) {
	out, _, stderr := convertModuleFiles(t, map[string]string{
		"app/go.mod":       "module example.com/app\n\ngo 1.23\n",
		"app/main.go":      "package main\n\nimport \"example.com/app/cpu\"\n\nfunc main() { println(cpu.MaxLeaf, cpu.HasAVX()) }\n",
		"app/cpu/other.go": "//go:build !amd64\n\npackage cpu\n\nfunc HasAVX() bool { return false }\n",
		"app/cpu/cpu_amd64.go": `package cpu

var MaxLeaf, _, _, _ = readLeaf(0, 0)

func HasAVX() bool { low, _ := xcr0(); return low&6 == 6 && brand() != 0 }

func readLeaf(op, op2 uint32) (eax, ebx, ecx, edx uint32)

func xcr0() (eax, edx uint32)

func brand() uint32

func swapped(ecxArg, eaxArg uint32) (eax, ebx, ecx, edx uint32)

func wide() (eax, edx uint64)
`,
		"app/cpu/cpu_amd64.s": `#include "textflag.h"

// func readLeaf(op, op2 uint32) (eax, ebx, ecx, edx uint32)
TEXT ·readLeaf(SB), 7, $0
	MOVL op+0(FP), AX
	MOVL op2+4(FP), CX
	CPUID
	MOVL AX, eax+8(FP)
	MOVL BX, ebx+12(FP)
	MOVL CX, ecx+16(FP)
	MOVL DX, edx+20(FP)
	RET

TEXT ·xcr0(SB), NOSPLIT, $0-8
	XORL CX, CX
	XGETBV
	MOVL AX, eax+0(FP)
	MOVL DX, edx+4(FP)
	RET

TEXT ·brand(SB), NOSPLIT, $0-4
	XORL AX, AX
	CPUID
	MOVL BX, ret+0(FP)
	RET

TEXT ·swapped(SB), NOSPLIT, $0-24
	MOVL ecxArg+0(FP), CX
	MOVL eaxArg+4(FP), AX
	CPUID
	MOVL AX, eax+8(FP)
	MOVL BX, ebx+12(FP)
	MOVL CX, ecx+16(FP)
	MOVL DX, edx+20(FP)
	RET

TEXT ·wide(SB), NOSPLIT, $0-16
	MOVL $0, CX
	XGETBV
	MOVL AX, eax+0(FP)
	MOVL DX, edx+4(FP)
	RET
`,
	})

	cpuCs := strings.ReplaceAll(readGenerated(t, filepath.Join(out, "src", "example.com", "app", "cpu", "cpu_amd64.cs")), "\r\n", "\n")

	for function, call := range map[string]string{
		"readLeaf": "global::go.golib.GoCpu.Cpuid(op, op2)",
		"xcr0":     "global::go.golib.GoCpu.Xgetbv()",
	} {
		if forwarder := emittedFunction(t, cpuCs, function); !strings.Contains(forwarder, call) {
			t.Errorf("%s must call %s:\n%s", function, call, forwarder)
		}

		if strings.Contains(stderr, "example.com/app/cpu."+function+" has no Go body") {
			t.Errorf("%s is forwarded, so it must not be named as a stub:\n%s", function, stderr)
		}
	}

	for _, function := range []string{"brand", "swapped", "wide"} {
		if !strings.Contains(stderr, "example.com/app/cpu."+function+" has no Go body") {
			t.Errorf("%s is not the instruction alone, so it must stay a named stub:\n%s", function, stderr)
		}
	}
}

// The sibling rows (zeebo/xxh3): a fixture module named github.com/zeebo/xxh3 whose two NEON functions are assembly
// with no body, and whose scalar siblings are Go with identical signatures (`ptr` an alias of unsafe.Pointer, as in
// xxh3 v1.1.0's utils.go).
const asmSiblingXxh3Go = `package xxh3

import "unsafe"

type (
	u64 = uint64
	ptr = unsafe.Pointer
)

func accumNEON(acc *[8]u64, data, key unsafe.Pointer, len u64)

func accumBlockNEON(acc *[8]u64, data, key unsafe.Pointer)

func accumScalar(accs *[8]u64, p, secret ptr, l u64) { accs[0] += l }

func accumBlockScalar(accs *[8]u64, p, secret ptr) { kept = accs; accs[1]++ }

var kept *[8]u64

func Sum(n u64) u64 {
	var acc [8]u64
	var block [64]byte
	accumNEON(&acc, unsafe.Pointer(&block), unsafe.Pointer(&block), n)
	accumBlockNEON(&acc, unsafe.Pointer(&block), unsafe.Pointer(&block))
	return acc[0] + acc[1]
}
`

const asmSiblingXxh3Asm = `#include "textflag.h"

TEXT ·accumNEON(SB), NOSPLIT, $0-40
	RET

TEXT ·accumBlockNEON(SB), NOSPLIT, $0-24
	RET
`

func TestAsmSiblingForwardEmission(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: runs the real converter over a module fixture")
	}

	root := t.TempDir()
	appDir := filepath.Join(root, "app")

	writeModuleFile(t, filepath.Join(appDir, "go.mod"), "module github.com/zeebo/xxh3\n\ngo 1.23\n")
	writeModuleFile(t, filepath.Join(appDir, "xxh3.go"), asmSiblingXxh3Go)
	writeModuleFile(t, filepath.Join(appDir, "accum_amd64.s"), asmSiblingXxh3Asm)

	goRoot := build.Default.GOROOT

	if goRoot == "" {
		goRoot = runtime.GOROOT()
	}

	options := Options{
		goRoot:              goRoot,
		goPath:              build.Default.GOPATH,
		go2csPath:           filepath.Join(root, "out"),
		recurse:             true,
		targetPlatform:      "windows/amd64",
		indentSpaces:        4,
		preferVarDecl:       true,
		useChannelOperators: true,
	}

	build.Default.GOROOT = options.goRoot
	build.Default.GOPATH = options.goPath

	var convertErr error

	stderr := captureStderr(t, func() {
		convertErr = NewModuleConverter(options).ConvertModule(appDir)
	})

	if convertErr != nil {
		t.Fatalf("ConvertModule: %v", convertErr)
	}

	xxh3Cs := strings.ReplaceAll(readGenerated(t, filepath.Join(options.go2csPath, "src", "github.com", "zeebo", "xxh3", "xxh3.cs")), "\r\n", "\n")

	// A forwarder is the partial's implementing declaration, with a body. accumScalar's pointer does not
	// escape, so ref lowering takes it as `ref array<u64>` and the forward passes `ref` (CS1620 on
	// linux/arm64 and darwin/arm64 before it did); accumBlockScalar keeps its pointer, so its parameter
	// stays a box and the forward passes the box through: the control.
	for _, sibling := range []struct{ stub, call, name, param string }{
		{"accumNEON", "accumScalar(ref (acc).DerefOrNull(), data, key, len);", "accumScalar", "ref array<u64> accs"},
		{"accumBlockNEON", "accumBlockScalar(acc, data, key);", "accumBlockScalar", "ж<array<u64>> Ꮡaccs"},
	} {
		forwarder := emittedFunction(t, xxh3Cs, sibling.stub)

		if !strings.Contains(forwarder, sibling.call) {
			t.Errorf("%s must forward to its same-package sibling, `%s`, not stay a bodyless stub:\n%s", sibling.stub, sibling.call, forwarder)
		}

		if declaration := emittedFunction(t, xxh3Cs, sibling.name); !strings.Contains(declaration, sibling.param) {
			t.Errorf("the fixture must give %s the parameter `%s`, or the row above does not test what it says:\n%s", sibling.name, sibling.param, declaration)
		}

		if strings.Contains(stderr, "github.com/zeebo/xxh3."+sibling.stub+" has no Go body") {
			t.Errorf("%s is forwarded, so it must not be named as a stub (GO2CS2012):\n%s", sibling.stub, stderr)
		}
	}
}

func TestAsmSiblingForwardIsRefusedBySite(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: loads the fixture package via go/packages")
	}

	write := func(xxh3Go string) string {
		dir := t.TempDir()

		writeModuleFiles(t, dir, map[string]string{
			"go.mod":        "module github.com/zeebo/xxh3\n\ngo 1.23\n",
			"xxh3.go":       xxh3Go,
			"accum_amd64.s": asmSiblingXxh3Asm,
		})

		return dir
	}

	if refusal := refuseAsmForwardSignatures(loadProductionForDir(t, write(asmSiblingXxh3Go))); refusal != nil {
		t.Fatalf("identical siblings were refused: %v", refusal)
	}

	// accumScalar drops a parameter, and accumBlockScalar is gone: both rows must be refused, each by name.
	wrong := strings.Replace(asmSiblingXxh3Go, "func accumScalar(accs *[8]u64, p, secret ptr, l u64) { accs[0] += l }", "func accumScalar(accs *[8]u64, p ptr, l u64) { accs[0] += l }", 1)
	wrong = strings.Replace(wrong, "func accumBlockScalar(accs *[8]u64, p, secret ptr) { kept = accs; accs[1]++ }\n", "", 1)

	refusal := refuseAsmForwardSignatures(loadProductionForDir(t, write(wrong)))

	if refusal == nil {
		t.Fatal("a sibling with another signature, and a missing sibling, were not refused")
	}

	if len(refusal.sites) != 2 {
		t.Fatalf("want exactly two refused sites (accumNEON, accumBlockNEON), got %d: %v", len(refusal.sites), refusal.sites)
	}

	texts := refusal.sites[0].text + "\n" + refusal.sites[1].text

	// Signatures are spelled as go/types prints them, aliases by name (github.com/zeebo/xxh3.u64).
	for _, want := range []string{
		"github.com/zeebo/xxh3.accumNEON is assembly that go2cs forwards to its same-package sibling accumScalar, which is func(*[8]github.com/zeebo/xxh3.u64, github.com/zeebo/xxh3.ptr, github.com/zeebo/xxh3.u64); this declaration is func(",
		"github.com/zeebo/xxh3.accumBlockNEON is assembly that go2cs forwards to its same-package sibling accumBlockScalar, which this package does not declare",
	} {
		if !strings.Contains(texts, want) {
			t.Errorf("the refusal must say %q:\n%s", want, texts)
		}
	}
}

// The real module, built and run both ways: a program hashing inputs on both sides of xxh3's 240-byte line with every
// entry point (Hash, Hash128, HashSeed, HashString and a streaming Hasher), printed by go and by the converted program.
// On linux/arm64 and darwin/arm64 every input over 240 bytes reaches accumNEON, and the Hasher reaches accumBlockNEON,
// so before the sibling rows the converted program died at the first long input; elsewhere the arm is the control,
// since those architectures' accum functions have Go bodies. On arm64 the program builds only where the sibling forward
// passes `ref` (claude/i9-asm-forward-ref); without it, CS1620 x2 is the expected red. Opt-in like the other
// build-and-run arms: the hosted cgo-e2e stage sets GO2CS_TESTS_E2E and is dispatched per leg with a filter naming
// this test.
const xxh3ProbeMain = `package main

import (
	"fmt"

	"github.com/zeebo/xxh3"
)

func main() {
	data := make([]byte, 4096)

	for i := range data {
		data[i] = byte(i*7 + i>>8)
	}

	for _, n := range []int{16, 240, 241, 1024, 4096} {
		h128 := xxh3.Hash128(data[:n])
		fmt.Printf("%d %016x %016x%016x %016x %016x\n", n, xxh3.Hash(data[:n]), h128.Hi, h128.Lo, xxh3.HashSeed(data[:n], 42), xxh3.HashString(string(data[:n])))
	}

	h := xxh3.New()
	h.Write(data)
	h.Write(data[:1000])
	sum := h.Sum128()
	fmt.Printf("hasher %016x %016x%016x\n", h.Sum64(), sum.Hi, sum.Lo)
}
`

func TestXxh3LongInputsHashAsGoDoes(t *testing.T) {
	if os.Getenv(testsE2EEnv) != "1" {
		t.Skipf("opt-in (%s=1): converts github.com/zeebo/xxh3 with -recurse, builds and runs it", testsE2EEnv)
	}

	framework := regexp.MustCompile(`<TargetFramework Condition="[^"]*">([^<]+)</TargetFramework>`).FindStringSubmatch(renderCsprojTemplate("Exe", "", ""))

	if framework == nil {
		t.Fatal("the rendered template names no TargetFramework")
	}

	dotnet := requireDotnetSdk(t, framework[1])
	target := runtime.GOOS + "/" + runtime.GOARCH

	// Resolved, as TestCgoSideTrimTakesTheModuleGoListReports does: on darwin the temporary directory is under /var, a
	// symlink to /private/var. The conversion wrote its project references relative to the /var spelling, and MSBuild
	// resolved them from /private/var, one directory deeper, so every reference missed (MSB3202 x58 on osx-arm64 and
	// osx-x64, cgo-e2e runs at d99ba2f176) and the program was never built.
	root, err := filepath.EvalSymlinks(t.TempDir())

	if err != nil {
		t.Fatal(err)
	}

	module := filepath.Join(root, "xxh3probe")
	out := filepath.Join(root, "out")

	writeModuleFile(t, filepath.Join(module, "go.mod"), "module example.com/xxh3probe\n\ngo 1.22\n\nrequire github.com/zeebo/xxh3 v1.1.0\n")
	writeModuleFile(t, filepath.Join(module, "main.go"), xxh3ProbeMain)

	goEnv := append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
	run := func(name string, args ...string) string {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir = module
		cmd.Env = goEnv
		output, err := cmd.CombinedOutput()

		if err != nil {
			t.Fatalf("%s %s: %v\n%s", name, strings.Join(args, " "), err, lastLines(string(output), 30))
		}

		return string(output)
	}

	run("go", "mod", "tidy")
	want := strings.ReplaceAll(run("go", "run", "."), "\r\n", "\n")

	treeSrc, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	converted := run(driverBinary(t), "-recurse", "-go2cspath", treeSrc, module, out)

	if strings.Contains(converted, "github.com/zeebo/xxh3.accumNEON has no Go body") || strings.Contains(converted, "github.com/zeebo/xxh3.accumBlockNEON has no Go body") {
		t.Errorf("the conversion left a NEON stub (GO2CS2012):\n%s", lastLines(converted, 30))
	}

	projects, err := filepath.Glob(filepath.Join(out, "src", "example.com", "xxh3probe", "*.csproj"))

	if err != nil || len(projects) != 1 {
		t.Fatalf("the conversion wrote %d main project files, want 1 (%v)\n%s", len(projects), err, lastLines(converted, 30))
	}

	dotnetBuild := exec.Command(dotnet, cgoBuildArgs(t, projects[0], runtime.GOOS, "")...)
	dotnetBuild.Env = cgoBuildEnvironment()

	if built, err := dotnetBuild.CombinedOutput(); err != nil {
		t.Fatalf("the converted program does not build on %s: %v\n%s", target, err, lastLines(strings.ReplaceAll(string(built), "\r\n", "\n"), 40))
	}

	csRun := exec.Command(dotnet, recurseBuiltAssembly(t, out, projects[0]))
	var stdout, stderr strings.Builder
	csRun.Stdout, csRun.Stderr = &stdout, &stderr
	runErr := csRun.Run()
	got := strings.ReplaceAll(stdout.String(), "\r\n", "\n")

	t.Logf("READING %s: go printed %d lines; the converted program printed %d lines (%v)", target, strings.Count(want, "\n"), strings.Count(got, "\n"), runErr)

	if runErr != nil || got != want {
		t.Errorf("the converted program differs from go on %s (%v):\n   go:\n%s\ngo2cs:\n%s\n%s", target, runErr, want, got, lastLines(stderr.String(), 12))
	}
}

// recurseBuiltAssembly is the assembly a build of a -recurse conversion's project left under the conversion's output
// root. A -recurse root collects every project's build output in its own artifacts tree (moduleConverter.go's
// generated Directory.Build.props), not beside the project, so the assembly is found by name under a bin directory.
func recurseBuiltAssembly(t *testing.T, outRoot, project string) string {
	t.Helper()

	contents, err := os.ReadFile(project)

	if err != nil {
		t.Fatal(err)
	}

	assemblyName := declaredAssemblyName(string(contents)) + ".dll"
	binSegment := string(filepath.Separator) + "bin" + string(filepath.Separator)
	var assemblies []string

	_ = filepath.WalkDir(outRoot, func(path string, entry os.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && entry.Name() == assemblyName && strings.Contains(path, binSegment) {
			assemblies = append(assemblies, path)
		}

		return nil
	})

	if len(assemblies) != 1 {
		t.Fatalf("the build left %d assemblies named %s under %s, want 1: %v", len(assemblies), assemblyName, outRoot, assemblies)
	}

	return assemblies[0]
}

func TestAsmForwardSignatureIsRefusedBySite(t *testing.T) {
	isolateConverterPathGlobals(t)
	if testing.Short() {
		t.Skip("integration test: loads the fixture package via go/packages")
	}

	write := func(cpuGo string) string {
		dir := t.TempDir()

		writeModuleFiles(t, dir, map[string]string{
			"go.mod":           "module golang.org/x/sys\n\ngo 1.23\n",
			"cpu/cpu.go":       cpuGo,
			"cpu/cpu_amd64.s":  asmForwardCpuAsm,
			"cpu/read_test.go": "package cpu\n",
		})

		return filepath.Join(dir, "cpu")
	}

	if refusal := refuseAsmForwardSignatures(loadProductionForDir(t, write(asmForwardCpuGo))); refusal != nil {
		t.Fatalf("the table's own signatures were refused: %v", refusal)
	}

	wrong := strings.Replace(asmForwardCpuGo, "func cpuid(eaxArg, ecxArg uint32) (eax, ebx, ecx, edx uint32)", "func cpuid(eaxArg uint32) uint32", 1)
	wrong = strings.Replace(wrong, "maxID, _, _, _ := cpuid(0, 0)", "maxID := cpuid(0)", 1)

	refusal := refuseAsmForwardSignatures(loadProductionForDir(t, write(wrong)))

	if refusal == nil {
		t.Fatal("cpuid declared as func(uint32) uint32 was not refused; golib's GoCpu.Cpuid answers another signature")
	}

	if len(refusal.sites) != 1 {
		t.Fatalf("want exactly one refused site (cpuid), got %d: %v", len(refusal.sites), refusal.sites)
	}

	text := refusal.sites[0].text

	for _, want := range []string{"golang.org/x/sys/cpu.cpuid", "go.golib.GoCpu.Cpuid", "func(uint32, uint32) (uint32, uint32, uint32, uint32)", "func(uint32) uint32"} {
		if !strings.Contains(text, want) {
			t.Errorf("the refusal must name %q: %s", want, text)
		}
	}
}
