// linknamePulls.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"regexp"
	"slices"
	"strings"
)

// The names that published modules reach through //go:linkname, beyond the rows of linknameForwardTargets
// (visitFuncDecl.go). Go's source names the best known of them in a comment on each function ("Notable members of the hall
// of shame include"). A pull is a bodyless declaration in the module, and go2cs gives each one of three answers:
//
//   - a forwarder to the target itself, where a program outside its package can call it (linknameForwardTargets);
//   - a forwarder to a public C# body in a hand-owned file, chosen by the signature that the module declares
//     (linknamePullBodies);
//   - a body that panics with the reason, where .NET has nothing that could answer (linknamePullRefusals).
//
// Any other pull stays a stub that throws NotImplementedException, and the conversion names it (GO2CS2012).

// linknamePullBodies names, for a target that a module cannot call by its own name, the C# body that answers it. Go
// checks no signature across a linkname, so a module may declare its own, and one target can have several: the key of the
// inner map is the signature as linknamePullSignature writes it, and the value is the body, "<pkgPath>.<func>". A pull
// with a signature that is not here is refused by name. TestLinknamePullBodies checks each row against Go's source and the
// hand-owned file.
var linknamePullBodies = map[string]map[string]string{
	// The runtime's random numbers, which github.com/phuslu/log and github.com/bytedance/gopkg pull.
	"runtime.cheaprand":   {"func() uint32": "runtime.GoLinknameCheaprand"},
	"runtime.cheaprand64": {"func() int64": "runtime.GoLinknameCheaprand64"},
	"runtime.cheaprandn":  {"func(uint32) uint32": "runtime.GoLinknameCheaprandn"},

	// The scheduler's names. gvisor.dev/gvisor and its forks pull wakep, goyield and the three system call marks;
	// github.com/bytedance/gopkg pins, and its per-P pools index by the number that procPin answers; wireguard, nebula
	// and xray spin with procyield.
	"runtime.wakep":             {"func()": "runtime.GoLinknameWakep"},
	"runtime.goyield":           {"func()": "runtime.GoLinknameGoyield"},
	"runtime.entersyscall":      {"func()": "runtime.GoLinknameEntersyscall"},
	"runtime.entersyscallblock": {"func()": "runtime.GoLinknameEntersyscallblock"},
	"runtime.exitsyscall":       {"func()": "runtime.GoLinknameExitsyscall"},
	"runtime.procPin":           {"func() int": "runtime.GoLinknameProcPin"},
	"runtime.procUnpin":         {"func()": "runtime.GoLinknameProcUnpin"},
	"runtime.procyield":         {"func(uint32)": "runtime.GoLinknameProcyield"},
	"runtime.walltime":          {"func() (int64, int32)": "runtime.GoLinknameWalltime"},

	// The caller's program counters: Go's own shape, and the one that github.com/phuslu/log declares for a single one.
	"runtime.callers": {
		"func(int, []uintptr) int":          "runtime.GoLinknameCallers",
		"func(int, *uintptr, int, int) int": "runtime.GoLinknameCallersAt",
	},

	// Pointers, memory and hashes: github.com/puzpuzpuz/xsync, github.com/bytedance/gopkg, github.com/bytedance/sonic and
	// github.com/k14s/starlark-go.
	"runtime.add":               {"func(unsafe.Pointer, uintptr) unsafe.Pointer": "runtime.GoLinknameAdd"},
	"runtime.noescape":          {"func(unsafe.Pointer) unsafe.Pointer": "runtime.GoLinknameNoescape"},
	"runtime.memequal":          {"func(unsafe.Pointer, unsafe.Pointer, uintptr) bool": "runtime.GoLinknameMemequal"},
	"runtime.memclrHasPointers": {"func(unsafe.Pointer, uintptr)": "runtime.GoLinknameMemclrNoHeapPointers"},
	"runtime.atomicwb":          {"func(*unsafe.Pointer, unsafe.Pointer)": "runtime.GoLinknameAtomicwb"},
	"runtime.stringHash":        {"func(string, uintptr) uintptr": "runtime.GoLinknameStringHash"},
	"runtime.nilinterhash":      {"func(unsafe.Pointer, uintptr) uintptr": "runtime.GoLinknameNilinterhash"},
	"runtime.cmpstring":         {"func(string, string) int": "runtime.GoLinknameCmpstring"},
	"runtime.convT64":           {"func(uint64) unsafe.Pointer": "runtime.GoLinknameConvT64"},
	"runtime.convTstring":       {"func(string) unsafe.Pointer": "runtime.GoLinknameConvTstring"},
	"runtime.convTslice":        {"func([]uint8) unsafe.Pointer": "runtime.GoLinknameConvTslice"},

	// The runtime's names for what reflect does with a type word: github.com/segmentio/encoding and
	// github.com/RomiChan/protobuf walk maps and grow slices with them.
	"runtime.mapiterinit":  {"func(unsafe.Pointer, unsafe.Pointer, *mapiter)": "reflect.GoLinknameMapiterinit"},
	"runtime.mapiternext":  {"func(*mapiter)": "reflect.GoLinknameMapiternext"},
	"runtime.newarray":     {"func(unsafe.Pointer, int) unsafe.Pointer": "reflect.GoLinknameUnsafeNewArray"},
	"runtime.typedmemmove": {"func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer)": "reflect.GoLinknameTypedmemmove"},
	"runtime.typedslicecopy": {
		"func(unsafe.Pointer, sliceheader, sliceheader) int":                 "reflect.GoLinknameTypedslicecopy",
		"func(unsafe.Pointer, unsafe.Pointer, int, unsafe.Pointer, int) int": "reflect.GoLinknameTypedslicecopy",
	},
	"runtime.makeslice": {"func(unsafe.Pointer, int, int) unsafe.Pointer": "reflect.GoLinknameMakeslice"},

	// The map functions that github.com/ugorji/go/codec calls where it is built without its safe tag. Its assignments
	// are in linknamePullRefusals.
	"runtime.makemap":            {"func(unsafe.Pointer, int, unsafe.Pointer) unsafe.Pointer": "reflect.GoLinknameRuntimeMakemap"},
	"runtime.mapdelete":          {"func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer)": "reflect.GoLinknameMapdelete"},
	"runtime.mapaccess2":         {"func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) (unsafe.Pointer, bool)": "reflect.GoLinknameMapaccess2"},
	"runtime.mapaccess2_fast32":  {"func(unsafe.Pointer, unsafe.Pointer, uint32) (unsafe.Pointer, bool)": "reflect.GoLinknameMapaccess2Fast32"},
	"runtime.mapaccess2_fast64":  {"func(unsafe.Pointer, unsafe.Pointer, uint64) (unsafe.Pointer, bool)": "reflect.GoLinknameMapaccess2Fast64"},
	"runtime.mapaccess2_faststr": {"func(unsafe.Pointer, unsafe.Pointer, string) (unsafe.Pointer, bool)": "reflect.GoLinknameMapaccess2Faststr"},

	// reflect's own, which github.com/wI2L/jettison and github.com/vmware/govmomi pull.
	"reflect.add":           {"func(unsafe.Pointer, uintptr, string) unsafe.Pointer": "reflect.GoLinknameAdd"},
	"reflect.maplen":        {"func(unsafe.Pointer) int": "reflect.GoLinknameMaplen"},
	"reflect.mapiterkey":    {"func(*mapiter) unsafe.Pointer": "reflect.GoLinknameMapiterkey"},
	"reflect.mapiterelem":   {"func(*mapiter) unsafe.Pointer": "reflect.GoLinknameMapiterelem"},
	"reflect.typedmemclr":   {"func(unsafe.Pointer, unsafe.Pointer)": "reflect.GoLinknameTypedmemclr"},
	"reflect.ifaceE2I":      {"func(unsafe.Pointer, any, unsafe.Pointer)": "reflect.GoLinknameIfaceE2I"},
	"reflect.addReflectOff": {"func(unsafe.Pointer) int32": "runtime.reflect_addReflectOff"},
	"reflect.mapassign0":    {"func(unsafe.Pointer, unsafe.Pointer, unsafe.Pointer, unsafe.Pointer)": "reflect.GoLinknameMapassign"},
	"reflect.toType":        {"func(unsafe.Pointer) reflect.Type": "reflect.GoLinknameToType"},

	// sync's names for the runtime's semaphore and its hook on each collection: gvisor, github.com/bytedance/gopkg and
	// github.com/sagernet/sing.
	"sync.runtime_canSpin":             {"func(int) bool": "runtime.GoLinknameCanSpin"},
	"sync.runtime_doSpin":              {"func()": "runtime.GoLinknameDoSpin"},
	"sync.runtime_Semacquire":          {"func(*uint32)": "runtime.GoLinknameSemacquire"},
	"sync.runtime_Semrelease":          {"func(*uint32, bool, int)": "runtime.GoLinknameSemrelease"},
	"sync.runtime_registerPoolCleanup": {"func(func())": "runtime.GoLinknameRegisterPoolCleanup"},

	// runtime/pprof's names: github.com/grafana/pyroscope-go/godeltaprof writes profiles with them, and
	// github.com/timandy/routine keeps its goroutine-local values under the label.
	"runtime/pprof.runtime_cyclesPerSecond":        {"func() int64": "runtime.pprof_cyclesPerSecond"},
	"runtime/pprof.runtime_setProfLabel":           {"func(unsafe.Pointer)": "runtime/pprof.GoLinknameSetProfLabel"},
	"runtime/pprof.runtime_getProfLabel":           {"func() unsafe.Pointer": "runtime/pprof.GoLinknameGetProfLabel"},
	"runtime/pprof.runtime_FrameStartLine":         {"func(*runtime.Frame) int": "runtime.GoLinknameFrameStartLine"},
	"runtime/pprof.runtime_FrameSymbolName":        {"func(*runtime.Frame) string": "runtime/pprof.GoLinknameFrameSymbolName"},
	"runtime/pprof.runtime_expandFinalInlineFrame": {"func([]uintptr) []uintptr": "runtime/pprof.GoLinknameExpandFinalInlineFrame"},

	"runtime/pprof.readProfile": {"func() ([]uint64, []unsafe.Pointer, bool)": "runtime.runtime_pprof_readProfile"},

	// Methods, which a //go:linkname names with their receiver: github.com/erda-project/erda-infra and
	// github.com/sagernet/sing.
	"net/http.(*Transport).RoundTrip": {"func(*net/http.Transport, *net/http.Request) (*net/http.Response, error)": "net/http.GoLinknameRoundTrip"},
	"net/url.(*URL).setPath":          {"func(*net/url.URL, string) error": "net/url.GoLinknameSetPath"},

	// math/big's word loops, which github.com/remyoudompheng/bigfft multiplies with, and with it every package of
	// modernc.org's compiler. The corpus is converted with math_big_pure_go, whose arith_decl_pure.go declares neither
	// shlVU nor addMulVVW, and gives the others no handle.
	"math/big.addVV":     {"func([]math/big.Word, []math/big.Word, []math/big.Word) math/big.Word": "math/big.GoLinknameAddVV"},
	"math/big.subVV":     {"func([]math/big.Word, []math/big.Word, []math/big.Word) math/big.Word": "math/big.GoLinknameSubVV"},
	"math/big.addVW":     {"func([]math/big.Word, []math/big.Word, math/big.Word) math/big.Word": "math/big.GoLinknameAddVW"},
	"math/big.subVW":     {"func([]math/big.Word, []math/big.Word, math/big.Word) math/big.Word": "math/big.GoLinknameSubVW"},
	"math/big.shlVU":     {"func([]math/big.Word, []math/big.Word, uint) math/big.Word": "math/big.GoLinknameShlVU"},
	"math/big.mulAddVWW": {"func([]math/big.Word, []math/big.Word, math/big.Word, math/big.Word) math/big.Word": "math/big.GoLinknameMulAddVWW"},
	"math/big.addMulVVW": {"func([]math/big.Word, []math/big.Word, math/big.Word) math/big.Word": "math/big.GoLinknameAddMulVVW"},

	// crypto/tls's record cipher, which github.com/quic-go/quic-go, nebula, v2ray and xray pull as a cipher.AEAD. Go's
	// own result is crypto/tls's unexported aead, an interface that holds cipher.AEAD's methods.
	"crypto/tls.aeadAESGCMTLS13": {"func([]uint8, []uint8) crypto/cipher.AEAD": "crypto/tls.GoLinknameAeadAESGCMTLS13"},

	// time's clock, which github.com/ulule/limiter and github.com/phuslu/log read without a time.Time.
	"time.now": {"func() (int64, int32, int64)": "time.GoLinknameNow"},
}

// linknamePullRefusals names the targets that .NET has nothing to answer with, and why. A pull of one is a body that
// panics with the reason, so that the module builds, and a program that calls it stops at a line that names the cause.
var linknamePullRefusals = map[string]string{
	"runtime.mapassign":           noMapSlotReason,
	"runtime.mapassign_fast32":    noMapSlotReason,
	"runtime.mapassign_fast32ptr": noMapSlotReason,
	"runtime.mapassign_fast64":    noMapSlotReason,
	"runtime.mapassign_fast64ptr": noMapSlotReason,
	"runtime.mapassign_faststr":   noMapSlotReason,

	"runtime.checkptrBase":      "the .NET collector does not say where the object that holds an address begins",
	"runtime.getm":              "a program reads the fields of the runtime's m through it by their offsets, and a .NET thread has none",
	"runtime.chanbuf":           "a .NET channel has no buffer that a program can address",
	"runtime.findObject":        "the .NET collector has no spans to look an address up in",
	"runtime.findfunc":          noFunctionTableReason,
	"runtime.funcline1":         noFunctionTableReason,
	"runtime.funcInfo.entry":    noFunctionTableReason,
	"runtime.srcFunc.name":      noFunctionTableReason,
	"runtime.newInlineUnwinder": "a .NET program has no table of inlined calls; runtime.CallersFrames answers a program counter",

	"runtime.growslice":        noGrownHeaderReason,
	"reflect.growslice":        noGrownHeaderReason,
	"runtime.makemap_small":    "its caller names no type for the map; reflect.MakeMap makes one of a type",
	"runtime.getitab":          "a .NET interface value has no itab",
	"runtime.gopark":           "a program names a goroutine to it by the address of the runtime's g, and a .NET program has none; a channel or a sync.Cond parks one",
	"runtime.goready":          "a program names a goroutine to it by the address of the runtime's g, and a .NET program has none; a channel or a sync.Cond wakes one",
	"runtime.cgocall":          "it calls machine code on a stack of the Go runtime, which a .NET program does not have",
	"runtime.morestack_noctxt": "it grows a stack of the Go runtime from assembly, and a .NET program has none",
	"runtime.overrideWrite":    "what println and a panic print does not pass through the Go runtime's write",
	"runtime.gcWriteBarrier2":  "it is the Go collector's write barrier, called from assembly; the .NET collector has its own",

	"syscall.runtime_BeforeFork":       noForkReason,
	"syscall.runtime_AfterFork":        noForkReason,
	"syscall.runtime_AfterForkInChild": noForkReason,

	"reflect.resolveNameOff": noTypeOffsetReason,
	"reflect.resolveTypeOff": noTypeOffsetReason,
	"reflect.resolveTextOff": noTypeOffsetReason,
	"reflect.rtypeOff":       noTypeOffsetReason,

	"reflect.typesByString":            "a .NET program has no table of its types to look a name up in",
	"net.favoriteAddrFamily":           "its parameters are of net's unexported type sockaddr",
	"net/http.serverHandler.ServeHTTP": "its receiver is of net/http's unexported type serverHandler; http.Server serves a handler",
	"go/types.(*Checker).infer":        "its parameters are of go/types' unexported types",
}

const (
	noGrownHeaderReason   = "it answers the words of a slice header; append and reflect.Value.Grow grow a slice"
	noForkReason          = "a .NET process cannot go on in a child that it forked; os/exec starts a program"
	noFunctionTableReason = "a .NET program has no table of functions to look a program counter up in; runtime.CallersFrames answers it"
	noTypeOffsetReason    = "a .NET type has no offsets into the tables of a Go program"
)

// noMapSlotReason is why no form of the runtime's map assignment has an answer: Go returns the address of the entry.
const noMapSlotReason = "it returns the address of a map's entry, which a .NET map does not have; reflect.Value.SetMapIndex assigns one"

// linknamePullSignature writes the signature of a pull as the inner key of linknamePullBodies: the types alone, a named
// type by its package's path. Two shapes that each module declares under a name of its own are written by what they are:
// a pointer to a struct that begins with the two words of Go's map iterator, its key and its element, is *mapiter, and a
// struct laid out as a slice is sliceheader.
func linknamePullSignature(signature *types.Signature) string {
	tuple := func(vars *types.Tuple) string {
		names := make([]string, vars.Len())

		for i := range names {
			t := vars.At(i).Type()

			if _, _, isIterator := linknameIterWordFields(t); isIterator {
				names[i] = "*mapiter"
			} else if _, _, isHeader := linknameSliceHeaderFields(t); isHeader {
				names[i] = "sliceheader"
			} else if types.Identical(t, types.NewInterfaceType(nil, nil)) {
				names[i] = "any"
			} else {
				names[i] = linknamePullTypeName(t)
			}
		}

		return strings.Join(names, ", ")
	}

	written := "func(" + tuple(signature.Params()) + ")"

	if signature.Variadic() {
		written = "variadic " + written
	}

	switch signature.Results().Len() {
	case 0:
		return written
	case 1:
		return written + " " + tuple(signature.Results())
	}

	return written + " (" + tuple(signature.Results()) + ")"
}

// byteAlias is the word byte in a written type: Go has it for uint8, and a module may write either.
var byteAlias = regexp.MustCompile(`\bbyte\b`)

// linknamePullTypeName writes a type with the paths of its packages, an alias as the type that it names.
func linknamePullTypeName(t types.Type) string {
	switch t := types.Unalias(t).(type) {
	case *types.Pointer:
		return "*" + linknamePullTypeName(t.Elem())
	case *types.Slice:
		return "[]" + linknamePullTypeName(t.Elem())
	}

	t = types.Unalias(t)

	return byteAlias.ReplaceAllString(types.TypeString(t, (*types.Package).Path), "uint8")
}

// varLinknameRefusal is the reason that a module's variable cannot be the variable it pulls, or empty: the target
// has another type, which Go's linker does not look at, or .NET has nothing that reads it.
func (v *Visitor) varLinknameRefusal(name string, pulled types.Type, pkgPath string, docs ...*ast.CommentGroup) string {
	if !currentPackageOutsideGoroot || v.pkg == nil {
		return ""
	}

	targetPkg := packageAmongImports(v.pkg, pkgPath)

	if targetPkg == nil {
		return ""
	}

	pulledName := linknamePullTargetOf(name, docs...)

	if refusal, isRefused := linknamePullRefusals[pulledName]; isRefused {
		return fmt.Sprintf("%s pulls the variable %s through //go:linkname, and go2cs has none for it: %s", name, pulledName, refusal)
	}

	target, isVar := targetPkg.Scope().Lookup(strings.TrimPrefix(pulledName, pkgPath+".")).(*types.Var)

	if !isVar || types.Identical(pulled, target.Type()) {
		return ""
	}

	return fmt.Sprintf("%s pulls the variable %s through //go:linkname as %s, and it is %s",
		name, pulledName, linknamePullTypeName(pulled), linknamePullTypeName(target.Type()))
}

// linknamePullTarget is the target of the two-argument //go:linkname directive that names a declaration, or empty. Go reads
// the directive anywhere in a package's files, and a module may keep its own in a block away from the declarations; the
// standard library writes each above its declaration.
func linknamePullTarget(funcDecl *ast.FuncDecl) string {
	if funcDecl.Name == nil {
		return ""
	}

	return linknamePullTargetOf(funcDecl.Name.Name, funcDecl.Doc)
}

// linknamePullTargetOf is linknamePullTarget for a name and the comments of its declaration.
func linknamePullTargetOf(name string, docs ...*ast.CommentGroup) string {
	for _, doc := range docs {
		if doc == nil {
			continue
		}

		for _, comment := range doc.List {
			if fields := strings.Fields(comment.Text); len(fields) == 3 && fields[0] == "//go:linkname" && fields[1] == name {
				return fields[2]
			}
		}
	}

	if currentPackageOutsideGoroot {
		return linknamePullDirectives[name]
	}

	return ""
}

// funcLinknamePull answers a module's pull that funcLinknameForward did not forward: the forward to its hand-owned body, or
// the reason that there is none. The standard library's own pulls are answered in its corpus.
func (v *Visitor) funcLinknamePull(funcDecl *ast.FuncDecl) (alias string, targetFunc string, reason string, ok bool) {
	target := linknamePullTarget(funcDecl)
	bodies, hasBodies := linknamePullBodies[target]

	if !currentPackageOutsideGoroot || target == "" || v.info == nil {
		return "", "", "", false
	}

	if refusal, isRefused := linknamePullRefusals[target]; isRefused {
		return "", "", fmt.Sprintf("%s pulls %s through //go:linkname, and go2cs has no body for it: %s", funcDecl.Name.Name, target, refusal), true
	}

	funcObj, isFunc := v.info.Defs[funcDecl.Name].(*types.Func)

	if !isFunc {
		return "", "", "", false
	}

	signature := linknamePullSignature(funcObj.Type().(*types.Signature))

	// The target's signature is not the one that this module declares (linknamePullFitsTarget). A row with a bridge leaves
	// such a pull as it was (linknameForwardBridgeShapes).
	if _, isBridge := linknameForwardBridges[target]; !isBridge && linknameForwardTargets[target] {
		return "", "", fmt.Sprintf("%s pulls %s through //go:linkname as %s, and go2cs answers it with another signature", funcDecl.Name.Name, target, signature), true
	}

	if !hasBodies {
		return "", "", "", false
	}

	body, hasBody := bodies[signature]

	if !hasBody {
		return "", "", fmt.Sprintf("%s pulls %s through //go:linkname as %s, and go2cs answers it as %s", funcDecl.Name.Name, target, signature, strings.Join(slices.Sorted(maps.Keys(bodies)), " or ")), true
	}

	dot := strings.LastIndex(body, ".")

	return v.linknameTargetAlias(body[:dot], funcDecl), getSanitizedFunctionName(body[dot+1:]), "", true
}

// linknamePullFitsTarget reports whether a pull may forward to target by its own name: the module declares the signature
// that the target has, where only a whole number may differ in its type, which the forwarder converts. A target that is not
// among the packages of this conversion is not judged, and forwards.
func (v *Visitor) linknamePullFitsTarget(funcDecl *ast.FuncDecl, target string) bool {
	dot := strings.LastIndex(target, ".")

	if !currentPackageOutsideGoroot || dot < 0 || v.info == nil || v.pkg == nil {
		return true
	}

	pullObj, isFunc := v.info.Defs[funcDecl.Name].(*types.Func)

	if !isFunc {
		return true
	}

	targetPkg := packageAmongImports(v.pkg, target[:dot])

	if targetPkg == nil {
		return true
	}

	targetObj, isFunc := targetPkg.Scope().Lookup(target[dot+1:]).(*types.Func)

	if !isFunc {
		return true
	}

	pull, own := pullObj.Type().(*types.Signature), targetObj.Type().(*types.Signature)

	fits := func(pulled *types.Tuple, owned *types.Tuple) bool {
		if pulled.Len() != owned.Len() {
			return false
		}

		for i := range pulled.Len() {
			pulledType, ownedType := pulled.At(i).Type(), owned.At(i).Type()

			if !types.Identical(pulledType, ownedType) && !(v.isUintptrBridgeable(pulledType) && v.isUintptrBridgeable(ownedType)) {
				return false
			}
		}

		return true
	}

	return pull.Variadic() == own.Variadic() && fits(pull.Params(), own.Params()) && fits(pull.Results(), own.Results())
}

// packageAmongImports finds the package of the given path among pkg's imports and theirs, or answers nil.
func packageAmongImports(pkg *types.Package, path string) *types.Package {
	seen := map[*types.Package]bool{pkg: true}

	for queue := []*types.Package{pkg}; len(queue) > 0; queue = queue[1:] {
		for _, imported := range queue[0].Imports() {
			if imported.Path() == path {
				return imported
			}

			if !seen[imported] {
				seen[imported] = true
				queue = append(queue, imported)
			}
		}
	}

	return nil
}
