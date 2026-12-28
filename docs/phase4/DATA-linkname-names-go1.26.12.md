# The names of Go's standard library that published modules reach with `//go:linkname` (Go 1.26.12)

Go's source says of a name that a well-known module pulls it ("Notable members of the hall of shame include"), and keeps it for that
reason. These are all such names at Go 1.26.12, with modules that the comment names and that were found to pull it, and what a
converted module gets. A module declares the function or variable without a body, with a directive over it:

```go
//go:linkname cheaprandn runtime.cheaprandn
func cheaprandn(n uint32) uint32
```

"As in Go" was read beside `go run` on linux/amd64 on 2026-12-28, each name in a package of its own, with the signature its best-known
user declares. The behavioral row `LinknameWellKnownNames` calls them, and the converter's `linknamePulls.go` and `visitFuncDecl.go` hold the lists.
Three names exist only on macOS and were not run there. A name that panics harms only a program that calls it.

| Name | Pulled by | In a converted module |
|---|---|---|
| `bytes.Repeat` | quant1x/num | as in Go |
| `crypto/tls.aeadAESGCMTLS13` | quic-go/quic-go, slackhq/nebula, v2ray-core/v5 and 1 more | as in Go |
| `crypto/tls.cipherSuitesTLS13` | quic-go/quic-go, sagernet/quic-go | panics with the reason: the module declares another type for it |
| `crypto/tls.defaultCipherSuitesTLS13` | quic-go/quic-go, sagernet/quic-go | as in Go |
| `crypto/tls.defaultCipherSuitesTLS13NoAES` | quic-go/quic-go, sagernet/quic-go | as in Go |
| `crypto/tls.errNoCertificates` | xtls/xray-core | as in Go |
| `crypto/x509.systemRoots` | breml/rootcerts | as in Go |
| `database/sql.convertAssign` | ariga.io/entcache | as in Go |
| `database/sql.drivers` | instana/go-sensor | as in Go |
| `debug/buildinfo.errNotGoExe` | quay/claircore | as in Go |
| `go/build.defaultReleaseTags` | gopherjs/gopherjs | as in Go |
| `go/build.defaultToolTags` | gopherjs/gopherjs | as in Go |
| `go/build.parseFileHeader` | bazelbuild/bazel-gazelle | as in Go |
| `go/build.readComments` | bazelbuild/bazel-gazelle | as in Go |
| `go/types.(*Checker).infer` | goplus/gox | panics with the reason: its parameters are of go/types' unexported types |
| `internal/cpu.sysctlEnabled` | bytedance/gopkg, songzhibin97/gkit | forwards; macOS only, not run |
| `internal/poll.IsPollDescriptor` | opencontainers/runc | as in Go |
| `math.Float32bits` | quant1x/num | as in Go |
| `math/big.addMulVVW` | remyoudompheng/bigfft | as in Go |
| `math/big.addVV` | remyoudompheng/bigfft | as in Go; with a `Word` of the module's own it panics and says both signatures |
| `math/big.addVW` | remyoudompheng/bigfft | as in Go |
| `math/big.mulAddVWW` | remyoudompheng/bigfft | as in Go |
| `math/big.shlVU` | remyoudompheng/bigfft | as in Go |
| `math/big.subVV` | remyoudompheng/bigfft | as in Go |
| `math/big.subVW` | remyoudompheng/bigfft | as in Go |
| `net.defaultNS` | hydrapp/hydrapp, mtibben/androiddnsfix | as in Go |
| `net.favoriteAddrFamily` | metacubex/tfo-go, sagernet/tfo-go | panics with the reason: its parameters are of net's unexported type sockaddr |
| `net.ipToSockaddr` | metacubex/tfo-go, sagernet/tfo-go | as in Go |
| `net.isDomainName` | sagernet/sing | as in Go |
| `net.listenerBacklog` | metacubex/tfo-go | as in Go |
| `net.loopbackIP` | metacubex/tfo-go, sagernet/tfo-go | as in Go |
| `net/http.(*Transport).RoundTrip` | erda-project/erda-infra | as in Go |
| `net/http.cloneMultipartFileHeader` | no public module found | as in Go |
| `net/http.cloneMultipartForm` | no public module found | as in Go |
| `net/http.cloneOrMakeHeader` | no public module found | as in Go |
| `net/http.cloneTLSConfig` | no public module found | as in Go |
| `net/http.cloneURL` | no public module found | as in Go |
| `net/http.cloneURLValues` | no public module found | as in Go |
| `net/http.parseBasicAuth` | sagernet/sing | as in Go |
| `net/http.readRequest` | sagernet/sing, v2ray-core/v4, v2ray-core/v5 and 1 more | as in Go |
| `net/http.serverHandler.ServeHTTP` | erda-project/erda-infra | panics with the reason: its receiver is of net/http's unexported type serverHandler; http.Server serves a handler |
| `net/url.(*URL).setPath` | sagernet/sing | as in Go |
| `reflect.add` | pinpoint-apm/pinpoint-go-agent, vmware/govmomi | as in Go |
| `reflect.addReflectOff` | goplus/reflectx | as in Go |
| `reflect.growslice` | cloudwego/dynamicgo | panics with the reason: it answers the words of a slice header; append and reflect.Value.Grow grow a slice |
| `reflect.ifaceE2I` | modern-go/reflect2, v2pro/plz | as in Go |
| `reflect.makemap` | !romi!chan/protobuf, segmentio/encoding, bytedance/sonic and 2 more | as in Go |
| `reflect.mapaccess` | modern-go/reflect2, v2pro/plz | as in Go |
| `reflect.mapassign` | modern-go/reflect2, v2pro/plz | as in Go |
| `reflect.mapassign0` | no public module found | as in Go |
| `reflect.mapiterelem` | v1/gonum | as in Go |
| `reflect.mapiterinit` | modern-go/reflect2, v2pro/plz, w!i2!l/jettison | as in Go |
| `reflect.mapiterkey` | v1/gonum | as in Go |
| `reflect.mapiternext` | modern-go/reflect2, v1/gonum, v2pro/plz and 1 more | as in Go |
| `reflect.maplen` | bytedance/sonic, w!i2!l/jettison | as in Go |
| `reflect.resolveNameOff` | gomonkey/v2, goplus/reflectx | panics with the reason: a .NET type has no offsets into the tables of a Go program |
| `reflect.resolveTextOff` | gomonkey/v2, goplus/reflectx | panics with the reason: a .NET type has no offsets into the tables of a Go program |
| `reflect.resolveTypeOff` | goplus/reflectx, modern-go/reflect2, timandy/routine and 1 more | panics with the reason: a .NET type has no offsets into the tables of a Go program |
| `reflect.rtypeOff` | goplus/reflectx | panics with the reason: a .NET type has no offsets into the tables of a Go program |
| `reflect.toType` | goccy/go-reflect, goplus/reflectx, sohaha/zlsgo | as in Go |
| `reflect.typedmemclr` | go/codec | as in Go |
| `reflect.typedmemmove` | goplus/reflectx, modern-go/reflect2, v2pro/plz and 1 more | as in Go |
| `reflect.typedslicecopy` | !romi!chan/protobuf, modern-go/reflect2, v2pro/plz and 2 more | as in Go |
| `reflect.typelinks` | goplus/reflectx, pinpoint-apm/pinpoint-go-agent, timandy/routine and 3 more | as in Go |
| `reflect.typesByString` | aristanetworks/goarista, goplus/reflectx | panics with the reason: a .NET program has no table of its types to look a name up in |
| `reflect.unsafe_New` | goplus/reflectx, modern-go/reflect2, v2pro/plz | as in Go |
| `reflect.unsafe_NewArray` | goplus/reflectx, modern-go/reflect2, segmentio/encoding and 2 more | as in Go |
| `runtime.FuncForPC` | no public module found | as in Go |
| `runtime._cgo_setenv` | ebitengine/purego | as in Go |
| `runtime._cgo_unsetenv` | ebitengine/purego | as in Go |
| `runtime.add` | no public module found | as in Go |
| `runtime.atomicwb` | bytedance/gopkg, songzhibin97/gkit | as in Go |
| `runtime.callers` | phuslu/log | as in Go |
| `runtime.cgocall` | ebitengine/purego | panics with the reason: it calls machine code on a stack of the Go runtime, which a .NET program does not have |
| `runtime.chanbuf` | fjl/memsize | panics with the reason: a .NET channel has no buffer that a program can address |
| `runtime.cheaprand` | bytedance/gopkg | as in Go |
| `runtime.cheaprand64` | no public module found | as in Go |
| `runtime.cheaprandn` | phuslu/log | as in Go |
| `runtime.checkptrBase` | bytedance/sonic | panics with the reason: the .NET collector does not say where the object that holds an address begins |
| `runtime.cmpstring` | zhaochuninhefei/gmgo, bytedance/gopkg, songzhibin97/gkit | as in Go |
| `runtime.convT64` | bytedance/sonic | as in Go |
| `runtime.convTslice` | bytedance/sonic | as in Go |
| `runtime.convTstring` | bytedance/sonic | as in Go |
| `runtime.cputicks` | dgraph-io/ristretto, outcaste-io/ristretto | as in Go |
| `runtime.entersyscall` | gvisor.dev/gvisor | as in Go |
| `runtime.entersyscallblock` | gvisor.dev/gvisor, sagernet/gvisor | as in Go |
| `runtime.exitsyscall` | gvisor.dev/gvisor, sagernet/gvisor | as in Go |
| `runtime.findObject` | bytedance/sonic | panics with the reason: the .NET collector has no spans to look an address up in |
| `runtime.findfunc` | phuslu/log | panics with the reason: a .NET program has no table of functions to look a program counter up in; runtime.CallersFrames answers it |
| `runtime.funcline1` | phuslu/log | panics with the reason: a .NET program has no table of functions to look a program counter up in; runtime.CallersFrames answers it |
| `runtime.gcWriteBarrier2` | bytedance/sonic | panics with the reason: it is the Go collector's write barrier, called from assembly; the .NET collector has its own |
| `runtime.getitab` | bytedance/sonic | panics with the reason: a .NET interface value has no itab |
| `runtime.getm` | phuslu/log | panics with the reason: a program reads the fields of the runtime's m through it by their offsets, and a .NET thread has none |
| `runtime.goarm` | no public module found | as in Go |
| `runtime.gopark` | gvisor.dev/gvisor, sagernet/gvisor | panics with the reason: a program names a goroutine to it by the address of the runtime's g, and a .NET program has none; a channel or a sync.Cond parks one |
| `runtime.goready` | gvisor.dev/gvisor, sagernet/gvisor | panics with the reason: a program names a goroutine to it by the address of the runtime's g, and a .NET program has none; a channel or a sync.Cond wakes one |
| `runtime.goyield` | gvisor.dev/gvisor, sagernet/gvisor | as in Go |
| `runtime.growslice` | bytedance/sonic, chenzhuoyu/iasm, cloudwego/dynamicgo and 1 more | panics with the reason: it answers the words of a slice header; append and reflect.Value.Grow grow a slice |
| `runtime.iscgo` | ebitengine/purego | as in Go |
| `runtime.makemap` | go/codec | as in Go |
| `runtime.makemap_small` | bytedance/sonic | panics with the reason: its caller names no type for the map; reflect.MakeMap makes one of a type |
| `runtime.makeslice` | bytedance/sonic | as in Go |
| `runtime.mallocgc` | bytedance/gopkg, cockroachdb/cockroach, cockroachdb/pebble and 3 more | as in Go |
| `runtime.mapaccess2` | go/codec | as in Go |
| `runtime.mapaccess2_fast32` | go/codec | as in Go |
| `runtime.mapaccess2_fast64` | go/codec | as in Go |
| `runtime.mapaccess2_faststr` | go/codec | as in Go |
| `runtime.mapassign` | !romi!chan/protobuf, segmentio/encoding, bytedance/sonic and 1 more | panics with the reason: it returns the address of a map's entry, which a .NET map does not have; reflect.Value.SetMapIndex assigns one |
| `runtime.mapassign_fast32` | bytedance/sonic, go/codec | panics with the reason: it returns the address of a map's entry, which a .NET map does not have; reflect.Value.SetMapIndex assigns one |
| `runtime.mapassign_fast32ptr` | go/codec | panics with the reason: it returns the address of a map's entry, which a .NET map does not have; reflect.Value.SetMapIndex assigns one |
| `runtime.mapassign_fast64` | bytedance/sonic, go/codec | panics with the reason: it returns the address of a map's entry, which a .NET map does not have; reflect.Value.SetMapIndex assigns one |
| `runtime.mapassign_fast64ptr` | bytedance/sonic, go/codec | panics with the reason: it returns the address of a map's entry, which a .NET map does not have; reflect.Value.SetMapIndex assigns one |
| `runtime.mapassign_faststr` | bytedance/sonic, go/codec | panics with the reason: it returns the address of a map's entry, which a .NET map does not have; reflect.Value.SetMapIndex assigns one |
| `runtime.mapdelete` | no public module found | as in Go |
| `runtime.mapiterinit` | !romi!chan/protobuf, segmentio/encoding, bytedance/sonic and 3 more | as in Go |
| `runtime.mapiternext` | !romi!chan/protobuf, segmentio/encoding, bytedance/sonic and 1 more | as in Go |
| `runtime.memclrHasPointers` | bytedance/sonic | right for memory without pointers; over strings or pointers it stops and names the pointer |
| `runtime.memclrNoHeapPointers` | bytedance/sonic, chenzhuoyu/iasm, dgraph-io/ristretto and 1 more | as in Go |
| `runtime.memequal` | zhaochuninhefei/gmgo, bytedance/sonic | as in Go |
| `runtime.memhash` | aacfactory/fns, dgraph-io/ristretto, minio/simdjson-go and 4 more | as in Go |
| `runtime.memmove` | bytedance/sonic, cloudwego/dynamicgo, gvisor.dev/gvisor and 2 more | as in Go |
| `runtime.morestack_noctxt` | no public module found | panics with the reason: it grows a stack of the Go runtime from assembly, and a .NET program has none |
| `runtime.newInlineUnwinder` | phuslu/log | panics with the reason: a .NET program has no table of inlined calls; runtime.CallersFrames answers a program counter |
| `runtime.newarray` | !romi!chan/protobuf, segmentio/encoding, bytedance/sonic and 1 more | as in Go |
| `runtime.nilinterhash` | no public module found | as in Go |
| `runtime.noescape` | bytedance/gopkg, songzhibin97/gkit, xsync/v3 | as in Go |
| `runtime.overrideWrite` | wireguard/windows | panics with the reason: what println and a panic print does not pass through the Go runtime's write |
| `runtime.procPin` | bytedance/gopkg, sohaha/zlsgo, songzhibin97/gkit and 1 more | as in Go |
| `runtime.procUnpin` | bytedance/gopkg, sohaha/zlsgo, songzhibin97/gkit and 1 more | as in Go |
| `runtime.procyield` | golang.zx2c4.com/wireguard, sagernet/sing-tun, slackhq/nebula and 1 more | as in Go |
| `runtime.set_crosscall2` | ebitengine/purego | as in Go |
| `runtime.strhash` | cloudwego/dynamicgo, go-tagexpr/v2, bytedance/sonic and 1 more | as in Go |
| `runtime.stringHash` | k14s/starlark-go | as in Go |
| `runtime.throw` | bytedance/sonic, cockroachdb/pebble, dgraph-io/ristretto and 3 more | as in Go |
| `runtime.typedmemmove` | !romi!chan/protobuf, segmentio/encoding | as in Go |
| `runtime.typedslicecopy` | segmentio/encoding | as in Go |
| `runtime.typehash` | xsync/v3 | as in Go |
| `runtime.wakep` | gvisor.dev/gvisor, sagernet/gvisor | as in Go |
| `runtime.walltime` | quant1x/gox | has a body; macOS only, not run |
| `runtime.writeBarrier` | bytedance/sonic | panics with the reason: the module declares another type for it |
| `runtime.zeroVal` | goplus/reflectx, go/codec | as in Go |
| `runtime/pprof.readProfile` | no public module found | as in Go |
| `runtime/pprof.runtime_FrameStartLine` | pyroscope-go/godeltaprof | as in Go |
| `runtime/pprof.runtime_FrameSymbolName` | pyroscope-go/godeltaprof | as in Go |
| `runtime/pprof.runtime_cyclesPerSecond` | pyroscope-go/godeltaprof, pyroscope-io/godeltaprof | as in Go |
| `runtime/pprof.runtime_expandFinalInlineFrame` | pyroscope-go/godeltaprof, pyroscope-io/godeltaprof | as in Go |
| `runtime/pprof.runtime_getProfLabel` | timandy/routine | as in Go |
| `runtime/pprof.runtime_setProfLabel` | timandy/routine | as in Go |
| `sync.poolCleanup` | bytedance/gopkg, songzhibin97/gkit, sagernet/sing | as in Go |
| `sync.runtime_Semacquire` | gopherjs/gopherjs, gvisor.dev/gvisor, sagernet/gvisor | as in Go |
| `sync.runtime_Semrelease` | gopherjs/gopherjs, gvisor.dev/gvisor, sagernet/gvisor | as in Go |
| `sync.runtime_canSpin` | gvisor.dev/gvisor, sagernet/gvisor | as in Go |
| `sync.runtime_doSpin` | gvisor.dev/gvisor, sagernet/gvisor | as in Go |
| `sync.runtime_registerPoolCleanup` | bytedance/gopkg, songzhibin97/gkit, sagernet/sing | as in Go |
| `syscall.mmap` | no public module found | as in Go |
| `syscall.runtime_AfterFork` | gvisor.dev/gvisor | panics with the reason: a .NET process cannot go on in a child that it forked; os/exec starts a program |
| `syscall.runtime_AfterForkInChild` | gvisor.dev/gvisor | panics with the reason: a .NET process cannot go on in a child that it forked; os/exec starts a program |
| `syscall.runtime_BeforeFork` | gvisor.dev/gvisor | panics with the reason: a .NET process cannot go on in a child that it forked; os/exec starts a program |
| `syscall.syscall6` | tetratelabs/wazero | forwards; macOS only, not run |
| `time.nextStdChunk` | no public module found | as in Go |
| `time.now` | limiter/v3, phuslu/log, quant1x/gox and 1 more | as in Go |
