// panicStackAot_test.go - Gbtc
// Copyright © 2027 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A panic that a deferred call raised, recovered further out, moves its site from one deferring function to the next
// (GoFrame.Run, PanicException.ExtendSite). That path compares stack frames with the deferred function, and under
// Native AOT a comparison by metadata token threw out of Run: the recover never ran and the program ended (G's find
// on J584). The behavioral stack rows run under the JIT only, so this row publishes natively. It compares function
// names: a native stack has no line numbers.
const panicStackAotMain = `package main

import (
	"fmt"
	"runtime/debug"
	"strings"
)

//go:noinline
func nothing() {}

//go:noinline
func f() {
	defer nothing()
	panic("in f")
}

//go:noinline
func g() {
	defer f()
}

//go:noinline
func h() {
	defer func() {
		r := recover()
		n := 0
		for _, line := range strings.Split(string(debug.Stack()), "\n") {
			if strings.HasPrefix(line, "main.") {
				n++
				name, _, _ := strings.Cut(line, "(")
				fmt.Println(" ", name)
			}
		}
		fmt.Println("recovered", r, n > 0)
	}()
	g()
}

//go:noinline
func x() {
	defer nothing()
	panic("in x")
}

//go:noinline
func f2() {
	defer nothing()
	x()
}

//go:noinline
func g2() {
	defer f2()
}

//go:noinline
func f3() {
	defer func() { panic("literal in f3") }()
}

//go:noinline
func g3() {
	defer f3()
}

//go:noinline
func catch(call func()) {
	defer func() {
		r := recover()
		for _, line := range strings.Split(string(debug.Stack()), "\n") {
			if strings.HasPrefix(line, "main.") {
				name, _, _ := strings.Cut(line, "(")
				fmt.Println(" ", name)
			}
		}
		fmt.Println("recovered", r)
	}()
	call()
}

func main() {
	h()
	catch(g2)
	catch(g3)
	fmt.Println("done")
}
`

func TestDeferredPanicStackNativeAot(t *testing.T) {
	// A conversion and a Native AOT publish of the converted closure: minutes, past a plain go test's budget.
	if os.Getenv(testsE2EEnv) != "1" {
		t.Skipf("opt-in (%s=1): converts and publishes a program with Native AOT", testsE2EEnv)
	}

	arch := map[string]string{"amd64": "x64", "arm64": "arm64"}[runtime.GOARCH]
	rid := map[string]string{"windows": "win-", "linux": "linux-", "darwin": "osx-"}[runtime.GOOS]

	if arch == "" || rid == "" {
		t.Skipf("no Native AOT runtime identifier here: NOT MEASURED on %s/%s", runtime.GOOS, runtime.GOARCH)
	}

	dotnet, err := exec.LookPath("dotnet")

	if err != nil {
		t.Fatalf("%s=1 needs the .NET SDK on PATH: %v", testsE2EEnv, err)
	}

	src, err := filepath.Abs("..")

	if err != nil {
		t.Fatal(err)
	}

	module := t.TempDir()
	writeCgoFixture(t, module, "go.mod", "module example.com/panicaot\n\ngo 1.26\n")
	writeCgoFixture(t, module, "main.go", panicStackAotMain)

	env := append(os.Environ(), "GOWORK=off", "GOFLAGS=", "DOTNET_CLI_TELEMETRY_OPTOUT=1", "DOTNET_NOLOGO=1",
		"MSBUILDDISABLENODEREUSE=1")

	// The reference: Go itself.
	goRun := exec.Command("go", "run", ".")
	goRun.Dir = module
	goRun.Env = env
	want, err := goRun.CombinedOutput()

	if err != nil {
		t.Fatalf("go run failed: %v\n%s", err, want)
	}

	output := t.TempDir()
	convert := exec.Command(driverBinary(t), "-recurse", "-go2cspath", src, module, output)
	convert.Env = env

	if combined, err := convert.CombinedOutput(); err != nil {
		t.Fatalf("converting the row's module failed: %v\n%s", err, lastLines(string(combined), 40))
	}

	project := filepath.Join(output, "src", "example.com", "panicaot", "example.com.panicaot.csproj")
	published := filepath.Join(output, "aot")
	publish := exec.Command(dotnet, "publish", project, "-c", "Release", "-r", rid+arch, "-nologo", "-o", published,
		"-p:PublishAot=true", "-p:GoTargetOS="+runtime.GOOS, "-p:GoTargetArch="+runtime.GOARCH,
		"-p:UseSharedCompilation=false")
	publish.Env = env

	if combined, err := publish.CombinedOutput(); err != nil {
		t.Fatalf("Native AOT publish failed: %v\n%s", err, lastLines(string(combined), 40))
	}

	exe := filepath.Join(published, "panicaot")

	if runtime.GOOS == "windows" {
		exe += ".exe"
	}

	got, err := exec.Command(exe).CombinedOutput()

	if err != nil {
		t.Fatalf("the native program failed: %v\n%s", err, lastLines(string(got), 40))
	}

	normalize := func(text []byte) string { return strings.ReplaceAll(string(text), "\r\n", "\n") }

	if normalize(got) != normalize(want) {
		t.Errorf("native output differs from go run:\n--- go\n%s--- native\n%s", normalize(want), normalize(got))
	}
}
