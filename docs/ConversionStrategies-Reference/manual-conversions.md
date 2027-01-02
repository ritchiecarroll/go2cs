# Manually-Converted Declarations

[Reference index](README.md) · [Summary of this topic](../ConversionStrategies.md#manually-converted-declarations)

Some Go declarations cannot be faithfully auto-converted because their semantics depend on hiding a managed pointer inside an integer. The canonical family is runtime's `guintptr`/`puintptr`/`muintptr` (`type guintptr uintptr` holding a `*g` the Go GC must not see): the CLR has the *opposite* constraint — a managed reference stored as a number is invisible to the .NET GC, so the referent can be collected or moved and the number is garbage. The managed conversion stores the `ж<T>` box **directly** and the numeric form never exists (model precedent: `core/sync/atomic`'s hand-rewritten `Pointer<T>`).

Two mechanisms deliver this, chosen by granularity:

* **Whole-file** (pre-existing): a hand-finished file marked `[module: GoManualConversion]` is never overwritten by the converter when it exists in place (`containsManualConversionMarker`), and is restored over auto output by the overlay on fresh (unseeded) reconversions. Right when the whole file is hand-owned (sync/atomic `type.cs`). The marked file's Go source is NOT dropped from conversion<!-- history: 2026-07-17 fix -->: it is still analyzed and visited with its package — its anonymous-struct lifts, package-var registrations, and other package-wide state must keep feeding the package's sibling files, or those emit corrupted (raw Go `struct{…}` text in selectors, package-var assignments re-declared as shadowing locals) — with emission redirected to a non-compiled `<name>.cs.auto` review sibling. Guarded by the `ManualConversionSiblingState` behavioral test.
* **Type-level** (`go2cs/manualTypeOperations.go`): the `manualConversionTypes`/`manualConversionFuncs` registry (keyed by package path and raw Go names) makes the converter skip emitting the listed **type declarations**, every **method on those types**, listed **adjacent free functions** (`setGNoWB`), and **`GoImplicitConv` assembly attributes** referencing the types — each replaced by a marker comment pointing at the package's `*_impl.cs`. Right when the types live in a large file (runtime2.go) that must otherwise keep receiving converter improvements. Each `manualConversionFuncs` entry also carries a **platform scope** — see *Hand-owns have a platform* below.

The hand implementation (`src/core/<pkg>/<file>_impl.cs`, e.g. `core/runtime/runtime2_impl.cs`) declares the same type/extension surface the auto call sites bind: value-receiver methods as `this T` extensions, pointer-receiver methods as `this ref T`, and the conversion operators call sites need. For the guintptr family that surface is: `.ptr()` returns the stored box, `.set()` stores it, `.cas()` is a real `Interlocked.CompareExchange` on the reference slot (the Go original's `atomic.Casuintptr` maps to a throwing asm stub — the managed model makes it *work*), `== 0`/`= 0` bind zero-comparison/nil operators, and numeric escapes are deliberate and loud: converting a non-zero integer **panics** (a number can never faithfully become a managed reference), and converting *to* a number (print/`hex` diagnostics) yields a stable object-identity hash — an opaque token, never an address.

One call-site emission cooperates (`convCallExpr.go`): a conversion **to** a manual type from an `unsafe.Pointer` — `guintptr(unsafe.Pointer(newg))` — unwraps the inner conversion and emits the referent-preserving ctor form `new Δguintptr(newg)` instead of the numeric cast chain `(Δguintptr)(uintptr)new @unsafe.Pointer(newg)`, which would lose the referent at the `(uintptr)` hop.

A package-level var can be displaced the same way, through the registry's `manualConversionVars`. A var whose
declaration is hand-owned (declared in a `[module: GoManualConversion]` file, or displaced there) is always built
eagerly, and so is every var whose initializer reads it: the converter gives a var a lazy `[GoLazy]` holder only
when it emits the declaration itself.
<!-- src/go2cs/manualTypeOperations.go:169 `var manualConversionVars = map[string]map[string]goosScope{`;
     the eager rule: commit bf3033b816 (collectHandOwnedDecls, packageHandOwnedVars), guards
     TestLazyPackageVarLeavesHandOwnedEager and TestLazyPackageVarLeavesManualVarEager
     (src/go2cs/lazyPackageVar_test.go). -->

A package-level **const** can be displaced too, through `manualConversionConsts`, when the converted program must
compute at run time what Go's toolchain fixes per build. Its first members are darwin's `runtime.GOARCH` and
`internal/buildcfg`'s `defaultGOARCH` (Go's `const defaultGOARCH = runtime.GOARCH`). The darwin flavour is converted
once, for `darwin/amd64`, and serves Intel and Apple-silicon Macs, so `runtime/darwin-amd64/goarch_darwin_impl.cs` reads the
process architecture: `runtime.GOARCH` is `arm64` on Apple silicon, as in Go's own binary there. **The asymmetry is
deliberate and visible:** only `runtime.GOARCH` moves. `internal/goarch` (`GOARCH`, `IsAmd64`, `IsArm64`,
`ArchFamily`), the files Go selected for `darwin/amd64`, and every constant folded at conversion keep `amd64`, so they
stay coherent with each other. A reader of the converted runtime will see `GOARCH` read `arm64` beside
`goarch.GOARCH` reading `amd64` on the same Mac. Each runtime branch on `GOARCH` was checked and reads correctly at
arm64. The windows flavour does the same (`runtime/windows/goarch_windows_impl.cs`), for Windows on Arm, by its own
census. The linux flavours keep the converted const: a linux process runs the flavour converted for its own architecture
(`runtime/linux-amd64/` or `runtime/linux-arm64/`), whose syscall numbers and struct layouts are that architecture's.
<!-- 2026-11-15 (user-facing docs audit, seat 3b): was "its syscall numbers and struct layouts are linux/amd64's, so it cannot
     run on linux/arm64 whatever GOARCH says, and needs a flavour of its own"; the linux/arm64 flavour exists
     (src/core/runtime/linux-arm64/extern.cs:375 `GOARCHᵇ = "arm64"`). -->
<!-- src/go2cs/manualTypeOperations.go `var manualConversionConsts`; the placeholder is visitValueSpec.go's
     constPlaceholderFormat. Guards: TestAManualConstIsDisplacedOnlyOnItsTarget (the emission, per target) and
     TestManualConversionConstsAreDisplacedAndDeclared (the committed corpus), src/go2cs/manualConversionVars_test.go.
     The census of record: docs/phase4/DESIGN-comparator-arms.md §5, layer 2 (categories A-D), plus census E, consts
     folded from runtime.GOARCH, which found defaultGOARCH (G, 2026-11-09). -->

**The runtime lock/note model (`core/runtime/lock_managed_impl.cs`).** Go's `mutex.key` is a tagged atomic slot — 0 unlocked, `locked` (1) held, or an `*m` `address|locked` heading a waiter chain through `m.nextwaitm`, parked on OS semaphores. The managed model hand-owns `mutexContended`/`lock2`/`unlock2`/`notewakeup`/`notesleep`/`notetsleep_internal` (via the same registry; thin wrappers and consts stay auto) and keeps the **same key protocol restricted to `{0, keyLocked}`**: the mutex is an `Interlocked` spinlock on the real `key` storage with `SpinWait` escalation standing in for the spin→yield→park ladder; the note is a signaled/clear latch (double-wakeup throw preserved; timeout at millisecond granularity). Deliberately not modeled, documented in place: the waiter queue (fairness), lock profiling, and the `m.locks`/preempt bookkeeping. `getg()` has since been realized (a thread-static g/m pair minted per goroutine, `runtime/stubs_impl.cs`), but the bookkeeping has not yet been returned to these bodies.

Go actually has **two** flavors of that protocol and picks one per GOOS: `lock_sema.go` (windows, darwin, plan9, aix …) parks on OS semaphores as described above, and `lock_futex.go` (linux, freebsd, dragonfly) uses a `{0,1,2}` slot and parks on a futex. Neither primitive survives conversion, so both collapse onto the identical managed answer — which is why the core above is **one flat, platform-neutral file** and not a copy per flavor. What genuinely differs is a single signature: `notetsleep_internal` is `(n, ns, gp, deadline)` in `lock_sema.go` and `(n, ns)` in `lock_futex.go`. Each flavor keeps only that declaration, four lines delegating to the shared `noteSleepDeadline`, in `runtime/{windows,darwin}/lock_sema_impl.cs` and `runtime/linux/lock_futex_impl.cs`. `keyLocked` is the managed spelling of the value Go calls `locked` on one flavor and `mutex_locked` on the other — both 1, and neither name is declared on the other flavor's platforms.

## The managed netpoller — the ten `runtime_poll*` contracts on .NET's completion machinery

**The fifth and deepest application of the managed-API-boundary pattern, and the one the sockaddr entry above predicted.** `internal/poll` declares **ten** bodyless `//go:linkname` entry points into the runtime's network poller (`fd_poll_runtime.cs:18–37`). The converter emits each as a bodyless `partial`, the `PartialStubGenerator` fills them with throwing stubs, and the first pollable `FD.Init` — which is *every socket the `net` package creates* — died in `serverInit.Do(runtime_pollServerInit)`. The Windows `os` asks far less: it passes `pollable: false` for every file, pipe and console it opens itself, and asks only for a handle already in overlapped mode (`newFile`'s `nonBlocking`, `os/windows/file_windows.cs:137`), so on its ordinary paths `runtimeCtx == 0` short-circuits every pd call.

**Why the counterparts could not simply be wired.** They exist — `runtime/netpoll.cs:217` carries `poll_runtime_pollServerInit` with its linkname comment intact, and all nine others sit beside it — but the SHALLOW wall (`netpollinit` → `stdcall4(_CreateIoCompletionPort, …)` → `asmstdcall`, a stub) is not the real one. Behind it the bodies consume runtime mutexes with lock-rank bookkeeping, `pollcache` over `persistentalloc`, the runtime timer engine, `gopark` with a commit callback, `goready`, and g-pointer CAS protocols — every one an organ of the Go scheduler. The decisive fact is that Go's poller is only **half** an API: the other half (`netpoll(delta)`, `netpollBreak`, `netpollready`) is called by the scheduler itself from `findrunnable` and sysmon. Under go2cs nothing would ever pump it, so a perfectly-wired conversion would initialize an IOCP and then **block forever** — the thread Go dedicates to draining it IS the scheduler. The ten-contract boundary is the only cut through this subsystem that does not drag a scheduler across; `runtime/netpoll.cs` and `runtime/windows/netpoll_windows.cs` stay converted and **dead**, with zero runtime edits.

**The shape.** `internal/poll/windows/runtime_netpoll_impl.cs` (per-GOOS folder, riding the existing `$(GoTargetOS)/*.cs` glob — **no csproj change**) supplies the ten bodies over a `ManagedPollDesc`: one Monitor, a sticky `closing`, and per mode a `ready` flag, a sticky `expired` flag, a generation counter and a golib `GoTimer`. Four decisions are worth cribbing:

- **One Monitor, not Go's lock-free `rg`/`wg` CAS protocol.** Go splits `pollDesc` state across atomics because `netpollcheckerr` runs where the pd lock cannot be taken and `netpollblock` parks through `gopark`'s publication protocol. Neither constraint survives the boundary — every managed caller is an ordinary blocked thread — and the single-waiter-per-mode contract (*"pollDesc can hold only a single waiting goroutine for each mode"*, enforced above by `fdMutex`) bounds contention to one reader + one writer + one timer callback. The CAS choreography would be emulation of a mechanism whose reason evaporated, the same reduction `runtime_sema_impl.cs` made for the runtime semaphore.
- **Completion delivery is `ThreadPoolBoundHandle` — the CLR's own IOCP**, so there is no poller thread of ours, no shutdown story, and no raw-address routing table. `isPollServerDescriptor` therefore answers **false** for every fd: there is no exposed poll-server descriptor, and its only consumer is the test-only `IsPollDescriptor`. Every handle but a socket is associated at `pollOpen`, as Go's `netpollopen` associates it, so an OS refusal (a second handle to one pipe object, under a shell's `2>&1`) returns Go's errno there (`syscall.GoAssociateAtOpen`). A **socket** is associated **lazily, at the first submit** — not at `pollOpen` — and that placement is load-bearing rather than incidental. Go's poller *rejects* completions it does not own (`pollOperationFromOverlappedEntry` compares the completion key against the `pollDesc` recorded in the operation and drops a mismatch, go.dev/issue/58870); `ThreadPoolBoundHandle` has no equivalent, because its callback resolves state *from* the `NativeOverlapped` it allocated, so a foreign overlapped is **misread rather than ignored**. Binding at open would make every pollable socket eligible for that, and `internal/poll` has a live producer: `FD.WSAIoctl` bypasses `execIO` and hands the kernel the *caller's* `syscall.Overlapped` — which, being an all-scalar struct in a standard box, genuinely pins and genuinely reaches the kernel. Binding at first submit removes the hazard structurally: a socket that only ever sees foreign overlapped IO is never associated at all. (Both production `FD.WSAIoctl` callers pass a `nil` overlapped, so no corpus path mixes the two on one socket.)
- **The load-bearing separation is wake-vs-readiness.** A completion sets `ready` and pulses; a deadline firing and `pollUnblock` pulse **without** setting it. Go encodes this as `pdReady`-vs-`pdNil`-wake, and it is what makes `waitCanceled`'s ignore-errors loop correct — that loop waits for a COMPLETION specifically, ignoring the very timeout that woke its caller. Readiness is also consumed *before* either error check, so a completion that raced the deadline is still delivered.
- **Deadlines are `GoTimer` + sticky flags + generations, not `CancellationToken`.** A CTS models a one-shot cancellation of a linked operation; a Go deadline is per-MODE, STICKY across future operations until re-set, REPLACEABLE while an op is in flight, and NON-ABANDONING (the timed-out op must still be cancelled *and harvested* by the same caller). Modeling all four with tokens reconstructs the flags+timer state machine anyway. The generation check is **not** optional hardening: `GoTimer.Stop` does not wait for a callback the timer service has already taken (Go's `t.stop()` does not either), so without it a cleared deadline can be expired by the callback of the deadline it replaced.

**The listener lifecycle is guarded on its own** — contracts 1 (`pollServerInit`), 2 (`pollOpen`), 8 (`pollUnblock`), 3 (`pollClose`), plus a `pollSetDeadline` smoke — with **zero data flow**, by the `NetListenSmoke` behavioral **output** test, which prints kernel-derived values rather than checking for absence of a fault (an ephemeral port was assigned, two live listeners differ, and, the strongest line, the port a closed listener released can be re-bound — only true if `pollClose` released the registration before `internal/poll` closed the socket; port numbers themselves are never printed, so the output is host-independent). The data path is the overlapped SUBMIT seam, below.<!-- Full design, and the eight resolved open questions: [`docs/phase4/DESIGN-netpoll-managed-poller.md`](../phase4/DESIGN-netpoll-managed-poller.md) (internal record, unlinked 2026-10-26, OQ-1). -->
<!-- history: landed in stages, S1 the listener lifecycle and S2 the overlapped SUBMIT seam; the design record holds
     the staging. -->

## The overlapped SUBMIT seam — a per-operation record owning native lifetime, and a golib rendezvous

Making `pollWait` wake up is half the netpoller arc. The other half is that the overlapped submissions `execIO` issues must actually reach the kernel and complete into memory the managed side can read — and three separate walls stand in the way. The hand-owns are `syscall/windows/zsyscall_windows_wsa_impl.cs` (`WSARecv`, `WSASend`, `AcceptEx`, `GetAcceptExSockaddrs`, `CancelIoEx`, `LoadConnectEx`; `ConnectEx` extended in `syscall_windows_impl.cs`) and `internal/syscall/windows/windows/zsyscall_windows_wsa_impl.cs` (`WSAGetOverlappedResult`), all displaced through `manualConversionFuncs`.

- **The native-layout wall, with async's twist.** `syscall.WSABuf` is `{uint32 Len; ж<byte> Buf}` — a managed reference where native `WSABUF` wants a `CHAR*` — so it takes the established blittable-mirror remedy. What async adds is that the mirror cannot be *a local at the call site*: the kernel retains the OVERLAPPED and the buffer pointers until COMPLETION, which is unbounded. `&o.o` is an interior field inside a reference-bearing container, which `ж.cs` states plainly it cannot hold still ("is left exactly as it was — a transient address") — the pipe-EOF defect with an unbounded window. And the OVERLAPPED doubles as the operation's kernel-side IDENTITY: `execIO` names the same `&o.o` at three call sites (submit, `CancelIoEx`, `WSAGetOverlappedResult`) and cancellation matches BY ADDRESS, so a fresh native copy per call would break cancellation outright.
- **The remedy is a per-operation RECORD keyed by `ж<Overlapped>`**, owning the `PreAllocatedOverlapped`/`NativeOverlapped`, the native `WSABUF` array or `AcceptEx` staging block, and — crucially — the `ж<byte>` **boxes** whose `GCHandle`s pin the caller's buffers (holding the address is not enough; the pin dies with the box). The key works because `ж<T>` equality for a struct-field reference is *(resolved source pointer, field identity)* and `SameSource` resolves an `of()` chain **recursively**, so both the three call sites of one `execIO` *and* two separate `FD.Read` calls on one FD resolve to ONE record. The bound worth carrying: equality is SOURCE-POINTER identity, so a future call site that re-BOXED the operation would silently mint a second record.
- **The overlapped is freed at the NEXT submit, never in the completion callback.** `execIO` harvests *after* its wait returns, and `WSAGetOverlappedResult` reads `Internal`/`InternalHigh` out of the very block the kernel wrote. Free-then-allocate at each rearm is also what `PreAllocatedOverlapped` requires (one outstanding allocation) and what covers `skipSyncNotif`, where a synchronously successful submit posts no packet and no callback ever runs.
- **The reference graph forces a PUSH through golib** (`core/golib/GoAsyncIO.cs`). `internal/poll` references `syscall`, so a completion callback cannot call back into the poller, and Go's own trick — reading the enclosing `operation` back out of the OVERLAPPED — is impossible because a `ж<T>` field reference does not expose the object it was taken from. The rendezvous is deliberately platform-neutral: a descriptor keys a readiness sink `Action<nint mode>`, plus opaque per-descriptor and per-operation state slots, plus one property (`IGoAsyncOperation.NativeAddress`) for the package that harvests. **Create-exactly-once must not be a bare `ConcurrentDictionary.GetOrAdd`** — its factory runs on several threads and one result is kept, which here means orphaned native allocations and, worse, one socket associated with a completion port twice; `Lazy<T>` with `ExecutionAndPublication` is the shape that holds. The sink must be REPLACEABLE (the kernel reissues descriptor numbers after close) and a signal for an unregistered descriptor a silent no-op (it runs on an IO thread, where an escaping exception ends the process).
- **The harvest calls the REAL OS routine, not the callback's result.** A completion callback's `errorCode` is a **Win32** code, while `execIO` and `net` branch on **WSA** ones (`ERROR_NETNAME_DELETED` where the suites expect `WSAECONNRESET`; `WSAEMSGSIZE`/`ERROR_MORE_DATA` are load-bearing in `execIO`'s own harvest branch). Asking Windows keeps the namespaces from being confused and narrows the cross-package contract to the operation's native address.
- **`GetAcceptExSockaddrs` carries no identity at all** — no handle, no overlapped, just the caller's buffer, which under go2cs is an unpinned reinterpret over a managed array (unusable as data *and* unusable as a key, its identity being physical). So `AcceptEx` parks its native staging block in a slot keyed by `golib.Goroutine.Current` and `GetAcceptExSockaddrs` consumes it. The premise is goroutine affinity — the corpus's only caller, `net.netFD.accept`, does accept-then-parse on one goroutine — and it is stated in the impl header rather than left implicit. Parking over a *different* record throws, naming both wrappers; re-parking the SAME record is a replace, because `FD.Accept` legitimately re-submits `fd.rop` after a `WSAECONNRESET`.
- **⚠ A hand-own writing a POINTER out-parameter needs `!= nil` and `ValueSlot`, not `IsNull` and `Value`.** `GetAcceptExSockaddrs` writes `**RawSockaddrAny`, i.e. a `ж<ж<RawSockaddrAny>>` whose held value is legitimately `nil` on entry. `IsNull` VALUE-PEEKS, so a `!Ꮡp.IsNull` guard reads false-nil and skips the write; `Value`'s nil check consults the same predicate, so the write itself panics. `Ꮡp != nil` is the pointer-identity predicate (what the converter's own emission uses) and `ValueSlot` is the documented deref for a reference-typed pointee.
- **`LoadConnectEx` is hand-owned for the ordinary struct-passing reason, not an async one**, and it is why *every* dial failed with `failed to find ConnectEx: An invalid argument was supplied`. `syscall.GUID` holds `Data4 [8]byte` as a managed `array<byte>`, so `ᏑWSAID_CONNECTEX.Reinterpret<GUID, byte>()` hands `WSAIoctl` a CLR auto-layout image with an object reference in it and Windows answers `WSAEINVAL` deterministically; the OUT buffer is an interior field of a struct holding an `error`, hence unpinnable. Both ends take the package's stack-mirror pattern, with the GUID value still read from the converted declaration.

Guarded at VALUE level by two behavioral output tests: `TcpLoopbackRoundTrip` (listen → dial → accept → 64 KiB echo → close on IPv4 and IPv6, payload compared by checksum, the accepted conn's remote address compared against the client's own local address — which is what proves the accept transcription and cannot be faked, the port being ephemeral — plus close-breaks-a-blocked-read and close-breaks-a-blocked-write) and `NetDeadlineMatrix` (the deadline interleavings the design's §5 enumerates). Neither prints a port, a timing or an error string, so both are host-independent. `GoAsyncIO` itself is guarded by GolibTests' `GoAsyncIOTests`, among them real contention tests for the create-exactly-once requirement.

## The Linux flavor's poller — the fallback first, then the readiness poller: epoll, one drain thread, and the Windows descriptor state machine

**The same ten contracts, the opposite answer, for the platform whose `os` ASKS.** The Windows netpoller above exists for sockets; its `os` reaches `pollDesc.init` only for a handle already in overlapped mode (every file, pipe and console it opens itself is `pollable: false`). Linux's `os` does: `newFile` marks every `OpenFile`, `Pipe` and socket descriptor pollable (`os/linux/file_unix.cs:164`), sets `O_NONBLOCK`, and calls `FD.Init(…, true)` → `pollDesc.init` → `serverInit.Do(runtime_pollServerInit)` → `runtime_pollOpen`. With only `windows/` carrying bodies, the `PartialStubGenerator`'s throwing stubs would end the first `os.Open` of every Linux test run, on exactly this stack (`System.NotImplementedException: runtime_pollServerInit … at sync.Once.Do → poll.init → os.newFile → os.Open`), while the same packages validate on Windows.<!-- history: the 2026-08-21 census found most of the Linux-residual roster rows dying on that stack before the Linux bodies existed. -->

**Go's own fallback is the contract.** `runtime.netpollopen` on Linux is one `epoll_ctl(EPOLL_CTL_ADD)`; for a regular file or a directory the kernel answers `EPERM`, `pollOpen` returns `(0, EPERM)`, `pollDesc.init` returns `errnoErr(EPERM)`, `FD.Init` sets `isBlocking = 1` and hands the error back, and `newFile` restores the blocking mode it had set and carries on — `file_unix.go`'s own comment: *"a file descriptor that is not supported by epoll/kqueue; for example, disk files on Linux systems."* From then on `runtimeCtx == 0` and every converted `pd` call short-circuits: `pollable()` false, `prepare` nil, `evict`/`waitCanceled`/`close` no-ops, `wait` unreachable (a blocking `read(2)` returns data or EOF, never `EAGAIN`), `SetDeadline` → `ErrNoDeadline`. `internal/poll/linux/runtime_netpoll_impl.cs` (per-GOOS, `[module: go.GoManualConversion]`, riding the same `$(GoTargetOS)/*.cs` glob — no csproj change, no os/poll edits, the Windows flavor untouched) answered, in its first form (since superseded by the readiness poller below, which keeps this contract for files), *un-armable* for **every** descriptor: `runtime_pollServerInit` is a no-op that keeps the Windows flavor's sequencing flag; `runtime_pollOpen` returns `(0, EPERM)`, bound from the converted `syscall` package; the six ctx-taking bodies throw `InvalidOperationException` as unreachable-by-construction (no ctx is ever minted and every caller guards on it — a code returned from a body that cannot legitimately run would be a lie); `runtime_isPollServerDescriptor` is false (no epoll instance exists, and `os/exec`'s `TestMain` asks it of every open fd); `runtimeNano` is the Windows shape verbatim, owed on every GOOS because the flat file declares it. The L3 corpus guard admits the placement (no principal `runtime_netpoll.cs` exists and `netpoll` is not a GOOS suffix), and the multi-platform merge cannot refuse the two divergent per-GOOS copies, because a placement is only ever resolved for a companion whose principal was emitted.

**What the fallback cost, while it stood.** Go arms pipes, FIFOs, ttys and sockets; the fallback could not, so those descriptors took Go's own blocking path for files that do not support `SetDeadline`: a read blocked its goroutine's thread, `SetDeadline` returned `ErrNoDeadline`, and `Close` did not cancel an in-flight read (the `PipeCloseUnblocksRead` behavioral test names that shape). The readiness poller below removed that degradation and kept the fallback's one contract, `EPERM` for the descriptors epoll refuses.

<!-- Provenance, the fallback as first landed (2026-08-22), moved into a comment at the 2026-10-22 docs review because the readiness poller below superseded it:
**What degrades, stated.** Go arms pipes, FIFOs, ttys and sockets; this flavor cannot yet — there is no readiness poller (`epoll` has no CLR surface, and `fd_unix.go`'s wait-then-retry-syscall consumer wants a different managed mechanism from the Windows completion model: `DESIGN-netpoll-managed-poller.md` §8's explicit non-goal, a separate design) — so those descriptors take the blocking path with Go's own contract for files that do not support `SetDeadline`: a read blocks its goroutine's thread, `SetDeadline` returns `ErrNoDeadline`, and `Close` does not cancel an in-flight I/O (`os.File.Close`: *"On files that support SetDeadline, any pending I/O operations will be canceled"* — these do not). Two visible consequences, named rather than discovered: `os.Pipe`'s read end does not unblock a blocked `Read` on `Close` — the read returns when the write end closes (the `PipeCloseUnblocksRead` behavioral test names the shape; before this file it faulted at the stub; measured 2026-08-22 on the Linux flavor: Go prints `read unblocked: read |0: file already closed`, the converted program prints `read did NOT unblock` and exits cleanly once the writer closes); and a `net` `Dial`/`Listen` — once the socket path reaches `FD.Init` at all — returns `operation not permitted` (`netFD.init` propagates the error) rather than a `NotImplementedException`; measured on the Linux roster re-run, today's socket path dies EARLIER, in `SockaddrInet4.sockaddr()`'s `(*[2]byte)(unsafe.Pointer(&sa.raw.Port))` uintptr round-trip at `syscall.Bind`/`Connect` (the L10 sockaddr seam, whose Windows remedy is `syscall/windows/syscall_windows_impl.cs`, not yet mirrored into `syscall/linux/`), so the EPERM arm is not yet reachable from `net` — an honest error in waiting, until the socket half of Linux lands. The errno is deliberately not discriminated by `fstat`: every descriptor is un-armable here for one reason, `EPERM` is the errno Go's poller produces for the class being modeled, it is invisible on every `os` path (`newFile` tests `pollErr != nil` and discards the value), and a syscall per open would buy nothing. darwin inherits the same seam (its `newFile` keeps regular files and directories out of kqueue by `fstat`, but pipes and sockets reach the stubs) and the same remedy, file for file; that corpus does not build today, so no unmeasured copy ships. -->

<!-- Provenance, roster arithmetic of the fallback (2026-08-22), moved into a comment at the 2026-10-22 docs review (corpus-wide figures; the BOARD entry of 2026-08-22 is the record):
**Measured (2026-08-22, the Linux roster re-run at `19b63567d`, Windows control 62/62 green):** of the census's 61 W1 rows, **28 flip to PASS** at their banked counts — every one of them had died at `runtime_pollServerInit` on its first fixture open — and the 33 that do not are attributed, row by row, to five further seams that sit BEHIND the poller, none of them this file: `syscall.Stat_t` passed by address as a non-blittable struct (every `Stat`/`Lstat`/`Fstat` misreads — 8 rows), the Linux process-launch wall reached through `testenv.MustHaveGoBuild` and the gc importer's `go list` (16), the still-stubbed `syscall.rawSyscallNoError` behind `Getuid`/`Getpid` (3), the un-mirrored L10 sockaddr seam at `syscall.Bind`/`Connect` (2: `encoding/json`'s one HTTP test, `crypto/tls`'s whole suite), the page-boundary mmap sub-class (2), the PE-not-ELF self-binary (1), and `mime`'s per-OS count (functionally validated at 18). The board entry of 2026-08-22 carries the per-row table and the pricing; the honest reading is that the poll seam was the FIRST wall on those rows, not the only one. -->


<!-- history: the readiness poller superseded the fallback in place on 2026-08-22 (branch claude/linux-poller-impl;
     design DESIGN-linux-readiness-poller.md, ratified). -->
**The readiness poller, in the same hand-owned file.** <!-- design: DESIGN-linux-readiness-poller.md (internal record) --> The fallback above was the honest answer while `internal/poll` had no readiness mechanism; the poller is the answer, and it lives in the same hand-owned file. `pollOpen`'s EPERM stops being a constant and becomes the KERNEL's — `epoll_ctl(EPOLL_CTL_ADD)` answers `EPERM` for a regular file or a directory (measured), precisely the class Go's own fallback covers — so the rows the fallback flipped keep their exact behavior while pipes, FIFOs, ttys and sockets become pollable.

**The shape, and why it is not Go's runtime poller.** Go drains epoll from the SCHEDULER (`netpoll(delta)` -> `netpollready` -> `goready`), which go2cs does not have; the converted `runtime/linux/netpoll_epoll.cs` therefore stays dead and is used as a SPECIFICATION. The hand-own reproduces its mechanism outside the scheduler: one `epoll_create1(EPOLL_CLOEXEC)`, one background thread blocked in `epoll_wait(-1)` forever, and per event Go's own mode mapping (`EPOLLIN|EPOLLRDHUP|EPOLLHUP|EPOLLERR` -> `'r'`, `EPOLLOUT|EPOLLHUP|EPOLLERR` -> `'w'`, `events == EPOLLERR` -> the eventErr bit -> `pollErrNotPollable` on the read side only) setting `Ready` under the descriptor's lock and pulsing it. `gopark`/`goready` become `Monitor.Wait`/`Monitor.PulseAll` on that lock — which is exactly what the Windows flavor already does, so its whole descriptor state machine (`Ready`/`Expired`/generation-checked `Timer`s, `pollBlock`, `pollReset`, `pollSetDeadline`, `pollUnblock`) is COPIED rather than re-derived, per the `lock_sema`/`lock_futex` per-GOOS-authority precedent. A waiting goroutine parks its dedicated thread on a gate instead of blocking in `read(2)`: the same one thread, but now `evict` and deadlines can reach it.

**Edge-triggered, and the argument that no edge is lost.** Registration is Go's `EPOLLIN|EPOLLOUT|EPOLLRDHUP|EPOLLET`. Level-triggered would force `EPOLLONESHOT` plus an `EPOLL_CTL_MOD` per wait, or a spinning drain. ET is sound because of the CONSUMER's protocol, not the poller's: every wrapper in `internal/poll/linux/fd_unix.cs` is `prepare` -> syscall -> (`EAGAIN` && pollable ? `wait` -> retry), so (1) `prepare` (`pollReset`) clears a stale `Ready`, (2) the syscall then either succeeds — making the discarded edge redundant — or answers `EAGAIN`, which means the buffer is empty/full AT THAT INSTANT, so any later readiness is a new transition and therefore a new edge, and (3) `wait` consumes `Ready` before parking, so an edge that landed between the `EAGAIN` and the gate is not missed. `fdMutex` admits one reader and one writer, so no second consumer can take the data an edge announced.

**Tokens, not pointers, and the two orderings that follow.** `epoll_event.data` carries an opaque token minted by `Interlocked.Increment`, which is also the `ctx` handed back to `internal/poll` — the kernel cannot hold a managed reference, and the fd number is the wrong key because the kernel reissues it at close (Go defends the same hazard with `fdseq`). So: the table entry is inserted BEFORE `EPOLL_CTL_ADD` (a socket can deliver its only ET edge before `epoll_ctl` returns), and `EPOLL_CTL_DEL` runs BEFORE `close(2)` — which `FD.destroy` already guarantees by calling `pd.close()` ahead of `CloseFunc` — because the kernel drops a closed fd from an epoll set only when its LAST reference closes, and `os.File.Fd()`/`os/exec` dup descriptors into children. A stale event is inert by construction: its token no longer resolves.

**The kernel image is native, per the struct-passing rule.** `struct epoll_event` on linux/amd64 is PACKED — `uint32 events` at 0, `uint64 data` at 4, 12 bytes — and the file writes and reads it with `Marshal.WriteInt32`/`WriteInt64` over `AllocHGlobal` memory, handed to the keystone `syscall(2)` binding as a `uintptr`. No `ж<T>` address and no generated address-taking wrapper reaches the kernel, the same rule the sockaddr and `struct stat` mirrors follow; and because the safe `Marshal` form needs no `unsafe`, `internal.poll.csproj`'s `<AllowUnsafeBlocks>` — ONE property serving every `$(GoTargetOS)` — stays `false` and the Windows build is untouched. `pollServerInit` takes the syscall numbers and the record's layout per architecture: amd64 as above, and arm64, whose record is 16 bytes, unpacked, and which has no `epoll_wait` at all (`epoll_pwait` with a NULL sigmask is the same call). An architecture with no mapping is REFUSED there rather than misread. <!-- src/core/internal/poll/linux/runtime_netpoll_impl.cs epollKernelFor and runtime_pollServerInit; the X64-only admission guard was lifted with the linux/arm64 proof (GolibTests LinuxEpollLiveTests). Re-read 2026-11-15, seat 3b. -->

**Deadlines are the Windows semantics minus one dimension.** Sticky per-mode expiry, generation-checked `Timer` callbacks, "a deadline in the past fires NOW against the current waiter", wake-without-ready for unblock, and the check order (closing > timeout > eventErr, readiness consumed first) are inherited verbatim. What Linux does NOT have is cancel-and-harvest: a Windows timeout wakes a thread still owning a kernel-pending overlapped operation (hence `CancelIoEx` + `pollWaitCanceled`), while a Linux timeout wakes a thread that owns nothing — the syscall already returned `EAGAIN` — so it simply returns `pollErrTimeout`. `pollWaitCanceled` has no Linux caller at all and is wired to the shared wait loop anyway, so the two flavors' machinery stays textually identical.

**No break eventfd, and `EINTR` is rarer than expected — both measured.** Go writes an eventfd to interrupt a `netpoll` the scheduler owns; nothing here needs to interrupt the drain thread (deadlines and unblocks reach waiters directly), and an `EPOLL_CTL_ADD` issued while another thread sat in `epoll_wait(-1)` was measured delivering the new descriptor's edge 1 ms later with no break write. So the poller owns ONE descriptor, which `isPollServerDescriptor` answers for truthfully — `os/exec`'s `TestExtraFiles` enumerates the parent's fds and skips it. `epoll_wait` is never restarted after a signal (`signal(7)`), so `EINTR` is retried; but measurement corrected the design's own expectation that this would be common — 0 EINTRs in 20 s of slices while the process spawned 22,819 children and ran 7,758 gen0 collections, because the CLR routes signals away from arbitrary threads. Any OTHER errno is Go's `throw("runtime: netpoll failed")`, realized as an unhandled exception on the drain thread: catch-and-continue would convert an invariant failure into a process that hangs on its next socket read.

<!-- Measured 2026-08-22 at 00cc122c9 (the Linux roster read encoding/json at PASS 491); the roster count moved into
     this comment at the 2026-10-25 docs review. -->
**Measured on the Linux flavor.** All four behavioral guards run by hand on the Linux flavor are stdout-IDENTICAL to `go run`: `PipeCloseUnblocksRead` prints Go's `read unblocked: read |0: file already closed` where the fallback printed `read did NOT unblock`; `TcpLoopbackRoundTrip` completes IPv4 and IPv6 round trips plus `CloseRead`/`CloseWrite` breaking blocked operations; `NetListenSmoke` binds, deadlines, closes and rebinds; and `NetDeadlineMatrix` passes every assertion including both race arms. `encoding/json` validates on Linux, including `TestHTTPDecoding`'s `httptest` loopback round trip, the row the design named first.

## The Linux `struct stat` mirror and the NoError raw bottom — the first Linux members of the struct-passing class

<!-- The two seams are R1 and R4 of the 2026-08-22 BOARD entry. -->
**The two seams the poll-seam measurement found standing directly behind the poller, both in the Linux `syscall` flavor, both the shape of a class already named on Windows.**

**`syscall.Stat_t` passed by address.** On linux/amd64 Go's `Stat_t` *is* the kernel's 144-byte `struct stat`, field for field, with `X__unused [3]int64` inline at the end, so the generated `Fstat`/`fstatat` wrappers pass `uintptr(unsafe.Pointer(stat))` and the kernel writes straight into it. The converted `Stat_t` cannot be that: the trailing array is a golib `array<int64>` MANAGED REFERENCE, so the struct is not blittable, the CLR lays it out itself (~128 bytes, its own field order), and `(uintptr)Ꮡstat` — golib pinning the box's value slot — hands the kernel that managed image. `fstat(2)`/`fstatat(2)` then write 144 bytes of native record over a field order that is not the kernel's **and 16 bytes past the object**. Nothing faults; it answers. Measured in an isolated probe on the Linux flavor: `os.Stat(dir)` returned `err == nil`, `IsDir() == false`, `Mode() == p---------` for a real directory, `Stat().Size()` read 0 for a 3,302-byte file, while `Readdirnames`/`ReadDir`/`Read` (dirent-typed, no stat) were correct — so every `filepath.Glob` answered nothing (glob swallows the I/O error and tests `IsDir`), every `Walk`/`WalkDir` visited only its root, `archive/zip` read "not a valid zip file" from a mis-sized archive, `MkdirAll` said "not a directory": several roster rows wall-to-wall plus partials, the quiet-wrong-answer shape that is the struct-passing class's worst.<!-- 2026-08-22: eight roster rows; the figure moved into this comment at the 2026-10-25 docs review. --> The remedy is that class's established one, now on Linux: `syscall/linux/zsyscall_linux_amd64_impl.cs` hand-owns **`Fstat` and `fstatat`** over a `[StructLayout(LayoutKind.Sequential)]` `NativeStatLinuxAmd64` mirror (the reserved words `fixed int64[3]` inline), hands the keystone libc `syscall(2)` binding the mirror's address, and copies field-for-field into the converted `Stat_t` on success — errors and the nil-pointer `EFAULT` follow the Go original, and the path argument keeps the generated wrapper's own `BytePtrFromString` + byte-box pinning verbatim, because that part was never the defect. The two wrappers are displaced from the generated file by `manualConversionFuncs` under a NEW **`goosLinux`** scope: darwin declares both names too, with libc-backed bodies that are not defective and must keep them, and Windows declares neither — `TestLinuxOnlyEntriesAreScopedToLinux` is the mirror of the Windows-only guard. `Stat` and `Lstat` are NOT hand-owned (on linux/amd64 they are pure Go over `fstatat` and inherit the fix), and the mirror is deliberately linux/amd64's layout alone (another Linux GOARCH's `Stat_t` differs and would want its own `zsyscall_<arch>_impl.cs`, stated rather than generalized); `Statfs_t`/`Sysinfo_t`/`Utsname` are the same class and are taken when a suite reaches them, per the class doctrine.

**`rawSyscallNoError` has a body.** Go declares it in `syscall_linux.go` and implements it in `asm_linux_amd64.s` as a bare `SYSCALL; MOVQ AX, r1; MOVQ DX, r2` with no errno handling, for the generated "NoError" family that cannot fail — `Getpid`, `Getppid`, `Gettid`, `Getuid`, `Geteuid`, `Getgid`, `Getegid`, `Umask` — and for `forkExec`'s own getpid/getppid. The Linux keystone hand-own had deliberately left it an announcing stub "until something genuinely needs them"; a re-run of the validated packages on Linux showed what the stub costs once the poll seam is open: `os.Getuid` → `NotImplementedException` at the top of `os/user.Current` (poisoning its `sync.Once`, so every later call NREs — `archive/tar`'s whole uid→name path), `time.interrupt`'s `Kill(Getpid())` in `TestSleep`, and `os/exec`'s test host dying in init before a single verdict. The body, beside `runtime_entersyscall` in `syscall_linux_impl.cs`, is the keystone binding once more with the errno folded back into the raw answer, `-errno`, which is what the asm returns; the callers are syscalls that cannot fail.

Guarded by the `StatLayoutTruth` behavioral output test (a temp tree: `Stat`/`Lstat`/`File.Stat` type bits, sizes and a sane `ModTime`; `Glob`, `ReadDir` with `Info()`, `WalkDir` counts; `Getpid`/`Getppid`/`Getuid`/`Getgid` as callable predicates — every line a boolean or a count, so Windows and Linux print the same bytes).

<!-- Provenance, roster arithmetic of the Stat_t and NoError bodies (2026-08-22), moved into a comment at the 2026-10-22 docs review (corpus-wide figures; the BOARD entry of 2026-08-22 is the record):
**Measured (2026-08-22, the Linux roster re-run against the poll-seam lane's 122/161 baseline; Windows control 39/39 green):** every one of the 13 rows the two classes had been attributed to moved exactly as predicted — **7 flip to PASS at their banked counts** (`archive/zip`, `debug/dwarf`, `html/template`, `io/ioutil`, `io/fs`, `internal/diff`, `archive/tar`), **`path/filepath` validates at its Linux count** (54 of 54 matching; the banked 61 is Windows-shaped), and the other **5 are improved to a residual of a different class** — `time` 156/157 (the ZONEINFO caching test), `go/doc/comment` 10,058/10,059, `text/template` 51/52, `go/internal/srcimporter` 4/7 and `os/exec` now running 16/72 (the package-level death is gone), each remaining test on the exec wall. The board entry of 2026-08-22 ("the three bodies") carries the roster arithmetic. -->

## `Uname` — the struct-passing class taken to its limit, and the deferral rule it exposed

**The member.** `Utsname` is the class's purest case: not a record with one array field at the end,
but a struct that is *nothing but* inline arrays. The kernel's `struct utsname` on linux/amd64 is
six 65-byte character arrays back to back — 390 bytes, every one of them storage. The converted
`Utsname` is six golib `array<int8>` MANAGED REFERENCES and no characters at all, so
`(uintptr)Ꮡbuf` hands `uname(2)` a managed image with nowhere to put what it writes.

**The symptom, and why it read as innocent.** `os/exec`'s `TestFindExecutableVsNoexec` gates itself
on `unix.KernelVersion()`, whose entire body is `syscall.Uname` plus a parse of the `Release` field.
The parse read `(0, 0)`, so the test took **Go's own** skip — `requires Linux kernel v5.8 with
faccessat2(2) syscall` — on a kernel that is 6.18 and has the syscall: Go passed the test, the
converted side skipped it. Two things about that are worth carrying:

- **It is a defect, not a `platform-skip` disclosure** (the disclosure classes are defined on
  [Validated Test Packages](../ValidatedTestPackages.md)). That class admits a Go=pass/C#=skip pair
  only when the skipped-on property is one the deployment genuinely holds. Here the property is
  false — the kernel has `faccessat2`; the conversion merely could not read its own `uname`.
  Disclosing it would have recorded a fixable seam as a permanent one, which the class's bar exists
  to prevent.
- **A smashed header reads as LENGTH ZERO, which is why the failure was quiet.** The `foreach` over
  `Release` iterated nothing and returned `(0, 0)` instead of faulting — so the run continued, and
  the clean skip looked like evidence that the kernel's write had never landed. It is the opposite:
  a zero-length read is what a smashed `array<T>` header looks like.

**The remedy** is the class's established one, third time on Linux after `Fstat`/`fstatat` and
`wait4`: a `[StructLayout(LayoutKind.Sequential)]` `NativeUtsnameLinux` with six `fixed int8[65]`
buffers, size-asserted at the boundary against the kernel's 390, handed to `RawSyscall` (the
wrapper it displaces is `//sysnb`, so there is no enter/exitsyscall bracket), then a field-for-field
copy back that reuses an already-correct backing store and copies the NUL and everything after it
verbatim — Go's caller receives the kernel's bytes, and the callers that want a string do their own
scan for the terminator. Registered `goosLinux` in `manualConversionFuncs`, because `Uname` is a
Linux-only declaration.

**⚠ The corpus half of a hand-own is not optional, and a `-tests` run will not reveal it.**
`manualConversionFuncs` displaces a wrapper at CONVERSION time; the committed corpus file still
carries the previously generated body until something regenerates it. The two coexisted here and
the Linux `syscall` package failed to compile with **CS0111** — while every `-tests` run stayed
green, because that pipeline converts *only the package under test* and never regenerates
`syscall`. `Fstat`, `fstatat` and `wait4` are absent from `zsyscall_linux_amd64.cs` for exactly this
reason (their regen removed them), so the generated `Uname` was deleted in the same commit rather
than deferred to the next `-stdlib` run. **The gate that catches this is a real build of the
package on its own target** (`dotnet build syscall.csproj -p:GoTargetOS=linux --no-incremental`);
no test-pipeline verdict can.

**What it did NOT fix, stated because the measurement was run.** The same suite's parallel-load
heap corruption is untouched: 4 compare rounds at the fixed tree, 4 crashes, with the `faccessat2`
skip gone in every one. The corruption is independently proven — a `verifyheap` over a crash dump
reports a contiguous run of errors (a zeroed method table, three members that are text where
pointers belong, a bogus syncblock index) — but its writer is a separate, still-open question.
The `Uname` mirror is credited only with what it demonstrably fixes.

**The deferral rule this exposed.** The `Fstat` entry above ends "`Statfs_t`/`Sysinfo_t`/`Utsname`
are the same class and are taken when a suite reaches them" — and `Utsname`
sat on that list, reached, quietly answering `(0, 0)`, because "no validated test reached it" is a
statement about our COVERAGE rather than about execution. For members whose converted struct carries
`array<>` fields the failure is not only a wrong answer: the kernel writes over GC-TRACKED
REFERENCE SLOTS, which the collector then follows. That is a memory-safety failure whose crash can
surface arbitrarily far away, so for that sub-class "when reached" is the wrong bar and the
remaining members (`Sysinfo_t`, `Statfs_t`, `Timex`, `Flock_t`, `FdSet` — the last two being kernel
write-backs any converted program can reach) were closed proactively: `syscall/linux/structclass_linux_impl.cs`
mirrors each one (`Select`, `FcntlFlock`, `Statfs`/`Fstatfs`, `Sysinfo`, `Adjtimex`).

<a id="the-sockaddr-family-on-linux--l10s-mirror-arm-for-arm-as-the-socket-pollers-prerequisite-and-mmaps-slice-is-a-snapshot"></a>

## The sockaddr family on Linux — the Windows mirror, arm for arm, as the socket poller's prerequisite; and `Mmap`'s slice aliases the mapping

**The sockaddr mirror.** The Linux flavor has the same two defects the Windows flavor's sockaddr hand-own (`syscall/windows/syscall_windows_impl.cs`, the SOCKET-ADDRESS surface) retires: `syscall_linux.go` writes the port through `(*[2]byte)(unsafe.Pointer(&sa.raw.Port))` — which converts to a length-zero `array<byte>` and panics `index out of range [0] with length 0` in `SockaddrInet4.sockaddr` — and `Bind`/`Connect` hand the kernel `unsafe.Pointer(&sa.raw)` while `accept4`/`getsockname`/`getpeername` hand it `&rsa` to fill, neither of which has a native layout (`RawSockaddrInet4.Addr/Zero`, `RawSockaddrAny.Data/Pad` are golib `array` references). Measured on a Linux re-run of the validated packages: `encoding/json`'s `TestHTTPDecoding` and `crypto/tls`'s `TestMain` both died in the encoder before any socket call. `syscall/linux/sockaddr_linux_impl.cs` mirrors the Windows hand-own exactly: the two INET encoders write the port arithmetically; `writeNativeSockaddr` builds the native `sockaddr_in`/`_in6`/`_un`/`_ll`/`_nl` image in a stack buffer (calling Go's own `sockaddr()` first, so there is ONE definition of what a Sockaddr means and the hand-own translates layout alone); `Bind`/`Connect` hand that address to the package's own generated address-taking `bind`/`connect`; `Getsockname`/`Getpeername`/`Accept4` go through the trampoline with a stack buffer — their generated wrappers take a typed `ж<RawSockaddrAny>` — and decode with `readNativeSockaddr`, Go's `anyToSockaddr` arm for arm over a native image; and `anyToSockaddr` itself becomes a flatten-then-decode of the managed struct (Family at 0, Data 2..15, Pad 16..111 = `SizeofSockaddrAny`), so any remaining auto caller decodes correctly once its own fill is. The registry carries the family under a new **`goosWindowsLinux`** scope for the names both flavors hand-own (the encoders, `Bind`/`Connect`/`Getsockname`/`Getpeername` — one entry, each flavor's per-GOOS file its own authority, the `lock_sema`/`lock_futex` precedent; darwin keeps its libc bodies) and `goosLinux` for `Accept4`/`anyToSockaddr`, guarded by `TestSockaddrFamilyIsScopedToEachHandOwningFlavor`. Not covered, named: `Recvfrom`/`Sendto`/`Recvmsg`/`Sendmsg` (UDP and ancillary), exactly the Windows hand-own's line.
<!-- The Windows hand-own is the L10 entry; the Linux measurement is R5 of the 2026-08-22 Linux roster re-run (BOARD).
     -->

**What it buys: the readiness poller's prerequisite.** The mirror alone does not open the wall: against the `EPERM` fallback above (`runtime_pollOpen` refusing every descriptor) it only moves the failure from the encoder to `FD.Init` (`operation not permitted`).<!-- history: the mirror landed while that fallback still stood, and was measured as such. --> With the readiness poller in the same file, `Bind`/`Connect` reach a pollable socket, and `TcpLoopbackRoundTrip` and `NetListenSmoke` run on the Linux flavor.

**`Mmap`'s slice aliases the mapping.** `syscall.Mmap` on Linux returns
`unsafe.Slice((*byte)(unsafe.Pointer(addr)), length)`, and golib's `unsafe.Slice` over a genuinely native pointer
builds a native-backed `slice<T>` (`slice<T>.OverNativeMemory`): writes reach the mapping, an element's address and
its `uintptr` are the mapping's real addresses, and the lifetime is the mapping's own, as in Go. Only an element type
that holds no managed references may alias native memory, which the creation door enforces with a named panic. This
is a golib slice-model capability rather than a per-GOOS hand-own (`src/core/golib/slice.cs`,
`src/core/unsafe/unsafe.cs`). <!-- design: docs/phase4/DESIGN-native-backed-slice.md (internal record) --> `crypto/sha1`'s
`TestOutOfBoundsRead` and `bytes`' `*NearPageBoundary` tests on Linux depend on it.
<!-- history (W1b): before the native-backed slice, unsafe.Slice over a native pointer SNAPSHOT the bytes into a managed
     slice. Probe, converted program: Mmap(0, 0, 3*pagesize, ...) gave a 12,288-byte slice, err nil;
     Mprotect(b[:pagesize],
     PROT_NONE) and Munmap(b) answered `invalid argument` (the kernel was handed a managed element address); writes
     landed
     in the copy. The native-backed arm that retires it: src/core/unsafe/unsafe.cs:2969
     (`A pointer that ALIASES a GENUINELY NATIVE address yields a NATIVE-BACKED slice over that`); the door:
     src/core/golib/slice.cs:422 (`The single creation door for a native-backed slice`). -->

## The CryptoAPI chain seam — when a native record must be READ as a struct and HANDED BACK as a pointer

`crypto/x509`'s Windows system verifier is the one place in the corpus where the two syscall
boundary classes meet inside a single call, and the transferable finding is that **they are not
separable**. `zsyscall_windows_certchain_impl.cs` owns `CertGetCertificateChain`,
`CertAddCertificateContextToStore` and the two `CertFree*` routines that pair with them.

The **input** half is the ordinary struct-passing defect over an unusually bad record.
`CERT_CHAIN_PARA` is 80 native bytes and Go's declaration mirrors them exactly — which is why
`root_windows.go` writes `para.Size = unsafe.Sizeof(*para)` and means the native size by it — while
the converted struct holds `RequestedUsage.Usage.UsageIdentifiers` as `ж<ж<byte>>` and `CacheResync`
as `ж<Filetime>`, so the CLR lays it out reference-first at roughly a third of the size. The field
that decides the symptom is `dwUrlRetrievalTimeout` at native offset 56: a **blocking network
budget** read out of whatever managed bytes land there, which is why the observed failures are a
process-length hang (`crypto/tls`'s `TestQUICHandshakeError`) or an `SEHException` out of `Syscall9`
(`TestVerifyHostname`, and the offline verifier) rather than a clean error. `UsageIdentifiers` is
the part that is more than a layout copy — an array of C string pointers into NUL-terminated managed
byte slices, with no native form at either level — so it is transcribed into one native block for
exactly the duration of the call, as every native mirror here is a local.

**Fixing only that was measured NOT to be enough**, and the reason generalizes past CryptoAPI: one
of this call's arguments is a field the CALLER reads out of a native record before the wrapper is
ever entered. `syscall.CertGetCertificateChain(0, storeCtx, verifyTime, storeCtx.Store, …)` reads
`hCertStore` at the *converted* `CertContext`'s offset, which under reference-first auto-layout is
where the native record keeps `cbCertEncoded` — so the store handle crypt32 receives is a
certificate LENGTH. With the parameter mirror in place and nothing else, the identical
`SEHException` remained. **When a wrapper's argument is a field of another wrapper's result, the
input fix and the read-back fix are one change.**

The read-back cannot take the `GetAddrInfoW` shape. That hand-own transcribes a native chain into
managed records and makes the free a NO-OP, which works because nothing native has to survive the
call; here the original pointer must go back to crypt32 three more times (as the next call's leaf,
to `CertVerifyCertificateChainPolicy`, and to the two `CertFree*` routines, which release
reference-counted memory). A managed view alone leaks a chain per verification; a native box alone
reads every field from the wrong offset. So each returned pointer becomes a **managed view that
remembers its native identity**: a real `ж<CertContext>`/`ж<CertChainContext>` the converted Go code
reads as an ordinary struct, with the address it was built from recorded beside it in a weak
`ConditionalWeakTable`. Every wrapper that must hand a pointer back asks that table first and falls
back to the box's own address, which is what lets `CertCreateCertificateContext` and
`CertEnumCertificatesInStore` stay generated — they produce plain native boxes nothing reads a field
through. The table is a **syscall-local** seam by design: `ж<T>` has no business knowing that one
pointee is reference-counted by crypt32, and the sync point is again something only the wrapper
knows. Note this is the third answer the corpus now has for a returned native pointer, and the
question that selects between them is not the struct's shape but **who else needs the pointer**:
publish a native box (`zsyscall_windows_ptrout_impl.cs`, for opaque handles), transcribe and free
eagerly (`zsyscall_windows_addrinfo_impl.cs`, when nothing native survives), or transcribe and
remember (here, when it must).

Guarded at VALUE level by the `SystemCertVerify` behavioral output test: a self-signed ECDSA leaf
verified with `Roots == nil` (an untrusted-root verdict every Windows host agrees on, with no
network and no dependence on the machine's stores), followed by the same CryptoAPI sequence driven
directly — the store handle read back through the context compared against the handle the store was
opened with, and the leaf's DER recovered through `CertChainElement → CertContext → EncodedCert` and
compared byte for byte against the original. A verdict alone could not carry this: a misread trust
status produces the same "unknown authority" answer, so the round trip is the evidence. Proven
failing-first — the pre-fix binary prints the first two lines and then dies with the SEHException.

**Still open, and named rather than papered over:** `CertVerifyCertificateChainPolicy`. Its
`CERT_CHAIN_POLICY_PARA` carries `pvExtraPolicyPara` as Go's opaque `syscall.Pointer`, minted in
`crypto/x509` as `unsafe.Pointer(sslPara)` over an `SSLExtraCertChainPolicyPara` whose `ServerName`
is itself a managed reference — so what reaches the boundary is a transient managed address with no
recoverable box behind it. That is a MINT-SITE problem (a `ManagedPointerTokens` registration at the
conversion, or a hand-own of `checkChainSSLServerPolicy`), not a boundary one, and it is reached
only when a chain is TRUSTED *and* the caller supplied a DNS name.

## A hand-owned file can declare that it needs `/unsafe`

`<AllowUnsafeBlocks>` is converter-generated from `usesUnsafeCode`, and `usesUnsafeCode` is an **emission** fact: it is set while visiting Go source, so it sees only C# the converter itself wrote. A hand-owned file is by definition code the converter did not write. That left a hole with no honest way through it — a package whose only need for `/unsafe` was hand-written could not express it, because the `.csproj` is regenerated on every transpile and any value set by hand is undone by the next reconvert overlay.

`[module: go.GoRequiresUnsafe]` closes it. The declaration lives in the file that HAS the requirement, and the emission unions it into the property:

<!-- illustration: adapted, owed a real excerpt -->
```csharp
// core/internal/runtime/syscall/linux/linux/syscall_linux_impl.cs — the Linux Syscall6 keystone
[module: go.GoRequiresUnsafe]

namespace go.@internal.runtime.syscall;
```

It is a **union**, and inert for the same reason the cross-platform union in `platformEmit.go` is: the property *grants* a capability rather than using one, so raising it moves no IL for code containing nothing unsafe. Together the two unions mean a `.csproj` says `true` when the converter's own emission needs it on **any** target, or when **any** hand-owned file in the package declares it.

Shape follows the [`GoManualConversion`](#manually-converted-declarations) precedent exactly — a module-scoped attribute class in `golib`, detected by scanning the file's header text — and shares that marker's **scan** rather than adding a second one, so it inherits the same comment lexer: a `/*` that is ordinary prose inside a `//` line comment opens no block, and a marker *mentioned* in a comment is not a declaration. Both marker names live in the canonical symbol table (`src/core/go2cs/symbols.json`), because each is one string spanning a C# attribute declaration and a Go regexp and belongs in neither.

The walk is the package's own files plus its per-GOOS source folders, **never recursive**: a converted package directory can hold nested packages (`internal/runtime` holds `syscall`, `atomic`, …) whose own `.csproj` answers for them, and the discriminator is layout L3's own — a per-GOOS folder holds no project file — so `internal/syscall/windows` is not read as its parent's Windows sources. The declaration is per **package** rather than per platform because a `.csproj` is one file serving every `$(GoTargetOS)`.

Like the hand-own marker itself, this reads the OUTPUT tree, so it inherits the same prerequisite: a reconvert must be **seeded** from the committed corpus, or there is nothing on disk to declare anything. That is already the standing reconvert ritual, so it adds no new rule.

The declarations sit at kernel boundaries: `internal/runtime/syscall` (the Linux `Syscall6` keystone) flips from `false`, and `syscall` states a requirement its converted emission already happened to satisfy — inheriting a requirement by luck is how it disappears. `time` declared it until its timers moved onto golib's `GoTimer`, which took the waitable-timer binding into golib with them; its `.csproj` returned to `false`, which is the union working in the other direction.<!-- the move is D3, 2026-10-19 --> See [Syscall-boundary P/Invokes are source-generated](#every-pinvoke-is-source-generated) for what the flag is spent on.

## Hand-owns have a platform, and it is not the same question as a folder

Two different mechanisms answer two different questions, and conflating them is what produced the Linux corpus's whole class-(b) failure surface. <!-- docs/phase4/DESIGN-multiplatform-corpus.md §12, increments 3.5 and 3.5b (internal record) -->

* **Where a hand-owned FILE is built** is layout L3's question, answered by the file's *principal*: an `*_impl.cs` takes part in exactly the platform builds the `<name>.cs` it supplements does; a marked whole-file hand-own follows its `.cs.auto` review sibling. Every platform ⟹ flat; a subset ⟹ one copy per platform in the subset. Routed automatically by the reconvert merge and guarded by a walk of the real corpus (`platformHandOwn_test.go`).
* **Whether a DECLARATION is hand-owned at all** is the registry's question, and it has a platform axis because a Go name is not unique across platforms — Go selects one of several files declaring the same function by build constraint — so an entry keyed by name alone would speak for every flavor, turning each one's declaration into a placeholder while an implementation exists only where somebody has written one.<!-- history: until 2026-08-08 manualConversionFuncs was keyed by name alone, with exactly that effect. -->

Entries carry a `goosScope`, whose empty value (`goosAny`) means every target and is what nearly all entries use. Scoping is load-bearing in both directions:

| Entry | Scope | Why |
|:--|:--|:--|
| runtime's `mutexContended`, `lock2`, `unlock2`, `notewakeup`, `notesleep`, `notetsleep_internal` | `goosAny` | Both flavors need hand-owning; the arity difference is the *file's* problem, not the registry's |
| `os.(*File).readdir` | windows, darwin | Those flavors hand OS memory to a Go struct (`FILE_ID_BOTH_DIR_INFO` reinterpreted; libc `readdir_r(&dirent)`). `dir_unix.go`'s is **pure Go** over `internal/poll` and converts faithfully |
| `os.readReparseLink`, `syscall`'s five generated wrappers | windows | Declared only in Go's Windows sources; already inert elsewhere, now stated rather than re-derived |

The `os.(*File).readdir` row is the one that cost something: unscoped, the entry deleted the perfectly convertible unix body too, so every Linux `os` build carried a placeholder with nothing to link against — a hand-own gap **invented by the registry rather than by the Go source**. Scoping it out is why Linux needs no `readdir` hand-own at all, which is strictly better than writing one.

What a scope deliberately does **not** express is a per-platform *signature*. The registry decides whether a declaration is hand-owned; the hand-owned file decides what it looks like. Guarded by `manualConversionScope_test.go`, whose fixture is the `lock_sema`/`lock_futex` pair at their real 4-vs-2 arity, plus a typo guard — a scope naming an unknown GOOS matches nothing, which would silently turn a hand-own off everywhere and is otherwise unreportable, since "not hand-owned" is a legitimate answer for every other declaration.


**`crypto/subtle`'s word-at-a-time XOR (`core/crypto/internal/fips140/subtle/xor_generic.cs`, whole-file — `crypto/subtle.XORBytes` delegates to it).** `xorBytes` XORs a machine WORD at a time by reinterpreting its three byte slices as `[]uintptr` (`unsafe.Slice((*uintptr)(unsafe.Pointer(&x[0])), len(x)/wordSize)`). A `uintptr[]` view over a `byte[]` does not exist in the managed model — golib's `slice<T>` is a window on a real `T[]` — so the converted `words()` could only SNAPSHOT the bytes into a detached `slice<uintptr>`, and the word loop XORed the snapshot and dropped it: for every length that is a multiple of 8, `XORBytes` wrote **nothing**. The whole file is hand-owned (marked `[module: GoManualConversion]`) and does the same reinterpret the managed way, `MemoryMarshal.Cast<byte, ulong>` over the slices' own spans — a genuine aliasing view, so the word writes land in place — keeping Go's word-at-a-time behavior and the performance contract crypto/cipher's CTR and GCM modes depend on. Only Go's `supportsUnaligned`/`aligned` gate is dropped (it exists for architectures whose unaligned word loads fault). Full detail: *`unsafe.Slice` over MANAGED element storage ALIASES it*. Guarded by crypto/subtle's own suite (validated in full, no disclosures, over the full 1..1024 x 8 x 8 x 8 alignment matrix).

**`sync/atomic.Value` (`core/sync/atomic/value.cs`, whole-file).** Go's `atomic.Value` stores and loads an `any` atomically by reinterpreting the interface's internal two-word `(type, data)` layout: `(*efaceWords)(unsafe.Pointer(&v))`, then `atomic.LoadPointer`/`StorePointer`/`CompareAndSwapPointer` on the `typ` and `data` slots, with a `firstStoreInProgress` sentinel guarding the first store. That layout is a Go runtime detail with **no managed equivalent** — an `any` here is a single `System.Object` reference (one word), and reinterpreting a managed reference as a raw address to poke type/data words simply NREs (the same managed-referent-through-`unsafe.Pointer` wall as the guintptr family). The first *operational* hit was `internal/testlog`'s package-level `var logger atomic.Value`, loaded during `os.Getenv` — so `atomic.Value.Load()` NRE'd on the zero value before any store. The whole file is hand-rewritten (marked `[module: GoManualConversion]`) to store the `any` **directly** in the `Value.v` field and use `Volatile.Read`/`Interlocked.CompareExchange` for the acquire/release ordering and CAS the literal conversion cannot provide; the nil-store and inconsistent-type panics, and `CompareAndSwap`'s by-value comparison (`AreEqual`, matching Go's `i != old`), preserve the spec. Guarded by the `AtomicValue` behavioral test (Load-nil / Store / Swap / CompareAndSwap over typed string values, output-compared vs Go).

**The `internal/reflectlite` mini-bridge (`value_impl.cs` + `swapper_impl.cs`, part of the reflection
bridge).** `sort.Slice`/`SliceStable`/`SliceIsSorted` route through reflectlite —
`ValueOf(x).Len()` and `Swapper(x)` — and the auto forms reinterpret the interface's eface
`{type,data}` words, so the first touch dereferenced a nil `ж<abi.Type>` (sort's `TestSlice`, the
first operational hit: `unpackEface` → `abi.Kind` → NRE). The fix mirrors the full `reflect`
bridge (see `reflect/value_impl.cs`) for exactly the<!-- design: docs/phase4/DESIGN-reflection-bridge.md (internal record) -->
mini-surface sort exercises: `ValueOf`/`unpackEface` build the `Value` over a companion
`partial struct Value { object boxed }` field — `typ_` takes the synthetic `abi.Type` and
the flag takes the Kind bits, so `Kind()`/`IsValid()` keep working from the auto `value.cs`
unchanged — `Value.Len` reads the boxed value through the golib container interfaces
(`@string`/`IArray`/`IMap`), and `Swapper` swaps through golib's non-generic `ISlice` indexer
(which applies the slice window offset, so swaps land on the shared backing store exactly like
Go's). The four declarations are skipped by the converter via the `manualConversionFuncs`
registry (`"internal/reflectlite"` in `go2cs/manualTypeOperations.go`). The registry covers the rest
of reflectlite's bridged surface too
(`Interface()` through `valueInterface`, `Elem`/`IsNil`/`Set`, the type relations and naming — see
*The reflectlite MINI-BRIDGE* below).<!-- history: a Phase-4 bridge increment; Phase-1 synthetic abi.Type -->
Verified by the sort differential: `TestSlice` flips to pass — `sort.Slice` sorts through the
managed Swapper, and its closing `SliceIsSorted` check reads length through the same `ValueOf` path.

**`testing.AllocsPerRun` (`core/testing/testing.cs`, the hand-owned `testing` package).** Go's version counts **mallocs**: it pins `GOMAXPROCS(1)`, runs `f` once as a warmup, then `runs` more times, and returns the `runtime.MemStats.Mallocs` delta divided (as integers) by `runs`. The CLR exposes no malloc counter, so the shim counts go2cs's own runtime allocations instead: golib's `AllocationCounter` is charged at golib's allocation sites, which is the structural mirror of Go's `Mallocs`, and its tally is per thread, which stands in for the GOMAXPROCS pinning (like Go's, `f` is assumed single-threaded — allocations made by goroutines `f` spawns land on other threads and are not observed). The count covers golib's sites only — allocations the C# compiler emits in converted code (closures, params arrays, interface boxing) and BCL internals are outside it — so it is a LOWER BOUND, and the shim also measures allocated **bytes** on the calling thread (`GC.GetAllocatedBytesForCurrentThread()`) as a cross-check. **Zero bytes maps exactly to 0** (0 bytes ⟺ 0 mallocs — and the stdlib tests that use AllocsPerRun overwhelmingly assert zero, e.g. sort's `TestSearchWrappersDontAlloc` and the strings/bytes no-alloc guards); nonzero bytes with a nonzero count report the count per run; nonzero bytes with a ZERO count — allocations the counter did not see — report the byte figure per run, because reporting the zero would be a false pass. Any nonzero result is floored at 1 so amortized sub-one-per-run allocation can never masquerade as the exact-zero case. A converted test asserting a specific nonzero *count* can therefore still diverge, as a loud failure in the differential oracle — the disclosed outcome. (`runs == 0` divides by zero, a runtime-error panic exactly where Go's own integer division panics.) The capability sits in the converter's supported list (`supportedTestCapabilities`, `testConversion.go`), so tests requiring it convert as *included*; guarded by `TestAllocsPerRunCapabilityIsSupported` (converter) and `TestingRuntimeTests.AllocsPerRunMapsZeroExactlyAndReportsBytesWhenAllocating` and `TestingRuntimeTests.AllocsPerRunReportsAGolibObjectCountAndFallsBackToBytesWhenNothingIsCounted` (shim).

**That the CLR offers no COUNT is measured, not assumed, and a nonzero result says which unit it is in.**<!-- r56d --> The value the shim returns is rendered by Go's own `"got %v allocs"` format, so a byte figure was reaching the page wearing the word *allocs* — `crypto/internal/nistec`'s row reads `got 21964011.0`, and nothing on it said that was 21 MB rather than 22 million objects. Since a disclosed divergence may never paper over a go2cs-owned defect, an invisible unit at the seam is itself the defect. The survey behind the claim (net9.0/9.0.18, x64) is recorded on the declaration: the whole public `GC` surface exposes byte totals only; `GetAllocatedBytesForCurrentThread` is exact (40.000 B/object over 1, 10, 1e3 and 1e5 allocations of a 40-byte type) yet cannot separate count from size, one `byte[40000]` and 1,000 40-byte objects both reading ≈40,000 B; `GCAllocationTick` is a byte-threshold *sample*, 378 events per 1,000,000 allocations (one per ≈105,820 B); `GCSampledObjectAllocation` — whose `ObjectCountForTypeSample` payload *would* be a count — raises **zero** events through an in-process `EventListener` in every configuration tried (High `0x200000`, Low `0x2000000`, both, and all keywords `0xFFFFFFFFFFFF`, at Verbose and Informational), with the GC keyword's own tick count as the live positive control; `System.Runtime`'s 27 EventCounters offer only `alloc-rate`, bytes per interval; and runtime events reach an in-process listener **asynchronously** — zero visible immediately after the measured loop, settling ≈117 ms later — so no event-derived figure could be returned by a synchronous call anyway. Accordingly a **nonzero** result records its unit — and both numbers, the count and the bytes — once on the running test (`TestExecution.NoteMeasurementUnitOnce`), landing beside the assert's own message and riding the `TestEvent` into `results.json`; the **zero** case is deliberately left silent, because there the two units agree exactly (0 bytes ⟺ 0 allocations) and a test that passes on the zero answer keeps its output byte-identical to before the seam existed. A true count *is* obtainable from go2cs's own runtime rather than the CLR's — golib allocates essentially every Go-semantic object, so counting there mirrors what Go's `Mallocs` already is, a runtime-owned counter rather than a platform facility (proven by measurement: nistec's P256 body allocates 241,077 golib objects per run for its 21,963,547 bytes) — and that is the count the shim reports: a count that silently omitted allocation sites would be worse than an honest byte figure, so it is taken with its coverage boundary stated (golib's sites only, a lower bound) and the byte cross-check above, which falls back to bytes whenever the counter saw nothing.

The strings suite exposed the two divergence classes this mapping discloses<!-- full analysis:
docs/phase4/StringsBytes-BlockerMap.md, *AllocsPerRun divergence analysis* (internal record) -->: **count-shape
asserts** (`TestBuilderAllocs` wants exactly 1 malloc; the shim's golib object count for the converted
body is higher than that, so it diverges loudly — by design), and **allocation-profile divergences**, where the zero-shape itself
is unsatisfiable because the managed model allocates where Go's compiler doesn't: an addressed
local (`var b Builder` + pointer-receiver calls) heap-boxes per run where Go stack-allocates
(`TestBuilderGrow`'s growLen=0 leg), and `string(r)` materializes a `byte[]` where Go uses a
stack buffer (`TestIndexRune`). Neither class is a shim defect — a malloc-counting shim would
fail the same asserts — and neither is faked.

**A third class is neither, and must not be filed as either: ELIMINABLE inefficiency.** Because zero
maps exactly, a want-zero assert is faithfully representable — so when one fails, the honest reading is
that the converted code genuinely allocates, and the question is *what*, not *whether the unit is
comparable*. `time`'s `TestUnmarshalTextAllocations` (`got 3784 allocs, want 0`) measured out at **3664
bytes/run** for `Time.UnmarshalText`, and profiling `parseRFC3339` — where nearly all of it lives —
attributes it to two shapes, both in shared machinery and both removable:

| Shape | Cost | Why | Status |
|:--|--:|:--|:--|
| `s[a:b]` on a <code>string &#124; &#91;&#93;byte</code>-constrained value | 48 B each | `IByteSeq<T>`'s range indexer returned the **interface**, so the `@string`/`slice<byte>` struct result was boxed | **fixed** — self-referential `IByteSeq<TSelf, T>` |
| `[]byte(s)` on the same (`new slice<byte>(sΔ1)`) | 48 B each | boxed the type-parameter value again to reach the interface | **fixed** — `ToSlice` extension |
| `len(s)` on the same | 48 B each | the `len<T>(IByteSeq<T>)` overload took an interface parameter | **fixed** — `len<TSeq>(TSeq) where TSeq : IByteSeq` |
| `for i, c := range s` over a `slice<T>` | **136 B, fixed** | the range enumerator allocated once per loop, independent of length; the indexed form allocates **0** | **fixed** — struct enumerator |

Six `parseUint` calls at ~232 B each, the closure and delegate for `parseUint` itself (112 B), the
fractional-second scan (~1728 B in the same shapes) and `Date` (~240 B) accounted for the total. None of
it was CLR-necessary: Go monomorphizes the union-constrained generic and stack-allocates all of it, and
nothing here was boxing that a managed model *must* do — it was boxing that the `IByteSeq`
modeling and range lowering happened to do. **So this row was performance work, not a disclosure
candidate** (a disclosure is only for asserts the CLR provably cannot satisfy<!-- see the campaign
charter §5 -->), and it was resolved as such: the range enumerator became a struct (every converted
`for i, v := range s` in the corpus had been paying it), and the union-constraint boxing was removed
wholesale by the self-referential redesign described under
[Allocation-free union-constrained bodies](generic-constraints.md#allocation-free-union-constrained-bodies) — a
`parseRFC3339`-shaped body over `slice<byte>` allocates **nothing** per parse.<!-- measured 0 B/parse where it measured 720; platform not recorded -->

**The disclosed-divergence manifest.**<!-- history: 2026-07-18 ruling, implemented --> These provably
unsatisfiable divergences are disclosed at TEST level, extending the declaration-level
"disclosed-unsupported" vocabulary: an affected package carries a hand-owned, repo-committed
`go2cs_test_disclosures.json` beside its converted sources (never generated — reviewed like
source; deliberately absent from `src/core/.gitignore`'s regenerated-artifact list),
pinning `{name, class, signature, reason}` per divergent test. The `-test-action compare` oracle
(`matchTerminalStatuses`, `testConversion.go`) reclassifies a Go=pass/C#=fail row as
**disclosed-divergent** ONLY when the exact test name is pinned AND the captured C# failure
output contains the pinned signature substring — the converted host attaches each test's
accumulated log text to its terminal event, which is what the signature matches against. The
signature pin is the integrity guard: a pinned test failing with ANY other signature (e.g. an
index-semantics leg regressing) is still a mismatch, a pinned test in any other status pair
(including C#=infrastructure-error) is still a mismatch, and a package with no manifest compares
strictly — sort and utf8 are unaffected. The validation summary discloses the reclassified rows
alongside the excluded declarations (`… N disclosed-divergent (deferred), …`), subtracting
them from the validated count, and the nonzero C# host exit the disclosed failures cause is
forgiven only when `go test` itself was clean and every divergence matched its pin (zero
mismatches — a truncated host run surfaces as one-sided rows and stays fatal). An empty
signature (which would substring-match anything) and duplicate names are load-time errors, never
silent no-ops. Guards: `TestDisclosedDivergenceOracle` (signature match discloses / different
signature still fails / no manifest strict / direction+status pairs never widen) and
`TestDisclosureManifestLoading` (absent-file no-op; empty-signature and duplicate rejection).
First users (history; both manifests have since been relabeled, and every row in them is now `deferred`):
`bytes` (7 alloc-profile rows) and `strings` (3 alloc-count-semantics + 1
alloc-profile), both validated with it.<!-- history: Phase-4 validated packages #3 and #4; utf16 was #5 -->
`unicode/utf16` is the first
to reuse the mechanism as a general tool rather than a bytes/strings special case: its lone
`TestAllocationsDecode` asserts `Decode` returns its non-escaping `[]rune` with **zero** allocations —
which Go reaches only through escape analysis (the test guards itself with `testenv.SkipIfOptimizationOff`),
and which the converted code does not reach today, since the returned `slice<rune>` is a heap allocation.
It discloses one row, classed `deferred` because a named plan would remove that allocation (signature `"Decode allocated "`), while `TestDecode` independently
proves the decoded output is correct — the disclosure covers exactly the allocation profile, nothing else.

**A pin whose GO side is not deterministic — the `hostConditional` annotation.**<!-- ruled by the coordinator 2026-08-20 --> A disclosure asserts *Go passes, C# provably cannot*, so it is only stable
while the **Go** side is stable. `crypto/tls`'s `TestBogoSuite` is the first pinned row whose Go side
is not: `go test` downloads the pinned boringssl module, builds BoringSSL's own runner from it, and
whether that runner passes, expands into its 3,243-row case matrix, or fails is decided per host and
per run by network reachability and by the 10-minute deadline Go's test binary carries by default.
That makes the pin brittle in **both** directions — the sweep goes red when Go starts failing (Go
fail / C# fail reads as an ordinary *agreed failure*, so the row leaves the disclosed set and
`crypto/tls` reports one disclosure fewer than the roster records)<!-- 401 + 1 where the roster recorded 400 + 2 -->, and red again when Go goes back to
passing on a quieter host. Nothing in a go2cs branch can move either reading: the baseline is
`go test -json` over GOROOT's own sources, where the BoGo shim is Go's own test binary.

<!-- At go1.24.13, after the annotation was introduced: the BoGo fan-out was 3,419 rows (1 parent + 1,022
     pass + 2,396 skip), crypto/tls validated at 4759 + 1, and TestBogoSuite agreed pass/pass on its proof
     page, so the annotated entry disclosed nothing there. The other figures in this entry are from the run
     that motivated the annotation. -->

The design **refuses** the broad remedy — accepting agreement-on-failure as satisfying a disclosure
*in general*, which would make every pin self-satisfying the moment its baseline broke for any
environmental reason, quietly decaying *Go passes, C# provably cannot* into *C# fails* — and adopts
a per-row annotation instead. A manifest entry may carry `hostConditional`, whose non-empty value IS
the marker **and** the one sentence naming the environmental dependency (so a row can never be marked
without saying what it depends on; a blank one is a load-time error, like an empty signature). An
annotated row is accepted in **exactly two shapes** and accounts as **disclosed — never as matching**
in both: Go pass / C# fail (the pinned divergence) and Go fail / C# fail (agreement, where the Go
premise itself fails). The roster arithmetic is therefore host-stable — `crypto/tls` reads the same validated and
disclosed counts on every machine. Go-side subtest children of an annotated row ride the existing withdrawal rule in the
second shape too, because shape (b) is precisely the shape in which Go DID reach its fan-out;
without that, `TestBogoSuite`'s 3,243 case rows land as one-sided mismatches on a run where the
converted side never moved. **The tolerance is confined to the half that was never deterministic:**
the signature pin governs both shapes, so a C# failure that moved is a strict mismatch under the same
wording the first shape uses, a C# side that starts passing leaves the disclosed set and the sweep's
`disclosed count moved` check fires, and an *unannotated* row gains no second shape at all. Only a
row with accepted rooting evidence is annotated; `TestBogoSuite` is the first and only
member. The generated proof page renders the row's own note from the manifest — naming the
dependency and both accepted shapes, the model the roster's `internal/zstd` row sets — rather than
carrying a hand edit a regeneration would drop. Guards:
`TestHostConditionalDisclosureAccountsInBothShapes` (both shapes disclose; a moved C# signature is a
mismatch; a C# side that starts passing leaves the set; an unannotated row stays an ordinary
agreement), `TestHostConditionalRootWithdrawsGoOnlyDescendantsWhenGoFails` (the flood exclusion, with
the un-annotated control that floods), `TestHostConditionalRowRendersDisclosedWhenBothSidesFail` (the
page's totals, its disclosed marker and the note) and `TestHostConditionalMarkerMustNameItsDependency`.
Shape (b) cannot be forced on a host whose Go BoGo run passes, so those fixtures ARE its proof.

**The reflect TYPE-RELATION mirrors + Convert.**<!-- history: Phase-3 continuation, 2026-07-26 --> Go's descriptor
model reaches its type relations by **descriptor specialization**: when `Kind() == Interface` the
`*abi.Type` IS an `interfaceType` allocation, so `implements()` does
`Reinterpret<abi.Type, interfaceType>` and walks `.Methods`; `ptrTo` builds a `ptrType` prototype
through an eface reinterpret; `FieldByName` reinterprets to `structType` and walks `.Fields`. Behind
a **synthesized** descriptor none of that layout exists — the reinterpret produces a struct whose
promoted-embed box is default, and the first read throws from `ж.ValueSlot` ("Cannot get reference
to value…", the encoding/gob type-initializer crash). Reinterpret-specialization is therefore a
class of descriptor reads that can never be honored behind the bridge; each surface severs at its
semantic boundary onto the SAME golib machinery emitted asserts use: `rtype.Implements` /
`rtype.AssignableTo` over `GoReflect.GoImplements` (mirroring the reflectlite increment-1 forms),
`PointerTo` synthesizing the managed `ж<T>` pointer type (canonical via `toType`),
`rtype.FieldByName` over the shared `GoFields` projection (direct fields first, then Go's
breadth-first search over embedded fields, `fieldByMatch`), `rtype.FieldByNameFunc` over the same search,
and `Value.Convert` over `GoReflect.TryConvertTo` — THE convertibility relation<!-- the recorded R-13 remedy -->,
severing the `cvtInt → makeInt → unsafe_New` stub chain (internal/fmtsort's
package-level `ct()` table)<!-- R-14 -->. `Value.Cap`/`Value.SetLen` join over the golib container interfaces
(gob's `decodeSlice` probes `Cap() < n` then re-lengths the header — SetLen writes the re-windowed
slice back through the aliased box), and the hand-owned `rtype.Field` stamps the single-hop
`StructField.Index` — an empty Index made the auto `FieldByIndex` return the struct ITSELF, so
gob's `encodeStruct` walked every wireType field as the whole struct. Demonstrated consumers:
encoding/gob's init + Encoder/Decoder engines (a struct round-trips end-to-end), go/token's
`TestSerialization` (FileSet through gob), internal/fmtsort. Registered in
`manualConversionFuncs["reflect"]`; the validated fmtsort/go-token test suites are the operational guards.

**The type NAME is a descriptor read too — `reflectlite`'s `rtype.String`.**<!-- history: 2026-08-02 --> The same
class as the specialization reads above, at its quietest. Go's `rtype.String()` is
`t.nameOff(t.Str).Name()`: `Str` is a **name offset** into the linker-built name blob, resolved by
pointer arithmetic from the descriptor's own address. A synthesized descriptor has no blob and no
`Str`, so the mini-bridge's `String()` answered `""` for every type — and answered it **silently**,
because `""` is a legal name for an unnamed Go type, so nothing panicked and no read faulted; the
empty string simply propagated into whatever the caller was building. `context`'s `stringify`
fallback (the arm for a key type with no `String()` method) printed
`context.Background.WithValue(, c1k1)` where Go prints
`context.Background.WithValue(context_test.key1, c1k1)`. That is the failure mode worth recording:
a descriptor read that cannot be honored does not always throw — this one degraded to a
plausible-looking empty field, and only a differential caught it.

`reflect`'s own `rtype.String` is hand-owned over `GoReflect.GoTypeName`; this<!-- history: since Phase 1 -->
is the identical answer for the mini-bridge (`internal/reflectlite/type_impl.cs`, registered as
`manualConversionFuncs["internal/reflectlite"]["rtype.String"]`), so the full bridge and the mini
bridge cannot disagree about what a type is called. Array dims ride along exactly as on the
`reflect` side — a descriptor that knows its length renders Go's `[N]T` rather than `[]T`. The
managed nesting supplies the package qualifier: `key1` is declared in class
`context_test_package`, stamped `[GoPackage("context_test")]`, so `GoQualifiedName` recovers
`context_test.key1` — including for a `-tests` external test package, whose Go-visible package name
is the stamp's authority rather than the class name.

**Blast radius, measured rather than assumed:** within `reflectlite` only three call sites reach
`String()` — `stringify`/`contextName` (the fix), and the `assignTo` and `elem()` **panic
messages**, which merely become legible. No comparison logic consumes it: `rtype.Name` answers from its
own `TFlagNamed` stamp (below), not from `String()`, and the `haveIdenticalType`/`directlyAssignable` chain that
would consume `Name()` is dead behind the hand-owned `Implements`/`AssignableTo`.
<!-- history: when the String() fix landed, rtype.Name still answered "" for every type, because HasName() read a
TFlagNamed bit synthesizeDescriptor did not yet set; the HasGoName stamp described below closed it. --> `errors` — the
mini-bridge's other consumer — never reaches `String()` at all (`Comparable`/`Kind`/`Implements`/
`AssignableTo`/`Elem`/`Set`/`IsNil` only), and re-validates unchanged. Demonstrated
consumer: `context`'s `TestValues`. <!-- figures: errors 61/61; context 36/38 -> 37/38, the remaining failure
TestAllocs, the measured alloc-count disclosure --> `rtype.Name`, the next gap of this shape, is closed the same way
(see *`reflect.Type.Name()`* below, whose `HasGoName`
gate stamps `TFlagNamed`).

**The method COUNT is a descriptor read too — `rtype.NumMethod`, the gate on json's Unmarshaler
discovery.**<!-- history: 2026-08-02 --> The same silent-degradation class as the NAME read above. Go's
`rtype.NumMethod` counts `uncommon()` method tables — trailing descriptor allocations the linker
lays out after the `abi.Type`, which a synthesized descriptor never populates — so it answered
**0 for every concrete type**, and answered it silently, because 0 is the correct count for most
types and nothing downstream faults on it. The consequence hid one hop away: `encoding/json`'s
`indirect()` only ATTEMPTS its `Unmarshaler`/`TextUnmarshaler` interface assert behind
`v.Type().NumMethod() > 0`, so no custom `UnmarshalJSON`/`UnmarshalText` was **ever** dispatched —
every `json.Unmarshal` into `time.Time` fell through to the raw-struct path and died with
`json: cannot unmarshal string into Go value of type time.Time` (time's `TestTimeJSON`; in
`TestUnmarshalInvalidTimes` the miss inverted the failure — `{}` decoded *silently* where
`Time.UnmarshalJSON` rejects it). The marshal side never had the problem: `newTypeEncoder` gates on
`Implements`, which is hand-owned (see the type-relation mirrors above).

Severed at the same semantic boundary as every read of this class: the hand-owned `rtype.NumMethod`
(`reflect/value_impl.cs`) answers over golib `GoReflect.GoMethodCount` →
`TypeExtensions.GoMethodSetCount`, which counts over `GetGoMethodSetCandidates` — the **same
candidate source** the structural probe (`StructurallyImplements`) and the duck-typing shell binder
resolve through, so the NumMethod gate and the interface assert behind it can never disagree about
a method set (a count from any other source could answer 0 for a set the assert would bind, and the
gate would silently re-skip the dispatch this fixes). Candidates are deduplicated by **projected Go
name** — one Go pointer-receiver method reaches the registry in two emitted shapes (the
RecvGenerator's `ж<X>` overload and the original `this ref X` extension) — and
exported-ness is judged Go's way (first rune uppercase) on the projection, after the same leading
collision-marker strip `GoMethodNameMatches` applies. Go's kind split is preserved: an interface
type counts ALL its methods (`GetInterfaceMethodNames`, instance members only — the golib static
`As<T>` helpers stay invisible), the empty interface (`object`) counts 0, a concrete type counts
exported only, with `ж<X>` seeing X's value- AND pointer-receiver methods and a plain X only the
value-receiver ones; an adapter shell answers as the Go dynamic type it stands for, mirroring the
`KindOf`/`ElementType` unwrap.<!-- R10 --> The count is memoized per (element, pointer-ness) and cleared
on assembly load with the candidate cache that feeds it.

One root, four symptom shapes — the guard (`tests/Behavioral/JsonUnmarshalerDispatch`) locks all
four against `go run`: unmarshal into `&t` directly (the Pointer-kind gate), whole-value dispatch
of a non-string JSON value (the error path), a user-declared named type with a pointer-receiver
`UnmarshalJSON` (dispatch is not stdlib-specific), and unmarshal into struct FIELDS (the
`Name() != "" && CanAddr()` → `Addr()` route through the field-alias box). Demonstrated consumer:
time's `TestTimeJSON` and `TestUnmarshalInvalidTimes`. `rtype.Method(i)` stays auto and still reads
the same absent tables — the recorded next gap of this shape: a `NumMethod() > 0` gate now lets a
method-ENUMERATION loop (`for i := range t.NumMethod() { t.Method(i) }`) get further than before,
and the first consumer that walks one demonstrates it.

**…and the count and the WALK are ONE increment — `Type.Method(i)`, `Value.Method(i)`,
`MethodByName`.** The count above cannot ship without the walk.<!-- history: 2026-08-03 --> `math/rand`
and `math/rand/v2`'s `TestRegress` enumerate every generator method — `typ.Method(i).Name`,
`rv.Method(i)`, `mv.Type()`'s `NumIn`/`In`, `mv.Call(args)` — against a golden output table, and
with the count alone, both fail with `panic: reflect: Method index out of range`. The lesson is general and
worth stating as a rule: **a truthful count is a PROMISE that the table behind it can be indexed.**
While `NumMethod` answered 0 the enumeration loops were unreachable and their auto `Method(i)`
(which reads the same absent `uncommon()` tables) could not be observed; making the count truthful
is exactly what made them reachable. A descriptor read and the gate in front of it belong in one
increment.
<!-- history: the NumMethod count first shipped alone and was reverted when the next all-package sweep
     reached the walk (math/rand and math/rand/v2 went from validated to the Method index panic). -->

The whole table is now ONE list — `TypeExtensions.GetGoMethodSetEntries` — and `NumMethod` is its
`.Count`, so a size and an order can no longer be derived separately and disagree. It is built over
`GetGoMethodSetCandidates`, the same candidate source `StructurallyImplements` and `AdapterBinder`
resolve through, then: deduplicated by projected Go name (keeping the shape a delegate can bind —
a `this ref X` receiver cannot be a `Func<>` parameter, and the RecvGenerator's `ж<X>`
overload always sits beside it), exported-only for a concrete type, and **sorted ORDINALLY by Go
method name**, which is Go's own method-table order (verified against `go run`: a promoted embedded
method sorts *in place*, it is not appended).

A **method value is an ordinary bound delegate**, and that is the design's whole economy. Go
carries `v.Method(i)` as the receiver's own Value plus a `flagMethod` bit with the index packed
into the flag, then rebuilds the signature (`typeSlow`) and re-resolves the receiver
(`methodReceiver`) on every use — all descriptor reads. The bridge instead BINDS the receiver into
a managed delegate at `Method(i)` time, so the result is a Kind-Func Value and everything
downstream is reuse rather than new surface: `mv.Type()` is the ordinary canonical Type of a
delegate, `NumIn`/`In`/`NumOut`/`Out` are the existing `TryFuncShape` readers, and `mv.Call(args)`
is the existing `Value.Call` **unchanged** — with the receiver already absent from the signature,
which is precisely Go's method-value contract. `Type.Method(i).Func` is the same delegate UNBOUND
(receiver first), Go's contract for the type side, and `Value.MethodByName` needs no hand-own at
all: it composes the hand-owned `rtype.MethodByName` and `Value.Method`.

Binding is **expression-compiled, and that is not a preference**: `Delegate.CreateDelegate(type,
firstArgument, method)` cannot close over a VALUE-type first argument (measured — `ArgumentException`)
and Go value receivers are by-value structs, so the closed-delegate form fails for every
value-receiver method, `time.Time`'s entire method set included. Each `MethodInfo` is compiled once
into a `Func<object?, Delegate>` factory (a nested lambda — the outer takes the receiver, the inner
IS the bound Go-signature delegate), so a bind costs a closure allocation, not a compile. A
value-receiver method reached through `*X` is handed a COPY of the pointee, Go's rule.

**A `this object` extension method is golib plumbing, never a Go method** — and filtering it is a
correctness fix, not tidiness. `GetGoMethodSetCandidates`' assignability safety net (there for
promotion and base relationships) is satisfied by EVERY type when the receiver is `object`, so
`TypeExtensions.TryCastAsInteger(this object, out ulong)` was entering every type's method table —
and entering it **nondeterministically**, because the candidate scan is redone whenever a late
assembly load clears the caches: the same binary reported `NumMethod` **4 or 6 for the same type**
depending only on which assemblies had loaded by the first read (it reproduced under the behavioral
runner's redirected stdout and not under a console). That also means the shipped-then-reverted
count was wrong in a way nothing could observe. It is filtered in the method-TABLE builder rather
than in the shared candidate source, whose admission rule the duck-typing assert and the shell
binder also read: a Go METHOD SET is a stricter question than "could this extension method dispatch
on this value?".

Guard: `tests/Behavioral/ReflectMethodTableWalk` locks the surface against `go run` — count/walk
agreement and sorted order, a value type's set excluding pointer-receiver methods, a bound
pointer-receiver call MUTATING the receiver across calls, a value-receiver method bound through a
pointer, a no-result method, `MethodByName` round-tripping to the same index (and both absent-name
forms), the unbound `Method.Func` called receiver-first, promoted-embed ordering, and an interface
table whose method value dispatches to the dynamic value. Demonstrated consumers: `math/rand`
and `math/rand/v2` validate in full with `TestRegress`
genuinely walking (the converted bridge reports `*rand.Rand NumMethod: 16` in Go's order and
`Intn(1000000000) = 526058514`, matching `go run` — where before the pair it reported 0 and the
test passed VACUOUSLY, executing none of its 320 golden comparisons); `time`'s two JSON rows
pass with it.<!-- 146 -> 148 pass of 159 when measured --> The next gaps this recorded — `MakeFunc`,
variadic `Call`/`CallSlice`, and `reflectlite`'s `rtype.Name` — are hand-owned too
(`manualConversionFuncs["reflect"]`; `rtype.Name` through the `TFlagNamed` stamp below).

<a id="variadic-call-and-makefunc-under-native-aot"></a>
**A variadic `Call` and `MakeFunc` work under Native AOT through compiled trampolines that go2cs-gen
registers.** A converted Go variadic takes its tail as golib's `variadic<T>` pack, so it is a golib `Funcꓸꓸꓸ<…>` or
`Actionꓸꓸꓸ<…>` delegate, and `reflect` calls or makes one through a generic trampoline closed over that
delegate's own type arguments (`GoReflect.VariadicRegistry.cs`). The JIT closes such a trampoline for any types.
Native AOT has code for it only when compiled code named the instantiation, and a value type such as `@string`, a
converted struct or `uintptr` gets no shared code. So go2cs-gen registers the trampolines, through
`GoReflect.RegisterVariadicFunc` or `RegisterVariadicAction`, for every variadic signature that can reach
`reflect` from its compilation:

* a func value converted to an interface, and a func type nested in the parameters or results of such a value
  (`EscapeRegistryGenerator`'s `VariadicRegistration`, on the same walk that registers the escaping containers);
* a variadic method, whose arms in the type's generated `IGoMethodSet` part register both its method-func and its
  method-value signature before `reflect` takes either (`MethodSet.cs`).

The escape registry's registrations are queued when the package loads and run on the registry's first miss
([Run-time registrations wait for the first lookup that misses](source-generators.md#run-time-registrations-wait-for-the-first-lookup-that-misses)),
so a lookup that finds no trampoline first runs the queue, then looks again. A signature still unregistered after
that is closed by `MakeGenericMethod`: always under the JIT, and under Native AOT when every type argument is a
reference type. Under Native AOT a family with a value-type argument is refused by name, as a Go panic that
`recover` can catch (`go2cs: reflect cannot call or make the variadic func …`), naming the family and the missing
registration, never the runtime's missing-native-code exception. No Native AOT measurement of this path records its
platform, so none is quoted here.

Guards: the behavioral test `ReflectVariadicCall`; GolibTests' `GoReflectBridgeClosureTests`
(`ARegisteredVariadicSignatureIsServedByItsCompiledTrampolines`,
`AnUnregisteredValueTypeVariadicIsRefusedByNameWithoutDynamicCode`); GenTests'
`EveryEscapingVariadicFuncSignatureIsRegistered` (`EscapeRegistryGeneratorTests`) and
`AVariadicArmRegistersItsSignatures` (`GoMethodSetTests`); and GolibTests' `DeferredRegistrationTests`
(`TheFirstVariadicMissRunsTheQueuedEscapeRegistry`).
<!-- golib: src/core/golib/GoReflect.VariadicRegistry.cs:26-28 (`go2cs-gen calls one of these for every variadic signature that can`),
     :49-53 (`GoDeferredRegistrations.EscapeRegistry.RunFor(familyType)`), :82-83
     (`if (!golib.TypeExtensions.IsDynamicCodeSupported && System.Array.Exists(typeArguments, static argument => argument.IsValueType))`),
     :100 (`go2cs: reflect cannot call or make the variadic func`). go2cs-gen: src/gen/go2cs-gen/EscapeRegistryGenerator.cs:547
     (`internal static string? VariadicRegistration(Compilation compilation, INamedTypeSymbol package, ITypeSymbol type)`),
     src/gen/go2cs-gen/MethodSet.cs:482 (`private static string? Registration(Compilation compilation, IReadOnlyList<string> parameters, string variadic, string returns)`),
     :443 (`Registration(compilation, [receiverType, .. shape.Parameters], shape.Variadic, shape.Returns)`), :137-138
     (`body.Append(register);`). Guards: src/tests/GolibTests/GoReflectBridgeClosureTests.cs:173
     (`public void ARegisteredVariadicSignatureIsServedByItsCompiledTrampolines()`), :209
     (`public void AnUnregisteredValueTypeVariadicIsRefusedByNameWithoutDynamicCode()`);
     src/tests/GenTests/EscapeRegistryGeneratorTests.cs:373 (`public void EveryEscapingVariadicFuncSignatureIsRegistered()`);
     src/tests/GenTests/GoMethodSetTests.cs:340 (`public void AVariadicArmRegistersItsSignatures()`);
     src/tests/GolibTests/DeferredRegistrationTests.cs:178 (`public void TheFirstVariadicMissRunsTheQueuedEscapeRegistry()`). -->

**A ZERO test is a descriptor read too, and this one had degraded to a CONSTANT — `Value.IsZero`,
`Value.Grow`, and the named-string `Len`.**<!-- history: 2026-08-03 --> Go's `IsZero` is three reads over flat
memory: an `Equal` function pointer compared against the shared `zeroVal` buffer, a
`TFlagRegularMemory` all-bits-zero scan, and — when the value is not `flagIndir` — plain
`v.ptr == nil`. A synthesized descriptor populates none of them, and the bridge never populates
`v.ptr` or `flagIndir` at all, so the Array and Struct arms both fell straight to that last test and
answered **true for every array and every struct, whatever it held**. Measured against `go run`
before the fix: `[2]uint8{1,2}`, `NA{1,2}`, `inner{N:1}`, `outer{P:&n}` — every one of them
`IsZero=true` in C# and `false` in Go. This is the `""`-type-name and `NumMethod`-0 family again,
and the worst-behaved member of it so far: `true` is the correct answer for the zero value of the
same type, so nothing faults and nothing looks wrong.

A **fourth** read failed independently and had to land with it. `IsZero`'s String arm is
`v.Len() == 0`, and `Len` answered through the golib container interfaces — a named slice is an
`IArray`, a named map an `IMap` — but a `type NS string` wrapper implements none of them, so it fell
to the `0` default. Every non-empty named string therefore reported itself both length-0 and zero.
`String()` had always unwrapped such a wrapper; `Len` now does the same, gated on Kind String.
That pairing is the gate-and-read rule above (a descriptor read and the gate in front of it land together) in its second form: **`IsZero`'s String arm is a GATE on `Len`,
so the gate and the read behind it are one increment** — fixing the arms without `Len` would have
left named strings silently zero, and fixing `Len` without the arms would have changed nothing.

The managed `IsZero` is Go's own recursive definition with the memory shortcuts *removed*: a
composite is zero exactly when every element (Array) or field (Struct) is, scalars test against
their zero, and the nilable kinds are `IsNil`. That is precisely the walk the shortcuts stand in for
— Go falls back to it itself when a type is not comparable and not regular-memory — so it needs no
descriptor state beyond `Index`/`Field`/`NumField`, which the bridge already answers. Go's blank-field
skip (`Name != "_"`) is preserved.

`Value.Grow` shares the root and the remedy shape: it reads a `*unsafeheader.Slice` off the same
never-populated `v.ptr`, so it **nil-deref'd for every caller** — `reflect.ValueOf(&s).Elem().Grow(1)`
on a `[]byte` prints `4 8` in Go and panicked here. It is now an ordinary managed reallocation
(golib `GoReflect.GrowSlice`) written back through the aliased box exactly as `SetLen` does, coerced
into a named slice wrapper's slot through the single convertibility relation. Two details are
load-bearing: growth **within** the existing capacity writes nothing at all, because Go reaches
`growslice` only past the capacity and a spurious write would detach any other view still sharing the
backing store; and the capacity landed on is Go's `growslice` answer, the same function `append` grows
through ([slices-and-arrays.md](slices-and-arrays.md#append-grows-a-slice-exactly-as-gos-growslice-does)),
which GolibTests' `GoGrowSliceTests` pins for `reflect.Value.Grow` too. This guard test asserts `cap >= n`.

Guard: `tests/Behavioral/ReflectZeroAndGrow` pins all four against `go run` — raw and named strings,
raw and named arrays (zero and non-zero, including an array OF named strings), the nil-vs-empty
distinction for slices and maps, structs made non-zero through a nested named-string field alone,
zeroness reached through an interface, and Grow from a nil slice / within capacity / past it /
with `Grow(0)`. Demonstrated consumer: `encoding/gob`, whose `gobEncodeOpFor` skips a field on
`!state.sendZero && v.IsZero()` — so the encoder was omitting non-zero named-string and array fields
from the wire entirely, visible as `v = "", want "forty-two"` on the value fields while the pointer
fields of the same type passed.

**Deliberately not populated as Go's: `MapType().Hasher` and `Key.Equal` cannot be honored at all.**
Without the hand-own described below, the `unique`/`net` wall is a map descriptor whose `Hasher`/`Key`/`Elem`
are unpopulated, so the auto-converted hash-trie map's delegate construction fails on the first field it touches. Populating
them looks like the same shape as the reads above and **is not**, because the contract differs in
kind: `Hasher(unsafe.Pointer, uintptr) uintptr` must hash *the value at an address*, and the address
the call site produces cannot name a managed value. Measured, three ways: two boxes holding equal
`@string` values necessarily have **different** addresses (so an address-derived hash can never make
`unique.Make("hello")` agree with itself — the package's entire purpose); a box whose pointee
contains a reference has no pinnable slot and its address **moved across a forced GC**; and the
`unsafe.Pointer` handed to the delegate carries no link back to its source box by construction, its
constructor taking a `uintptr`. The key and elem *types* ARE recoverable from the descriptor's
carried `System.Type` — but populating those alone would be actively worse than the present failure:
`Key.Equal` is the comparability SIGNAL (a pointer-identity compare, not a value compare), so a
half-populated descriptor turns a loud construction failure into a map that silently mislays every
key. That is the gate-and-read lesson inverted — **a descriptor field whose read cannot be honored must
not be populated to look truthful** — and it is why the fix sits one layer down rather than half
here (the `HashTrieMap` hand-own below takes it; `MapType()` itself is synthesized with a
seed-only `Hasher` that ignores the address, which is a different contract — see *`abi.Type`'s
SPECIALIZATIONS are synthesized*). A program that reads the descriptor through a struct of its own does get a hash function and
an `equal` that read the values: an `unsafe.Pointer` now carries the box it was taken from, which these find
([a type descriptor read as a struct of the program's own](pointers.md)). The remedy is one layer down and outside these files:
`internal/sync.HashTrieMap` (`internal/concurrent.HashTrieMap` at Go 1.23)
is a managed-referent raw-metal case whose *contract* (a concurrent map over comparable `K`) the CLR
answers natively while its *mechanism* (hash the bytes at an address) it cannot, so it is hand-owned
whole-file (`src/core/internal/sync/hashtriemap.cs`) on the `sync.Mutex` precedent — see
[`internal/sync.HashTrieMap`](#internalsynchashtriemap--a-managed-map-where-go-seeds-itself-from-maptypehasher).

**Pointer order tokens — `Value.Pointer()`/`UnsafePointer()` (golib `PointerOrderToken`).** Go
programs order pointers *arithmetically* (`cmp.Compare(a.Pointer(), b.Pointer())` —
internal/fmtsort's map-key ordering of `*T`/`chan`/`unsafe.Pointer` keys), so the bridge's token
must be more than stable-per-instance: **equal Go pointers must token equally, and same-storage
element pointers must order by element index** (Go's `&a[0] < &a[1] < &a[2]`). `INilPointer` gains
the `PointerOrderToken` surface (a DIM default of per-instance identity): `ж<T>` answers nil → 0,
a native alias → its real address, an array/slice-element reference → the canonical backing
storage's identity in the high bits with the ABSOLUTE element index below (the same
`CanonicalElement` reduction pointer equality uses), a struct-field reference → source identity ×
field-identity token, a heap box → the referent's identity; `unsafe.Pointer` (whose VALUE is a
real pinned address) overrides with the address itself; `channel<T>` answers through its shared
core's identity, so every struct copy/boxing of one channel reports ONE token — what makes
sorting channels by `Pointer()` self-consistent (fmtsort's `makeChans` pre-sorts by the same
key). Tokens are order keys consistent with pointer equality, never an identity substitute
(distinct storages can collide); generated named pointer/channel wrappers keep the DIM default —
a recorded fidelity residual with no consumer. The fmtsort test suite (TestCompare/TestOrder)
is the operational guard.

**…except a TYPE DESCRIPTOR pointer, which orders by the type's NAME.**<!-- history: 2026-08-10 --> The same
`Value.Pointer()` carries one ordering that is visible in ordinary program output rather than only
in a map of pointers: fmtsort's `reflect.Interface` arm orders interface-kinded map keys by dynamic
type, and it does that by comparing the two descriptors as pointers —
`compare(reflect.ValueOf(a.Elem().Type()), reflect.ValueOf(b.Elem().Type()))` recurses into the
`ΔPointer` arm — so this token *is* the printed order of `fmt.Println(map[I]int{…})`. Go answers with
the linker's type-section address, which is unspecified by its own admission (fmtsort's
`TestInterface`: "the relative ordering of types is unspecified", asserting only that same-type keys
group) and is not a function of anything the managed side can see. The identity-hash fallback above is
*worse* than unspecified for this case — CoreCLR draws an object's identity hash from a per-thread
PRNG, so the token is fixed per build but unrelated to the type, and the printed order flips whenever
an unrelated edit shifts how many hashes are drawn first. `reflectPointerToken` therefore routes a
`ж<rtype>`/`ж<abi.Type>` through `typeDescriptorNumber`, which gives each type **a number of its own, in
the order of the types' printed names**. A program may key a table on that number (`ugorji/go/codec`
keys its functions on `reflect.ValueOf(t).Pointer()`), so two types may not share one, as they did while
the number was the first eight bytes of the name: `main.User` and `main.UserID` were one. The number is
now the name's first eight characters (the name `Type.String()` prints) read as digits in base 97, with room
for 1,176 types between two such numbers; a hash of the whole name picks the place there, and a type whose
place is taken gets the next free number, for the life of the process. So types whose names differ in the
first eight characters order by name, types with one beginning order alike in every run, and no two types are
one number. Matching Go's layout order is not on offer and would not be a property Go promises.
Guarded by the fmtsort test suite (TestInterface's grouping) and the
`InterfaceInheritance` behavioral test's output comparison, which is what caught the PRNG model
landing tails; and by `ReflectTypeIdentity`, which counts the numbers of 33 types with alike names and of 400
types made at run time.
<!-- Full derivation: [`docs/phase4/DESIGN-reflection-bridge.md`](../phase4/DESIGN-reflection-bridge.md) (internal record, unlinked 2026-10-26, OQ-1). -->

**EXPORTEDNESS is a descriptor read too, and the value side had been right about it all along —
`StructField.PkgPath`.**<!-- history: 2026-08-11 --> `reflect.StructField.IsExported()` is nothing but
`f.PkgPath == ""`, and Go fills `PkgPath` with the declaring package's import path for an
unexported field (`type.go`: `if !p.Name.IsExported() { f.PkgPath = t.PkgPath.Name() }`). The
hand-owned `rtype.Field(i)` left it unset — the field's own comment said so, on the reading that no
truthful read backed it — so `IsExported()` answered **true for every field of every converted
struct**. Silent, like every member of this family: `""` is the correct `PkgPath` for the exported
fields that are most fields, so nothing faulted and nothing looked wrong.

The consequence is a **guard that can never fire**. `encoding/asn1` opens both its struct arms —
`parseField` and `makeField` — with

```go
for i := 0; i < structType.NumField(); i++ {
    if !structType.Field(i).IsExported() {
        return StructuralError{"struct contains unexported fields"}
    }
}
```

so `Marshal(unexported{X: 5, y: 1})` returned a **nil** error where Go returns that structural
error, and `Unmarshal` ran straight past the refusal into `parseField(val.Field(i), …)` on the
unexported field, where `SetInt` reached `mustBeAssignable` and panicked
(`TestUnexportedStructField`). Note what that panic proves: the two halves of the read-only model
had degraded **independently**. `Value.Field` already stamped `flagStickyRO` for an unexported
field — from `GoReflect.GoFields`, the same projection the type side walks — so `CanSet()`/
`CanInterface()` were correct and the write was correctly refused; it was only the TYPE-side
descriptor that had no answer, which is why a package that *probes* settability got no warning
while a package that simply *writes* got a clean Go-shaped panic. `PkgPath` now derives from the
same projection's `Exported` bit plus `GoReflect.GoPackagePath` (the package identity the managed
nesting carries, already `rtype.PkgPath`'s source), so a probe of the type and a write through the
value cannot disagree about a field.

Two neighbouring `StructField` members stay unpopulated, for two different reasons worth keeping
apart.<!-- The inverse-atomic rule is recorded as the r39d rule, and the gate-and-read rule as increment 6's, in the
     reflection-bridge records. --> **`Offset`** is the inverse-atomic rule — a descriptor field whose read cannot be honored must not be
populated to look truthful: a Go byte offset exists to be added to a data pointer, and managed
storage has no such pointer. (`abi.StructType` does populate `Offset`, and correctly: its consumers
— `unique`'s clone sequencer, `internal/reflectlite` — read it as layout metadata, never as an
address to walk.) **`Anonymous`** is the opposite case: it IS knowable, since the converter declares
each embedded field where Go declares it and marks it `/*embed*/`, and it is populated (see *An EMBEDDED
field is an embed to `reflect`* below).
<!-- history: Anonymous first waited on field ORDER, because go2cs-gen declared the promoted-embed backing box
     after the declared fields, so struct{X; y; Inner; inner; Ptr} walked as X, y, Ptr, Inner, inner; GoFields'
     reorder by the all-fields constructor and the Anonymous projection landed together. The converter has since
     declared embeds in place (src/go2cs/visitStructType.go:1280 `// declaration order, marked like every other embed:`). -->

Guard: `tests/Behavioral/ReflectUnexportedFieldFlags`, byte-identical to `go run` — the indexed
walk's `IsExported`/`PkgPath`/`Tag`, `FieldByName` carrying the same flags (including the blank
field, which Go also reports unexported), a field-for-field assertion that the type side and the
value side AGREE (`v.Field(i).CanSet() == t.Field(i).IsExported()`), and the consumer shape itself:
a decoder that probes before writing must be able to refuse with a returned error rather than a
panic. Demonstrated consumer: `encoding/asn1`'s `TestUnexportedStructField`.

**A func PARAMETER is the one position an array's LENGTH cannot be recovered from — the `/*[N]*/` comment.**
A Go array's length is part of its type, and it is the one part the managed emission<!-- history: 2026-08-11 -->
cannot carry: `[32]byte` renders as golib `array<byte>`, and C# has no const generic parameter to
hold the 32. The bridge has always answered that by recovering the dimension from a live source
instead, and the two it had covered every position that mattered — a VALUE measures itself
(`GoReflect.ArrayDimsOfValue`), and a struct FIELD reads it off a cached zero instance of the
declaring struct, because the converter emits the dimension as a field initializer (`= new(32)`)
that the generated parameterless constructor runs.

A func parameter has neither. There is no value at a type-only position, no initializer to read,
and the emitted delegate type is a bare `Func<array<byte>, bool>` that `func([32]byte) bool` and
`func([64]byte) bool` **share**. So `reflect.TypeOf(f).In(0)` answered a dims-less array descriptor:
`Len()` 0 and `String()` `"[]uint8"` — which does not even read as an array — and `reflect.New`/
`reflect.Zero` of it built a **zero-length** array. `testing/quick` is the consumer that shows what
that costs, because its generator allocates the argument from the parameter type alone
(`v := reflect.New(concrete).Elem()`, then `for i := 0; i < v.Len(); i++`): every property test over
a fixed-size array ran against the EMPTY value. `crypto/internal/edwards25519`'s
`TestScalarSetCanonicalBytes` indexed `in[len(in)-1]` and panicked with `index out of range [-1]
with length 0`; its sibling `TestScalarSetUniformBytes` reported `failed on input [0]uint8{}`, which
names the empty array outright.

<!-- attribute-shown: a converted func literal, local function, func type or interface method keeps [GoArrayDims] -->
The datum therefore has to live at the parameter, and it does, outermost dimension first, from
the single `generateParametersSignature` all three signature builders share. On a func or method
declaration it is Go's own prefix in a comment before the type, `/*[32]*/` (`[2][3]int` ⇒ `/*[2][3]*/`),
which go2cs-gen records on the declaring type. A func literal, a local function, a func type and an
interface method have no declaration a record can name, so there it stays the attribute
`[GoArrayDims(32)]` (`[GoArrayDims(2, 3)]`).

```go
f1 := func(in [32]byte, sc Scalar) bool { … }      // edwards25519's scalar_test.go
```
<!-- illustration: not converter output -->
<!-- attribute-shown: a converted func literal keeps [GoArrayDims] on its parameters -->
```csharp
var f1 = ([GoArrayDims(32)] array<byte> @in, Scalar sc) => { … };
```

`GoReflect.FuncParamDims` reads it back off the delegate **INSTANCE** —
`Delegate.Method.GetParameters()`, which resolves to the real declaration for every shape go2cs
emits (a declared func used as a method group, a non-capturing lambda, a capturing lambda's
display-class method, a natural-typed lambda, a local function) — and `abi.TypeOf` stamps it as
descriptor cargo beside `arrayDims`, so `reflect.Type.In(i)` hands out an array type that knows its
length. The cargo joins BOTH interning keys (`abi.descriptorDimsKey`, shared with reflect's
`canonType`) for the reason the array dims are already in them: `func([32]byte) bool` and
`func([64]byte) bool` are distinct Go types over one managed delegate type, so interning them
together would let whichever arrived first answer `In(0).Len()` for both.

Three boundaries are deliberate. A **defined** (named) array type is not stamped — its managed form
is a generated wrapper, not `array<T>`, so dims cargo could not be consumed even if carried — while
an **alias** for an array is, because a Go alias *is* its target type. **Result** dims are not
carried at all: a multi-result Go func returns a `ValueTuple`, which has no per-element attribute
position, and no measured consumer reads `Out(i).Len()`. And a delegate whose target method's
parameter list does not line up one-for-one with `Invoke`'s — an open instance delegate carries the
receiver as an extra leading parameter, and the bridge's own method values are expression-compiled
closures with no attributes — is answered `null` rather than mis-indexed, which is the inverse-atomic rule in
its usual form: a dims-less descriptor is a state the bridge already handles, a mis-indexed one is
not.

**The same datum two hops further out — a METHOD's parameters, and a `*[N]T`.**<!-- history: 2026-08-14 -->
`net/rpc` is the consumer that found both hops missing, and it found them the hard way. Its server
allocates every reply argument from the method type alone —
`replyv = reflect.New(mtype.ReplyType.Elem())`, where `ReplyType` came from `mtype.In(2)` — so a
service method declared `func (BuiltinTypes) Array(i int, reply *[1]int) error` needs the `1` to
survive two hops the func-value route does not have:

1. **The func type comes from the method TABLE, not from a delegate instance.**
   `reflect.Type.Method(i).Type` is synthesized in `value_impl.cs` from `GoMethodFuncType` over the
   `MethodInfo`'s parameters, and nothing in that path ever holds a delegate for
   `GoReflect.FuncParamDims` to read. `GoReflect.MethodParamDims(t, i)` reads the same
   dims for those parameters, from the method's record on its declaring type, and `Method(i)` carries them as the
   descriptor's `funcParamDims`. It owes no arity guard, unlike the delegate route: the delegate
   type is synthesized FROM that parameter list, receiver included, so the indices line up with
   `In(i)` by construction — which is Go's own shape for a method type, receiver first.
2. **The array sits behind a POINTER.** A callee that writes its result through a parameter takes a
   `*T`, so the type-only position whose length must survive is the *pointee's*. The converter now
   stamps a BOXED pointer-to-array parameter's pointee dims (one hop; that is all a Go signature spells
   here), as `/*[N]*/ ж<array<T>>` (`/*[1]*/ ж<array<nint>> Ꮡreply`); a `*[N]T` parameter the converter
   lowers to a `ref` is `ref array<T>` and carries no stamp. A
   pointer descriptor's dims pass through `Elem()` **unshifted** — there is nothing else they could
   describe, a pointer having no length of its own — while an array's dims still shift, its element
   consuming the outer one. The stamp had to be added to `visitFuncDecl`'s REBUILT signature path as
   well, and that is where it actually fires: having a pointer parameter is itself what triggers the
   rebuild, so a `*[N]T` parameter never reaches `generateParametersSignature` at all.

Without either hop, `reflect.New(In(2).Elem())` built a zero-length array and the callee's first
write panicked `index out of range [0] with length 0` — on an rpc goroutine, which took the entire
converted-test host down with it (`net/rpc/jsonrpc`'s `TestBuiltinTypes`; the same run's other eight
tests then recorded no verdict at all, which is what made the panic read as three failures instead
of one).

Guard: `tests/Behavioral/ReflectFuncArrayParamDims`, byte-identical to `go run` — `In(0)`'s
`String`/`Kind`/`Len` and the `New`/`Zero` lengths across a literal, a multi-parameter literal, a
nested `[2][3]int`, a declared func used as a value and a func with no array parameter at all; the
distinctness of `[32]byte` and `[64]byte` as `In(0)` types; the inner dimension surviving `Elem()`;
the struct-field route still answering; and quick's generation loop in miniature (allocate from the
parameter type, fill through `Index(i).Set`, `Call`), so a zero-length synthesis shows up as the
callee's wrong answer rather than a silent pass. It carries rpc's shape too:<!-- history: 2026-08-14 -->
`Method(i).Type.In(2).Elem().Len()` for a `*[3]int` reply, `reflect.New` of it, and the callee
writing through the pointer — a length the descriptor does not know is not merely mis-reported
there, it PANICS. Converter unit guard: `TestGoArrayDimsAttribute` (both shapes, including the
boundaries: a pointer to a DEFINED array type, to a slice, and a double pointer are all unstamped).
Stamping these touches only a handful of one-line declarations in converted code — the
`*[N]T` parameters, plus one `[4]byte` VALUE parameter (`DeferTypelessReturns`' `first`) that had
been silently unstamped all along, its function taking the rebuilt path because it heap-boxes.
<!-- Measured 2026-08-14 by re-transpiling all 592 behavioral packages: 5 declarations in 5 files,
one line each (four *[N]T parameters plus DeferTypelessReturns' first). Nothing else moved. The exact
figure moved into this comment at the 2026-10-22 docs review (a corpus-wide count no guard re-measures). -->

**The same datum one level deeper: a func-typed parameter's own signature.** A parameter whose
type is itself an unnamed func type has no value to measure either. `func(f func([2]uintptr, M) [2]uintptr)`
emits `f` as a bare `Func<array<uintptr>, M, array<uintptr>>` that every length shares, so
`reflect.TypeOf(callFn).In(0).In(0)` had no length to hand out. `reflect`'s own
`TestReflectMakeFuncCallABI` reads exactly that, and then builds each argument with `quick.Value(fnTyp.In(i))`.
The converter therefore states the nested func type's signature at the parameter, in Go's own spelling
with each type reduced to its dims. That is `func(` slots `)`, then `(` slots `)` when a result has any.
A slot is empty, an array's dims outermost first (a pointer to an array gives its pointee's), or a
nested signature, recursively. As with the dims above, a declaration carries it as a comment before
the type, which go2cs-gen records on the declaring type (`GoParamSigDimsAttribute`), and a func
literal or local function carries the attribute `[GoSigDims("func([5])")]`.

```go
func nestedDecl(f func([2]uintptr, M) [2]uintptr, a0 [2]uintptr) [2]uintptr { return f(a0, M{}) }
```
<!-- source: src/tests/Behavioral/ReflectNestedFuncSigDims/main.cs.target:26 -->
```csharp
internal static partial /*[2]*/ array<uintptr> nestedDecl(/*func([2],)([2])*/ Func<array<uintptr>, M, array<uintptr>> f, /*[2]*/ array<uintptr> a0) {
```

`GoReflect.FuncSigDims` (a func value) and `GoReflect.MethodSigDims` (a method's type) read it back
as a parsed `go.golib.GoSigDims`, and `abi.synthType` carries it on the func descriptor as `funcSig`,
so `In(i)` and `Out(i)` of the NESTED func type hand out arrays that know their length, at any depth.
The cargo joins the interning key only by what it adds beyond `funcParamDims`, the nested signatures
and the results, and adds nothing when it states nothing. So no key that existed before changes, and
the value route and the nested route key one Go type the same way. A text that does not parse is
refused by name, since it can only be a drift between the converter and the reader.

**A signature's own array results.** `reflect.TypeOf(f).Out(0)` for `func f() [4]int32` has the same
problem: a result has no value to measure, and a multi-result func returns a `ValueTuple`, whose
elements have no attribute position. So a declaration states each array result's dims as a comment
before that result's type, a lone result or a tuple element, and go2cs-gen records the results as
one `GoParamSigDimsAttribute` at position `-1`, "the method's own results", whose text is the
results' signature with no parameters, `func()(` slots `)`. A func literal, a local function, an
interface member or the delegate of a defined func type carries the same text on its return value,
`[return: GoSigDims("func()([3])")]`. The delegate's makes a defined func type ONE type to `reflect`,
whether reached through a value or through a field, a type argument or a nil value, which have only
the type (`GoReflect.DelegateTypeDims`). For a generic type over an array the declaration cannot state
the type argument's length, so `GoSigDims.Union` joins what the declaration and a value state.

```go
func retArr() [4]int32 { return [4]int32{} }
```
<!-- source: src/tests/Behavioral/ReflectNestedFuncSigDims/main.cs.target:44 -->
```csharp
internal static /*[4]*/ array<int32> retArr() { return new int32[]{}.array(4); }
```

```go
func mixed(f func(int, [1]uint32, float64, M) (int, [1]uint32, float64), a0 int, a1 [1]uint32, a2 float64) (int, [1]uint32, float64) {
```
<!-- source: src/tests/Behavioral/ReflectNestedFuncSigDims/main.cs.target:32 -->
```csharp
internal static partial (nint, /*[1]*/ array<uint32>, float64) mixed(/*func(,[1],,)(,[1],)*/ Func<nint, array<uint32>, float64, M, (nint, array<uint32>, float64)> f, nint a0, /*[1]*/ array<uint32> a1, float64 a2) {
```

```go
show("lambda result Out(0).Len", func() any { return reflect.TypeOf(func() [3]int { return [3]int{} }).Out(0).Len() })
```
<!-- source: src/tests/Behavioral/ReflectNestedFuncSigDims/main.cs.target:154 -->
```csharp
    show("lambda result Out(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func21")] () => reflect.TypeOf([GoFunc("main.func21.1")] [return: GoSigDims("func()([3])")] array<nint> () => new nint[]{}.array(3)).Out(0).Len());
```

```go
type IR interface{ Get() [4]int32 }
```
<!-- source: src/tests/Behavioral/ReflectNestedFuncSigDims/main.cs.target:22-24 -->
```csharp
partial interface IR {
    [return: GoSigDims("func()([4])")] array<int32> Get();
}
```

```go
type hashFunc func([]byte) [32]byte
```
<!-- source: src/tests/Behavioral/ReflectDefinedFuncResultDims/main.cs.target:11 -->
```csharp
[return: GoSigDims("func()([32])")] public delegate array<byte> hashFunc(slice<byte> _);
```

The reader stores the results one slot past the parameters, and `GoReflect.FuncSigDims` and
`GoReflect.MethodSigDims` fold them into the same `GoSigDims` as the results' dims, so `Out(i)` of the
top-level func type knows its length exactly as `Out(i)` of a nested one does. A `-1` record on a
method that returns nothing is refused by name.

`reflect.FuncOf` composes the same cargo from the types it is given, by the converter's own rule: an
unnamed array (or an unnamed pointer to one) gives its dims, an unnamed func type gives its own
signature, and a named type gives nothing. So `reflect.FuncOf(nil, []reflect.Type{reflect.TypeOf([4]int32{})}, false)`
is the very type `reflect.TypeOf(retArr)` reads, as in Go, and its `Out(0).Len()` is 4.

Two positions are not carried yet and refuse by name, as
[`reflect.Type.Len` refuses an array length it cannot see](#reflecttypelen-refuses-an-array-length-it-cannot-see).
They are a func-typed struct **field**'s signature, and a func variable's signature reached through a
**pointer** (`reflect.TypeOf(&g).Elem()`).
See [Known issues](../KnownIssues.md#reflection-refuses-the-length-of-an-unnamed-array-type-built-without-a-value).

Guarded by: `tests/Behavioral/ReflectNestedFuncSigDims`, which is byte-identical to `go run`. It covers
the nested `Len`, `String`, `Zero` and `New` lengths through a declaration, a mixed signature, two
levels of nesting, a pointer to an array, a `[2][3]` element, a lambda and a method's type. It also
replays `TestReflectMakeFuncCallABI`'s `MakeFunc`, `Call` and `DeepEqual` flow over a nested func type.
It reads a signature's own results through a declaration, a tuple, a nested declaration, a lambda and
an interface method,
checks that `FuncOf` over arrays, a pointer to an array and a func-typed parameter equals `TypeOf` of
the matching declaration with the same lengths on both sides, and checks that the two uncarried
positions refuse rather than answer a wrong length. `tests/Behavioral/ArrayTypeArgZeroRefusals` pins
the attribute form on two lambdas. `tests/Behavioral/ReflectDefinedFuncResultDims` compares each defined
func type's field, value and nil value. `GenTests.MemberRecordGeneratorTests` pins the `-1` record.

<!-- 2026-12-06, i9 P1 (claude/i9-g5-sig-dims-nested), COORD rulings that day: G5's reflect sweep read
     TestReflectMakeFuncCallABI and its three subtests undisclosed (the B2 Zero refusal firing on In(0).In(0));
     before B2, Zero built [0] silently. Census of array-in-signature sites (go/ast, parse-only, build
     constraints per flavour): 7 nested sites in std on each of five flavours (reflect/abi_test.go 6,
     crypto/internal/entropy Depleted 1), 2 in the behavioral tree (lambdas), 0 func-typed struct fields.
     Corpus footprint: entropy.cs 1 line, the ArrayTypeArgZeroRefusals golden 2 lines. Results (P2) are
     the next seat; the field (P3) and the pointer route (P4) stay refused. -->
<!-- 2026-12-06, i9 P2 (claude/i9-g5-sig-dims-results), COORD ruling 2026-12-06T21:45Z: A, the results ride
     GoParamSigDims at position -1 with the text func()(slots), no new name; B, GoSigDimsAttribute's targets widen
     to ReturnValue (a [go-tier2] ruling line in PublicSurface.golib.txt); FuncOf folds in the parameters' dims as
     well as the results', closing the parity gap in which FuncOf built a dims-less func type unequal to TypeOf of
     the matching declaration. Census of array results in signatures (go/ast, parse-only, per flavour): windows/amd64
     49 value + 11 pointer, linux/amd64 52 + 10, darwin/amd64 51 + 10; 0 nested func types in a result position in
     std or the behavioral tree. Interface-method results fold in because the reader route was free at the cut: golib
     reads [return: GoSigDims] off whichever method Method(i) resolves, measured by hand-placing the attribute on the
     row's interface member before the converter emitted it (0 such sites in std on any flavour, 1 in the behavioral
     tree). The field (P3) and the pointer route (P4) stay refused, as KnownIssues. -->

**The `reflect.DeepEqual` bridge (`reflect/deepequal_impl.cs`).**<!-- history: Phase-4, blocker-map R5 --> Go's
`deepValueEqual` keys its cycle-detection `visited` map on the values' internal data words (`v.ptr` /
`v.pointer()`) — eface addresses the managed bridge never populates — so the first slice/map/pointer
comparison converted the null `unsafe.Pointer` slot and NREd (`deepequal.cs:74` → unsafe `op_Implicit`;
first operational hits: strings and bytes `TestSplit`/`TestSplitAfter`). The converter skips **only**
`deepValueEqual` (`manualConversionFuncs["reflect"]`; `DeepEqual` itself stays auto — its body only
touches the bridged `ValueOf`/`Type`/`AreEqual`), and the hand-owned form re-implements the recursion
arm-for-arm with Go's switch over the bridge's **boxed** values: elementwise arrays/slices with the
`[]byte` fast path (`Span.SequenceEqual` standing in for `bytealg.Equal`); the nil-vs-empty slice
distinction read from the REAL backing (`m_array` null ⟺ the golib `default` = nil — the public
`slice<T>.Source` materializes a detached copy, so the impl reads `m_array`/`m_low` via cached
reflection, the same pattern as the bridge's `IsNull`/`Value` property reads); struct fields via
the bridged `NumField`/`Field(i)`; maps compared key-by-key through the backing `Dictionary` (same-map identity
short-circuits — Go's "same map object" rule — and a missing key fails exactly like Go's invalid
`MapIndex`); pointer identity asked by Go's `==` of the two pointers, since `&table[0]` makes a new box each
time (so the same slice/pointer is deeply equal to itself even holding NaN or a func); IEEE float semantics
(C# `==` on `double` — NaN ≠ NaN, like Go); funcs never deeply equal unless both nil. Cycle detection
mirrors Go's `hard()` step on managed identity: (pointer box | map `Dictionary` | slice backing array
+ `Low`) pairs in a reference-identity set, added before recursing so in-progress checks are assumed
true — self-referential structures terminate. A hand-written struct whose state is not in its Go fields
(`reflect.Value`, `atomic.Pointer`, `sync.Map`, `sync.WaitGroup`, `sync.Pool`, `weak.Pointer`) implements golib's
`IGoDeepEquatable` and answers for itself, since the walk over its fields would find no difference.

**Two defects the guard could not see, one of them the guard itself.**<!-- history: 2026-07-26 --> The recursion read
the Value's raw `boxed` field, but an **ADDRESSABLE** Value — a slice element, an array element, a
struct field — carries its value behind `addrBox` (the `ж<T>` it aliases) and leaves `boxed` **null**,
so every such read saw null on *both* sides and the identity short-circuits fired:
`DeepEqual([][]byte{[]byte("ab")}, [][]byte{[]byte("ac")})` was **true** — each element's backing read
as null, matched "same initial entry of the same underlying array", and the elementwise walk never
ran. The recursion now reads `live` (identical to `boxed` for a non-addressable Value) once per side
and threads it through every arm. Second, `mapBacking` probed for a field assignable to the
**non-generic** `IDictionary`, which a generated named-map wrapper does not have — it holds a
`map<K,V>` **struct**, whose own backing store is one level deeper — so both sides of a *named*-map
comparison resolved to null, `ReferenceEquals(m1, m2)` matched them as "the same map object", and two
named maps of equal length were deeply equal **regardless of contents** (`identityRoot` was blind the
same way, so a named-map cycle was never detected either). The probe now takes that second step.

Neither showed up because the guard's own comparison was **vacuous**: it printed with the builtin
`println`, which writes to **stderr**, and the runners compare stderr by FIRST LINE only (Go's panic
reports carry a machine-specific stack trace, so a full stderr comparison can never match). 46 of its
47 assertions were unchecked. The guard now prints with `fmt.Println` — stdout, compared in full — and
is extended to 47 cases: the original slice/struct/map/pointer/cycle set plus named maps (equal,
differing value, differing key, differing length, self, nil-vs-empty), a named map as a struct field, a
named map OF slices, and nil-map-key parity on both plain and named `map[any]int`. Counter-proven: pre-
fix the `[][]byte` case and six named-map cases printed the wrong answer. (`Solitaire` is the only other
output-compared project that prints solely through `println`; its comparison is vacuous for the same
reason — recorded as a follow-up, together with tightening the runners' stderr rule to a full compare
whenever the exit code is not a panic.) The guard project references the
converted `reflect` directly (`$(go2csPath)core/reflect/reflect.csproj`). Surfaced by the guard's output
comparison: golib's `print`/`println` now render a `bool` as gc's runtime printer does (`true`/`false`,
not the BCL `True`/`False`).

**A third defect: the FUNC arm asked the wrong question.**<!-- history: 2026-07-31 --> Go's rule is "func values are
deeply equal if both are nil; otherwise they are not deeply equal," and the arm implemented only the
second half — an unconditional `return false` — on the reasoning that two nil funcs would already have
matched through the `invalid == invalid` rule at the top. That reasoning holds for a **top-level** nil
func boxed as `any` (the null object, whose Value is invalid), and for nothing else: a nil func reached
as a struct **field** — or a slice/array element, or a map value — is typed by its *static* func type,
which by design makes it a **VALID** nil Value (see `Value.Field`). So any two structs carrying a nil
func field were reported unequal, and asking `IsNil()` of both values is the fix. The observable form is
a whole-struct comparison that can never succeed no matter how carefully the test normalizes the rest:
`compress/flate`'s `TestWriterReset` nils `fill`/`step`/`bulkHasher`/`bestSpeed`, copies `hashMatch`, and
substitutes `tokens`/`window` precisely so `DeepEqual` can compare everything else — and it failed at
**all ten** compression levels. That was the package's only failing test; with the arm corrected
`compress/flate` validates in full. The diagnosis is worth recording because every *individual*
field compared equal (through `Field(i).Interface()`, which re-boxes and so re-enters the invalid-value
path) while the enclosing struct did not — the discrepancy between the two is what named the arm. The
`DeepEqual` guard gains nine cases: nil-func struct fields equal, one side non-nil, a struct with a
non-nil func field compared to **itself** (Go says not equal), differing non-func fields, nil funcs as
slice elements and as map values, and the top-level nil/non-nil pair that the old arm did handle.
Counter-proven by neutering the arm back to `return false`: the guard's output comparison fails.

**A fourth defect, the same shape one level out: the MAP arm read its entries UNTYPED.**<!-- history: 2026-08-17 -->
The walk builds each entry's Value from the backing `Dictionary` — it cannot use the `MapRange`
iterator, because golib keeps a nil KEY in a side slot no iterator can see — and it built them with
`makeReflectValue`, i.e. from the stored object's dynamic type, where every other arm in the bridge
types a slot-derived Value by the slot's DECLARED type. An entry physically holding C# `null` therefore
came back as the **invalid** Value, so a nil element compared equal to a MISSING key and unequal to the
canonical typed nil that a reflective write stores. `encoding/json`'s `TestUnmarshal` rows #56–#63
decode into the 40-field `All` fixture and compare it against the table literal; `All.MapP` carries a
nil element, the decoder writes the box, the literal writes null, and eight subtests plus the aggregate
failed on that alone while `Marshal` of both sides produced byte-identical JSON. Entries are typed by
`Elem()` of the map's type now (`mapElemValue`), which is what `MapIndex` and `MapIter.Value` have
always done — so a lookup, a range and a `DeepEqual` over one map finally describe its elements
identically. The full rule, and why the container's verdict disagreed with every one of its elements,
is *A map ENTRY is a SLOT* below. Guarded by `ReflectBridgeClosure`'s *map nil element* rows;
counter-proven by reverting the arm, which reports `false false` where Go reports `true true`.

**A fifth defect, and it is the named-map one with SLICE substituted throughout.**<!-- history: 2026-08-19 -->
`sliceData` — the probe that answers a Value's backing array and window offset, which is both the
`&x[0] == &y[0]` short-circuit's input and `identityRoot`'s cycle key — read `m_array`/`m_low` off the
boxed object's own type. A generated NAMED-slice wrapper (`type S []E`, e.g. `xml.CharData`,
`xml.Comment`, `net.IP`) has neither: it holds a `slice<E>` **struct** one level down, exactly as the
named-MAP wrapper holds its `map<K,V>`. So both sides resolved to `(null, 0)`, `ReferenceEquals(data1,
data2)` matched them as "the same initial entry of the same underlying array", and two named slices of
equal length were deeply equal **regardless of contents**; a nil named slice compared equal to an empty
one (the nil/empty rule tests the same two nulls); and `identityRoot` was blind the same way, so a
named-slice cycle was never detected. The probe now takes the same second step `mapBacking` takes,
gated on the type being slice-KINDED so a struct that merely HAS a slice field can never be mistaken
for one, and terminating because the nested value is a strictly smaller struct that carries the pair
itself.

The observable form is worth recording because it points at the wrong package. `encoding/xml`'s
`TestCopyTokenCharData`/`TestCopyTokenComment` clone a token's buffer, mutate the ORIGINAL, and assert
the two are no longer deeply equal; the failure message is *"CopyToken(CharData) uses same buffer"*,
which reads as a copy that failed to copy. It is not — `bytes.Clone` allocates a fresh backing array
and the `slice<byte>`→`CharData` conversion aliases correctly. The values were wrongly EQUAL, never
wrongly SHARING, and the owner was `reflect`.

**And the `[]byte` fast path was a second, independent gap in the same arm** — real, but NOT what made
the values compare equal (measured by A/B: fixing only the fast path leaves all eight wrong rows wrong;
fixing only `sliceData` makes all of them right, because the identity short-circuit fires FIRST and the
fast path is never reached). Go's `[]byte` special case is selected by the element **KIND**, never by
the slice's or the element's name — a raw `[]byte`, a defined slice type over `byte`, and a slice over
a defined byte element all route through `bytealg.Equal` — while the managed arm tested `live is
slice<byte>`, which only the first satisfies. It now asks `GoReflect.TryByteSliceView`, the same
element-kind alias `Value.Bytes`/`SetBytes` are built on (see *the `[]byte` VIEW of any Uint8-element
slice*), so all three shapes take one route in both APIs; both sides are the same Go type by the
`AreEqual` check above, so one view test settles both.

Guarded by the `DeepEqual` project's twenty new named-slice rows — the `CopyToken` shape verbatim
(clone, mutate the original, re-compare) plus a named byte slice through an interface, as a slice
element and as a map value; nil vs empty vs self; a named slice over a DEFINED byte element and one
over `string` so the fix cannot be byte-specific; and a self-referential `type recur []any` cycle,
which terminates only once the unwrap reaches the real backing array. Counter-proven failing-first:
**eight** of the twenty printed the wrong answer, every one of them wrongly `true`.

**The Windows directory-entry walk (`os/windows/dir_windows_impl.cs`).**<!-- history: Phase-4, os operational --> Go's
`(*File).readdir` walks the buffer `GetFileInformationByHandleEx` fills by REINTERPRETING it as a Go
struct — `info := (*windows.FILE_ID_BOTH_DIR_INFO)(entry)`, then
`unsafe.Slice(&info.FileName[0], info.FileNameLength/2)`. That struct is **managed-referent**: its
inline Go arrays (`ShortName [12]uint16`, the variable-length trailing `FileName [1]uint16`) convert to
golib `array<uint16>` OBJECT references — 8 bytes each where the OS wrote 24 and 2 bytes inline — so
the managed layout does not describe the buffer bytes at all. `&info.FileName[0]` addressed a
zero-length array (`System.IndexOutOfRangeException` on the FIRST directory read: `path/filepath.Glob`,
`os.ReadDir`, `os.File.Readdirnames`, and every test that walks a testdata directory), the fields after
`ShortName` sit at the wrong offsets, and merely *copying* the reinterpreted struct hands the GC a
fabricated object reference. No converter or golib change can rescue this — a managed array reference
can never be laid out like an inline OS array — so it is the *raw metal on non-native types* arm of the
[conversion fork](../../src/archived/Baseline-vs-FullConversion.md): the declaration is hand-owned.

Scope is one declaration, via the type-level registry (`manualConversionFuncs["os"]["File.readdir"]`);
everything else in `dir_windows.go` (`dirInfo.init`/`close`, the pool, `dirEntry`) stays auto and keeps
receiving converter improvements. The hand-owned form decodes the two entry layouts straight out of the
byte slice at their documented offsets and never materializes a managed struct over OS memory — every
read is an ordinary **bounds-checked managed** slice read, so there is no pointer, no pinning and no
`unsafe` block in the file (a short or truncated buffer surfaces as an index panic rather than reading
past the OS data). Offsets come from the **Go** declarations in `internal/syscall/windows`, which match
the buffer bytes for every field Go reads: Go widens Win32's `CCHAR ShortNameLength` to `uint32`, which
shifts only `ShortName` — a field neither Go nor the impl reads — while `FileID` (96) and `FileName`
(104) land identically either way. The auto `newFileStatFromFileIDBothDirInfo` /
`newFileStatFromFileFullDirInfo` remain emitted but are now unreachable (their parameter *is* the
unusable reinterpret); the impl builds the `fileStat` from the same offsets.
The registry entry is scoped `goosWindowsDarwin` (see *Hand-owns have a platform* above), so a Linux
conversion of `os` keeps `dir_unix.go`'s pure-Go readdir. The guard is the operational one — `go/doc/comment`'s
`TestTestdata`
(`filepath.Glob` over `testdata/`) went from *zero subtests ran* to 54 enumerated.

**The testing shim's benchmarks and `CoverMode` (`core/testing/testing.cs`, `BenchmarkRun.cs`).** Capability-excluded test and benchmark declarations still **compile** — exclusion gates the run registry, not emission — so every member their bodies reference must exist even though the code never executes (a broken emission inside an excluded test blocks the whole package build)<!-- the strings/bytes blocker map, B6 -->. The `Benchmark` functions of test files are such declarations: they compile and are not run. `testing.Benchmark` does run, in a program and in a test: `BenchmarkRun.cs` is a port of Go's `benchmark.go`, with `b.Run`, `b.RunParallel`, `b.Loop`, the timer, `ReportMetric` and the methods of `BenchmarkResult`, and `-test.benchtime` is read as in Go. The state of a running benchmark is a field that `BenchmarkRun.cs` adds to `B` in a second part of the struct, which the generator does not read, so `B` keeps its public constructor. `MemBytes` is what .NET allocates, and `MemAllocs` is golib's count, or the bytes where golib counted none, as in `AllocsPerRun`. The params-taking members of `B` carry explicit `ж<B>` overloads exactly as `T`'s do (ref-like `params` Spans are outside the RecvGenerator's synthesis). Guarded by the behavioral test `TestingBenchmark`. `testing.CoverMode()` returns `""` — not a stub-lie but Go's exact coverage-off value: the sole caller across the strings/bytes suites (strings' TestIndexRune) branches on `CoverMode() == ""` and so takes the same path as an uncovered `go test` run. Guarded by `TestingRuntimeTests.ZeroBenchmarkActsAsInGoAndCoverModeReportsCoverageOff`, which compile-references every member through both receiver shapes and asserts the coverage-off semantic — removing any member fails the suite at build.

**The same rule extends to `testing.F`.**<!-- history: 2026-07-20 --> A `Fuzz*` declaration is classified disclosed-unsupported in the manifest exactly as a benchmark is (`testConversion.go` emits the `fuzz`/"deferred to Phase 4D" entry), but its converted body still compiles into the test assembly — and `F` simply did not exist, so math/big's `func FuzzExpMont(f *testing.F)` (nat_test.go) failed the whole package build with CS0426 *the type name 'F' does not exist in the type 'testing_package'*. `F` now mirrors `B`: a compile-only struct whose members are safe non-throwing no-ops, with explicit `ж<F>` overloads on the params-taking members. Its member set is Go 1.23's full public surface for `*testing.F` — the `TB` members it inherits from the embedded `common`, plus its own `Add` and `Fuzz` — declared complete under the same anti-drift rule as `TB` above rather than trimmed to today's callers. `Fuzz` takes a **`System.Delegate`**: a Go fuzz target's signature is arbitrary (`*testing.T` followed by the fuzzed argument types), and the converted body is an explicitly-typed lambda, so C# infers its natural `Action<…>` and converts — no per-arity overload set is needed. Nothing is invoked and no seed corpus is retained, because there is no fuzzing engine to consume either. This is not math/big-specific: many stdlib packages ship fuzz targets (archive/tar, archive/zip, compress/gzip, encoding/csv, encoding/json, html, image/{gif,jpeg,png}, net/netip, time, syscall, …), every one of which would hit the identical build blocker. The set follows the corpus's Go version: `Chdir` and `Context`, which Go 1.24 added to `TB` and `F` inherits from `common`, joined it, and so did Go 1.25/1.26's `Attr`, `Output` and `ArtifactDir` (`src/core/testing/testing.cs:895-901`).

<!-- attribute-shown: a hand-written type of a hand-owned package carries [GoType] -->
**A hand-owned type is marked `[GoType]`, so that go2cs-gen writes for it what it writes for a converted one.** In a hand-owned package the generator takes only the types that carry the attribute. Each struct of `testing` (`T`, `M`, `B`, `F`, `PB`, `InternalTest`, ...) is a `[GoType] public partial struct`, which gives it the `X(NilType _)` constructor, the constructor by field names, `==`, and the box of a field. The converter counts on all of them: the zero of an address-taken package-level `var x T` reads `new StaticBox<T>(new T(nil))`, and `type mock struct{ testing.T }` gets an `==` that compares its `T`. `testing.TB` is a `[GoType] public partial interface`, which gives it the class that answers `v.(testing.TB)` for a type that no conversion in the program names. TB's unexported `private` needs its method on `T`, `B` and `F` too, or the answer is no. Go's `T`, `M`, `B` and `F` hold funcs and cannot be compared; the C# ones have a field of func type, `Uncomparable`, only so that comparing two of them in interfaces panics as in Go. An empty composite literal does not need the constructor<!-- since parity seat #21 (Z1) -->: `&testing.T{}` (testify's require tests construct one) reads `Ꮡ(new testing.T())`, which binds the parameterless constructor (see [An empty struct literal `T{}` reads `new T()`](struct-types.md#an-empty-struct-literal-t-reads-new-t)). Guarded by the `TestingStructZeroLiteral` and `TestingTBAssert` behavioral tests.

**A detached `testing.T` behaves as Go's zero `T`.** A `T` that was never handed to a test (`new(testing.T)`, `&testing.T{}`) is a legal Go value: testify's assert tests pass one to every assertion and then read `Failed()`. Measured on Go 1.26.10 (linux/amd64) inside `go test`, a zero `T` does nothing on `Helper`, `Log`, `Name` and `Cleanup`; `Error` and `Fail` set `Failed`; `FailNow` and `Fatal` set `Failed` and then end the calling goroutine (`runtime.Goexit`); `Skip` and `SkipNow` set `Skipped` and end it the same way. The hand-owned `T` keeps two flags for exactly that state and throws `GoexitException` where Go calls `Goexit`; an attached `T` is unchanged. A zero `B` and `F` behave the same in Go, so they keep the same state. Guarded by `DetachedTestingValueTests` (GolibTests).

## Realizing an asm-backed arch layer with managed hardware intrinsics

Hand-owning an asm-backed declaration does not have to mean stubbing it. Where .NET exposes the *same* instructions the `.s` file issues — via `System.Runtime.Intrinsics` — the architecture layer can be ported for real, and the converted package gains genuine hardware acceleration rather than a fallback. **`hash/crc32` is the first of its kind and sets the pattern.**<!-- history: 2026-07-24 -->

Go's `crc32_amd64.go` declares three functions with no body — `castagnoliSSE42`, `castagnoliSSE42Triple` (the SSE4.2 `CRC32` instruction) and `ieeeCLMUL` (PCLMULQDQ carry-less multiply folding) — implemented in `crc32_amd64.s`. Converted literally they become bodyless `partial`s that the [`PartialStubGenerator`](source-generators.md#source-generators) fills with `NotImplementedException`, so `crc32.go` always took the slicing-by-8 fallback and the package's own `TestArchIEEE`/`TestArchCastagnoli` **skipped**. `crc32_amd64.cs` is hand-owned (`[module: go.GoManualConversion]`, whole-file) and the three functions are transcribed against `System.Runtime.Intrinsics.X86` — `Sse42.X64.Crc32` for the CRC32B/W/L/Q chain, `Pclmulqdq.CarrylessMultiply` + `Sse2` for the fold and Barrett reduction, `Sse41.Extract` for the final `PEXTRD`. The amd64 flavour is also the arch layer an Apple silicon or Windows-on-Arm process runs, because those platforms are served by the amd64 conversion, so it also carries an arm64 arm that transcribes `crc32_arm64.go`/`.s` against `System.Runtime.Intrinsics.Arm.Crc32`, probed locally the same way; the x86 path keeps precedence. The linux/arm64 flavour has an arch layer of its own, `hash/crc32/linux-arm64/crc32_arm64_impl.cs`, over the same intrinsics. Every other declaration in the file is the converted output verbatim.

Three rules make this a repeatable recipe rather than a one-off:

* **Probe capabilities LOCALLY; never flip `internal/cpu`'s global flags.** The Go guards read `cpu.X86.HasSSE42` / `HasPCLMULQDQ` / `HasSSE41`. Those flags are shared by **every** converted package's arch path, and the rest of those arch layers are still throwing stubs — setting them centrally would trade each package's working portable fallback for a `NotImplementedException`. The hand-owned file instead defines its own predicates over the `.IsSupported` properties of exactly the instruction sets it uses (`Sse42.X64.IsSupported`; `Pclmulqdq.IsSupported && Sse41.IsSupported`) and `archAvailable*` returns those. The claim then stays precisely true — "these instructions are available to *this* code" — and `internal/cpu` is untouched. When a probe is false, `crc32.go`'s own `archAvailable*` branch falls back to slicing-by-8, which is exactly how Go degrades on an architecture with no arch implementation.
* **Port the `.s` file, label for label, and say so.** The fold constants are the `.s` `DATA` pairs verbatim; a 128-bit load puts the offset-0 quadword in the low half, so `Vector128.Create(offset0, offset8)` reproduces each register image exactly. `PCLMULQDQ`'s `imm8` maps directly onto `CarrylessMultiply`'s `control` (bit 0 selects the *left* operand's quadword, bit 4 the *right*'s), so `PCLMULQDQ $0x11, X0, X1` is `CarrylessMultiply(x1, x0, 0x11)`. Each ported block carries the `.s` label it transcribes (`aligned`, `less_than_8`, `loopback64`, `remain64`, `remain16`, `finish`) so the two can be diffed by eye at upgrade time.
* **Divergences are deliberate, documented in place, and result-neutral.** The `.s` file walks the buffer to an 8-byte boundary before its `CRC32Q` loop; the managed port drops that step. It exists to align the loads, it cannot change the answer (CRC is a pure function of the initial value and the byte *sequence*, and the `CRC(I, ABC)` combining identity holds for any split), and it has no managed counterpart — a slice's backing array can be moved by the GC, so an address observed here is not an address the loads keep. Likewise the `.s` triple loop is a `DECQ`/`JNZ` do-while that would wrap on `rounds == 0`; the managed form is a counted loop, identical for every real input.

Note the csproj constraint this recipe was written under: the converter **regenerates each package's `.csproj` on every transpile**, and it sets `AllowUnsafeBlocks` from `usesUnsafeCode` alone -- which was `false` here, so a hand-owned file could not use `byte*`/`fixed`/`stackalloc` and any setting added by hand was clobbered on the next run. That is no longer the only option (a file may now [declare the requirement](#a-hand-owned-file-can-declare-that-it-needs-unsafe)), but this recipe is still the better answer where it applies: it needs no compiler flag at all. The loads go through `MemoryMarshal.GetReference(p.ToSpan())` plus `Unsafe.ReadUnaligned<T>` / `Unsafe.Add`, which need no compiler flag and read the slice's real backing window (offset included) with no copy.

The payoff is that the package's *own* test suite becomes the correctness oracle, which is what makes this pattern safe to repeat: `TestArchIEEE` and `TestArchCastagnoli` cross-check the intrinsics against the portable slicing-by-8 implementation over randomized buffers at 46 lengths chosen to straddle the `168*3=504` and `1344*3=4032` cutoffs, and enabling the arch path also routes `TestGolden`/`TestGoldenMarshal` through it against known vectors. Every `hash/crc32` Test function matches `go test`, with nothing skipped and no disclosed divergences (a validated package; see `docs/ValidatedTestPackages.md`). Confirmed by positive control — corrupting a fold constant and the `CRC32B` tail turns exactly the arch-dependent tests red while the portable-only ones stay green.

**A compiler intrinsic that HAS a Go body takes the same route in miniature: `math/bits`.** Go's compiler
replaces `bits.Add64`, `Sub64` and `Mul64`, and the word-size `Add`, `Sub` and `Mul` built on them, with
machine instructions, so their Go bodies never run in a Go binary. Converted, they are ordinary calls, and in a
caller as large as fiat's P-256 field multiply (dozens of such calls per method) the JIT's inlining budget runs
out before it reaches them. `core/math/bits/bits_impl.cs` hand-owns all six (`manualConversionFuncs["math/bits"]`,
so `bits.cs` keeps a placeholder comment for each): `Mul64` is one `Math.BigMul`; `Add64`, `Sub64` and `Mul64`
carry `AggressiveInlining`, which an over-budget caller still honors, and `Add64`/`Sub64` keep Go's own carry and
borrow expressions; each word-size function is a single expression with no `UintSize` branch, `Mul` on
`Math.BigMul` too. Measured on linux/amd64 (the minimum over seven processes), the P-256 field multiply went from 122 to 95 ns and nistec's P-256
`ScalarMult` from 1470 to 1295 µs. Guarded by GolibTests' `MathBitsLeafTests` and the `MathBitsLeaves`
behavioral test, whose output matches Go over the edge cases and a 100,000-value sweep.
<!-- src/core/math/bits/bits_impl.cs:159 `public static (uint64 hi, uint64 lo) Mul64(uint64 x, uint64 y)`,
     :129 `public static (uint64 sum, uint64 carryOut) Add64(uint64 x, uint64 y, uint64 carry)`,
     :70-71 (`MEASURED (linux/amd64, min over seven`); src/go2cs/manualTypeOperations.go:2977 (`"math/bits": {`);
     src/tests/Behavioral/MathBitsLeaves/main.go:37 (`for i := 0; i < 100000; i++ {`); commit d89ec81a23. -->

`math.Sqrt`, `FMA` and `RoundToEven` are the same case, and `math_impl.cs` gives them, and `Floor`, `Ceil` and `Trunc`, as the methods of
`System.Math` that are the same instructions. There the choice is not for speed alone: the instruction makes another NaN than Go's body does.
`math.Sqrt(-1)` has the bits `fff8000000000000` on amd64, and Go's own body, which Go never runs, gives `7ff8000000000001`. Guarded by the
`MathInstructions` behavioral test.

## A cross-package `//go:linkname` PULL emits a forwarder, not a throwing stub

A bodyless function carrying `//go:linkname <local> <pkgpath>.<func>` (a three-field directive naming another package) is a **PULL** — the function has no body of its own and links to another package's (often unexported) symbol. `golang.org/x/sys/windows`'s `LazyDLL`/`LazyProc` reach the Go runtime's DLL loaders this way:

```go
//go:linkname syscall_loadlibrary syscall.loadlibrary
func syscall_loadlibrary(filename *uint16) (handle Handle, err Errno)
```

Left as an ordinary bodyless declaration, it would emit a `partial` that the [`PartialStubGenerator`](source-generators.md#source-generators) turns into a **throwing** stub — dead DLL loading. The converter (`visitFuncDecl.go`) instead recognizes the directive and emits a **forwarder body** that calls the target, bridging any nominal `num:uintptr` type difference through `uintptr` (the linked signatures are structurally identical, so a mismatch is only between two such types):

<!-- illustration: not converter output -->
```csharp
/*linkname*/ internal static partial (Handle handle, Errno err) syscall_loadlibrary(ж<uint16> filename) {
    var (ᴛ1, ᴛ2) = syscall.loadlibrary(filename);
    return ((Handle)(uintptr)ᴛ1, (Errno)(uintptr)ᴛ2);
}
```

The forwarder is the implementing part of a partial method, opened by the `/*linkname*/` marker: go2cs-gen writes the declaring part with `[StackTraceHidden]`, because Go binds the name to the target's symbol and the puller never appears as a frame (`runtime.Callers` and `Exception.StackTrace` skip it). Pointer/slice/string parameters (`filename`) pass through unchanged (the same golib type on both sides); a **uintptr-kind** parameter is passed `(uintptr)p` and a uintptr-kind result returned `(LocalType)(uintptr)r`. The bridge is scoped to uintptr-kind types (`uintptr` and named types whose underlying type is `uintptr`, e.g. `Handle`/`Errno`) — precisely the case where the two linked signatures name the same value under two different *nominal* C# types. A **sized** integer (`int32`/`int64`/…) is the same C# type on both sides and passes through bare; routing it through `uintptr` instead narrows it on 32-bit and does not even bind (`(uintptr)timeout` handed to an `int64` parameter — sync's `runtime.blockUntilEmptyFinalizerQueue` pull, CS1503).

The target alias is **whatever the importing file actually emitted** for the target package, not the bare last path segment: an explicit `import r "runtime"` is looked up in the file's recorded import aliases, and otherwise the canonical alias is taken through the same collision-rename the import machinery applies. That rename is not hypothetical — a file that pulls from `runtime` while any `go.runtime.*` namespace is in scope emits `using Δruntime = runtime_package;`, because a bare `runtime` alias would bind the **namespace**, and a forwarder spelled `runtime.<fn>` is then CS0234 (sync's `oncefunc_test.go`).

**Forwarding is gated on an explicit whitelist of implemented targets** (`linknameForwardTargets`, `visitFuncDecl.go`; among them `syscall.loadlibrary`/`loadsystemlibrary`/`getprocaddress`, the native P/Invokes in `core/syscall/windows/dll_windows.cs`, plus `runtime.blockUntilEmptyFinalizerQueue`, the finalizer-queue drain that sync's and runtime's own tests pull and that `mfinal.cs` answers with `GC.WaitForPendingFinalizers`). This is not optional prudence: a linkname target is **indistinguishable at conversion time** from any other bodyless assembly/intrinsic Go function — `syscall.loadlibrary` and `runtime.reflectcall` are *both* bodyless `//go:` asm in Go — so only the whitelisted targets are known to have a real C# implementation to call. Every other linkname pull stays a bodyless stub, the pre-forwarder behavior: a method-receiver PUSH (`//go:linkname X reflect.(*rtype).Align`, reflect's `badlinkname.go` "pushes linknames of the methods"), a same-package pull (`//go:linkname unusedIfaceIndir reflect.ifaceIndir` inside reflect), and an unimplemented intrinsic (`//go:linkname call runtime.reflectcall`) would each otherwise emit an uncompilable forwarder (a nonexistent `reflect.(*rtype)`/`runtime.reflectcall` member, or a package alias that doesn't exist for the package's own name). Extend the whitelist when a new native linkname target gains a hand-written C# implementation — and remember the **accessibility** half: Go's linkname crosses the package boundary the way C# `public` does, so an unexported target (which the exported-ness rule emits `internal`) is invisible to the forwarder in the pulling *assembly* and must be widened where it is declared (`runtime.blockUntilEmptyFinalizerQueue` is `public` in the hand-owned `mfinal.cs` for exactly this reason). Guarded by `TestRecurseLinknameForwarder` (asserts the whitelisted `syscall.loadlibrary` forwarder body + the uintptr result bridge, and that a non-whitelisted `runtime.reflectcall` target stays a stub).

**A whitelisted target may be ORDINARY CONVERTED GO, and then the converter widens it itself.** Every
entry above answers a *hand-written* body. `time.registerLoadFromEmbeddedTZData` is the first that does
not: `time/zoneinfo_read.go` declares it with a real Go body, `time` authorizes the pull with the
matching one-arg handle, and `time/tzdata`'s `init()` calls it — the only edge between the two packages,
since `time/tzdata` imports `errors`, `syscall` and `unsafe` and never `time`. Two consequences follow
from that, and both are general:

* **The accessibility half is no longer a hand-own's responsibility.** `packageFuncAccess` emits a
  package-level free function `public` when it carries a one-arg linkname handle **and** its
  `<pkgpath>.<name>` is a forward target. The handle alone is deliberately not enough — Go carries
  several hundred of them outside `cmd/`, and publicizing every one would widen the corpus's whole surface for pulls
  that are never emitted.<!-- 340 at Go 1.23; 407 one-arg handles at Go 1.26.10 (measured at the 2026-10-25 docs review). --> The whitelist is the converter's own record of which pulls actually become a
  call, so gating on it moves exactly the symbols that need to move.
* **The forwarder must be able to name a package the file never imports.** The pull queues the target's
  path for a **project reference** (as the var-pull arm already did) and, when the file carries no import
  spec for it, emits the call **fully qualified** — `go.time_package.registerLoadFromEmbeddedTZData(…)`,
  which resolves inside `namespace go;` with no alias. A bare `time.` would have bound the `go.time`
  CHILD namespace — tzdata's own — rather than the package class (CS0234).

Without it, a blank `import _ "time/tzdata"` throws `NotImplementedException` out of a **module
initializer** and takes the whole program down before `main`, which is exactly what the blank-import
`init` forcing makes reachable. It also turns out to be what lets `time`'s test suite load zone data at
all: with tzdata registered, `loadLocation` falls back to the embedded database when the GOROOT
`lib/time/zoneinfo.zip` path a test hard-codes does not resolve from the C# host's working directory.

**A linkname target implemented as a golib BUILTIN forwards to a bare, unqualified call** (`linknameForwardBuiltins`, a sibling map of Go linkname target → golib builtin name). Some Go compiler intrinsics live in `runtime` and are linked into another package by symbol, but their go2cs implementation is a golib builtin — in scope UNQUALIFIED via each converted project's `using static go.builtin`, so the forwarder emits `<builtin>(args)` with no package qualifier (an empty alias is the sentinel `writeLinknameForwarder` reads to drop the `<alias>.` prefix). The canonical case is **`maps.Clone`**: Go implements its worker as `runtime.mapclone` (`//go:linkname mapclone maps.clone`) and the `maps` package pulls it as a bodyless `func clone(m any) any` carrying `//go:linkname clone maps.clone` — a *same-package-named* target (`maps.clone`) whose real definition is elsewhere, so it is neither a native whitelist target nor a normal pull, and was left a **throwing** `PartialStubGenerator` stub (every `maps.Clone`/`maps.Copy`/`maps.DeleteFunc` test threw `NotImplementedException: clone: external (assembly or cgo) function is not implemented`). It now forwards:

<!-- source: src/core/maps/maps.cs:51-54 -->
```csharp
//go:linkname clone maps.clone
/*linkname*/ internal static partial any clone(any m) {
    return builtin.mapclone(m);
}
```

`builtin.mapclone(any m)` is Go's `runtime.mapclone` at golib level: it recovers the boxed map's concrete key/value types through `IMap.CloneMap()` (a default interface method on `IMap<TKey, TValue>` for the concrete `map<K, V>`, which a generated named-map wrapper overrides to keep its own type — see below; no reflection either way) and returns a fresh `map<K, V>` populated from the source's entries. The clone's backing `Dictionary` is **independent** — Go's shallow clone (keys/values copied by ordinary assignment), so mutating the clone never touches the original — and a nil map clones to nil. This is what lets the `maps` package validate fully against `go test`.<!-- history: Phase-4 validation at 14/14 tests; the 6 Clone/Copy/DeleteFunc tests previously threw. --> Extend `linknameForwardBuiltins` when another linkname intrinsic gains a golib builtin. Guarded by the `MapCloneLinkname` behavioral test — the exact `//go:linkname clone maps.clone` shape in a `main` package, cloning a `map[string]int`, mutating the clone (overwrite/add/delete) and asserting the original is unchanged, output-compared vs `go run`; proven to emit the throwing stub against the un-fixed converter.

**A NAMED map clones to its own type.** The default above returns a plain `map<K, V>` for every
receiver, but `maps.Clone[M ~map[K]V](m M) M` asserts its worker's result back to `M`
(`clone(m).(M)`), so cloning a defined map type panicked: logrus's `maps.Clone(entry.Data)` on
`type Fields map[string]interface{}` read "interface {} is map, not logrus.Fields" on a goroutine and
cost the module 102 infrastructure errors. go2cs-gen's Map template now implements `IMap.CloneMap` on
every generated wrapper: a nil wrapper clones to the wrapper's own `default`, any other to
`new Named(new map<K, V>(…))` over the wrapper's map. The map is read through the same expression every
other member uses, which for a self-containing wrapper (`type Tree map[string]Tree`, held in a reference
holder) is `Value` and never the holder's storage. (Guarded by the `NamedMapClone` behavioral output
test — an ordinary named map, a nil one and a self-containing one, each read back through `%T`, with
the clone's storage independent and a `.(Fields)` assertion true where `.(map[string]any)` is false,
against Go.)

**A pull of one of `reflect`'s bodyless functions forwards to a hand-written BRIDGE** (`linknameForwardBridges`). Go's
runtime pushes the bodies of `reflect.typedmemmove`, `unsafe_New`, `unsafe_NewArray`, `typedslicecopy` and the map
functions, so `reflect` has no body for a forwarder to call. reflect2, and json-iterator over it, pull them. Each bridge
is a public `reflect.GoLinkname…` function in `core/reflect/value_impl.cs` that answers through `reflect`'s own managed
operations: `unsafe_NewArray` returns the address of a new `MakeSlice`'s first element, `typedslicecopy` is `Copy` over
the two headers' slices. The pull forwards only when its signature has the shape the bridge answers
(`linknameForwardBridgeShapes`); any other keeps the throwing stub. Two parameter shapes are passed as words: the map
iterator's box with a `ref` to its key and element words, and a slice header, whose `Data` and `Len` are passed because
the puller's header struct is its own type:

<!-- source: src/tests/Behavioral/ReflectSliceLinknamePull/main.cs:48-54 -->
```csharp
/*linkname*/ internal static partial @unsafe.Pointer unsafe_NewArray(@unsafe.Pointer rtype, nint length) {
    return reflect.GoLinknameUnsafeNewArray(rtype, length);
}

/*linkname*/ internal static partial nint typedslicecopy(@unsafe.Pointer elemType, sliceHeader dst, sliceHeader src) {
    return reflect.GoLinknameTypedslicecopy(elemType, dst.Data, dst.Len, src.Data, src.Len);
}
```

Guarded by the behavioral `ReflectTypedmemmovePull`, `ReflectMapLinknamePull` and `ReflectSliceLinknamePull`, GolibTests'
`MapLinknameForwardTests`, and the converter's `linknameForward_test.go`.

**The runtime functions that modules pull take the same bridges.** Go keeps `runtime.memhash`, `strhash`, `nanotime`,
`cputicks`, `memclrNoHeapPointers`, `memmove`, `mallocgc`, `throw` and `getAuxv` linkable because published modules pull
them, and names some of those modules in its own comments: ristretto, badger's cache, hashes every key with `memhash`;
go-ethereum's clock is `nanotime`; pebble takes the buffer of every write batch from `mallocgc`; `Auxv` of
`golang.org/x/sys/unix` is `getAuxv`, the auxiliary vector, which is empty outside Linux. Each bridge is a public
`runtime.GoLinkname…` function in `core/runtime/linkname_impl.cs` that calls the runtime's own function, which keeps its
Go access. `mallocgc` answers the request those modules make, bytes with no type, with the address of a new byte slice's
first element, so the slice taken over the address is that slice's storage; a request with a type panics by name.
`typehash`, which `xsync` hashes the keys of its `MapOf` with, takes the number of a Type word
([the header whose first word is a `uintptr`](pointers.md#an-interfaces-type-data-header-read-through-unsafe--efaceunsafepointeri)),
finds the type and the value the two words name, and hashes the value as golib's `map` hashes a key of that type: equal
keys have equal hashes, and a type Go cannot hash panics with Go's text. An example of a bridge:

<!-- source: src/tests/Behavioral/RuntimeLinknamePull/main.cs:185-192 -->
```csharp
/*linkname*/ internal static partial @unsafe.Pointer mallocgc(uintptr size, @unsafe.Pointer typ, bool needzero) {
    return go.runtime_package.GoLinknameMallocgc((uintptr)size, typ, needzero);
}

public static slice<byte> New(nint len, nint cap) {
    @unsafe.Pointer ptr = mallocgc((uintptr)cap, nil, false);
    return @unsafe.Pointer.View<byte>(ptr, 0, len, cap, 1125899906842623);
}
```

`internal/poll`, which pulls `runtime.nanotime` too, has a body of its own for it and keeps that
(`linknameForwardOwnBodies`). The other runtime functions a module may pull, such as `growslice`, `newarray`,
`typedmemmove` and the `mapassign_fast` family, are not forwarded and stay stubs. Guarded by the behavioral
`RuntimeLinknamePull` and `RuntimeAuxv`, and for `unix.Auxv` itself by the program `src/tests/PackageTests/XSysCpuStart`.

**A pure-JMP ASSEMBLY TRAMPOLINE takes the same forwarder** (`asmTrampolines.go`).<!-- 2026-09-24 --> A bodyless
function whose platform-selected `.s` block holds ONE instruction, a jump to a Go function, is Go's own
statement that the two are one function under two names. golang.org/x/sys/unix builds `Syscall`,
`Syscall6`, `RawSyscall` and `RawSyscall6` that way (`JMP syscall·Syscall(SB)`), and before this rule each
was a throwing stub that go-isatty reached inside fatih/color's type initializer:

<!-- illustration: not converter output -->
```csharp
/*linkname*/ public static partial (uintptr r1, uintptr r2, syscall.Errno err) Syscall(uintptr trap, uintptr a1, uintptr a2, uintptr a3) {
    var (ᴛ1, ᴛ2, ᴛ3) = syscall.Syscall((uintptr)trap, (uintptr)a1, (uintptr)a2, (uintptr)a3);
    return ((uintptr)(uintptr)ᴛ1, (uintptr)(uintptr)ᴛ2, (syscall.Errno)(uintptr)ᴛ3);
}
```

The rule is deliberately narrow. The block is selected with the conversion's own build context (target
platform, `-tags`, the loader toolchain's release tags, and `cgo` only when `-tags` names it, as for Go
files); a block containing a preprocessor conditional, or a block with any other instruction, keeps its
stub. The one other shape that forwards is x/sys/unix's raw-`SYSCALL` NoError pair: a `SyscallNoError` or
`RawSyscallNoError` block that matches the known instruction sequence of its processor, amd64 or arm64, EXACTLY
(`asmRawSyscallNoErrorBlocks`)
forwards to `syscall.Syscall` or `syscall.RawSyscall` and folds the target's trailing errno back into the
kernel's raw answer. The functions of x/sys/unix that use the pair (`Getpid`, `Getuid`, `Umask`, …) cannot fail, but the pair is
exported, and a program can make a call with it that fails: r1 is then the negated errno, and r2 the argument that the second
result register still holds, a3 on amd64 and a2 on arm64. A jump
proves an identical FRAME and nothing more, so the local and target signatures must be
`types.Identical`: x/sys/unix's `gettimeofday` jumps to `syscall·gettimeofday` but takes its OWN
`*Timeval`, and forwarding it would be CS1503 that stops the whole package building. A cross-package target
must be exported (nothing widens the target package's surface) and must live in a package the trampoline's
package imports DIRECTLY, since only a direct import carries the type information the signature check
reads; a same-package target whose parameters
are lowered to `ref` keeps its stub. It applies only OUTSIDE the converted standard library: the
corpus's own trampolines (internal/runtime/atomic and the hand-owned sync/atomic) are governed by hand-owns
and the stub census, and a forwarder there would collide with a hand-owned partial.

## Assembly with real machine code takes a golib body by name — x/sys/cpu's `cpuid` and `xgetbv`

A module function written in assembly that holds real machine code has nothing to forward to: no jump
target, no linkname. Its bodyless declaration would convert to a stub that throws when called. For
golang.org/x/sys/cpu that stub sat in the package's init: x/sys/cpu decodes its feature flags from `cpuid`
and `xgetbv` as it loads, and modernc.org/libc imports it on windows and darwin, so every converted
program on that path died before `main`.<!-- sqlite-cs row S21; docs/phase4/DESIGN-sqlite-cs-funcptr.md sections
2.3 and 3.7. -->

**A small table, `asmForwardBodies` (`asmForwardBodies.go`), maps (package, function) to a managed body
in golib, `go.golib.GoCpu`, together with the Go signature that body implements.** A listed function
takes the linkname forwarder above, a body calling `global::go.golib.GoCpu.Cpuid(eaxArg, ecxArg)` or
`global::go.golib.GoCpu.Xgetbv()`:
- `Cpuid` reads the processor through `X86Base.CpuId`, the same leaves Go's assembly reads, so x/sys/cpu
  keeps its own decoding of the bits;
- `Xgetbv` is SYNTHESISED, since .NET has no XGETBV: XCR0 is built from `Sse`, `Avx` and
  `Avx512F.IsSupported`, which .NET reports only when the OS enables the state. It is a register image from
  .NET's view of the CPU, not a hardware read, and its doc comment says so.

**The signature is checked.** A listed function declared with another signature refuses its package
(`GO2CS2011`) before any file is written: the body would answer another question. The table keys on the
module path alone, so the standard library's vendored copy (`vendor/golang.org/x/sys/cpu`) is not forwarded: its companion
`arm64/cpu_gc_arm64_impl.cs` answers for it, and its x86 pair keeps its stubs.

**Some modules carry a copy of the two functions under names of their own** (wazero, gmsm, decred's blake256).
Default tags leave most of these files out; with `-module-safe-tag=false` or with `-tags` of your own they are converted. A
function of a module whose whole assembly body is x/sys/cpu's `cpuid` or `xgetbv`, instruction for instruction with only the
argument names free, takes the same forwarder (`asmCpuInstructionBlocks`). A body that does anything else, or declares other
types, keeps its stub, and a module that has the function in Go for other processors
[converts from those files](package-conversion.md#portable-files-of-a-modules-package).

**A stub that stays is named.** Any bodyless function of a module outside GOROOT that nothing forwards
(assembly, or a `//go:linkname` pull go2cs does not forward) keeps its throwing stub, and the conversion
reports it as `GO2CS2012`, a warning naming the function. A program that never calls it is unaffected.

**The arm64 ID registers are synthesised too.** x/sys/cpu reads four of them (`getisar0`, `getisar1`, `getpfr0`,
`getzfr0`) on linux/arm64 when it cannot read `/proc/self/auxv`, as in a program with file capabilities. `GoCpu` builds
each register from the kernel's own feature bits, which libc's `getauxval` still has, with the value in each field that
the Arm architecture gives the feature. The standard library's vendored copy and `internal/cpu` call the same bodies from
hand-written companions.<!-- 2026-12-28 (R, issue 106): this page said that x/sys/cpu reads them only on freebsd; doinit in
cpu_linux_arm64.go reads them on linux as well. -->

**Guarded by:**
- the converter's `TestAsmForwardBodiesEmission` (both forwards, the stub kept, the warning naming only the
  stub), `TestAsmForwardSignatureIsRefusedBySite` and `TestAsmCpuInstructionForwards`;
- GolibTests' `GoCpuTests` (the CPUID leaves against `X86Base.CpuId`, the synthesised XCR0 bit by bit).

## A cross-package `//go:linkname` PUSH resolves per recorded disposition — forwarder or announced panic

The PULL above is one of two directions, and the converter long handled only that one. A **PUSH** runs the
other way: the *defining* package carries the body and names ANOTHER package's declaration as the symbol it
defines, while the consuming side is an ordinary bodyless func under a **one-argument**
`//go:linkname <thisFunc>` handle. `runtime/panic.go` pushes into `crypto/internal/sysrand`, `runtime/mheap.go` into
`weak`:

```go
// crypto/internal/sysrand/rand.go — the CONSUMER: bodyless, one-arg handle (Go's authorization for the push)
//go:linkname fatal
func fatal(string)

// runtime/panic.go — the PUSHER: an ordinary body naming the consumer's symbol
//go:linkname sysrand_fatal crypto/internal/sysrand.fatal
func sysrand_fatal(s string) { … }
```

Nothing linked the two, so the consumer's declaration fell to the [`PartialStubGenerator`](source-generators.md#source-generators)
and threw on first call — at Go 1.24 the pushed `unique.runtime_registerUniqueMapCleanup` (a pair Go 1.26 removed)
made `unique.Make`'s `setupMake.Do(registerCleanup)` take `net/netip`'s initializer and
`encoding/gob`'s `TestNetIP` with it. The consuming side now resolves to one of **two** emissions, chosen by a
disposition recorded per pair in `linknamePushTargets` (`linknameOperations.go`), keyed by the consumer's own
`<pkgPath>.<symbol>`:

FORWARDED — the pushed body is ordinary converted Go, so call it (`crypto/internal/sysrand/rand.cs`):

<!-- source: src/core/crypto/internal/sysrand/rand.cs:26-30 -->
```csharp
//go:linkname fatal
/*linkname*/ internal static partial void fatal(@string _) {
    go.runtime_package.sysrand_fatal(_);
}
```

UNHONORABLE — announce the pair, never fabricate a body (`weak/pointer.cs`'s `.cs.auto` review sibling):

<!-- source: src/core/weak/pointer.cs.auto:102-105 -->
```csharp
//go:linkname runtime_registerWeakPointer
internal static @unsafe.Pointer runtime_registerWeakPointer(@unsafe.Pointer _) {
    throw panic("go2cs: //go:linkname push runtime.internal_weak_runtime_registerWeakPointer -> weak.runtime_registerWeakPointer is not honored: the pushed body walks mheap_ span metadata the managed model does not populate; use the hand-owned managed weak reference in weak/pointer.cs");
}
```

The accessibility half mirrors the pull's: a forwarder calls the pushing definition **across an assembly
boundary**, so `packageFuncAccess` emits that definition `public` from the reverse index `linknamePushSources`.
The pull arm requires the target's own one-arg handle as Go's authorization; a push carries its authorization on
the **pushing** side instead, so this arm reads the registry alone. Reaching the
pusher can be the only edge to its package, so the path is queued for a project reference exactly as the pull
queues its target (`linknameTargetAlias`, now shared by both arms, also resolves the file's actual using-alias, or
qualifies fully when the file never imports the pusher — `crypto/internal/sysrand/rand.cs` spells
`go.runtime_package.sysrand_fatal`).

**The consumer has TWO shapes, and a row records which one it is** (`bareDecl`).<!-- added 2026-08-08 --> The example
above is the **handle** shape — a one-arg `//go:linkname <thisFunc>` above the bodyless declaration, Go's modern
way of opening a symbol to a push, used by `crypto/internal/sysrand` and `weak`. The standard library also pushes into a
**bare** shape that predates that convention: a bodyless declaration with *no directive at all*, carrying only a
prose comment saying where the body lives. `syscall` and `os` still use it, and it is every bit as legal:

```go
// syscall/env_unix.go — the BARE consumer: no directive of its own
func runtime_envs() []string // in package runtime

// runtime/runtime.go — the PUSHER, where this pair's only directive lives
//go:linkname syscall_runtime_envs syscall.runtime_envs
func syscall_runtime_envs() []string { return append([]string{}, envs...) }
```

The matcher originally required the handle unconditionally (it returned early on `funcDecl.Doc == nil`, before
even reading the registry), so the bare shape could never resolve — it fell to the `PartialStubGenerator`, and
because `syscall.envs` is a package-level var *initialized* from that call, the throw came out of `syscall`'s
type initializer and took `os.init()`, and every Linux program that so much as touches `fmt`, with it. Nothing
on Windows could see it: `env_unix.go` is `//go:build unix || (js && wasm) || plan9 || wasip1`, so that
declaration does not exist in the Windows corpus, and the registry's original census was taken against a
Windows-only emission.

The shape is **recorded per row rather than inferred**, so the match fails closed in both directions: a handle
row will not forward a bare declaration, a bare row will not forward one carrying a handle, and a two-arg
directive (a PULL — a different mechanism) is rejected by both arms. Neither shape is verifiable from the
consumer's own syntax, which is the whole reason this registry is curated, so the shape belongs in the same
recorded judgment as the disposition (`linknamePushDeclMatches`, `visitFuncDecl.go`). The `syscall.runtime_envs`
row forwards honorably rather than plausibly: `runtime.envs` really is populated in the managed model, by the
hand-owned `runtime/goenvs_impl.cs` module initializer, so the forwarder hands back the real process
environment. Guarded two ways — `TestRecurseLinknamePush` carries the 2x2 over shape (`unauthorized` and `bare`
are *syntactically identical* and differ only in what their row records, which is what proves the recorded shape
is what decides), and `TestLinknamePushRegistryMatchesGoSource` checks every row against the real Go source in
GOROOT: the consumer's declaration exists, is bodyless, matches the recorded shape, and the pushing side really
does carry the two-arg directive the row vouches for.

**Why a curated registry rather than general detection.** The same reason the pull whitelist exists, plus one
more that is structural: **the converter never sees the pushing package's directives while converting the
consumer.** A package is converted from its own syntax; its dependencies contribute types, not comments — and
the pusher is not even guaranteed to be a dependency. So a bodyless one-arg-handle func is indistinguishable at
conversion time from an ordinary assembly stub, and the disposition has to be recorded. Go carries a couple of
hundred pushes outside `cmd/`; the converted corpus exposes only a handful of them as bodyless one-arg-handle
declarations, and linking those wholesale would be a regression dressed as a feature — `time`'s timer trio is already
answered
by `time_impl.cs` and a converter-emitted body would collide with it, while `internal/syscall/windows`'s
`stdcall` wrappers and `internal/coverage/cfile`'s linker-section walk push bodies the managed model cannot run
at all. Each entry is therefore a judgment, recorded with its reasoning beside the key.

**The unhonorable arm is the inverse-atomic rule in emission form.** `weak`'s two halves reach the span
allocator (`registerWeakPointer` → `getOrAddWeakHandle` → `spanOfHeap` → `throw("getWeakHandle on invalid
pointer")`; `makeStrongFromWeak` re-derives an object pointer from a heap address). A forwarder there would
either fault or — far worse — hand back a plausible-looking pointer derived from garbage, which is exactly the
"populate a field whose read cannot be honored" move the rule forbids. The panic is deliberately a **Go panic
naming both halves of the pair and the reason**, not the generator's `NotImplementedException`: the declaration
is not an unimplemented assembly stub, it is a real Go contract this conversion has decided it cannot keep, and
the first caller to hit it should land on the hand-own the row actually needs. That hand-own has since
LANDED — see [*`internal/weak.Pointer`*](#internalweakpointer--the-clr-already-has-weak-references-so-the-runtime-handle-becomes-one)
below — so these two rows no longer describe the deployed corpus, where `pointer.cs` is marked and never
regenerated; they describe what a conversion into a root that does *not* already carry the hand-own emits,
which must still be the loud pair. The reason string now names the file to reach for.

By contrast a forwarded row's pushed body is **ordinary converted Go** (or a hand-own's), so the managed
model runs the real thing. At Go 1.24 the example was `unique`'s pushed body, which made a `chan struct{}` and
started a goroutine that drained it and called the callback: the registration succeeded and the cleanup goroutine
parked on the channel, Go's OWN behavior for a program whose GC never fires rather than a fabricated answer — the
distinction the two arms turn on.

Guarded by `TestRecurseLinknamePush`, which runs the real `-recurse` converter over a two-package module fixture
with its dispositions injected for the test's duration, and asserts all four arms: the forwarder body, the
pushing definition's publicization, the pair-naming panic, and that both an unregistered handle and a registered
declaration *without* a handle stay bodyless stubs. (A behavioral project cannot reach this mechanism — the
registry is keyed by the consumer's import path, and the behavioral harness converts each package alone, so
neither a fixture path nor cross-package discovery is available to it. The pull forwarder is guarded at the same
layer, and for the same reason, by `TestRecurseLinknameForwarder`.)

**A push whose consumer is an EXTERNAL TEST package needs no new machinery — the key simply spells the test
package path**.<!-- history: 2026-08-12 --> `runtime/metrics.go` pushes its test-only name reader into the package's own
test suite:

```go
// runtime/metrics/description_test.go — the CONSUMER, in package metrics_test (handle shape)
//go:linkname runtime_readMetricNames
func runtime_readMetricNames() []string

// runtime/metrics.go (package runtime) — the PUSHER
//go:linkname readMetricNames runtime/metrics_test.runtime_readMetricNames
func readMetricNames() []string { … }
```

The `-tests` conversion's `convertTestVariant` resets package state from the external variant's own
`packages.Package`, so `currentPackagePath` is already `runtime/metrics_test` while its files convert — the
registry row `"runtime/metrics_test.runtime_readMetricNames"` matches through the exact code path every
production consumer uses, and the emitted forwarder
(`return global::go.runtime_package.readMetricNames();`) replaced the throwing stub that held the package's
`TestNames` at 1 of 2. Any production package pushing into its own `_test` package takes the same shape. The
registry guard learned the location half: an external test package has no GOROOT directory of its own, so
`TestLinknamePushRegistryMatchesGoSource` resolves `<base>_test` to the base package's directory and scans
its `_test.go` files (only those whose package clause carries the `_test` suffix — in-package test files
belong to `<base>` itself).

The same package's `Read` entry point is the registry's second **measured** unhonorable row, and the
measurement is worth recording: a forwarder was tried first, and the pushed body ran — through the
hand-owned managed `metricsLock` — all the way to `readMetricsLocked`'s slice-header reconstruct
(`*(*[]metricSample)(unsafe.Pointer(&sl))` over a raw first-element address), which no managed pointer can
alias: the fabricated slice read garbage `@string` names. The deployed corpus routes around the seam instead
of through it — `runtime/metrics/sample.cs` is hand-owned and its `Read` marshals names in and computed
`(kind, scalar, pointer)` out through the public `runtime.readMetricsManaged` shim (`managed_impl.cs`, the
`registerPoolCleanup` pattern), preserving the batch semantics while the metrics table and every compute
closure stay auto-converted (the heap's numbers are the reading `ReadMemStats` takes, see *The GC measurement surface* below) — so the `runtime_readMetrics` row exists for a conversion into a root WITHOUT
the hand-own, where the bodyless declaration reappears and must announce the wall rather than fabricate past
it. `runtime/metrics` validates in full on this arrangement.

**`os/signal`'s six primitives — the push that needed an OS EDGE and a real BLOCK before it could be
honored**.<!-- 2026-08-14 --> `os/signal` declares six symbols the runtime defines, all bare shape: five under one
`// Defined by the runtime package.` comment in `signal_unix.go` (whose build constraint includes windows),
and `signalWaitUntilIdle` in `signal.go`. `runtime/sigqueue.go` carries the matching two-argument directives.
Unhonored, every one is a throwing `PartialStubGenerator` stub, which is what fails `os/exec`'s `TestWaitInterrupt`
rows: the `hang` helper's `signal.Ignore(os.Interrupt)` dies with
`NotImplementedException: signal_ignore`.

The rows themselves are unremarkable — six `{source: "runtime.signal_…", bareDecl: true}` entries, and the
first forwarders with a BLANK parameter, which emit `signal_disable(_)` against the parameter the signature
already names `_`. What the row set is worth recording for is the `GetSystemDirectory` precedent applied
twice over, because the pushed bodies bottomed out in two dead ends rather than one:

1. **Nobody was queueing.** Go arms Windows signal delivery in `osinit` with
   `stdcall2(_SetConsoleCtrlHandler, ctrlHandlerPC, 1)`, and neither half runs in the managed model —
   `osinit` is emitted already marked not-run, `stdcall` bottoms out in `asmstdcall`, and `compileCallback`
   builds a native thunk out of generated assembly. So the converted `ctrlHandler` was reachable code nobody
   called, and a forwarder alone would have made `signal.Notify` succeed and then never deliver.
2. **Nobody could wait.** `signal_recv` blocks in `notetsleepg(&sig.note, -1)`, whose Go prologue is
   `getg()` — then an unimplemented intrinsic (realized since, in `runtime/stubs_impl.cs`) — so the receive
   loop threw before it reached the note.

Both were closed in the same change, and the shape of each closure is the point. The OS edge is a hand-owned
`runtime/windows/signal_windows_impl.cs` that registers a real `SetConsoleCtrlHandler` whose
`[UnmanagedCallersOnly]` callback calls the **converted** `ctrlHandler` — it reimplements no mapping, no
bitset and no state machine, so `sigsend`, `signal_recv` and the `{sigIdle, sigReceiving, sigSending}` CAS
protocol all stay auto-converted in `runtime/windows/sigqueue.cs`. `notetsleepg` joins the mutex/note family in
`manualConversionFuncs` and gains the family's only genuinely BLOCKING body
(`runtime/lock_managed_impl.cs`): a `Monitor.Wait` against a gate that `notewakeup` pulses after it flips the
key, rather than the `SpinWait` escalation its siblings use, because its two callers — `signal_recv` and
`profbuf`'s reader — idle indefinitely and polling either would burn a thread forever to observe nothing.
No park-accounting scope is taken<!-- DESIGN-cooperative-scheduler.md §6 row 11 (internal record) -->: the design places the note protocol below
the goroutine model by design, and golib's `Goroutine.Park` is design-only regardless.

**Faithfulness is the whole mechanism, including where it looks wrong.** With both halves in place the pushed
bodies run end to end and Go's own Windows semantics fall out unaltered. `sigenable`/`sigdisable`/`sigignore`
really are empty on Windows — `signal_windows.go` says so under a literal "Following are not implemented" —
so the `wanted` bitset is the only gate there is: `Notify` makes ^C and ^BREAK deliver `os.Interrupt` and the
program survive, `Stop`/`Reset` restore the default, and `Ignore` clears `wanted` and sets `ignored`, which
leaves ^C **terminating the process** while `Ignored()` truthfully answers `true`. That last one reads like a
defect and is not: `os/signal`'s own `doc.go` documents only `Notify`, `Reset` and `Stop` under "# Windows",
because `Ignore` has no console-event lever to pull. It is Go's behavior, not a go2cs declared limit, and
reproducing it rather than "fixing" it is the requirement. Signals with no Windows source are the same story
— `ctrlHandler` can only ever produce `SIGINT` and `SIGTERM`, so a `Notify` for anything else simply never
fires, in Go and here alike. `Reset` not clearing the `ignored` bit is a third such subtlety, and the
`SignalPrimitives` behavioral test pins all of them against `go run` — including, indirectly, that
`signal_recv` really parks, since `Stop` blocks in `signalWaitUntilIdle` until the watcher goroutine
has reached `sigReceiving`.

Delivery itself was measured out of band, in `TestCtrlBreak`'s own shape: a child started with
`CREATE_NEW_PROCESS_GROUP` and sent `GenerateConsoleCtrlEvent(CTRL_BREAK_EVENT, childPid)`, run
against the converted child and against a native Go child built from the same source. Both print
`ready` then `got: interrupt` and exit 0. One trap that probe is worth remembering for: sending the
event on a fixed timer races a cold Debug child carrying the whole converted runtime closure, and
losing that race looks alarming rather than obviously benign — the child dies with `0xc000013a`
(STATUS_CONTROL_C_EXIT) and **no output at all**, because it had not yet reached `signal.Notify`, so
the `wanted` bit was unset, `sigsend` correctly returned false, the default handler killed it, and
its buffered stdout went with it. That is the machinery working exactly as specified. Wait for the
child to announce readiness rather than sleeping on a timer.

**A close, logoff or shutdown event that the program asked for parks the console-control thread, as Go
does.** For `CTRL_CLOSE_EVENT`, `CTRL_LOGOFF_EVENT` and `CTRL_SHUTDOWN_EVENT`, Go's `ctrlHandler` queues
`SIGTERM` and, if it was wanted, calls `block()` so the program's signal handlers get Windows' grace
period before the process ends. `block()` is `gopark`, and `gopark` refuses a thread with no goroutine
identity, which the console-control thread is (`runtime/park_impl.cs`). The callback in
`runtime/windows/signal_windows_impl.cs` recognises that one refusal and parks the thread itself
(`Thread.Sleep(Timeout.Infinite)`), so the event counts as handled and the queued `SIGTERM` reaches
`signal_recv`. (An older arm parks the same way on a `NotImplementedException` from that call.) Any other
exception in the handler is reported on stderr and declines the event. An interrupt (`CTRL_C`,
`CTRL_BREAK`) never reaches `block()` and returns at once, and a close nobody asked for is declined, so
Windows ends the process as it would a Go program. (Guarded by `ConsoleCtrlCloseGraceTests`: a close with
`SIGTERM` wanted keeps the thread and delivers `SIGTERM`; an interrupt is handled without parking; an
unwanted close is declined. Windows only.)
<!-- 2026-12-01, i9 (claude/i9-ctrl-close-grace, the CTRL_CLOSE item for READY). Before the fix the gopark refusal
     (a PanicException) fell to the generic catch, which DECLINED the event, so Windows ended the process at once.
     Red at 4e3850f0b8 with only the new PanicException arm removed (seam kept): the parking test failed, the other
     two passed; green 3/3 with it. -->


**`net.newUnixFile` — the row where the precondition was ALREADY true, and where the tempting substitution is
the wrong answer**.<!-- history: 2026-08-28 --> `os/file_unix.go` pushes a hidden `*os.File` constructor into `net`:

```go
// os/file_unix.go (package os) — the PUSHER
//go:linkname net_newUnixFile net.newUnixFile
func net_newUnixFile(fd int, name string) *File {
	if fd < 0 {
		panic("invalid FD")
	}
	return newFile(fd, name, kindSock, true)
}

// net/fd_unix.go — the CONSUMER, bare shape
// Defined in os package.
func newUnixFile(fd int, name string) *os.File
```

Every other honorable row in this registry had to answer "what else must move before the forwarder is honest?"
— Go's `osinit` had not filled `sysDirectory`, `argslice` was empty, `metricsLock` could not be taken.
**Here nothing else had to move.** `os.newFile` is the same function `os.NewFile` and `os.Pipe` reach; it is
exercised on every row that opens anything, and the `kindSock` path differs from the `kindPipe` path only in
skipping the `SetNonblock` call — the descriptor is already non-blocking — while still registering with the
poller. So the row is one line, the forwarder is `return os.net_newUnixFile(fd, name);`, and
`packageFuncAccess` widens the pushing definition to `public` from the reverse index. No new project reference
and no cycle: `net` already imports `os` (`fd_unix.go`'s own `dup()` calls `os.NewSyscallError`), and `os`
imports no part of `net`.

**Why `os.NewFile` is not a substitute, which is what makes this a registry row rather than a hand-patch in
`net`.** `kind` is precisely the distinction Go's own comment on `net_newUnixFile` exists to preserve:
`kindSock` sets `f.nonblock = true` so a later `Fd()` hands back a **blocking** descriptor — the historical
behavior `net.conn.File` callers depend on — while `kindNewFile` on an already-non-blocking descriptor leaves
it non-blocking. Substituting would compile, run, and quietly change the descriptor's mode: a
plausible-looking wrong answer, which is the failure this project rules against. The seam is also why the
other tempting framing — "emit `InternalsVisibleTo` so the puller can see the private symbol" — is not reached
for: the push machinery already crosses the assembly boundary by publicizing exactly the one symbol Go opened
with its directive, rather than widening a package's whole private surface to another assembly.

What the stub was costing on Linux: `(*net.TCPListener).File()` → `netFD.dup()` bottoms out here, so
`os/exec`'s `TestExtraFilesRace` — which builds its `ExtraFiles` out of listener files — died on the
`PartialStubGenerator` throw as an infrastructure-error, the last named residual of that row. Windows never
surfaced it: `net/fd_unix.go` is `//go:build unix` and `os/file_unix.go` is
`//go:build unix || (js && wasm) || wasip1`, so neither declaration exists there at all — the same
platform-blindness that hid `syscall.runtime_envs` and `runtime.fcntl`. Guarded by
`TestLinknamePushRoutesNetNewUnixFile`, which re-derives both halves of the pair from GOROOT and then asserts
the routing, the honorable disposition, and — exercising `packageFuncAccess` rather than the index it reads —
the publicization that makes the cross-assembly call compile.

## A `//go:cgo_import_dynamic` trampoline gets a RECORD, so its address can be resolved rather than invented

`abi.FuncPCABI0(f)` asks for the program-counter of `f`, and the darwin syscall layer asks it of a
**trampoline**: a bodyless `func libc_getgroups_trampoline()` whose real body is one assembly
instruction jumping to a dynamically-imported C symbol. Converted literally the declaration is a
bodyless `partial` the [`PartialStubGenerator`](source-generators.md#source-generators) fills with a throw, and
`FuncPCABI0` itself answered `return default` — a zero that is *plausible*, unique and stable, and
fatal the moment `rawSyscall` jumps to it.

The two halves of `FuncPCABI0` want opposite things, and that is the whole design. A PC read BACK —
`runtime.Callers`, pprof, `textAddr` — wants a synthetic token that symbolizes and is never
dereferenced. A trampoline wants a REAL, callable address. So the converter publishes a
discriminator: one assembly attribute per pragma it can bind, in a `<CgoDynamicImports>` section of
`package_info.cs`.

```go
// crypto/x509/internal/macos/corefoundation.go
func x509_CFDataCreate_trampoline()

//go:cgo_import_dynamic x509_CFDataCreate CFDataCreate "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation"
```

<!-- illustration: adapted, owed a real excerpt -->
```csharp
// crypto/x509/internal/macos/darwin/package_info.cs
[assembly: go.GoCgoImportDynamic("x509_CFDataCreate_trampoline", "CFDataCreate", "/System/Library/Frameworks/CoreFoundation.framework/Versions/A/CoreFoundation")]
```

`golib`'s `GoCgoDynamicImports` reaches the record from the ARGUMENT — the delegate's method, its
declaring type, that type's assembly — so no package publishes a registry, no initialization order
matters, and a package that declares no trampolines contributes nothing. A stub **with** a record is
class B and resolves through `NativeLibrary`; the same stub **without** one is class C — Go's own
assembly (`goexit`, `asyncPreempt`, `sigtramp`) — and stays a loud throw. A record that exists but
fails to resolve throws too, naming the symbol and library: "there is no record" and "the record is
wrong" are different answers, and collapsing them would let a typo read as class C.

<!-- Measured at Go 1.23.12 over all 1650 //go:cgo_import_dynamic records outside cmd/ and vendor/: 345 absolute-path
     (all darwin) records, both derivations agreeing on all 345; windows' 51 kernel32.dll records; runtime/race's 196
     library-less darwin records; 28 framework records; trampoline == local + "_trampoline" for 297 of 297 declarations
     outside runtime; the strip-then-match normalizer covering 334 of 340; local == "libc_" + symbol in 312 of 345, the
     other 33 being 28 x509_<sym>, 3 libresolv_<sym>, one libc<sym> and libc_error/__error. Re-measured at the
     2026-10-25
     docs review over the Go 1.26.10 GOROOT: 1657 records, 350 absolute-path (all darwin, both derivations agreeing),
     24 framework, 320 libc_<sym>, 24 x509_<sym>, 3 libresolv_<sym>, and libc_exit/_exit plus libc_error/__error (in
     runtime/sys_darwin.go and syscall/syscall_darwin.go); the binding-rule counts were not re-measured. The figures
     moved into this comment (a GOROOT-wide count no guard re-measures). -->
**Three properties are measurements, not preferences** (over every `//go:cgo_import_dynamic` record outside `cmd/`
and `vendor/`, first at Go 1.23.12; the first and third re-checked at Go 1.26.10):

* **The gate is that the library argument is an ABSOLUTE PATH.** Every darwin record names one
  (`/usr/lib/libSystem.B.dylib`, `/usr/lib/libresolv.9.dylib`, and the two
  `/System/Library/Frameworks/…` frameworks `crypto/x509/internal/macos` imports); every other
  platform names a BARE library — windows' `kernel32.dll`, openbsd and solaris' `libc.so`, aix's
  `libc.a/shr_64.o` — or names none at all, as `runtime/race`'s darwin records do. Selecting on
  the leading slash and selecting on "`.dylib` or a framework path" are two independent derivations
  of the same records and they agree on every one, which is what makes the shape safe to read
  instead of a list a later Go release could add to. A `.dylib`-SUFFIX gate would be wrong in a way
  that is easy to miss: it drops exactly the framework records.
* **The binding rule is two EXACT spellings, and its boundary is a package.** Outside `runtime`,
  `trampoline == local + "_trampoline"` holds for every declaration measured. Inside `runtime` the
  declaration drops the `libc_` prefix the pragma carries (`pthread_attr_init_trampoline` ←
  `libc_pthread_attr_init pthread_attr_init`), and that second spelling binds too, because Go's
  `sys_darwin_{amd64,arm64}.s` was read once and shows each such trampoline is a single call to
  `libc_<stem>`. A declaration matching neither spelling — `osinit_hack`, `nanotime`, `walltime`,
  `sigprocmask`, `raiseproc`, multi-call or differently named assembly — mints nothing and is
  correctly class C. Neither spelling is a normalizer: a rule that stripped `_trampoline`, then
  optionally stripped `libc_`, then matched the symbol would cover all but a handful and guess at the rest
  (`TestCgoDynamicImportsBindingIsMechanical`).
* **The `libc_<sym>` naming is a MAJORITY, not a rule.** `local == "libc_" + symbol` holds for most
  records; the rest are the `x509_<sym>` records (`crypto/x509/internal/macos`), three `libresolv_<sym>`,
  and a few outliers, among them `libc_error` / `__error`, the one pragma whose local does not even END
  with the symbol. That last row is why a name-derived cross-check between the pragma and the trampoline
  is not worth having: it would be correct for every other record and silently wrong there.

The emission covers four darwin packages — `syscall`, `runtime`, `crypto/x509/internal/macos` and
`internal/syscall/unix` — and the section is created **only when a package has records**, which is the one deliberate
departure from the
`<GoSourcePositionMaps>` section's "always emitted, so absence never has to be told apart from
emptiness". That reasoning holds where every package converts source files; here the population is
four packages of the corpus and darwin-only, so an unconditional section would put marker lines into
every `package_info.cs` of every platform flavor to record a property absent from nearly all of them — and
it makes the windows and linux emissions byte-identical **by construction** rather than by a diff
that happens to come back empty (both measured at 0 differing paths).

Both conversion drivers run the pre-pass. A `-tests` conversion recompiles the production sources
into the test assembly, so that assembly declares the same trampolines and needs the same records;
and because the section is rewritten from what the current run bound, a driver that never binds would
not merely skip the records — it would EMPTY a section the `-stdlib` emission had populated.
`TestBothDriversCollectCgoDynamicImports` pins that.

**The caller that `crypto/x509/internal/macos` was missing.** A resolved address only matters once
something calls it. `syscall` and `internal/syscall/unix` call theirs through the libc funnel. The
`x509_<sym>` records are called through `macOS.syscall`, which is Go's `runtime·syscall_x509`. Go
pushes that function into the package by `//go:linkname` and writes its body in
`runtime/sys_darwin_{amd64,arm64}.s`: one call to `fn` with five pointer-sized integers and one
`float64` (only `CFDateCreate` uses the float), returning one word and reading no errno. The push
never reaches the converted package, so without a hand-own the declaration keeps the<!-- until 2026-10-11 -->
`PartialStubGenerator`'s throwing body, and `Certificate.Verify` with system roots throws
`NotImplementedException` on both mac chips. `macos/darwin/corefoundation_impl.cs` supplies the
body as a forward to golib's `GoLibcCall.CallFiveAndDouble`. That method puts the double in the first
floating-point register, where Go's entry puts it, and sends the wrappers' `unsafe.Pointer(&local)`
out-parameters through `NativeStructMarshal`, the same path the libc funnel's arguments take
(`CallLibcWithDouble` beside `CallLibc`). The framework binaries need no special handling, because
`GoCgoDynamicImports` loads whatever absolute path a record names. The `X509SystemVerify` behavioral
test guards the result on every OS: a self-signed leaf must fail with `UnknownAuthorityError`, and Go's
own `verify_test.go` public chain must verify against the system store at that fixture's fixed time.

<a id="internalconcurrenthashtriemap--a-managed-map-where-go-seeds-itself-from-maptypehasher"></a>

## `internal/sync.HashTrieMap` — a managed map where Go seeds itself from `MapType().Hasher`

> **The current surface (Go 1.24 onward, unchanged in substance at Go 1.26.10; the section below is the Go 1.23
> surface it was written against).** The package moved to `internal/sync`, and the hand-own is
> [`src/core/internal/sync/hashtriemap.cs`](../../src/core/internal/sync/hashtriemap.cs), whose header
> records that surface: `NewHashTrieMap` is gone and the zero map is seeded by `init`/`initSlow`
> on first touch (still from `abi.TypeOf(m).MapType()`'s `Hasher`); `V` widened to `any`, so
> `CompareAndSwap` and `CompareAndDelete` panic up front for a non-comparable `V`; `keyEqual` is gone;
> seven methods were added (`Clear`, `CompareAndSwap`, `Delete`, `LoadAndDelete`, `Range`, `Store`,
> `Swap`); and `internal/sync` is no longer fully hand-owned, because `mutex.go` and `runtime.go`
> convert. At 1.24 the same map also backed every `sync.Map` by default (`goexperiment.synchashtriemap`); at
> Go 1.26 `sync.Map` is built on it unconditionally.
<!-- Checked at the 2026-10-25 docs review: internal/sync/hashtriemap.go at Go 1.26.10 differs from Go 1.24.13 only in
     Store's parameter name and the text of the ran-out-of-hash-bits panic, neither of which the hand-own reproduces.
     -->

`internal/concurrent` is the whole of `unique`'s storage, and `unique` is `net/netip`'s address interner —
so this one type sits in front of `unique`'s entire suite, `net`'s last package-initializer root and
`encoding/gob`'s `TestNetIP`. Go 1.23's implementation is a lock-free hash-trie, and **every bit of its
behavior comes from one runtime descriptor read**:

```go
func NewHashTrieMap[K, V comparable]() *HashTrieMap[K, V] {
	var m map[K]V
	mapType := abi.TypeOf(m).MapType()
	ht := &HashTrieMap[K, V]{
		root: newIndirectNode[K, V](nil), keyHash: mapType.Hasher,
		keyEqual: mapType.Key.Equal, valEqual: mapType.Elem.Equal,
		seed: uintptr(rand.Uint64()),
	}
	return ht
}
```

`Hasher` is a raw function pointer into the hashing machinery the compiler emits for `map[K]V`;
`Key.Equal`/`Elem.Equal` are its matching bit-compare thunks. All three take `unsafe.Pointer`s and mean
*"hash / compare the bytes AT this address"* — and **the managed reflection bridge cannot honor that
contract**. An address in the CLR names no value: two boxes holding equal strings sit at different
addresses, and a pointee containing references moves across a GC. An address-derived hash would therefore
stop `unique.Make("hello")` agreeing with itself, which is the exact inverse of the package's purpose.

Populating `Hasher` anyway — with anything plausible — is barred by the **inverse of the atomic rule**: a
descriptor field whose read cannot be honored must stay EMPTY, because a half-populated descriptor converts
a loud construction failure into a map that is silently wrong. (The reflection bridge cannot
populate it.)<!-- Reflection increment 8 rooted the row there and reported it not landable in the bridge. --> So the literal conversion compiles and can never run:
`NewHashTrieMap` threw inside the package initializer of every `unique` consumer, taking `net/netip` and
every dependent with it.

**The design is the `sync` precedent applied one level up: hand-own the whole file, and keep<!-- ruled 2026-08-03 -->
the SEMANTICS rather than the mechanism.** `sync`'s Mutex/RWMutex/WaitGroup are reimplemented on
`SemaphoreSlim`/monitors because Go's sleeping semaphore is co-designed with the state machine and cannot be
emulated;<!-- 2026-11-18: of the three, only WaitGroup still is. Mutex took Go's eight bytes (W9a) and RWMutex became Go's own code over it (P2, .5), which needs no handoff. --> here the coupling is to the descriptor surface instead of to the scheduler, but the fork is the
same one — the raw-metal arm of the split between a managed reimplementation and a real conversion (see
[`Baseline-vs-FullConversion.md`](../../src/archived/Baseline-vs-FullConversion.md)).
`src/core/internal/sync/hashtriemap.cs`
(at Go 1.23, `internal/concurrent/hashtriemap.cs`) carries `[module: go.GoManualConversion]` and contains **no trie at
all**. The exported API and its
concurrency contract are preserved exactly; the store is a `ConcurrentDictionary`, whose guarantees line up
member for member:

| Go member | Managed mechanism | Semantic note |
|:--|:--|:--|
| the fields of `HashTrieMap[K, V]` | Go's six; the store is in the node that `root` points to | a by-value copy of the struct shares one map, as Go's `root *indirect[K,V]` pointer gives. The first use sets `inited`, `keyHash`, `valEqual` and `seed`, as in Go. Go's two functions take addresses, so the ones here fail by name if anything calls them |
| `(*HashTrieMap).Load(key)` | `TryGetValue`; miss returns `(*new(V), false)` as `@new<V>().ValueSlot` | `this ref`, so the RecvGenerator still mints the `ж<…>` overload `unique` binds |
| `(*HashTrieMap).LoadOrStore(key, value)` | `TryGetValue` → `TryAdd` retry loop | exactly one caller of a racing set observes `loaded == false`; `GetOrAdd` is a single call but cannot report WHICH outcome occurred, and `unique.Make` depends on that answer |
| `(*HashTrieMap).CompareAndDelete(key, old)` | `ContainsKey` gate → `TryRemove(KeyValuePair)` | the pair overload is an atomic compare-and-remove on the cell just compared; the gate reproduces Go's order (a missing key returns false *without* comparing values) |
| `(*HashTrieMap).All()` | closure over the store's enumerator | ConcurrentDictionary's enumeration is **weakly consistent** — never throws on concurrent mutation, visits each live key once, promises no order — which is Go's documented contract verbatim, and is what lets `unique`'s cleanup pass `CompareAndDelete` while it walks |
| zero `HashTrieMap` | `storeOf` lazily installs the store in `root` (`Interlocked.CompareExchange`) | Go 1.23's zero value is unusable (nil `root`/`keyHash`); nothing depends on that panic, and the same `gateOf` idiom `sync.Mutex` uses removes a whole class of null dereference |
| `keyHash` + `keyEqual` | `GoEqualityComparer.ForKeys<K>()`, the comparer behind golib's `map`; `EqualityComparer<K>.Default` for a K it leaves alone | an interface K (`sync.Map`'s `any`) compares the dynamic value under its adapter, panics for an unhashable one and never finds a NaN; the default is verified to BE Go's `==` for every concrete key shape the corpus interns, see below |
| `valEqual` | `valuesEqual`: `builtin.AreEqual` for an INTERFACE `V`, else `V`'s key comparer | Go's value comparison answers false for two dynamic types and panics for two values of one uncomparable type (`V comparable` admits `any` since Go 1.20, moving the check to run time); `AreEqual` is golib's one definition of that relation |

**The equality/hash bridge is the correctness question, and it was measured, not reasoned.** Go hashes and
compares keys by K's own `==`. For an interface K that is golib's map-key comparer: the pointer `c` and an
interface holding `c` are one key, though the interface value is another .NET object (its adapter), so
`conns.Store(c, v)` is found by `conns.Load(i)` and removed by `conns.Delete(i)`. Guarded by the
`InterfaceAssertionMapKey` row and GolibTests' `SyncMapGoEqualityTests`.<!-- 2026-12-21, i9
claude/i9-syncmap-go-equality: the store took the default comparer for every K until then, so that lookup missed,
an unhashable key was stored without Go's panic, and a NaN key was found again (found by the hunter C4 at
691f8bb007). --> For a concrete K the managed implementation uses `EqualityComparer<K>.Default`, and for every key
shape the converted corpus actually interns the two agree:

* **`ж<T>`** (`unique`'s own `map[*abi.Type]any`) implements `IEquatable<ж<T>>` as pointer IDENTITY with a
  matching identity hash, and `abi.TypeFor<T>()` interns one descriptor box per `System.Type` — so one Go
  type always presents one key, and a second `TypeFor` call finds the first call's entry.
* **A converted struct** — `net/netip`'s `addrDetail{isV6 bool; zoneV6 string}`, the shape `unique`
  actually interns — carries a generated field-wise `Equals` over `==` plus a `HashCode.Combine` of the
  same fields, which is Go's struct `==` exactly. It implements `IEquatable<T>`, so
  `EqualityComparer<T>.Default` calls the typed `Equals(T)` and a lookup boxes nothing; the hash is the typed
  `go.golib.HashCode.Combine` overload, which gives the value the boxed form gives and allocates nothing. A
  defined type over a struct (`type K S`) declares its own `Equals(K)`, `Equals(object)`, `GetHashCode` and
  `IEquatable<K>`, each forwarding to the struct's. Guarded by `GenTests.EqualityWithoutBoxingTests` and
  `GolibTests.HashCodeCombineAllocationTests`. <!-- history: until the S4 fix of the TypeScript perf scout,
  a struct declared Equals(T) without IEquatable<T>, so each probe boxed, its
  GetHashCode bound Combine(params object[]), and a defined type over a struct declared no equality at all and
  fell back to ValueType.Equals and ValueType.GetHashCode. -->
* **`@string`** compares and hashes by CONTENT, as Go's string `==` does — verified with two keys built
  from distinct backing storage.
* **A defined string, bool or channel** (`type K string`), and a channel, take golib's comparer for them
  (`DefinedEquality`): .NET's default answers the same, by reflection.

**Two further walls sit BEHIND this one**, both uncovered by making `unique` reachable for the first time
and both outside this file:

1. ~~**A cross-assembly `//go:linkname` PUSH never links.**~~ **CLOSED** — see
   [*A cross-package `//go:linkname` PUSH resolves per recorded disposition*](#a-cross-package-golinkname-push-resolves-per-recorded-disposition--forwarder-or-announced-panic)
   above. The forwarder machinery handled the PULL direction only (a bodyless declaration naming another
   package's symbol); `runtime` pushes the other way —
   `//go:linkname unique_runtime_registerUniqueMapCleanup unique.runtime_registerUniqueMapCleanup`
   (`mgc.go`), `//go:linkname internal_weak_runtime_registerWeakPointer internal/weak.runtime_registerWeakPointer`
   (`mheap.go`) — and the *consuming* package's bodyless declaration was left for the
   [`PartialStubGenerator`](source-generators.md#source-generators) to fill with `NotImplementedException`. `unique`'s
   registration then FORWARDED to runtime's converted body (Go 1.26 removed that pair); `internal/weak`'s two halves stay unlinked **by
   design** (the pushed bodies walk `mheap_` span metadata) and announce the linkname pair rather than
   fabricate one. The remedy they name — a hand-owned managed weak reference — is implemented; see
   [*`internal/weak.Pointer`*](#internalweakpointer--the-clr-already-has-weak-references-so-the-runtime-handle-becomes-one)
   below.
2. **`abi.TypeFor<T>()` is silently WRONG for an interface `T`.** Its non-interface branch returns an
   interned descriptor; the interface branch is `TypeOf((*T)(nil)).Elem()`, and `Type.Elem()` for
   `Kind == Pointer` reinterprets the descriptor as a `PtrType` (`Ꮡt.Reinterpret<Type, PtrType>()`) and
   reads `.Elem` — which under the managed layout lands on the descriptor's `Equal` field. `TypeFor<any>()`
   and `TypeFor<error>()` therefore return a `System.Func<unsafe.Pointer, unsafe.Pointer, bool>`, not a
   `ж<abi.Type>` at all. Shared generics let that object be *stored* into
   `ConcurrentDictionary<ж<abi.Type>, any>` without a cast check, and the first real key comparison then
   dispatches `IEquatable<ж<abi.Type>>.Equals` on a delegate → `EntryPointNotFoundException`. The old trie
   never dispatched anything on a key's runtime type (it compared raw addresses through `keyEqual`), which
   is why a corpus-wide bridge defect could hide behind it. **Not hardened against here on purpose** —
   tolerating a type-unsafe key would be the same "plausible but fake" move the inverse-atomic rule
   forbids; the loud failure is the correct behavior and the fix belongs in `abi`.

**Guarding measurement.** No `encoding/gob` test regresses,<!-- gob held at 95 of 106 --> and `TestNetIP`'s root moves from
`NewHashTrieMap` → `ArgumentException: Delegate to an instance method cannot have null 'this'` to the
linkname stub above (no row regresses; `TestNetIP` is the only gob row whose closure reaches `unique` at
all). `unique` itself gains its first passing test<!-- 0 -> 1 of 19 --> and, more usefully, stops failing at one root: its identical
`TypeInitializationException` rows resolve into five distinct downstream roots (the two linkname pushes, a
`GCHandle: Object contains references` on `abi.Escape`, an `IndexOutOfRangeException` in `makeCloneSeq`'s
`slice<T>` enumeration, and the `TypeFor` hole above). The hand-owned file is also its package's only Go
file, which makes `internal/concurrent` fully hand-owned — see
[`Baseline-vs-FullConversion.md`](../../src/archived/Baseline-vs-FullConversion.md) for what that does to the package's
`.csproj`/`package_info.cs`/`README.md`, and for the seeded-reconvert proof in both directions.

## The Linux syscall bottom — ONE libc P/Invoke, and why `r2` is exact rather than approximate

Go reaches the Linux kernel through a single assembly function. `internal/runtime/syscall/asm_linux_amd64.s` loads the call number into `RAX` and `a1..a6` into `RDI, RSI, RDX, R10, R8, R9`, executes `SYSCALL`, and reports `RAX` and `RDX`:

```go
// internal/runtime/syscall/syscall_linux.go — no body, no linkname, no Go anywhere
func Syscall6(num, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2, errno uintptr)
```

Everything funnels through it: `syscall`'s `RawSyscall`/`RawSyscall6`/`Syscall`/`Syscall6`, every generated wrapper in `zsyscall_linux_amd64.cs` (open, read, write, close, stat, getrlimit, …), and this package's own `EpollCreate1`/`EpollWait`/`EpollCtl`/`Eventfd`, which is how `internal/poll` and the netpoller reach the kernel. Converted, it is a bodyless partial, so the [`PartialStubGenerator`](source-generators.md#source-generators) filled it with a throw — and because `syscall`'s own `init()` calls `Getrlimit(RLIMIT_NOFILE)` before `os` is usable, that one throw stopped every Linux program before `fmt.Println` could emit a byte.

The hand-own (`core/internal/runtime/syscall/linux/linux/syscall_linux_impl.cs`) binds **glibc's `syscall(2)`** rather than reproducing the instruction — a deliberate choice over the alternative of mapping each wrapper onto a .NET API. One P/Invoke lights the whole generated surface at once; the per-call alternative is N hand-owns, each independently guessing at semantics the kernel already defines exactly.

<!-- source: src/core/internal/runtime/syscall/linux/linux/syscall_linux_impl.cs:106-107 -->
```csharp
[LibraryImport("libc", EntryPoint = "syscall", SetLastError = true)]
private static partial nint libc_syscall(nint number, nint a1, nint a2, nint a3, nint a4, nint a5, nint a6);
```

Three details separate a faithful binding from a plausible one. Each was **measured on linux/amd64** (glibc 2.35, .NET 9) rather than argued from the ABI documents, because each is exactly the kind of claim that reads as obviously true and is expensive when it is not:

* **The variadic.** C declares `long syscall(long number, ...)`; this declares seven fixed native ints. That is correct under SysV AMD64 — integer-class variadic arguments ride the same registers as fixed ones, with the seventh spilling to the stack, which is precisely where glibc's hand-written `syscall.S` reads `a6`. Proven with a real six-argument call: `mmap(NULL, 4096, PROT_READ|PROT_WRITE, MAP_PRIVATE|MAP_ANONYMOUS, -1, 0)` returned a live mapping that `munmap` then released. (`AL`, which a true variadic call sets to the vector-register count, is unused by `syscall.S`.)
* **`r2`.** Go's contract returns `RDX`, which libc's wrapper cannot hand back — the reason it was once listed as an open question.<!-- the [run-layer finding](../phase4/FINDING-linux-run-layer.md) listed it (internal record, unlinked 2026-10-26, OQ-1) --> It does not need to: the Linux x86-64 convention clobbers only `RCX` and `R11`, so `RDX` still holds what entered the kernel, and the asm's `MOVQ DX, BX` observes `a3` unchanged. Returning `a3` is therefore not a stand-in for `r2` on this architecture — it *is* `r2`. Probed under the real Go runtime: `syscall.Syscall6(SYS_GETPID, …, a3=0xDEADBEEF, …)` returns `r2=0xdeadbeef`. The failure path zeroes `r2`, which the shim mirrors.
* **`errno`.** libc collapses the kernel's whole `[-4095, -1]` error band to a `-1` return and reports the positive errno out of band — the same number Go's asm produces by negating the raw return — and `SetLastError` lets the CLR capture it before managed code can perturb it. Probed: `openat(AT_FDCWD, NULL)` returns `-1` with `Marshal.GetLastPInvokeError() == 14` (EFAULT).

**One divergence is disclosed rather than papered over:** a syscall that legitimately returns `-1` as a *success* value is indistinguishable from a failure through libc, and would report a stale errno. Go's asm has no such ambiguity because it tests the raw return against the whole band. Nothing the converted corpus reaches behaves that way, and the only true fix is an instruction-level bottom the managed model cannot express.

**The pointer half needed nothing.** These wrappers pass addresses as `uintptr` — `Getrlimit` emits `RawSyscall(SYS_GETRLIMIT, (uintptr)resource, (uintptr)Ꮡrlim, 0)` — and golib's `ж<T>` → `uintptr` operator does not hand out a token: it calls `EnsureStableAddress()` to pin the managed storage and returns a real address, so the kernel genuinely reads and writes through it. The residual risk is per-struct **layout**, not addressing, and it is the same open class as the Windows non-blittable-wrapper census (see `zsyscall_windows_impl.cs`); `Rlimit` is two `uint64`s, so the first crosser was blittable and worked untouched.

**Portability.** The file is shared by both linux flavours, amd64 and arm64, and echoes `a3` as `r2`, which is amd64's answer. `asm_linux_arm64.s` puts `a1..a6` in `X0..X5` with the number in `X8` and reads `r2` from `X1`, which holds `a2`, so on linux/arm64 Go's `r2` is `a2` and the converted call returns `a3`; a caller that reads `r2` on linux/arm64 reads a different value from Go's.<!-- 2026-11-16 (docs audit seat 4): was "Portability, stated in the file for the arm64 increment: ... so an arm64 flavor must echo a2 and must re-run the r2 probe there rather than inherit this answer." Read at the tree: src/core/internal/runtime/syscall/linux/linux/syscall_linux_impl.cs rawSyscall6 returns (r1, a3, 0) on success and is compiled for both flavours (linux-arm64/ holds only defs and package_info); GOROOT go1.26.11 asm_linux_arm64.s `MOVD R1, r2+64(FP)` after SVC, R1 = a2. Reported to COORD as a finding. --> The variadic shortcut is likewise a per-platform judgment (standard AAPCS64 passes variadic integer args in the same registers as named ones; Apple's arm64 ABI deliberately does not), and a musl target would likely need a `NativeLibrary.SetDllImportResolver` fallback.

The binding itself is `[LibraryImport]` rather than `[DllImport]` — the syscall boundary's FFI convention; see [Syscall-boundary P/Invokes are source-generated](#every-pinvoke-is-source-generated) for what that buys and what it cost to reach.

## The Windows syscall trampoline — Go's register shape on amd64, and `r2` is XMM0

Every Windows system call a converted program makes, `syscall.SyscallN`, every fixed-arity `Syscall*`, `Proc.Call`, `LazyProc.Call` and the `golang.org/x/sys/windows` wrappers that route through them, ends in one hand-owned function, `syscalln` in `core/syscall/windows/dll_windows.cs`. Go's own end of that funnel is assembly, `asmstdcall` in `internal/runtime/syscall/windows/asm_windows_amd64.s`, and its contract has a floating-point half: it loads each of the first four argument words into **both** its integer register (`RCX`, `RDX`, `R8`, `R9`) and its XMM register (`XMM0`–`XMM3`), because the Windows x64 convention passes a floating-point argument in the XMM register of its position, and it stores `XMM0`, where a native function leaves a `double` or `float` result, as `r2`. A Go program therefore calls a C function that takes or returns a double with `math.Float64bits` words in and `math.Float64frombits(r2)` out; `modernc.org/libc`'s Windows `strtod` does exactly that.

A C# function pointer typed over `nuint` cannot honor that: it passes integer registers only and reads `RAX` only, and no single C# call returns both `RAX` and `XMM0`. The call shape is therefore Go's, in machine code: a 150-byte transcription of `asmstdcall` for the Windows x64 convention (Go's `MaxArgs`, 42 words, with a 43rd refused before the call in Go's own text; the words in both register files; `SetLastError(0)` and `GetLastError()` read straight from the TEB around the call; `RAX` to `r1`, `XMM0` to `r2`), mapped once into a page that is never writable and executable at once. The page is registered with `RtlAddFunctionTable`, with unwind codes for its three pushes and its stack allocation, so an exception raised in a callback the native function makes (`syscall.NewCallback`) unwinds through the frame as it does through any compiled frame. Guarded by `WindowsSyscallFloatReturn` (`strtod`, `sqrt`, `pow` and `ldexp` through `msvcrt`, `labs` as the integer control, 19 and 42 arguments, 43 recovered, and a failing call's errno), compared with `go run`, and by `TestSyscallTrampolineShipped`, `TestSyscallTrampolineShippedCfg` and `TestSyscallTrampolineShippedCoreClr` in the callers a converted program can have.

**Under Control Flow Guard the stub does what the process's own calls do.** A Native AOT program built with CFG checks its indirect calls, so a stub that forwarded to `Fn` unchecked would remove a check the C# function-pointer call makes there: the stub calls the process image's own check routine (`GuardCFCheckFunctionPointer`, read from the loaded image's load config) on `Fn` before the call. Under the JIT managed code makes no such check, and neither does Go, so the stub makes none: Windows leaves some exports that Go programs call, `GetProcAddress` among them, off its list of valid call targets. There no location of the stub's page is a valid call target, so native code, whose calls are checked, cannot enter the stub. Design: `docs/phase4/DESIGN-syscall-windows-amd64-trampoline.md`.

**arm64 keeps the C# call, and that is Go's behavior too.** Go's `asm_windows_arm64.s` passes integer registers only and never writes `R2` (a TODO in its source), so `r2` reads 0 there in Go as in go2cs. A process that cannot map executable memory also keeps the C# call, which is exact for every call that passes and returns integers only.

<a id="every-pinvoke-is-source-generated"></a>

## Syscall-boundary P/Invokes are source-generated

The native bindings at Go's kernel boundary — the `syscall` and `internal/runtime/syscall` hand-owns (which `internal/poll`'s Linux poller reaches through `syscall.RawSyscall6`), golib's timers and process setup — are `[LibraryImport]`, and a `[DllImport]` there, for any signature that passes a struct or a pointer to one, is a mistake rather than a style choice. Not every binding in the corpus is generated: several later runtime, testing and darwin hand-owns (memory mapping, signal masks, darwin's argv and process spawn) still declare `[DllImport]`, almost all over scalar and `IntPtr` signatures, where the two attributes produce the same call.

The reason is one property of the two attributes and nothing else. `[DllImport]` answers a signature it cannot marshal by marshalling something *else*: a non-blittable struct becomes a temporary copy, and a kernel that writes through the pointer writes into a temporary the caller never reads. That is a wrong **answer**, produced silently, at run time. The source generator refuses to emit the call at all, so the same mistake is a compile error with a line number.

That distinction is not hypothetical here. It is the exact defect `zsyscall_windows_impl.cs` exists to repair — three times over, at 172, 592 and 568 bytes — where the converted `Timezoneinformation`, `win32finddata1` and `ProcessEntry32` hold their inline `WCHAR[]` buffers as managed `array<uint16>` references and the kernel wrote native records over smaller managed objects. The remedy each time was an explicitly blittable mirror plus a pointer, and until now that discipline was enforced only by a reviewer noticing. It is now enforced by the compiler, which is the whole return on the migration: the residual risk of routing Go's kernel boundary through managed structs is per-struct **layout**, and this makes layout a build-time question.

**What the property costs, and the mechanism that pays it.** `SYSLIB1062` requires `<AllowUnsafeBlocks>true</AllowUnsafeBlocks>` unconditionally — even for an all-`nint` signature — because the generated stub is written in terms of pointers. That property is converter-generated from `usesUnsafeCode`, an *emission* fact that observes only C# the converter wrote, so a hand-owned file was structurally unable to ask for it: setting it by hand is undone by the next reconvert overlay. [`[module: go.GoRequiresUnsafe]`](#a-hand-owned-file-can-declare-that-it-needs-unsafe) is that mechanism. `time` was where it was genuinely load-bearing rather than merely honest — its converted emission contains nothing unsafe at all — until its timers moved onto golib's `GoTimer` and took its one binding with them.<!-- D3, 2026-10-19 -->

**The rejection census, at the migration.** Twelve of the fifteen declarations the generator accepted **unchanged**, which is itself the finding: `exec_windows.cs`'s five and `zsyscall_windows_impl.cs`'s five were already all-pointer, all-blittable, because both files were written under exactly the discipline the generator checks. Three needed a different signature, and each rejection was a latent hazard rather than a formality:

| Declaration | Rejected for | Became |
|---|---|---|
| `LoadLibraryExW` (`dll_windows.cs`) | `CharSet` has no `[LibraryImport]` equivalent | `StringMarshalling = StringMarshalling.Utf16` — and *not* merely equivalent: UTF-16 marshalling of a `string` is a **pin**, so the stub hands Windows the string's own storage instead of a copy |
| `GetProcAddress` (`dll_windows.cs`) | `CharSet.Ansi` + `BestFitMapping=false` + `ThrowOnUnmappableChar=true`; the latter two are unsupported outright | `byte*`. The mechanical translation (`StringMarshalling.Custom` over `AnsiStringMarshaller`) would have kept the transcode while silently dropping the guard that made it safe — an unmappable rune stops throwing and becomes `'?'`, i.e. a lookup of a *different symbol*. There was never a transcode to preserve: Go passes this entry point a `*byte` with no codepage step anywhere, and the caller already holds that NUL-terminated buffer. The old form decoded it through the ANSI codepage and the marshaller re-encoded it back, lossy in both directions |
| `SetWaitableTimer` (`time_impl.cs` then; golib's `GoHighResolutionTimer` now) | `SafeWaitHandle`, and `bool` in both directions | The handle parameter becomes `nint` with `DangerousAddRef`/`DangerousRelease` taken **visibly** in the caller — SafeHandle marshalling is a runtime service, and `[DllImport]` supplied the reference count invisibly, so nothing in the source said where it was taken. `bool` becomes `[MarshalAs(UnmanagedType.Bool)]` on the return and the parameter: its native width is a marshalling decision (Win32 `BOOL` is four bytes, C++ `bool` is one), the runtime marshaller's silent default happened to be right, and the generator refuses to guess. `UnmanagedType.Bool` *is* the four-byte `BOOL`, so the ABI is unchanged and the choice is now written down |

**One converter-side change was required, and it is the interesting one.** `go2cs-gen`'s `PartialStubGenerator` fills every bodyless `partial` method with a throwing stub, which is how the converter emits Go's asm/cgo functions. A `[LibraryImport]` declaration is also a bodyless `partial` method — and **source generators cannot observe each other's output**, so `PartialImplementationPart` is null from there and the declaration looks exactly like an unimplemented asm function. Stubbing it produced two implementing parts and failed the whole package with `CS0757`, for all twelve P/Invokes at once, and only once a hand-own adopted the form. The generator now skips any partial declaration carrying an attribute that obliges a *different* generator to implement it; the test is on the attribute, because the attribute is the obligation. A second such attribute (`JSImport`, `GeneratedComInterface`, …) is added to that set rather than worked around at the call site.

Guarded by the `LibraryImportPartial` behavioral test, which is deliberately a *compile* assertion — both failure modes (`SYSLIB1062` from a missing declaration, `CS0757` from an over-eager stub) are compile failures — carrying a hand-owned `[LibraryImport]` of exactly the corpus's shape, plus a module initializer that calls it, so a program that prints at all is one whose generated marshalling stub reached the kernel.

## The scheduler brackets are a faithful no-op, not an omission

`syscall_linux.go` pulls the pair that wraps every non-`Raw` kernel call:

```go
//go:linkname runtime_entersyscall runtime.entersyscall
func runtime_entersyscall()
//go:linkname runtime_exitsyscall runtime.exitsyscall
func runtime_exitsyscall()
```

Forwarding is the shape this converter reaches for first (see the PULL section above), and it is unavailable here — not marginally: runtime's `entersyscall` opens with `getcallerfp()` / `getcallerpc()` / `getcallersp()`, raw-metal frame intrinsics with no managed realization, and hands them to `reentersyscall`, which drives the P state machine across `sched`, `mp.oldp` and `casgstatus`. None of that state exists in the managed model, so a forwarder faults on the first intrinsic.

`core/syscall/linux/syscall_linux_impl.cs` implements both as empty. That is a *realization*, not a stub: the pair's whole job is to release the P around a blocking call so other goroutines can run on another M, and to reacquire one after. Both are `func()`, they compute nothing any caller consumes, and no converted code reads state they would set — while the obligation they discharge is discharged by the host instead, since a converted goroutine is a .NET thread, a blocking syscall blocks that thread as the CLR expects, and every other goroutine keeps running on a thread of its own. This is the same judgment `syscall_impl.cs` records for `runtimeSetenv`/`runtimeUnsetenv`, and it is *not* the fabricated-answer failure mode the project rules against — there is no answer to fabricate. The package's other bodyless declarations are separate questions: `rawSyscallNoError` has a body beside this pair (see *The Linux `struct stat` mirror and the NoError raw bottom*), `cgocaller` has its own hand-own (`cgocaller_linux_impl.cs`), `runtime_doAllThreadsSyscall` answers `ENOTSUP` as Go's own cgo-enabled binaries do (the CLR owns threads Go's runtime never sees), and `rawVforkSyscall` stays an announcing stub.

The file lives in `linux/` rather than flat because the declarations it implements are linux-only; a flat implementing part would have no defining declaration on Windows. See *Hand-owns have a platform*.

## `runtime.argslice` — forwarding and populating are ONE change

`os.init()` on unix assigns `Args = runtime_args()`, a bare-shape PUSH whose pushed body is ordinary converted Go: `append([]string{}, argslice...)`. Adding the registry row alone would have *worked* and been wrong — `runtime.argslice` is filled by `goargs()` reading the argv vector off the initial stack, a raw address the CLR does not hand out, so `os.Args` would have come back **empty**: not an error, just a plausible-looking wrong answer.

`core/runtime/goargs_impl.cs` is the sibling of `goenvs_impl.cs` and closes that: a `[ModuleInitializer]` — the faithful stand-in for schedinit's slot, running once before any converted Go code in the assembly — fills `argslice` from `Environment.GetCommandLineArgs()`, which is the managed mirror of the same vector (measured under `dotnet prog.dll alpha beta`: `{".../prog.dll", "alpha", "beta"}` — the program followed by its arguments, exactly Go's shape; *not* `Environment.ProcessPath`, which names the host, and *not* Main's `args`, which omits element zero). The row and the companion therefore land together, or the pair announces a falsehood.

**Windows is untouched in both halves**, and by Go's own construction rather than by an exception: `goargs()` itself opens `if GOOS == "windows" { return }`, and the companion keeps that guard verbatim, so `argslice` stays unset exactly as in Go — which is what `runtime_boring.cs`'s `boring_runtime_arg0` already documents and depends on ("On Windows, argslice is not set").

## `runtime.sysDirectory` — the same pairing, one consumer shape further out

`internal/syscall/windows.GetSystemDirectory` is a PUSH from `runtime/os_windows.go`, and it is the HANDLE consumer shape rather than `argslice`'s bare one: `security_windows.go` carries its own one-arg `//go:linkname GetSystemDirectory` above the bodyless declaration, so the registry row records `bareDecl: false`. Everything else is the `argslice` lesson repeated — which is the point, since it shows the rule is about the STATE behind the push, not about either syntax.

The pushed body is one line (`unsafe.String(&sysDirectory[0], sysDirectoryLen)`), and the buffer behind it is filled by `initSysDirectory()` calling `stdcall2(_GetSystemDirectoryA, …)` from `osinit`. **Neither half runs in the managed model** — `osinit` is the runtime bootstrap the converter emits already marked not-run, and `stdcall` bottoms out in `asmstdcall`, a [`PartialStubGenerator`](source-generators.md#source-generators) throw — so the buffer stays all-zero and its length `0`. A forwarder alone would have returned `""`, turning `net`'s `hostsFilePath = windows.GetSystemDirectory() + "/Drivers/etc/hosts"` into `"/Drivers/etc/hosts"`.

`core/runtime/windows/os_windows_impl.cs` closes it the way `goargs_impl.cs` does: a `[ModuleInitializer]` fills the buffer from `Environment.GetFolderPath(SpecialFolder.System)`. Two details are reproduced rather than tidied. Go appends a separator (`sysDirectory[l] = '\\'; sysDirectoryLen = l + 1`), so the answer really does end in a backslash and `net`'s concatenation really does produce `<system directory>\/Drivers/etc/hosts`; and Go's `throw("Unable to determine system directory")` is mirrored rather than softened into a short answer that would read as real.

What the missing row cost is out of all proportion to one symbol, and worth recording as a shape to look for: the throw came out of a package-level VAR INITIALIZER, so it surfaced from `net_package`'s type initializer — **every `httptest` consumer died in `net`'s cctor**, whatever it was actually testing.

## The runtime's CPU feature flags — cpuinit's copy half

Go sets the runtime's own feature flags (`x86HasAVX`, `x86HasFMA`, `x86HasPOPCNT`, `x86HasSSE41`, and the arm, arm64, loong64 and riscv64 ones in `cpuflags.go`) in `cpuinit`, which `schedinit` calls before `alginit`. `cpuinit` calls `internal/cpu.Initialize` and then copies the flags the compiler's generated guards read out of `cpu.X86` (or `cpu.ARM`, ...). go2cs never runs `schedinit`, so every flag stayed false, though `internal/cpu` itself answered correctly: `cpu_x86_impl.cs` fills `cpu.X86` from its own module initializer. The runtime's `TestHasAVX` reads `x86HasAVX` through `export_test.go` and compares it with what a child process finds, so on an AVX host it failed with `x86HasAVX: false, CheckAVX got: OK`.

`core/runtime/cpuflags_impl.cs` is the copy half of `cpuinit`, line for line, in a `[ModuleInitializer]`, the same stand-in for `schedinit`'s slot that `goenvs_impl.cs` and `goargs_impl.cs` use. It does not call `cpu.Initialize`, because `internal/cpu`'s initializer has already run it (with GODEBUG's `cpu.*` options off Windows) by the time `cpu.X86` can be read. `cpuinit` itself stays converted in `proc.go` and unreachable. (Guarded by `GolibTests.RuntimeCpuinitFlagsTests`: the four x86 flags equal `cpu.X86`'s, and `x86HasAVX` is true on an AVX host.)

## Long-path awareness is process SETUP, and golib does what Go's `osinit` does

`runtime.osinit` is not only where `goenvs`/`goargs`/`initSysDirectory` run; it is also where every Go Windows binary opts its own process into long-path handling. `initLongPathSupport()` checks for Windows 10.0.15063 or later and then sets the undocumented `IsLongPathAwareProcess` bit in the PEB's bit field. ntdll's path canonicalizer consults that bit, so with it set a plain, un-prefixed path longer than `MAX_PATH` reaches the kernel intact.

A converted program is an ordinary .NET process and gets none of that. The divergence is measured, not theoretical: at a 434-character path, `Directory.SetCurrentDirectory` fails `ERROR_FILENAME_EXCED_RANGE` (206, `0x800700CE`) where Go's `os.Chdir` succeeds. `MkdirAll` works on both sides because `os.fixLongPath` prefixes `\\?\` explicitly; `Chdir` hands the plain path to `SetCurrentDirectoryW`, and `\\?\` is no escape hatch there — `SetCurrentDirectory` rejects the extended form outright.

`golib/builtin.WindowsLongPaths.cs` therefore sets the same bit from `InitializeGoLib`, golib's analogue of `osinit`, under the same version guard, and defensively: it is a parity measure rather than a prerequisite, since the `\\?\` fallback still works with the flag clear.

**Why not an `<ApplicationManifest>` carrying `longPathAware`.** It reaches the same PEB flag and was the first remedy proposed, but Windows honors a manifest's declaration only when the machine-wide policy `HKLM\SYSTEM\CurrentControlSet\Control\FileSystem\LongPathsEnabled` is *also* 1. Go asks for neither the manifest nor the policy — so a manifested converted binary would still diverge from the Go binary on a default install, where that value is 0, and the manifest measures as a fix only on machines where the policy happens to be on. Doing what Go does is also the smaller change: no per-project manifest artifact and nothing in the emitted `.csproj`, which is what keeps the behavioral corpus and every validated package's `<pkg>.tests.csproj` byte-identical (the behavioral regression check compares the emitted `.csproj` too).

**What is deliberately left alone.** `initLongPathSupport` also sets `internal/syscall/windows.CanUseLongPaths`, which makes `os.fixLongPath` stop adding the prefix. That flag lives in a converted package golib cannot reference — golib is the root of the dependency graph — and `false` is the conservative side: the extended-prefix spelling still reaches the kernel with the PEB bit set, so the only difference is which spelling it sees.

Guarded by `syscall`'s own `TestGetwd_DoesNotPanicWhenPathIsLong`, which skips on `Chdir failed: … The filename or extension is too long` without the bit and passes on both sides with it.

## Linux standard-descriptor hygiene is process SETUP too — Go's close-of-stdout must release the pipe

The Linux member of the same `osinit`-parity family. A Go process holds exactly one file descriptor per standard stream, so closing `os.Stdout` releases the last reference to a stdout pipe's write end and the parent reading it sees EOF **immediately** — the readiness-barrier idiom Go programs use and os/exec's own test suite is built on ("Wait for cmd to close stdout to signal that its handlers are installed", the `startHang` shape behind `TestWaitInterrupt/*`).

The .NET runtime breaks the invariant before user code runs: at startup on Linux it duplicates each standard descriptor — `fcntl(0/1/2, F_DUPFD_CLOEXEC)` landing at the first free slots, observed unconditionally on linux-x64 net10.0 via strace with an empty `Main` and zero `Console` touches. Those duplicates hold the underlying pipe description open for the life of the process, so a converted child's `os.Stdout.Close()` no longer EOFs the parent: the pipe releases only at child **exit**. Measured, not theoretical — the pipe-EOF-barrier witness reads EOF 1.1 ms after the child's close in native Go and 8.27 s (exactly the child's lifetime) in the unfixed conversion. The same duplicates are what a `/proc` fd census of a hung child shows as "leaked parent pipes", which is how this was first misdiagnosed as spawn-side fd leakage — the `posix_spawn` hand-own (`syscall/linux/exec_unix.cs`) produces a clean child; the write-end holder was the child's *own* runtime duplicate, born after exec (it carries `FD_CLOEXEC`, which no inherited descriptor can).

`golib/builtin.LinuxStdDescriptors.cs` therefore closes the duplicates from `InitializeGoLib`, first thing, Linux-gated: every fd above 2 whose `/proc/self/fd` target equals that of fd 0, 1 or 2 **and** which carries `FD_CLOEXEC`. Both conditions are load-bearing — an inherited descriptor can never carry `FD_CLOEXEC` (it would not have survived the exec), so a deliberately passed `ExtraFiles` duplicate of a standard stream is untouchable by construction; and at module-initialization time no managed user code has run, so every close-on-exec alias is the runtime's own. The timing is the safety contract: `System.Console` creates its *own* on-demand duplicates when first touched (sweeping after that point kills a live `SafeFileHandle` — measured as `ConsolePal` "Bad file descriptor"), and a full-lifecycle strace shows the runtime never operates on the startup duplicates again, so closing them at managed dawn orphans nothing.

Guarded by the `StdoutCloseEofBarrier` behavioral test, deliberately deadlock-shaped rather than timed: the child closes stdout and then blocks on stdin until the parent — who must first see the EOF — writes the release byte. A regression deadlocks both sides into the harness run-timeout instead of flaking on a threshold. The residual is documented in the golib file: `println` routes through `Console.Error`, whose on-demand duplicate of fd 2 would hold a *stderr* pipe the same way; no measured row needs stderr-close EOF propagation yet.

## A child with its own terminal, user or namespaces runs a list of system calls

`syscall`'s Linux `forkExec` starts a child with `posix_spawn` (`syscall/linux/exec_unix.cs`), and `posix_spawn` has no form of most `SysProcAttr` fields: a controlling terminal, a credential, a root folder, namespaces with their ID maps, a cgroup, ptrace, a parent death signal. Go's child sets them itself, in Go code between `clone` and `execve`. No managed code can run there: the child has one thread of the CLR, whose locks and collector belong to the parent.

Everything Go's child does in that window is a system call. So for a command that sets one of these fields, `syscall/linux/exec_child_linux_impl.cs` has the *parent* write the calls down before the child exists, in native memory, following Go's `forkAndExecInChild1` line for line; a routine of about fifty machine instructions then makes them one after the other. The first is `clone`, the last is `execve`. The routine touches nothing but the list: no stack, no libc, no managed memory. So it runs in a child that shares its parent's memory (`CLONE_VFORK|CLONE_VM`), as Go's does, and Go's own errno comes back through the same pipe. The bytes are there for amd64 and arm64, each beside the assembler text it was made from. On a system that grants a program no executable memory, `Start` answers an error that says so and that is `errors.ErrUnsupported`.

A command that sets none of these fields still starts through `posix_spawn`. One start is an exception: the program ignores a signal that this process has a handler for, one that drops it. `posix_spawn` can set a signal to its default and to nothing else, so the list sets it to ignored. Without executable memory `posix_spawn` starts that child too, and this process ignores the signal for the length of the call, because a child inherits an ignored signal. The runtime's signal lock is held for that time, and while the program's signals are compared with Go's: two starts at once would otherwise take each other's ignore for the program's own, or end it too early.

The child's list sets every signal, not only those that have a handler when the list is written: another goroutine, or the CLR, may install one before `clone`, and a handler must not run in the child. Last it restores the signal mask that the starting thread had, as Go's child does; `posix_spawn` gets the same mask. `syscall.Exec` runs while the rest of the program goes on, so until `execve` a signal that only the CLR ignores, SIGPIPE above all, has a handler that does nothing, never its default: a write to a closed pipe in that moment would end the program.

The kernel sends the parent death signal when the *thread* that started the child ends. Go never ends an idle thread; golib does, after ten seconds, and then such a child would die while its parent is well. `GoroutineThreadState.KeepThread` keeps the thread of such a start. A goroutine that ends locked to its thread still ends it, and the child, as in Go.

Guarded by the `ChildProcessAttributes` behavioral test (about thirty settings, each read back from inside the child, and the errors of those that must fail), `GoroutinePoolTests.KeptThread_OutlivesTheIdleTimeout`, and the suites of `syscall`, `os/exec` and `crypto/x509`.

macOS does the same for its five fields, `Chroot`, `Credential`, `Ptrace`, `Setctty` and `Noctty` (`syscall/darwin/exec_child_darwin_impl.cs`), with one difference: its system calls have no stable numbers, so the list holds the addresses of libSystem's functions, `fork` first, as Go's own child calls them. Guarded by the `UnixChildAttributes` behavioral test, which runs on both systems.

<a id="internalweakpointer--the-clr-already-has-weak-references-so-the-runtime-handle-becomes-one"></a>

## `weak.Pointer` — the CLR already has weak references, so the runtime handle becomes one

> **The current surface (Go 1.24 onward, unchanged at Go 1.26.10; the section below is the Go 1.23 `internal/weak`
> it was written against).** The package is the public `weak`, and `Strong` became `Value`; the hand-own is
> [`src/core/weak/pointer.cs`](../../src/core/weak/pointer.cs), on the same `WeakReference` design. It is
> no longer its package's only Go file (`doc.go` converts), so `weak` re-emits its `.csproj`,
> `package_info.cs` and `README.md`, and the layer beneath it is `internal/sync.HashTrieMap`.
<!-- Checked at the 2026-10-25 docs review: weak/ holds the same files and funcs at Go 1.24.13 and Go 1.26.10. -->

`internal/weak` was `unique`'s liveness model, one layer below `internal/concurrent.HashTrieMap` and in
front of the same consumers. The package's entire body is two `//go:linkname` declarations, and both
pushed bodies live in `runtime/mheap.go`:

```go
func Make[T any](ptr *T) Pointer[T] {
	ptr = abi.Escape(ptr)                                   // force the pointee onto the heap
	var u unsafe.Pointer
	if ptr != nil {
		u = runtime_registerWeakPointer(unsafe.Pointer(ptr))
	}
	runtime.KeepAlive(ptr)
	return Pointer[T]{u}
}

func (p Pointer[T]) Strong() *T { return (*T)(runtime_makeStrongFromWeak(p.u)) }
```

`registerWeakPointer` → `getOrAddWeakHandle` → `getWeakHandle` → `spanOfHeap` walks `mheap_` span
metadata to find or hang a `specialWeakHandle` off the span, and `makeStrongFromWeak` loads a word out of
that handle and **re-derives an object pointer from the address**. The managed model populates no span
metadata, and *"what object lives at this address?"* is a question the CLR does not answer at all — so the
pair is registered UNHONORABLE in `linknamePushTargets` and each half announces itself by name (see
[*A cross-package `//go:linkname` PUSH resolves per recorded disposition*](#a-cross-package-golinkname-push-resolves-per-recorded-disposition--forwarder-or-announced-panic)).
The announcement is what pointed at this hand-own; this is what it was pointing at.

**The design is the `sync.Mutex` / `internal/sync.HashTrieMap` precedent, and it fits better here
than anywhere it has been applied before, because the CLR has first-class weak references of its own.**
`src/core/weak/pointer.cs` (at Go 1.23, `internal/weak/pointer.cs`) carries `[module: go.GoManualConversion]` and
contains no span walk.
The contract translates clause for clause:

| Go's contract | Managed mechanism |
|:--|:--|
| `Make(ptr)` never fails; `Strong()` yields the ORIGINAL pointer while the referent is reachable, and nil once the collector has identified it unreachable — **before** a finalizer can resurrect it | `WeakReference<ж<T>>` over the `ж<T>` box, **SHORT** (`trackResurrection: false`); Go's handle likewise clears ahead of finalization |
| A weak pointer does not keep its referent alive | Nothing on the `Pointer<T>` → `handle<T>` → referent path is a strong reference |
| Weak handles are **unique and canonical per byte offset into an object**, so weak pointers made from pointers that compare equal compare equal — and pointers to different offsets within one object do not | A `ConditionalWeakTable` keyed on the referent ALLOCATION whose value is a `ConcurrentDictionary` keyed on the GO POINTER. `ж<T>`'s own `Equals`/`GetHashCode` ARE Go's pointer identity, including "two fields of one struct are different addresses" |
| Equality is retained after the referent is reclaimed | `Pointer<T>` holds the handle STRONGLY, so the handle outlives the referent and keeps answering — it just answers nil forever after |
| A weak pointer made after a resurrection is NEWLY UNIQUE | The table entry dies with the referent (that is what a `ConditionalWeakTable` key is), so a later `Make` mints a fresh handle |
| `abi.Escape(ptr)` — force the pointee out of the frame | Nothing to force: a `ж<T>` IS a heap allocation from construction, whatever its pointee's type |
| `runtime.KeepAlive(ptr)` | `GC.KeepAlive` — load-bearing, not decorative: the referent is reachable from `Make`'s frame only through the argument, and every use of it is finished before the return |

**Why the canonical table does not pin what it indexes — the one subtle claim.** A
`ConditionalWeakTable` is an EPHEMERON: its value is kept alive only while the KEY is independently
reachable, and edges *from* the value *to* the key do not count as reachability. The key is
`ж<T>.ReferentObject` — the same lifetime question `runtime.SetFinalizer` already keys on (`mfinal.cs`),
answered the same way: an element ref resolves to its backing storage, a field ref to the containing
allocation, and a standard heap box to itself. The value holds the `ж<T>` boxes strongly, as dictionary
keys, which is deliberate — for a field or element pointer the box is a per-expression view that would
otherwise die long before the struct does, and `Strong()` must keep returning it; the ephemeron makes
that safe. The handle holds only a `WeakReference`. Composing the three, **a box is reachable exactly
when its referent is**, so one plain `WeakReference` tracks the REFERENT's liveness for every pointer
shape, not merely the standard-box shape.

One shape is deliberately not modelled, and it is Go's error case too: a box that ALIASES A NATIVE
ADDRESS names unmanaged storage the collector does not own, so its managed reachability is not the Go
question. Go answers by faulting (`throw("getWeakHandle on invalid pointer")` — a non-heap address has no
span); here it would observe an eventual nil rather than a fabricated pointer, the safe direction.
Nothing in the converted corpus takes a weak pointer to one.

**A second, independent defect this closes.** `Pointer[T]` is written out rather than left to the type generator,
because the generated struct equality is field-wise `==` **guarded on every type parameter carrying an
`IEqualityOperators` constraint** (`TypeGenerator`'s `hasEqualityOperators` → `AllGenericTypesHaveConstraint`),
and Go's `Pointer[T any]` carries none — so the emitted body was literally
`Equals(other) => false /* missing equality constraints */`. Two weak pointers to one object NEVER
compared equal, contradicting the type's own doc comment and silently defeating `unique.Make`'s
`m.CompareAndDelete(value, wp)`, which could therefore never match and never evict a dead entry.
Equality is the *whole reason* the runtime canonicalizes the handle, so it is hand-written here — and as
`IEquatable<Pointer<T>>`, which the generated form does not implement, so `EqualityComparer<Pointer<T>>.Default`
reaches it without boxing on every lookup. The gate itself was over-conservative: it disqualified a
struct when ANY type parameter lacked the constraint, even when no field's type mentions that parameter,
and `unique.Handle[T]` (a single `ж<T>` field, which defines `==` for every `T`) was the other confirmed
victim. The generator handles both: a generic struct that fails the whole-struct gate
compares field-wise, sending only the members whose type cannot use `==` through golib's `AreEqual`
(`GetEqualityFallbackMembers`, `StructDeclarationSyntaxExtensions.cs`).

**Guarding measurement.** `internal/weak`'s own suite now links and runs
(`go2cs -tests -test-action all "<GOROOT>/src/internal/weak" src/core/internal/weak`): **`TestPointerEquality`
PASSES against `go test`** — the canonicalization clause, the hardest one, validated end to end.
`TestPointer` and `TestPointerFinalizer` do not, and the reason is the already-named
[**`codegen-liveness`**](#codegen-liveness--a-frame-holds-what-go-has-already-dropped) class rather than the weak model: both hold the referent in a live C# local (`bt`)
across the `runtime.GC()` that is supposed to kill it, where Go's per-safepoint liveness maps drop it at
its last use. (Neither is *disclosable* — `TestPointerFinalizer` does not fail an assertion, it blocks
forever on `<-done` waiting for a finalizer that a still-rooted object can never queue — so
a disclosure cannot validate `internal/weak` either.) A dedicated probe separates the two — a referent
created and dropped inside a `[MethodImpl(NoInlining)]` helper is reported collected, and only a weak
pointer that had `Strong()` called on it *earlier in the same frame* stays alive:

```
PASS  Strong() is nil once the referent is unreachable (never probed)
FAIL  Strong() is nil once the referent is unreachable (probed first)
```

with a self-keyed `ConditionalWeakTable` control and the two-level table control both collecting, so the
ephemeron reasoning above is confirmed rather than assumed. `unique` reads the same way from the other
side: every `TestHandle` subtest that gets far enough reports **only** `v0 != v1` (the generated-equality
gate above) and never `v0.Value() != v1.Value()` — i.e. both `Make` calls interned the *same* `ж<T>`, which
is exactly what canonical weak handles plus `LoadOrStore` are for.

At Go 1.23 `pointer.go` was the package's only Go file, so marking it made `internal/weak` **fully
hand-owned**: the driver `continue`s on `unmarkedFileCount == 0` and stops re-emitting the package's
`.csproj`, `package_info.cs` and `README.md`. The public `weak` is not in that position (see the
amendment above): `doc.go` converts, and `pointer.cs.auto` is its review sibling.
<!-- 2026-08 record: the marker census moved 39 -> 40 with this hand-own. Moved into this comment at the
2026-10-22 docs review (a corpus-wide count no guard re-measures). -->

## `unique.clone` — a raw-offset string walk the managed model cannot express, hand-owned after the `@string` window made it GC-fatal

Go's `unique.clone[T]` rewrites every string field of a just-interned value in place, addressing each
by raw ABI offset so an interned handle never keeps a large parent string alive:

```go
func clone[T comparable](value T, seq *cloneSeq) T {
	for _, offset := range seq.stringOffsets {
		ps := (*string)(unsafe.Pointer(uintptr(unsafe.Pointer(&value)) + offset))
		*ps = stringslite.Clone(*ps)
	}
	return value
}
```

The converted form — `(ж<@string>)(uintptr)((uintptr)Ꮡvalue + offset)` followed by a `.Value` write —
adds a **Go ABI** offset to the transient interior address of the movable `ж<T>` heap box, whose CLR
field layout is unrelated to Go's ABI (`EnsureStableAddress` cannot pin a box whose `T` contains
references, and for `[2]struct{a string}` the +16 offset is outside the 8-byte `array<T>` reference
that is the entire CLR value). Every such store landed on the box's OWN fields. While `@string` was a
single 8-byte reference the damage was a type-confused slot holding a valid object — silently wrong
values, nothing the collector trips over. When `@string` became an offset/length **window**
(16 bytes: `byte[]` + two `int`s)<!-- the window landed at fc6d8c179 (r57c) -->, the same store's integer tail began landing in
an adjacent GC-scanned reference slot, and the next collection — which `unique`'s own `drainMaps`
forces via `runtime.GC()` — walked a garbage pointer and fail-fasted the process with
`COR_E_EXECUTIONENGINE` (0x80131506). Bisected, and reproduced in about 25 lines against golib alone.<!-- by the 2026-08-12 unique-bisect lane; the BOARD's scout-batch-1 `unique` entry holds the full record -->

`src/core/unique/clone.cs` therefore carries `[module: go.GoManualConversion]` — the standard S1
managed-referent remedy — with **only `clone<T>` departing from the conversion**. Its contract is
"makes a copy of value, and MAY update string values found in value with a cloned version": the
cloning is a retention optimization, never a semantic requirement, so the hand-own does the
`T == string` case exactly (a right-sized `stringslite.Clone`, no address arithmetic — worth more,
not less, now that `@string` windows share backing) and returns aggregate values unchanged. The one
observable divergence from Go is retention: an interned aggregate's strings keep sharing their
original backing arrays. Equality, identity and intern-map drainage — what `unique.Make` is *for* —
are unaffected. `makeCloneSeq` and the `cloneSeq` builders remain the verbatim conversion (pure
descriptor arithmetic, still validated by `TestMakeCloneSeq`), so a `clone.cs.auto` review sibling is
emitted on every reconvert as usual.

## `internal/cpu.getGOAMD64level` — a BUILD constant, so the honest answer is the baseline

Go declares `getGOAMD64level() int32` bodyless and implements it in `cpu_x86.s`, where it is not code at
all but a compile-time constant selected by the `GOAMD64_vN` define the toolchain sets from
`go env GOAMD64`:

```asm
TEXT ·getGOAMD64level(SB),NOSPLIT,$0-4
#ifdef GOAMD64_v4
	MOVL $4, ret+0(FP)
#else
#ifdef GOAMD64_v3
	MOVL $3, ret+0(FP)
#else
#ifdef GOAMD64_v2
	MOVL $2, ret+0(FP)
#else
	MOVL $1, ret+0(FP)
#endif
```

The question it answers is *which amd64 microarchitecture level was this BINARY built for*, never *which
level does this CPU support* — the two differ constantly, and Go depends on the difference: `doinit`'s
option table gates the `sse3`/`avx`/`avx512` GODEBUG knobs on `level < 2/3/4`, so a v1 build running on a
v3 machine keeps them switchable. go2cs emits portable C# with no GOAMD64 define, no
microarchitecture-gated emission and no instruction-set floor above the amd64 baseline, so the faithful
answer is the same constant Go's own assembly produces for a build without a `GOAMD64_vN` define: **1**.
That is a measured property of the emission rather than a placeholder value, and probing the host through
`System.Runtime.Intrinsics.X86` would answer a *different question* — the inverse-atomic rule's exact
prohibition, since the returned number would look truthful while meaning something else.

`cpu_x86_impl.cs` returns it under `[module: go.GoManualConversion]`, registered as
`manualConversionFuncs["internal/cpu"]["getGOAMD64level"]`, so the converter leaves the standard
placeholder comment where the bodyless partial was. A/B footprint: **one corpus file**. Demonstrated
consumer: `internal/cpu`'s own `TestDisableSSE3`, whose first statement is
`if GetGOAMD64level() > 1 { t.Skip(…) }` — against the unimplemented `PartialStubGenerator` stub that
guard was an infrastructure-error, and it was the package's only divergence. With the constant in
place the test reads 1, walks on into `runDebugOptionsTest`, and skips exactly where Go does:
`internal/cpu` validates in full.

## `StructField.Tag` is a REAL read — the converter has always emitted the tag, nothing had ever read it

The converter emits a tagged field's Go struct tag verbatim at the declaration:

```go
NamedCurveOID asn1.ObjectIdentifier `asn1:"optional,explicit,tag:0"`
```
<!-- source: src/core/crypto/x509/sec1.cs:31 -->
```csharp
public asn1.ObjectIdentifier NamedCurveOID; /*`asn1:"optional,explicit,tag:0"`*/
```

<!-- attribute-shown: hand-written code can carry [GoTag] -->
go2cs-gen records that comment on the struct as a member record (hand-written code can carry
`[GoTag("…")]` instead, an alias of `System.ComponentModel.DescriptionAttribute`), so the text survives into
metadata; see [Marker comments](source-generators.md#marker-comments-what-converted-code-carries-instead-of-an-attribute).
Reaching metadata is not enough — **something must read the tag**: without it in golib's Go-field
projection (`GoReflect.GoFieldInfo`) and in the reflection bridge's `rtype.Field`,<!-- until 2026-08-09 -->
`StructField.Tag` stays at its zero value, every converted struct reports as UNTAGGED, and every
tag-driven decoder in the standard library — `encoding/json`, `encoding/xml`, `encoding/asn1` — sees a
type with no tags at all.

The failure that surfaced it is subtle rather than loud, which is the point: `encoding/asn1`
omits an `optional` field whose value `DeepEqual`s its zero, so with the tag invisible
`crypto/x509`'s `marshalECPrivateKeyWithOID(k, nil)` MARSHALLED the nil `NamedCurveOID` instead
of omitting it, and `makeObjectIdentifier` rejected the empty arc list — `asn1: structure
error: invalid object identifier`, the whole of `crypto/ecdsa`'s `TestEqual`. Nothing about the
message points at reflection.

<!-- attribute-shown: hand-written code can carry [GoTag] -->
`GoFieldInfo` carries `Tag`, read from the field's record or its `[GoTag]` (an embedded field's too,
since Go allows a tag on an embedded field); `rtype.Field`
surfaces it as `StructTag`. `Offset` stays **unpopulated**: no truthful read backs it here, and a
descriptor field whose read cannot be honored must not be made to look truthful. (`PkgPath` and
`Anonymous` were unpopulated here too, and are now populated from truthful reads — see
*EXPORTEDNESS is a descriptor read too* above and *An EMBEDDED field is an embed to `reflect`* below.) (Guarded by the
`ReflectStructTagCopy` behavioral test — raw tag text,
`Tag.Get` for two keys, `Tag.Lookup`'s absent-vs-empty distinction, and untagged fields
answering `""`, output-compared vs Go.)

## `reflect.Copy` is bridged element-wise — the auto form is a flat two-header memory move

`reflect.Copy` reinterprets BOTH operands' data words as `unsafeheader.Slice` headers
(`*(*unsafeheader.Slice)(dst.ptr)`) and hands them to `typedslicecopy`. That is a raw memory
move with no managed form, and on the bridge's never-populated `ptr` slot it dereferences a nil
`ж` outright. `encoding/asn1`'s `parseField` copies every parsed `[]byte` into its destination
through it, so this was `crypto/x509`'s `ParsePKCS8PrivateKey` and therefore the second half of
`crypto/ecdsa`'s `TestEqual` — reached only once the tag fix above let the marshal succeed.

The bridge uses golib's own `copy` (`GoElementCopy.CopyInto`): a slice VALUE windows the backing store it shares with
its parent, so the parent sees the copy, as after `typedslicecopy`. Each element is copied by value, so the two sides
share no array element, and they may overlap, as in `reflect.Copy(s[1:], s)`. `reflect.AppendSlice` ends in the same
copy. (Guarded by the `ReflectCopyArrayElements` behavioral test.) Kind and element-type
validation mirror Go's, including the documented special case where `src` may be a `String`
when `dst`'s element type is `byte`; a nil container on either side copies nothing, matching
Go's zero-length header. (Guarded by the `ReflectStructTagCopy` behavioral test — slice←slice
truncating at either side, slice←string, an addressable array through `Elem()`, a nil
destination, and a window slice whose copy must be visible in the ORIGINAL backing array.)

## `reflect.Type.Name()` — a DEFINED type HAS a name even when its underlying type is a composite

Go's rule is about DEFINEDNESS, not shape: `Name()` reports the type's name within its package for
any defined type and `""` only for a type that was never defined — `[]int`, `map[string]int`, `*T`,
`chan int`, `interface {}`, `struct { … }`. `type testSET []int` is defined, so its `Name()` is
`"testSET"` even though its underlying type is a slice.

The bridge had that backwards. Go's own `rtype.Name()` gates on the descriptor's `TFlagNamed` bit
(`abi.Type.HasName()`), which a **synthesized** `abi.Type` never carries, so the hand-owned
`rtype.Name()` substituted a shape test — `GoReflect.ElementType(st) is not null`, i.e. "does this
type have an element type?". That is true of a defined container exactly as it is of an unnamed one,
so every `type S []T` / `[N]T` / `map[K]V` / `chan T` / `*T` in the corpus reported no name at all.

The tell was already in the same descriptor: `PkgPath()` reads the SAME managed nesting and answered
`"main"` for those types while `Name()` answered `""` — a pair Go's own model cannot produce, since
a type with a package path is by definition a defined type.

The visible symptom was one byte. `encoding/asn1`'s `getUniversalType` distinguishes a SET from a
SEQUENCE on the type's name and nothing else:

```go
if strings.HasSuffix(t.Name(), "SET") {
    return false, TagSet, true, true
}
return false, TagSequence, true, true
```

so `Marshal(testSET([]int{10}))` produced `300302010a` where Go writes `310302010a` — `0x30`
SEQUENCE for `0x31` SET, with no error, no panic and no other divergence anywhere in the encoding.

The gate is now `GoReflect.HasGoName`, the managed stand-in for `TFlagNamed`. It mirrors
`GoTypeName` ARM FOR ARM, because `Name()` IS that method's output with the package qualifier
trimmed — the two disagreeing would let a type report a name it does not have, or hide one it does.
False for exactly the arms that render Go structurally: the raw golib containers matched by open
generic definition (`slice<>`/`array<>`/`map<,>`/`channel<>`/`ж<>`), `object` (`interface {}`),
`EmptyStruct` (`struct {}`), an anonymous-struct lift (`/*dyn*/` without a `[GoLocalName]`,
which would make it a named function-local type), and the pointer-sourced adapter that stands for
`*T`. True everywhere else — including the predeclared scalars, since Go's `int` IS a named type.

The distinction the fix turns on is that a DEFINED container is not a golib container: the converter
emits it as its own wrapper type that merely IMPLEMENTS the container interface, which is why the
open-generic-definition test separates the two where an element-type probe cannot:

```go
type intSET []int
type byteArray [4]byte
type stringMap map[string]int
type intChan chan int
type intPtr *int
```
<!-- source: src/tests/Behavioral/ReflectStructTagCopy/main.cs.target:16-24 -->
```csharp
partial struct intSET /*[]nint*/;

partial struct byteArray /*[4]byte*/;

partial struct stringMap /*map[@string, nint]*/;

partial struct intChan /*chan nint*/;

partial struct intPtr /*ж<nint>*/;
```

Three further answers change with it, all in the same direction and none of them a value Go can
produce: `interface {}`, `struct {}` and a lifted anonymous struct used to return their STRUCTURAL
spelling from `Name()` (there is no dot to trim, so the whole string came back) and now correctly
return `""`. `String()` was never affected — it has no such gate and rendered all of these correctly
throughout, which is why the defect stayed invisible to `%T` and to the `ReflectliteTypeName` guard.

(Guarded by the `ReflectStructTagCopy` behavioral test, which pairs each of the five named shapes
with its unnamed control and re-runs asn1's own `HasSuffix(Name(), "SET")` decision. Measured on
`encoding/asn1`'s converted suite<!-- 37 of 38, up from 35 -->: it closes `TestMarshal` #37 and also
`TestCertificate`, whose "sequence tag mismatch" and empty RDN name
are the same root, since its `RDNSequence` is a `[]RelativeDistinguishedNameSET`.)

**The follow-on this section recorded is now CLOSED.** It read: `abi.Type.HasName()` itself is still
`false` for every synthesized descriptor, so `internal/reflectlite.rtype.Name()` — the ordinary
converted Go body, which gates on it — answers `""` for EVERY type; and populating the bit would
ALSO change `directlyAssignable`'s `T.HasName() && V.HasName()` short-circuit, "a corpus-wide
assignability change, not a naming one". That reading was exactly right, and the assignability
change is precisely why the bit was worth carrying. `synthesizeDescriptor` now stamps `TFlagNamed`
from the same `GoReflect.HasGoName` gate this section installed, so the descriptor bit and the name
a `Type` reports come from ONE predicate, and `reflectlite`'s `Name()` becomes truthful with it. See
[*Go's ASSIGNABILITY rule, and the identity walk underneath
it*](#gos-assignability-rule-and-the-identity-walk-underneath-it).

## Go's ASSIGNABILITY rule, and the identity walk underneath it

`reflect.Type.AssignableTo` was hand-owned as **identity on the carried `System.Type`, or
interface-implements**. Distinct Go types are distinct managed types, so identity gets named-type
distinctness for free — but it is strictly narrower than Go's rule, which also admits a value whose
type has the same UNDERLYING type as the destination provided **at least one of the two is not a
defined type**:

```go
type userDefinedBytes []byte
var u userDefinedBytes
u = []byte{1, 2, 3}   // legal: []byte is undefined, userDefinedBytes is defined
```

`database/sql`'s `TestUserDefinedBytes` is the measured consumer, and its symptom is a data bug
rather than an error. `convertAssignRows` tries two arms in order:

<!-- illustration: adapted, owed a real excerpt -->
```csharp
if (sv.IsValid() && sv.Type().AssignableTo(dv.Type())) {
    case slice<byte> b: dv.Set(reflect.ValueOf(bytes.Clone(b)));   // arm 1 — CLONES
}
if (dv.Kind() == sv.Kind() && sv.Type().ConvertibleTo(dv.Type())) {
    dv.Set(sv.Convert(dv.Type()));                                 // arm 2 — SHARES the array
}
```

Go takes arm 1 and copies. The identity rule rejected the pair, so the converted run fell through to
arm 2 and handed the caller a **view over the driver's own array** — the test's own words, "got
potentially dirty driver memory".

**Go's own body runs, with no hand-own:** `directlyAssignable(uu.t, t.t) || implements(uu.t, t.t)`.
It stands on three things a synthesized descriptor must answer, and the three hold together or not at
all: any one alone would trade one wrong answer for a wider one.

**(1) `HasName()` had to become truthful FIRST.** `directlyAssignable`'s first gate is
`if T.HasName() && V.HasName() || T.Kind() != V.Kind() { return false }`. With the bit never set,
that gate passed for every pair — so retiring the hand-own without it would have called two DISTINCT
defined types over one underlying type assignable, which Go rejects:

```go
type myBytes []byte
type myOtherBytes []byte
// Go: myBytes is NOT assignable to myOtherBytes — both are defined.
```

**(2) `implements` — the FREE function — had to be bridged, not just the method.** `rtype.Implements`
was already hand-owned over `GoReflect.GoImplements`, but Go's own `directlyAssignable`,
`AssignableTo`, `convertOp` and `Value.assignTo` all route through the free `implements(T, V)`, whose
auto form reinterprets the descriptor as an `interfaceType` and reads `.Methods` off a promoted-embed
box that is default behind a synthesized descriptor — it **throws** for any non-empty interface. It
now answers from the same `GoReflect.GoImplements` probe the emitted `_<T>` asserts use, so a method
set cannot be answered one way by a type assertion and another by reflection.

**(3) `haveIdenticalUnderlyingType`'s downcast arms had to be fixed WITH it.** This is where
Go's type-identity relation lives — `ConvertibleTo` reaches it through `convertOp`, `AssignableTo` through
`directlyAssignable`. Five of its eight arms already worked: the scalar arm needs nothing, and
Array/Map/Pointer/Slice recurse through the `Elem()`/`Key()`/`Len()` that `internal/abi` synthesizes
(previous section). The **struct**, **func** and **interface** arms reached their operands by the
prefix-downcast idiom instead — and they did not fail loudly. They read ZERO of everything and
returned **true**:

| Arm | What it read | What it therefore reported |
|---|---|---|
| Struct | `len(structType.Fields)` → 0 for both operands, so the field loop never ran | any two structs IDENTICAL — including different field TYPES, a renamed field, and a different field COUNT |
| Func | `funcType.InCount`/`OutCount` → 0 for both | any two func types IDENTICAL |
| Interface | `len(interfaceType.Methods)` → 0 for both, which is Go's own "both empty ⇒ identical" | any two interface types IDENTICAL |

A false positive in an identity relation is the most dangerous shape this bridge produces, because
every caller reads it as permission. It was already live through `ConvertibleTo`; routing
`AssignableTo` through the same walk would have widened it to assignment.

All three arms are now bridged in `reflect`'s `value_impl.cs`, and the struct arm sits at the
**`reflect`** level on purpose rather than in `internal/abi`. abi's synthesized `StructType()`
deliberately leaves `StructField.Name` the zero `ΔName` — a `ΔName` is a pointer into the linker's
name blob and every reader walks it with raw-address arithmetic — so the field NAMES and TAGS Go's
identity walk compares are not there to be had one layer down. `reflect` already owns the named-field
projection (`rtype.Field`, over `GoReflect.GoFields`), and the walk reads that SAME projection, so
the fields a type hands out and the fields its identity is decided by cannot disagree. Every clause
Go compares is compared: field count, the struct's `PkgPath` (set when the struct holds an unexported
field), and per field the name, the type, the **tag when `cmpTags`** — the single place assignability
and convertibility diverge — the offset, and **embeddedness**, for which `GoReflect.GoFieldInfo`
gained an `Embedded` flag, since `struct{T}` and `struct{T T}` agree on everything else (an embed's
Go field name IS its type name).

Two residuals are stated rather than hidden. The **interface** arm proves "methodless" only for
`object` (Go's `any`), so a DEFINED empty interface with a managed type of its own is answered *not
identical* — the conservative direction, since a false negative degrades a caller to "this needs a
conversion" while a false positive hands it a silent wrong assignment. And the **func** pairs are
new: until 2026-11-23 a defined methodless func type was rendered inline as its base delegate, so
`type myFunc func(int) bool` and `func(int) bool` were one managed type and no named/unnamed func pair
could be produced. Every defined func type now declares a delegate of its own
([struct-types.md](struct-types.md#every-defined-func-type-declares-its-own-delegate)), so the pair exists,
and what this walk answers for it has not been measured.

<!-- history: 2026-08-20 -->
<a id="the-chan-direction-is-carried-by-the-value--descriptor-cargo-exactly-like-an-arrays-length-2026-08-20"></a>
### The CHAN direction is carried by the VALUE — descriptor cargo, exactly like an array's length

`ChanDir()` is the fourth member of the downcast family, and the one whose datum is not merely
unpopulated but **not in the managed type at all**. A Go channel type emits as golib's `channel<T>`
whatever its direction, distinguished only by the `/*<-*/` marker comment the type renderer places
for the reader:

```go
var recv <-chan int
var send chan<- int
var both chan int
```
<!-- illustration: not converter output -->
```csharp
/*<-*/channel<nint> recv;   // all three land on ONE managed type
channel/*<-*/<nint> send;
channel<nint> both;
```

That is the same shape a fixed-size array's LENGTH has, and it is now solved the same way: the
direction rides on the **value** and reaches `reflect` as non-identity descriptor cargo. The datum
sits on the `channel<T>` struct rather than on its heap core — direction belongs to the Go TYPE, not
to the channel object, so two values of different directions may share one core, and the NIL channel
of a directional type has no core at all yet still has a direction (`channel<T>.SendOnly` /
`.RecvOnly`, the direction-carrying nil).

Three converter emission sites stamp it, and they are the three places a directional channel value is
BORN — the same finite set the array dims occupy, position for position:

| Position | Array length | Channel direction |
|:--|:--|:--|
| the made/constructed value | `new(32)` | `new channel<nint>(0, GoChanDir.Send)` |
| a struct FIELD's zero | `= new(4)` field initializer | `= channel<@string>.SendOnly` field initializer |
| behind a POINTER | `GoReflect.PointeeArrayDims` | `GoReflect.PointeeChanDir` |
| a func PARAMETER | `/*[32]*/` before its type | *not carried — see the boundaries* |

```go
ch := make(chan<- int)                       // text/template's TestIssue43065
p  := new(chan<- string)                     // reflectlite's TestSetValue row
type holder struct{ x chan<- string }        // reflectlite's TestTypes row
```
<!-- illustration: not converter output -->
```csharp
var ch = new channel/*<-*/<nint>(0, GoChanDir.Send);
var p = Ꮡ(channel/*<-*/<@string>.SendOnly);
partial struct holder {
    internal channel/*<-*/<@string> x = channel/*<-*/<@string>.SendOnly;
}
```

A type that a program gives `reflect` by itself has no channel to ask: `reflect.TypeOf((*chan<- int)(nil)).Elem()`, and
`reflect.TypeFor[chan<- int]()`, whose body in Go is that call. The nil pointer carries the direction, as one to an array
carries its length (`nilChanPtrValue`; guarded by `ReflectCallChanDir`):

<!-- illustration: not converter output -->
```csharp
reflect.TypeOf(ж<channel/*<-*/<nint>>.NilBoxOfChan(ChanCargo.Of(GoChanDir.Send))).Elem()
```

`GoReflect.ChanDirOfValue` / `PointeeChanDir` / `FieldChanDir` read it back — the field route off a
cached zero instance of the declaring struct, exactly as `FieldArrayDims` does — and `abi.TypeOf`
stamps it on the descriptor. The cargo joins BOTH interning keys (`abi.descriptorDimsKey`, shared
with reflect's `canonType`) for the reason the array dims are in them: `chan<- int` and `chan int`
are distinct Go types over one managed `channel<int>`, so interning them together would let whichever
arrived first answer `ChanDir()` and `String()` for both. `Type.String()` renders the arrow from the
same cargo (`GoTypeName(t, dims, chanDir)`), and a POINTER hands its pointee's direction down
**unshifted** through `Elem()` — a pointer has no direction of its own — which is the hop
`new(chan<- string)` takes.

**Unstamped is not a failure state.** A channel nothing stamped answers `BothDir`, which is what this
accessor reported for every channel before the cargo existed and remains the honest answer for a type
nothing narrowed. That is what keeps the change additive: only directional sites move.

A NARROWING is carried too, though it has no construction to hook: `var s chan<- int = ch` makes a
value of a new Go type out of one that already exists, so at var-init, assignment, call argument and
return the converter re-stamps the copy — `ch.AsSendOnly()` (or `ch.AsRecvOnly()`), golib's spelling of `ch.WithDirection(GoChanDir.Send)`, sharing the same core
(`chanDirNarrowedValue`, `chanDirectionCargo.go`). It was first left out for want of a consumer; reflect's
`TestMakeFuncInvalidReturnAssignments` measured one (Go refuses to widen a narrowed `<-chan int` back
into a `chan int` result), and the `ReflectChanNarrowing` behavioral test guards all four positions.

The EXPLICIT spelling of that narrowing, a conversion `(<-chan int)(c)` or `(chan<- int)(c)` of a live
bidirectional channel, takes the same re-stamp: it emits `c.AsRecvOnly()` / `c.AsSendOnly()` where it
used to emit a bare cast `(/*<-*/channel<nint>)(c)` that kept no direction, so `%T`, `ChanDir`,
`AssignableTo`, a reflect `Set` and `Convert` all answered as for `chan int`. The conversion arm
declines the pair (a directional and a bidirectional channel do not share an underlying type), so
the narrowing is claimed ahead of it in `convCallExpr`. An untyped `nil` is not a channel and keeps
the directional nil factory. Guarded by `ChanDirectionLiveConversion`.

The narrowing has four more IMPLICIT positions with no statement of their own: a composite
literal's slot (a struct field, keyed or positional, and a map, slice or array key or element of a
directional channel type, an inner literal under a pointer element included), the operand of a send
on a channel whose element type is directional, and a variadic argument after the first, `append`'s too.
`h{R: ch}` emits `new h(R: ch.AsRecvOnly())`, `[]chan<- int{ch}` emits `[ch.AsSendOnly()]`, and
`cc <- ch` emits `cc.ᐸꟷ(ch.AsRecvOnly())`. Composite literals render through several paths, so the
slots are recorded once per file (`markChanDirNarrowSlots`) and `convExpr` re-stamps whichever path
renders the value. Guarded by `ChanDirectionLiterals`.

A result of a multi-value expression narrows too, though a C# tuple converts no element: `r, w = two()`, with `two`
returning `(chan int, chan int)`, takes each result into a temporary and stamps the store, `(var rᴛ1, var wᴛ1) = two();
r = rᴛ1.AsRecvOnly(); w = wᴛ1.AsSendOnly();`. The same holds for `var r, w T = two()`, a call returned or passed whole
(`return two()`, `use(two())`), the comma-ok forms, a `select` receive into a variable, and the variables a `range` clause
assigns. A target with operands of its own, `m[k], n = next()`, takes the forms that a
[func value](struct-types.md) takes there: the results first, then the whole assignment with the element stamped on the
right. An `any` boundary reads the direction from the static type,
so only a generic function, `func f[T any](v T)`, showed the loss: `reflect.TypeOf(v)` printed `chan int`, and a type
switch on `any(v)` took the `chan int` case. Guarded by `ChanDirectionTuples`.

A value of a DEFINED channel type (`type C chan int`, or the already directional `type RC <-chan int`) narrows the same way at every one of these positions, but it is
a go2cs-gen wrapper with no cargo of its own, so it is first cast to its underlying channel:
`((channel<nint>)(dc)).AsRecvOnly()`. And the zero value of an address-taken directional local is the directional
nil, `heap(/*<-*/channel<nint>.RecvOnly, out var Ꮡc)`, as the unboxed local's is, so a reflect `Set` of a value of
its own direction through `&c` is accepted. Both are guarded by `ChanDirectionLiterals` too.

The remaining boundaries are deliberate, and each is the same shape as one the array dims already draw:

- **A DEFINED channel type is not stamped** (`type closeWaiter chan struct{}`), for the reason a
  defined ARRAY type carries no dims: its managed form is a go2cs-gen wrapper struct rather than
  `channel<T>`, so there is no field to carry the cargo. An ALIAS for a channel type IS its target
  and is stamped.
- **A func PARAMETER is not stamped.** The parameter's dims comment exists for arrays because
  `testing/quick` and `net/rpc` allocate from a parameter type; nothing measured reads
  `reflect.TypeOf(f).In(i).ChanDir()`.
- **A type PARAMETER instantiated at a channel type** routes through `ISupportMake`, which has no
  direction-taking form.
- **`reflect.ChanOf(dir, elem)` is untouched and still answers `BothDir`.** It is the auto
  conversion, and it fabricates a descriptor with no value behind it by reinterpreting a boxed
  `channel<unsafe.Pointer>` as Go's linker-allocated `chanType` record — a path the managed bridge
  cannot honor at all, of which the direction is the smallest part. Its behavior is unchanged by the
  cargo (it answered `BothDir` before and after), and no measured consumer reaches it; a change that
  needs it owes the whole descriptor, not just the arrow.

The downcast this replaced read a direction out of the memory following the descriptor's value slot,
**non-deterministically**, so `reflect.MakeChan`'s `ChanDir() != BothDir` guard and the identity
walk's chan arm each answered differently run to run.

**The cargo retires the `chan-direction` disclosure class.** `internal/reflectlite`'s suite reads the
direction three ways — `TestAssignableTo`'s `<-chan int → chan int` row (want false), and
`TestTypes`/`TestSetValue` stringifying a `chan<- string` slot (want `chan<- string`) — and all three
are birth positions, which is why a value-carried direction reaches them: two go through
`new(<directional chan>)` and one through a struct field's zero. All three pass, the manifest is
gone, and the class's own self-retirement text is spent.

**Two latent defects the cargo exposed, both fixed here.** `internal/reflectlite`'s hand-owned
`haveIdenticalUnderlyingType` chan arm had dropped Go's FIRST rule — *"x is a bidirectional channel
value, T is a channel type, and V and T have identical element types"* — keeping only the
strict-equality rule. It was invisible while every `ChanDir()` answered `BothDir`, because both rules
then agreed for every pair; with real directions it makes `var r <-chan int = make(chan int)` report
unassignable. And `reflect.Value.Len()` had no `IChannel` arm at all, so every channel Value reported
length 0 while `Cap()` answered correctly one method away — silent for the same reason the
named-string arm was, 0 being a real length.

### `reflect.Value.Recv` / `Send` over golib's channel, and why they could not land alone

Both auto forms open with the same downcast one layer down, and behind a synthesized descriptor the
reinterpreted `.Dir` reads **zero** — so `0 & RecvDir == 0` held for every channel and a plain
bidirectional `chan string` was refused as send-only. Past that test neither could have worked
either: both hand a `uintptr` channel address and an `unsafe.Pointer` element slot to `chanrecv` /
`chansend0`, external stubs the `PartialStubGenerator` fills with `NotImplementedException`. Both are
hand-owned over golib's `channel<T>`, reached through `IChannel`'s type-erased `ChanRecv`/`ChanSend`
(the bridge holds a BOXED channel, never a `channel<T>`), and bridging them removes the last live
caller of both stubs.

**The direction guard must fire BEFORE the receive, and that ordering is the whole reason the two
halves are one change.** A working `recv` behind a direction that always reads bidirectional converts
`text/template`'s `range` over a send-only channel from a fast, attributable error into an unbounded
hang — measured at **51 verdicts lost** to a package deadline against
the 1 the bridge buys, which is why the bridge was first written, measured, and reverted.<!-- measured by the near-miss-finish lane -->

`send` assigns its argument through `marshalIntoSlot`, the rule `Value.Call` already used for a call
argument — Go's `assignTo` cannot serve here, because its managed form returns a Value carrying only
the never-populated raw `ptr` slot and drops the boxed companion the bridge actually reads, so the
channel received a bare null. Keeping both boundaries on one renderer is what makes a channel send
and a call argument box a typed nil the same way.

(Guarded by the `ReflectChanDirection` behavioral test, byte-identical to `go run`: all three birth
positions read back through `TypeOf`/`Elem`/`Field`, Go's four assignability answers, the recv bridge
over `text/template`'s own `count(5)` helper, blocking and non-blocking `Send`/`Recv`/`TrySend`/
`TryRecv`, a closed channel's drain-then-zero comma-ok, both direction panics by their Go messages,
a defined-channel-type control, and — timeout-bounded so a regression prints a named line instead of
wedging the suite — the `walkRange` shape itself. Proven failing-first by neutering each half
separately: with the cargo neutered every `dir=` reads `chan`, all four assignability answers flip to
`true`, and the send-only range prints `HUNG -- the direction guard did not fire before Recv`; with
the recv bridge's guard neutered to the auto form's zero, `range count(5)` panics
`reflect: recv on send-only channel`.)

(Guarded by the `ReflectConvertAssignable` behavioral test, extended from the `ConvertibleTo`
recursions to Go's full assignability rule: both gates of the unnamed↔named clause including the
two-defined-types negative, the interface clause in both directions, the struct arm against a
differing field type / a renamed field / a differing field count / a tag that conversion ignores and
assignment honors, the func arm's parameter and result discrimination, and the chan rows the bridge
can truthfully produce. 34 rows, compared line for line against `go run`, measured failing-first —
the struct and func arms reported `true` where Go reports `false`.
`GolibTests.GoStructLayoutTests.EmbeddedField_IsDistinguishableFromADeclaredFieldOfTheSameNameAndType`
pins the projection flag the struct arm stands on.)

<!-- history: 2026-08-20 -->
<a id="a-struct-fields-type-only-array-dims--the-n-comment-2026-08-20"></a>
### A struct FIELD's TYPE-ONLY array dims — the `/*[N]*/` comment

The array-length cargo had a hole, and it was in the position that decodes: a field's dims came from
the declaring type's **zero instance**, which reaches an array the field IS and nothing an array is
BEHIND.

```go
type T1 struct {                              // encoding/gob's TestEndToEnd
    Marr map[[2]string][2]*float64
    N    *[3]float64
}
type Indirect struct{ A ***[3]int }           // encoding/gob's TestIndirectSliceMapArray
```

`FieldArrayDims` reads `= new(N)` back off `Activator.CreateInstance(declaringType)`. On `Marr` that
instance holds a **nil map**, and a populated one would help no more — a map entry is a value, while
`Key()`/`Elem()` answer for the TYPE. On `N` and `A` it holds a **nil pointer**, with no pointee to
measure. Both hops are ordinary at a **decode target**, which is exactly a struct nothing has
populated yet, so the datum has to be in the emitted C#. That is the same conclusion the func
PARAMETER position reached, and it takes the same carrier — Go's array prefix in a comment before the type. One comment serves any
pointer depth, and a map's key carries its own inside the `map<…>`:

<!-- source: src/tests/Behavioral/FieldDimsCargo/main.cs.target:10-13 -->
```csharp
partial struct Target {
    public /*[2]*/ map</*[2]*/ array<@string>, array<ж<float64>>> Marr;
    public /*[3]*/ ж<array<float64>> N;
    public /*[3]*/ ж<ж<ж<array<nint>>>> Deep;
```

The two positions are named for **the accessor each feeds**, which is also what the descriptor's own
slots have always meant:

| Cargo slot | Comment | What it is | Handed down by |
|:--|:--|:--|:--|
| `abi.Type.arrayDims` | before the field's type | an ARRAY's own dims (head consumed), a POINTER's pointee's, a MAP's element's | `Elem()` — tail for an array, **unshifted** for a pointer and a map |
| `abi.Type.keyDims` | before the key type, inside `map<…>` | a MAP's key's dims | `Key()` |

So nothing about `arrayDims` changed meaning; a MAP simply joined the POINTER in the unshifted arm it
already had, and `Key()` — a map type's second accessor, which had no slot at all — got one.
`keyDims` joins **both** interning keys (`abi.descriptorDimsKey`, shared with reflect's `canonType`)
for the third time and the third instance of one reason: `map[[2]string]V` and `map[[3]string]V` are
distinct Go types over one managed `map<array<@string>, V>`, so interning them together would let
whichever arrived first answer `Key().Len()` for both. `Type.String()` renders from the same pair
(`GoTypeName(t, dims, chanDir, keyDims)`), which is what turns `map[[]string][]*float64` back into
`map[[2]string][2]*float64` and `***[]int` back into `***[3]int`.

**Unstamped is not a failure state**, exactly as with the chan direction: a field nothing stamped
carries null and every accessor answers the dimension-less array it answered before, so only the
shapes above move.

**The pointer hop had to land on the VALUE side too, and that was found by measurement.** With the
stamps in, `encoding/gob`'s `TestEndToEnd` passed and `TestIndirectSliceMapArray`'s root moved one
frame — out of the type-compatibility rejection and into
`panic: reflect: reflect.Set using unaddressable value`, inside `growSlice`. The cause is that
`reflect.Value.Elem()` recovered a pointee's dims from the LIVE value alone
(`ArrayDimsOfValue(ReadPointerSlot(box))`), while `rtype.Elem` hands the descriptor's cargo down
unshifted. gob's `decIndirect` walks a `***[3]int` target by allocating each level from
`value.Type().Elem()`, so a hop reading the live value reads the nil pointer it is standing on,
allocates a **zero-length** array from the dimension-less descriptor, and the next hop measures that
zero as the truth. `Value.Elem()` now prefers the carried dims and falls back to the live
measurement — and it descends them through EVERY pointer hop, not only the one whose pointee is the
array, because `***[3]int`'s intermediate pointees are pointers. The live route still answers where
the descriptor is silent (`ValueOf(&[100]T{}).Elem().Type()` carries 100). This is the same lesson
the chan-direction cargo's fourth position taught, one layer over: **a value the bridge hands out
must describe itself the way the descriptor does.**

Four boundaries are deliberate:

- **A field that IS an array is NOT stamped** when its zero instance can measure the whole chain. Its
  `= new(N)` initializer already carries the length, through a route that also survives a value copy;
  stamping it would duplicate the datum and churn every array-bearing struct in the corpus for
  nothing. It IS stamped when the zero instance cannot: a zero length above an inner array (`[0][4]int`),
  or a pointer inside the chain (`[4]*[4]int`, see the next section).
- **A DEFINED array or map type is not stamped** (`type Row [3]int` behind a pointer,
  `type Set map[[2]string]bool`) — the same one-sentence boundary the chan direction draws, for the
  same reason: its managed form is a go2cs-gen wrapper rather than `array<T>`/`map<K,V>`. An ALIAS
  for one IS its target and is stamped (`types.Unalias` resolves it).
- **A second level of KEY is not carried** — `map[K]map[[2]string]V` — nor a func field's parameters. The
  cargo has exactly one `Key()` slot, so a second level has nowhere to live and no measured consumer asks
  (the inverse-atomic rule). An array under a second container IS carried: the `Elem()` slot is a flat list
  that a slice and a map hand down unshifted, so `[][][2]float64` and `map[string][][3]int` record `[2]` and
  `[3]` (`NilSliceArrayLength`).
- **A func PARAMETER of map type is not stamped.** The dims comment reaches parameters already, but
  nothing measured reads `reflect.TypeOf(f).In(i).Key().Len()`.

(Guarded by the `FieldDimsCargo` behavioral test, byte-identical to `go run`: gob's own field shapes
read back through `Field(i).Type`, both map accessors, `reflect.New(mtyp.Key())` and
`reflect.New(mtyp.Elem())` — the exact pair `decodeMap` performs before it fills an entry — a
three-hop pointer chain on the type side, gob's `decIndirect` walk verbatim on the value side, each
map accessor exercised alone, the untouched initializer route, and the defined-type and
slice-element boundaries. Converter unit guard: `TestFieldDimsCargo`, 20 rows including every
boundary above. Proven failing-first by neutering each of the three halves separately: with the
converter stamp neutered every carried length reads 0 and every type string loses its dims — which is
`length mismatch in decodeArray` one frame down — while the initializer route is untouched; with the
bridge's `Key()` and map-`Elem()` arms neutered the field type strings still render correctly, off
the descriptor's own cargo, and only the accessor answers collapse; with `Value.Elem()`'s descriptor
precedence neutered ONLY the `decIndirect` line moves, landing on `[0]int 0` — the zero-length array
`growSlice` panics on.)

### Array dims chain THROUGH a pointer — `[4]*[4]T` carries `[4, 4]`

An array type whose element reaches another array through a pointer carries the lengths of BOTH
arrays as its dims cargo. Each array consumes one length, and a pointer between two arrays hands the
dims on unshifted, so `[4]*[4]T` is `[4, 4]` and `*[2]*[3]*[5]T` is `[2, 3, 5]`. That is the spelling
`reflect.ArrayOf` composes (`ArrayOf(4, PointerTo(ArrayOf(4, T)))`), so a type the converter stamps and
the same type built at run time are ONE descriptor.

```go
type holder struct {
    A [4]*[4]int16
    P *[4]*[4]int16
    S []*[4]*[4]int16
    C chan [2]*[3]int16
}

func take(p *[4]*[4]uint32, q [2]*[3]byte) {}

    oracle := []any{
        (*[4]*[4]bool)(nil),
        …
    }
    s := make([][2]*[3]int64, 0)
    ch := make(chan [2]*[3]int64)
```

Every position that stamps dims spells the whole chain: the struct field comment, the parameter
comment, the nil pointer box, the slice element and the channel element.

<!-- source: src/tests/Behavioral/ReflectArrayDimsThroughPointer/main.cs.target:56-63 -->
```csharp
partial struct holder {
    public /*[4][4]*/ array<ж<array<int16>>> A = new(4);
    public /*[4][4]*/ ж<array<ж<array<int16>>>> P;
    public /*[4][4]*/ slice<ж<array<ж<array<int16>>>>> S;
    public /*[2][3]*/ channel<array<ж<array<int16>>>> C = channel<array<ж<array<int16>>>>.Nil(ChanCargo.Of(null, new nint[] { 2, 3 }));
}

internal static void take(/*[4][4]*/ ж<array<ж<array<uint32>>>> p, /*[2][3]*/ array<ж<array<byte>>> q) { q = q.Clone(); }
```

<!-- source: src/tests/Behavioral/ReflectArrayDimsThroughPointer/main.cs.target:73-75 -->
```csharp
    var oracle = slice<any>([
        ж<array<ж<array<bool>>>>.NilBoxOfDims(4L, 4L),
        ж<array<ж<array<byte>>>>.NilBoxOfDims(4L, 4L),
…
```

<!-- source: src/tests/Behavioral/ReflectArrayDimsThroughPointer/main.cs.target:108,112 -->
```csharp
    var s = GoReflect.WithElemDims(new slice<array<ж<array<int64>>>>(0, () => new(2)), 2, 3);
…
    var ch = new channel<array<ж<array<int64>>>>(0, ChanCargo.Of(null, new nint[] { 2, 3 }));
```

The allocation is unchanged: `A = new(4)` and the slice element's `() => new(2)` still build only the
nested arrays, because an initializer must not build the arrays behind a pointer. The cargo walk and
the allocation walk are two different walks over the same type.

**Field `A` is stamped although it IS an array.** Its zero instance holds four nil pointers, so it can
measure the outer `[4]` and nothing behind it. That is the reason a `[0][4]int` field is stamped, one
level over.

**A live value measures through its first element.** `GoReflect.ArrayDimsOfValue` reads a live
`[4]*[4]T` as its own length plus the dims of the array its first element points at
(`PointeeArrayDims`). `abi.TypeOf`'s one-dimension fast path, which interns any array whose element
is not an array, excludes an element that is a pointer to an array through the same predicate
(`GoReflect.ElementCarriesArrayDims`), so a live `[4]*[4]int` reaches that measurement; a `[6]byte`
still takes the fast path.

Why: the cargo is positional, so a producer that stopped its walk at the first inner pointer spelled
`[4]*[4]T` as `[4]`. One Go type then had two descriptors. The inner `Len()` read 0, `String()` printed
`[4]*[]T`, and the type was not equal to the one `ArrayOf`/`PointerTo` built.

Limits:

- **A live value whose FIRST element is nil, at a position nothing stamps, carries only its own
  length.** There is nothing to measure behind a nil pointer, and the bridge does not invent a length
  no source knows.
- **A generic's own zero value of such a type parameter** (`var z T`, `new(T)` with `T = [4]*[4]int`) is
  the same case: the array-dims companion spells the whole chain, but the zero value it builds holds
  nil pointers. A generic that RECEIVES a value describes it from the value, which is what the guard
  checks.
- **A DEFINED array type stops the walk** where the producer stops at one today (its generated wrapper
  knows its own length).

Guarded by: `ReflectArrayDimsThroughPointer` (output-compared with `go run`: json-iterator's seven
`(*[4]*[4]T)(nil)` types, a three-level chain, a live value and its pointer, the four struct fields, both
parameters, the slice, `arr[:]` and channel elements, and a generic that receives the value; each line
prints `String()` and `Len()` at every level and asserts that rebuilding the type with
`ArrayOf`/`PointerTo` gives the same `reflect.Type`).
<!-- The converter producers share arrayOfDims (src/go2cs/convArrayType.go); goArrayDims stays the
allocation walk. Seat claude/i9-g3-dims-through-pointer, off master 961eca583c, COORD ruling G3 (2):
before it, each producer walked nested arrays only, so every through-pointer Len read 0. -->

### A typed nil pointer carries every array on its pointee's element chain — `(*[][4]T)(nil)` carries `[4]`

A typed nil pointer is boxed with the lengths of every array its pointee reaches through slices, maps,
channels and pointers, not only of an array it points at directly. The walk is the one `abi.Type.Elem`
reads back: a slice, a map's value, a channel and a pointer hand the dims on unshifted, an array consumes
one length, and a map's KEY is not walked. So `(*[][4]T)(nil)`, `(*map[K][4]T)(nil)` and
`(*map[K]*[4]T)(nil)` each carry `[4]`, `(*chan [5]byte)(nil)` carries `[5]`, and `(**[][2][4]T)(nil)`
carries `[2, 4]`.

```go
type holder struct{ m *map[string][4]int32 }

func retSliceArray() *[][4]int32 { return nil }

func argSliceArray(p *[][4]int32) reflect.Type { return reflect.TypeOf(p) }

    show("(*[][4]int32)(nil)", reflect.TypeOf((*[][4]int32)(nil)), sliceA4)
    …
    show("(**[][2][4]int32)(nil)", reflect.TypeOf((**[][2][4]int32)(nil)), ptrPtrSlice)
    …
    var h holder
    h.m = nil
    …
    show("argument *[][4]int32", argSliceArray(nil), sliceA4)
```

Every position that stamps a typed nil spells the chain: a conversion, an assignment (to a variable or a
field), a return and a call argument.

<!-- source: src/tests/Behavioral/ReflectNilArrayDimsThroughContainers/main.cs.target:89 -->
```csharp
internal static ж<slice<array<int32>>> retSliceArray() { return ж<slice<array<int32>>>.NilBoxOfDims(4L); }
```

<!-- source: src/tests/Behavioral/ReflectNilArrayDimsThroughContainers/main.cs.target:125-130 -->
```csharp
    show("(*[][4]int32)(nil)", reflect.TypeOf(ж<slice<array<int32>>>.NilBoxOfDims(4L)), sliceA4);
…
    show("(**[][2][4]int32)(nil)", reflect.TypeOf(ж<ж<slice<array<array<int32>>>>>.NilBoxOfDims(2L, 4L)), ptrPtrSlice);
```

<!-- source: src/tests/Behavioral/ReflectNilArrayDimsThroughContainers/main.cs.target:133-142 -->
```csharp
    holder h = default;
    h.m = ж<map<@string, array<int32>>>.NilBoxOfDims(4L);
…
    show("argument *[][4]int32", argSliceArray(ж<slice<array<int32>>>.NilBoxOfDims(4L)), sliceA4);
```

`ж<T>.NilBoxOfDims` is the nil pointer box that carries array lengths as cargo (see
[array dims chain THROUGH a pointer](#array-dims-chain-through-a-pointer--44t-carries-4-4)). A
named array type on the chain is read through its underlying array, so `(*[]quad)(nil)` with
`type quad [4]int32` carries `[4]` too. A named type that is not an array stops the walk, because its own
descriptor carries its fields' lengths, and a named array that reaches itself is taken once.

Why: C# spells every Go `[N]T` as `array<T>`, so a nil pointer has no value to measure. Without the
cargo, `reflect.TypeOf((*[][4]int32)(nil)).Elem().Elem()` could not answer `Len()` or `Size()` and
refused, and `(*[]quad)(nil)` compared unequal to the type `reflect.PointerTo` builds for it.

Limits:

- **A nil pointer that no position stamps carries no lengths** until it reaches an empty interface: a
  comparison, a composite literal's element and a channel send. Reflection on such a value inside a
  non-empty interface refuses by name, as below. A local or package variable declared with its zero value or
  with `= nil` takes the box a typed nil takes, and the empty-interface boundary hands the lengths to any
  other nil (see [a nil pointer to an array carries its lengths into `any`](#a-nil-pointer-to-an-array-carries-its-lengths-into-any--an-empty-map-records-them-where-it-is-made)).
- **A DEFINED pointer type** (`type P *[4]int32`) converts to its own struct over the box and takes no such stamped box.

Guarded by: `ReflectNilArrayDimsThroughContainers` (output-compared with `go run`: each position above,
each container, and controls for a direct `*[4]T`, a named array element and a struct element; every line
asserts the type equals the one `PointerTo`/`SliceOf`/`MapOf`/`ChanOf`/`ArrayOf` build) and the converter
unit test `TestNilArrayPtrDimsWalksTheElementChain`.

### A variable's own box carries the arrays its zero value reaches — `var s [][4]T` answers through `&s`

A variable declared with its zero value, whose type reaches an array through a slice, a map's value, a
channel or a pointer, is created carrying that array's length. A nil slice or map holds no element to
measure, so the length rides the variable's heap box instead: `heap` and `new` take the lengths as
trailing arguments and build an `ArrayDimsBox<T>`, a `ж<T>` box that also reports them. So
`reflect.TypeOf(&s).Elem().Elem()` answers `Len` 4 for `var s [][4]int32` before anything is
assigned, and so do `encoding/gob` and `reflect.Value.Set` when they fill `s` through its address. The address
itself passes the lengths too, `Ꮡs.OrTypedNil(4L)`, for a variable whose box has none (below).

```go
	var s [][4]int32
	try("&s nil var Elem.Elem", func() string { return lenOf(reflect.TypeOf(&s).Elem().Elem()) })
	…
	var m map[string][4]int32
	…
	h := new([][4]int32)
	…
	var n Named
```

<!-- source: src/tests/Behavioral/SliceArrayAddrDims/main.cs.target:47-48 -->
```csharp
    ref var s = ref heap<slice<array<int32>>>(out var Ꮡs, 4L);
    @try("&s nil var Elem.Elem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => lenOf(reflect.TypeOf(Ꮡs.OrTypedNil(4L)).Elem().Elem()));
```

<!-- source: src/tests/Behavioral/SliceArrayAddrDims/main.cs.target:59 -->
```csharp
    ref var m = ref heap<map<@string, array<int32>>>(out var Ꮡm, 4L);
```

<!-- source: src/tests/Behavioral/SliceArrayAddrDims/main.cs.target:64 -->
```csharp
    var h = @newOfDims<slice<array<int32>>>(4L);
```

<!-- source: src/tests/Behavioral/SliceArrayAddrDims/main.cs.target:67 -->
```csharp
    ref var n = ref heap<Named>(out var Ꮡn, 4L);
```

`Ꮡs` is the variable's box, and `ref var s` is its value (see
[array dims chain THROUGH a pointer](#array-dims-chain-through-a-pointer--44t-carries-4-4)). The walk is
the one a typed nil uses: a slice, a map's value, a channel and a pointer hand the lengths on unshifted,
an array takes one, and a named type is read through its underlying type (`type Named [][4]int32` above).
A variable initialized with a value takes the value's lengths rather than a stamp.

That value may be a nil, which has none: `conv := [][2]int(nil)`, a parameter, a result, a field, an element.
Its box is made without them, so the address passes them where it enters an interface, the last place that names
the static type:

```go
	conv := [][2]int(nil)
	err := json.Unmarshal(doc, &conv)
	…
	err = json.Unmarshal(doc, &r.F)
```

<!-- source: src/tests/Behavioral/NilSliceArrayLength/main.cs.target:57-58 -->
```csharp
    ref var conv = ref heap<slice<array<nint>>>(slice<array<nint>>(default), out var Ꮡconv);
    var err = json.Unmarshal(doc, Ꮡconv.OrTypedNil(2L));
```

<!-- source: src/tests/Behavioral/NilSliceArrayLength/main.cs.target:87 -->
```csharp
    err = json.Unmarshal(doc, Ꮡr.ᏑF.OrTypedNil(2L));
```

The pointer crosses as itself, and golib records the lengths against its box
(`GoReflect.RecordPointeeArrayDims`), so they hold whatever the variable is assigned later. A pointer whose
pointee cannot hide a length, `&buf` of a `[32]byte`, `&s` of a `[]int` or of a named slice, crosses bare. A slice
value whose array lies under a second container (`[][][2]int`) passes its lengths the same way, live or nil, and
golib records them on its backing. Where no route names the length, `reflect.Value.SetLen` and `reflect.MakeSlice`
refuse by name rather than expose an array of length 0.

A nil pointer to an array declared with its zero value, in a function body or as a named result, takes the
nil box a typed nil takes:

```go
	var nilp *[3]int
	…
	var nilg *grid
```

<!-- source: src/tests/Behavioral/PointerArraySlice/main.cs.target:53 -->
```csharp
    ж<array<nint>> nilp = ж<array<nint>>.NilBoxOfDims(3L);
```

<!-- source: src/tests/Behavioral/PointerArraySlice/main.cs.target:59 -->
```csharp
    ж<grid> nilg = ж<grid>.NilBoxOfDims(4L);
```

and in the converted standard library, `var helperTable *[8]Table` (with `type Table [256]uint64`) in
`hash/crc64`:

<!-- source: src/core/hash/crc64/crc64.cs:154 -->
```csharp
        ж<array<Table>> helperTable = ж<array<Table>>.NilBoxOfDims(8L, 256L);
```

Why: C# spells every Go `[N]T` as `array<T>`, and a zero value has no element to measure, so without
the box's cargo `Len` and `Size` refused and `encoding/gob` could not decode into `&s`.

Limits:

- **The type of a nil slice VALUE carries no length**: `reflect.TypeOf(s).Elem()` for `var s [][4]int32`
  has no box and no record to read, and refuses by name, and so does `encoding/gob` encoding such a slice.
  Go answers both ([Known issues](../KnownIssues.md#reflection-refuses-the-length-of-an-unnamed-array-type-built-without-a-value)).
  Taken through the variable's address, the same type answers.
- **A variable that is never addressed is not boxed**, so it carries only what its value carries.

Guarded by: `SliceArrayAddrDims` (output-compared with `go run`: a nil, empty, made, literal and appended
slice of arrays, a nil map, `new`, a named slice and a struct field, each through its address; the
`encoding/gob` round trips into each; `reflect` `Set`, `MakeSlice` and `Index` into a field and a
variable), `PointerArraySlice` (a nil `*[N]T` and a nil pointer to a named array), the GolibTests
`ZeroValueDimsStampTests`, `NilSliceArrayLength` (output-compared: a nil from each kind of site decoded by
`encoding/json`, the nested shapes, and the types each route names), and the converter unit tests `TestZeroValueBoxDimsWalksContainerPointees`,
`TestZeroValueBoxesCarryTheirArrayDims` and `TestZeroValueDimsStampBindsGolibsDimsOverloads` (the last
reads `builtin.cs` and asserts the emission binds the dims overload of `heap`).
<!-- Seat claude/i9-slice-array-addr-dims, M2 of three, stacked on P2 0cfecfb64c; COORD ruling
     2026-12-07T07:20Z: "M2 (a) APPROVED: a static-type stamp on a dims-carrying StandardBox subclass, minted only at
     the two emission sites", plus the zero-value `var p *[N]T` -> NilBoxOfDims(N) half in the same seat. The
     producer is zeroValueBoxDims (src/go2cs/arrayDimsNilCargo.go), used by convertToHeapTypeDecl and the @new
     emission only when the box holds the zero value; the pointer half is nilArrayPtrValueForTarget in
     visitValueSpec's local zero ladder and in zeroValueInitializer (named results). Measured: the converted
     G5SadProbe read 23 of 24 lines equal to go run, the 24th the nil slice value refusing by name, as ruled. The
     boundary probe g5sadprobe3 read 7 of 11 equal, written before its run: `var p2 *[4]int32 = nil` and a package
     var refuse (not M2 sites), the nil slice value and gob Encode of a nil [][4]int32 refuse (the ruled
     boundary); gob Encode of an empty [][4]int32 answers. Red control: the guard converted by the base converter
     (29d36b0fac) against the M2 core reads 9 of its 23 lines refusing, exactly the zero-value lines. -->

### A nil pointer to an array carries its lengths into `any` — an empty map records them where it is made

Every producer of a nil `*[N]T` now hands N to reflection. A variable declared `= nil`, and a package-level
variable declared with its zero value or `= nil`, take the typed nil a local zero takes. A nil that no
declaration produces (a struct field, a slice or array element, a map miss, a channel receive) is a plain
C# null, so the empty-interface boundary names the lengths: `OrTypedNil(dims)` turns a null, or the
undimensioned nil box, into `NilBoxOfDims(dims)` and passes a live pointer through unchanged.

```go
var pkgZero *[5]uint16
var pkgNil *[6]int = nil
var pkgNamed *grid
…
	var localNil *[3]int = nil
…
	var h holder
	show("struct field:", reflect.TypeOf(h.p).Elem())
```

<!-- source: src/tests/Behavioral/NilPtrArrayDimsProducers/main.cs.target:16-17 -->
```csharp
internal static ж<array<nint>> pkgNil = ж<array<nint>>.NilBoxOfDims(6L);
internal static ж<grid> pkgNamed = ж<grid>.NilBoxOfDims(3L, 2L);
```

<!-- source: src/tests/Behavioral/NilPtrArrayDimsProducers/main.cs.target:37 -->
```csharp
    ref var localNil = ref heap(ж<array<nint>>.NilBoxOfDims(3L), out var ᏑlocalNil);
```

<!-- source: src/tests/Behavioral/NilPtrArrayDimsProducers/main.cs.target:47 -->
```csharp
    show("struct field:", reflect.TypeOf(h.p.OrTypedNil(2L)).Elem());
```

A map whose key or value reaches an array has the same problem when it is empty: there is no entry to
measure. Its creation, a literal or `make`, records the lengths on the map's store, which every copy of the
map shares, so the record follows assignment and passing. `WithMapElemDims` records the value side and
`WithMapKeyDims` the key side; the walk is the one a typed nil uses.

```go
	values := map[string][4]int{}
…
	keys := make(map[[8]byte]bool)
```

<!-- source: src/tests/Behavioral/NilPtrArrayDimsProducers/main.cs.target:60 -->
```csharp
    var values = GoReflect.WithMapElemDims(new map<@string, array<nint>>{}, 4);
```

<!-- source: src/tests/Behavioral/NilPtrArrayDimsProducers/main.cs.target:64 -->
```csharp
    var keys = GoReflect.WithMapKeyDims(new map<array<byte>, bool>(), 8);
```

A slice or channel whose element reaches such a map, at any depth (`[]map[[2]int]bool`, `chan map[[7]int]bool`),
records that map's KEY lengths the same way, so an empty slice or a made channel names the type a struct field
of the same Go type has. `WithElemKeyDims` records on the slice's backing, and a channel carries them as the
third argument of its cargo. A slice or array that holds a map reads them from its first non-nil map as well.

```go
		{"F empty", 1, []map[[2]int]bool{}},
…
		{"C make", 5, make(chan map[[7]int]bool)},
```

<!-- source: src/tests/Behavioral/ReflectFieldElemMapKeyDims/main.cs.target:80 -->
```csharp
        new("F empty", 1, GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 2)),
```

<!-- source: src/tests/Behavioral/ReflectFieldElemMapKeyDims/main.cs.target:89 -->
```csharp
        new("C make", 5, new channel<map<array<nint>, bool>>(0, ChanCargo.Of(null, null, new nint[] { 7 }))),
```

Why: C# spells every Go `[N]T` as `array<T>`, so a nil pointer and an empty map have no value to measure.
Without the cargo `reflect.TypeOf(p).Elem()` read `[]int` where Go reads `[6]int`, and `Len` refused.

Limits:

- **A nil element of a slice of pointers read as a type** (`reflect.TypeOf(s).Elem().Elem()` for
  `s := []*[4]int{nil}`) keeps the old answer: it is a type, not a value, so no boundary sees it.
- **A nil map** has no store to record on; it carries its lengths into `any` the way a nil slice does (next
  section).
- **A nil slice of maps, an array whose maps are nil, or a slice `append` grew whose maps are nil,** has nothing
  to read the key lengths from
  ([Known issues](../KnownIssues.md#a-nil-slice-of-maps-or-an-array-of-nil-maps-names-a-different-type-through-reflect-than-its-struct-field)).

Guarded by: `NilPtrArrayDimsProducers` (output-compared with `go run`: every producer above, the addresses
of the stamped variables, the map literal, `make` and a nested map value), the GolibTests
`NilPtrArrayDimsProducerTests` (each carrier against an uncarried control), and the arms `assignedNil`,
`fieldNil`, `mapLiteral`, `mapMake` and the package variables of the converter unit test
`TestZeroValueBoxesCarryTheirArrayDims` The key records of a slice or channel of maps are guarded by
`ReflectFieldElemMapKeyDims` (output-compared: each value against its struct field's type), the GolibTests
`FieldElemMapKeyDimsTests`, and the creation forms in `TestDefinedContainersCarryTheirOwnArrayDims`.
<!-- Seat claude/p2-nilptr-dims (I9-NILPTR-DIMS), on claude/i9-typefor-dims df695f89bd. COORD ruling
     2026-12-07T21:50Z approved the design: OrTypedNil(box, params dims) at every empty-interface boundary, the
     producer stamps for local and package nil and zero, and the map store dims at creation. Red control: the
     row converted by df695f89bd reads 17 of its 22 lines wrong. Filed for after this seat: a nil element of
     []*[N]T, non-empty-interface adapters, defined pointer types. -->

### A nil slice or map of arrays carries its lengths into `any` — `sn.OrTypedNil(2L)`

A nil slice has no backing and a nil map has no store, so neither has anywhere to record the lengths of the
arrays its element, key or value reaches, and the plain C# value that crosses into an interface carries none.
Where the converter writes such a value into an empty-interface slot, the same boundary that names a nil
pointer's lengths names the container's: `OrTypedNil(dims)` for a slice or a map value, `OrTypedNilKeyDims(keyDims,
dims)` for a map key. A live value crosses as itself, at the bare conversion's cost: the lengths arrive as spans
the call builds on the stack. A nil one crosses as an interned box, one per type and lengths, that reflection reads
the lengths from; it finds that box in its type's intern list, so only the first crossing of a (type, lengths) pair
allocates, as Go's convTslice answers a nil slice with no malloc. The slots are the ones the pointer arm already covers: a
declared `any` parameter, a `...any` element, an `append` into `[]any`, an assignment, a declaration, a `return`,
a channel send, and an `any` field or element of a composite literal.

```go
	var sn [][2]byte
	row("1d var sn [][2]byte", sn, sa)
…
	var mn map[[2]quad]int
	row("b3 var mn map[[2]quad]int", mn, reflect.TypeOf(map[[2]quad]int{}))
…
	var sp []*[4]int
	row("c4 var sp []*[4]int", sp, reflect.TypeOf([]*[4]int{new([4]int)}))
```

<!-- source: src/tests/Behavioral/ReflectNilSliceDims/main.cs.target:75, 95, 101 -->
```csharp
    row("1d var sn [][2]byte", sn.OrTypedNil(2L), sa);
…
    row("b3 var mn map[[2]quad]int", mn.OrTypedNilKeyDims([2L, 4L]), reflect.TypeOf(GoReflect.WithMapKeyDims(new map<array<quad>, nint>{}, 2, 4)));
…
    row("c4 var sp []*[4]int", sp.OrTypedNil(4L), reflect.TypeOf(GoReflect.WithElemDims(slice<ж<array<nint>>>([Ꮡ(new array<nint>(4))]), 4)));
```

A composite literal, a builtin `make`, and a slice over an array or a pointer to an array never render nil, so
they cross bare. On the reflection side, a nil slice or map `reflect.Value` whose descriptor carries the lengths
(`reflect.Zero(t)`, a nil field read through `Field`) hands the same interned box to `Interface()`.

Why: C# spells every Go `[N]T` as `array<T>`. Without the box `reflect.TypeOf(sn).Elem()` named `[?]uint8` where
Go reads `[2]uint8`, `Len` refused, and `%T` printed `[][?]uint8`.

Limits:

- **A nil container that reaches `any` through a type parameter** (`func f[T any](v T) any { return v }` with
  `T` a `[][4]int32`) crosses through the type parameter's arm, which knows no lengths, and keeps the refusal.
- **A nil container boxed with no conversion written in the program**, such as one built and boxed in C#, has no
  boundary to name it.

Guarded by: `ReflectNilSliceDims` lines 1c, 1d, 14, b3, b4, b7 and c4 (output-compared with `go run`), and the
GolibTests `NilContainerBoxTests` (a nil slice, a nested slice, a live slice, a nil map's key and value,
`reflect.Zero`), with the remaining refusals pinned in `NilSliceAndMapDimsPinTests` and
`SliceArrayPointerDimsTests`.
<!-- P2-DIMS-FOLLOWON E2, branch claude/p2-dims-e2 on 20d027bbff; COORD rulings 2026-12-09T08:46Z (GO) and
     09:35Z (prediction accepted). Red row 5a8b25a3c6 (7 lines red at 20d027bbff), golib 6a9e94553b, converter
     dae3320ce0. CNR: 20 behavioral packages, 113 wraps, each line differing only by the appended call. -->

### A map key's lengths ride a pointer to the map

The flat list of lengths a typed nil carries follows a map's value, so `(*map[[2]int32]bool)(nil)` and
`(*map[[3]int32]bool)(nil)` were the same C# value, and `reflect.TypeFor[map[[3]byte]string]().Key().Len()`
refused. A pointer that reaches a map through pointers alone now carries the key's lengths in a slot of their
own: `NilBoxOfKeyDims(keyDims, dims)` for a nil, `OrTypedNilKeyDims` at the empty-interface boundary, and a
live pointer asks the map it points at, which recorded its key's lengths when `make` or a literal made it.
`reflect.TypeFor` of such a map takes the same rewrite as an array type argument.

```go
	line("TypeFor[map[[3]byte]string]", func() any { return keyOf(reflect.TypeFor[map[[3]byte]string]()) })
…
	var pm *map[[2]int32]bool
…
	line("field pm into any", func() any { return keyOf(reflect.TypeOf(h.pm).Elem()) })
```

<!-- source: src/tests/Behavioral/ReflectArrayDimsCarriers/main.cs.target:71 -->
```csharp
    line("TypeFor[map[[3]byte]string]", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => keyOf(reflect.TypeOf(ж<map<array<byte>, @string>>.NilBoxOfKeyDims([3L])).Elem()));
```

<!-- source: src/tests/Behavioral/ReflectArrayDimsCarriers/main.cs.target:83 -->
```csharp
    ж<map<array<int32>, bool>> pm = ж<map<array<int32>, bool>>.NilBoxOfKeyDims([2L]);
```

<!-- source: src/tests/Behavioral/ReflectArrayDimsCarriers/main.cs.target:87 -->
```csharp
    line("field pm into any", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func12")] () => keyOf(reflect.TypeOf(Ꮡh.Value.pm.OrTypedNilKeyDims([2L])).Elem()));
```

Why: a pointer descriptor already hands its key cargo down to the map in `Elem()`; nothing filled it from a
nil or a live pointer.

`reflect.New` fills the same slots. A type whose zero value cannot say its array lengths (a nil slice, map,
pointer or channel) gets a box that carries them, the descriptor's dims and a map key's dims, so the box
`Interface()` hands out answers what the `reflect.Type` that made it answers:
`reflect.New(reflect.TypeOf([][2]byte{})).Interface()` reads `*[][2]uint8`, and the key of a map in such a box
keeps its length. An array pointee keeps the plain box, because its own value says its length.

Limits:

- **A map under a slice, an array, a channel or another map's value** keeps the old answer
  (`reflect.TypeFor[[]map[[2]int]bool]().Elem().Key()` refuses by name): those descriptors carry no key cargo,
  and giving them one would make `TypeFor` and `TypeOf` of the same slice type two descriptors.
- **A nil map behind a pointer the program made** has no store to record on, so the pointer carries the lengths
  where it enters `any`: `Ꮡm.OrTypedNilKeyDims([2L])` for the address of a nil map and `q.OrTypedNilKeyDims([2L])`
  for a variable `q := new(map[[2]int]bool)`. The call written in place, `reflect.TypeOf(new(map[[2]int]bool))`,
  is passed bare and refuses by name. A box `reflect.New` made carries the key's lengths itself, as above.
- **A defined map type** (`type M map[[2]int32]bool`) carries no key lengths on its declaration, so
  `reflect.TypeFor[*M]().Elem().Key()`, and even `reflect.TypeOf(M{}).Key()`, refuse by name.

Guarded by: `ReflectArrayDimsCarriers` (output-compared with `go run`: TypeFor, a conversion, a declared nil, a
nil and a live field, `TypeOf(&m)`, identity against `TypeOf(make(…))` and `MapOf`, and guard sections for a
non-empty interface over an array, a defined pointer type `type P *[4]int` and pointers to arrays converted from
`unsafe.Pointer`), the GolibTests `MapKeyDimsCarrierTests` (with the nil map behind an address and behind `new`), and the unit
tests `TestNilArrayPtrKeyDimsReachesTheFirstMapThroughPointers` and `TestTypeForCarriesArrayDimsPredicate`.
<!-- Seat claude/p2-dims-followon (P2-DIMS-FOLLOWON step 1), on b53e211ee3 + i9 G2 d3cd00b55d. COORD ruling
     2026-12-08T05:45Z (plan) and 06:32Z (design approved). Red control: the row converted at 6983c808c9 reads 13
     of its 34 lines wrong, all in the map key section. Footprint predicted before the fix: std 0 files, CNR the
     new row plus ReflectTypeForArrayDims main.cs 1 line. CNR met it. The non-empty-interface and defined-pointer
     shapes filed by the seat above read go run on every probed line at the merge; they are guards here. -->

### A slice of array pointers records its pointee's lengths where it is made — `[]*[4]T{nil}`

A slice whose element is a pointer that reaches an unnamed array has nothing to measure when no element is live:
`[]*[4]int{nil}` holds one nil pointer, and its CLR type, `slice<ж<array<nint>>>`, names no length. So the
converter records the lengths where the slice is made, as it already does for a slice of arrays: a literal, a
`make` and a reslice of such a type get the `GoReflect.WithElemDims` wrap, with the lengths read through the
pointer (`[]*[2][3]T` records `2, 3`; `[]**[4]T` records `4`).

```go
type PS []*[4]int

    sl := []*[4]int{nil}
    mk := make([]*[4]int, 2)
    ps := PS{nil}
```

<!-- source: src/tests/Behavioral/ReflectSliceArrayPtrDims/main.cs.target:33,45 -->
```csharp
    var sl = GoReflect.WithElemDims(slice<ж<array<nint>>>([default]), 4);
…
    var mk = GoReflect.WithElemDims(new slice<ж<array<nint>>>(2), 4);
```

<!-- source: src/tests/Behavioral/ReflectSliceArrayPtrDims/main.cs.target:56 -->
```csharp
    var ps = new PS(GoReflect.WithElemDims(new ж<array<nint>>[]{default}.slice(), 4));
```

`reflect.TypeOf(sl).Elem().Elem()` then reads `[4]int` with `Len()` 4, and the slice is the same `reflect.Type`
as one holding a live pointer. A named slice type's wrapper hands its record to `TypeOf` at any length when its
element is such a pointer (a named slice of arrays hands it on only when empty, because a live element measures
itself). `reflect.Value.Index` passes the slice's dims to the element it hands out, so
`reflect.ValueOf(sl).Index(0).Type().Elem().Len()` answers 4 for a nil element too.

A literal that records lengths is never written as a bare collection expression (`[default]`): the wrap's generic
parameter gives C# no target type, so it would not compile (CS0411). It is written `slice<T>([...])` inside the
wrap, which is why a field value `S: [default]` and a `return [default]` change shape.

A pointer that reaches only named arrays (`[]*quad` for `type quad [4]int32`) records nothing: the named array's
wrapper knows its length, and the hot paths that slice such pointers (`crypto/internal/nistec`'s
`[]*p256OrdElement`) stay unwrapped.

Why: before, `reflect.TypeOf([]*[4]int{nil})` printed `[]*[]int`, refused `Len()` by name, and was a different
type from the same slice holding a live pointer.

Limits:

- **A nil slice of array pointers** (`var sp []*[4]int`) has no backing to record on; it is the nil-slice case
  the E2 step of this seat takes.
- **A growing `append`** hands out a fresh backing that carries no record (`append([]*[4]int{}, nil)`), the
  boundary `GoReflect.TypeLayout.cs` records for a slice of arrays too. An `append` within capacity keeps the
  record.
- **An array of array pointers with no live element** (`[2]*[4]int{}`) measures only its own length.

Guarded by: `ReflectSliceArrayPtrDims` (22 lines output-compared with `go run`: a literal, `make`, a reslice, a
nested pointee, a pointer to a pointer, a named slice type, a struct field, an `any`, an assigned and a returned
literal, `Index` on each, `%T` and identity; controls for a live element, a named array, a named slice of arrays
and appends onto a slice of arrays).
<!-- P2-DIMS-FOLLOWON c type level (COORD ruling 2026-12-08T08:55Z, item iv), claude/p2-dims-followon. The converter's
     sliceElemArrayDims (src/go2cs/convSliceExpr.go) takes nilPointeeDims for a pointer element that
     reachesUnnamedArray; sliceLiteralIsTargeted refuses a recording literal. Red control: the row at 914ef0eabc reads
     16 of its 22 lines wrong. Footprint predicted before the cut: std 0 files on 5 targets, CNR the row plus seven
     goldens (13 sites). -->

### `reflect.Type.Len` refuses an array length it cannot see

`reflect.Type.Len` reads exactly what `abi.Type.Len` reads one layer down: 0 for a type that is not an array,
then the descriptor's carried dims, then the declared length of a named array type, and otherwise it panics
with a runtime error that names the type with a `?` for each length it lacks:

```
runtime error: the length of [?]int is not known (the length of [?]int is not carried for an unnamed array type argument)
```

The array types reflection cannot measure are the ones nothing carries a length for:
an array of a named array type named as a type argument (`reflect.TypeFor[[2]quad]()` for `type quad [4]int32`),
a nil pointer no position stamps (above), a nil `*[N]E` converted
from an `unsafe.Pointer` or a number when `E` is an array or holds a reference (`(*[2]string)(p)`), the element
of a nil slice of arrays taken from its value (`reflect.TypeOf(s).Elem()` for `var s [][4]int32`), and the pointee
of a nil slice of array pointers (`var sp []*[4]int`) and the other shapes the section above lists. A type taken
from an array value, a struct field, an `ArrayOf`, a stamped nil, a variable's box or another nil `*[N]E` from a
pointer carries its lengths and answers.

Every caller of `Type.Len` refuses through it: `Value.CanConvert` and `Value.Convert` from a slice to an array
or to an array pointer, and package code such as `encoding/gob` and `encoding/binary`. `Value.Len`, type
identity and assignability already read `abi.Type.Len`.

`reflect.New` and `reflect.Zero` of such a type refuse the same way, by reading `Type.Len` before they build
anything. A named array type and a type that carries its lengths build as before.

The type's name follows the same rule and never refuses: `GoReflect.GoTypeName` prints each length it cannot see as
`?`, so `Type.String`, `%T` and the refusal message all read `[?]int`, or `[][?]uint8` for the element of a nil
slice of arrays. Go never prints `[?]`, so the name is still wrong against Go, but it no longer reads as a slice
type: the managed `array<T>` used to print `[]T`, which is a different Go type.

Why: a length of 0 is a plausible answer and a wrong one. It made `CanConvert` from a slice to `[5]int`
answer true for a slice of three, `Convert` build a 0-length array, and `New` and `Zero` build one too.

Guarded by: `GolibTests.ReflectArrayLenRefusalTests` (a `TypeFor` array's `Len`, `New` and `Zero` each refuse
and name `[?]string`; a live array still answers its length, and `New` and `Zero` of its type build it) and
`GolibTests.AbiUnknownArrayLengthTests` one layer down, and the last section of
`ReflectNilArrayDimsThroughContainers` (output-compared with `go run`: `New` and `Zero` of a `TypeFor` array
either answer Go's length or refuse by name, never a silent 0; controls for `ArrayOf`, a value's type and a named
array).
<!-- Seat claude/i9-g5-nil-array-dims, stacked on G3 (3edeca289b), COORD ruling G5 = A + B ("a silent 0 is worse
     than any refusal. Mirror abi exactly: carried dims, then declared dims, then UnknownGoSize by name"). The
     producer is nilPointeeDims (src/go2cs/arrayDimsNilCargo.go); before it nilArrayPtrDims returned dims only for a
     pointer whose pointee WAS an array. Red at base: 12 of the row's lines refused by name and (*[]quad)(nil)
     compared unequal. B's site readings, ruled uniform 2026-12-06 (a CanConvert true for N <= len was right only
     by coincidence, and the Convert behind it built a 0-length array). Measured by a converted probe, B on against B
     off over one converter and core: 5 of 27 lines moved, all on a dims-less array. New and Zero folded in as B's
     twin by COORD ruling 2026-12-06 ("reflect.New and reflect.Zero of a dims-less array type refuse by name,
     exactly as Len now does"): with the guard removed, the row's three TypeFor lines read "WRONG: len 0" and the
     two GolibTests refusal tests fail, the controls agreeing in both arms. -->

## The reflectlite MINI-BRIDGE mirrors reflect one layer down — and the closure that validated it landed five rules in SHARED machinery

`internal/reflectlite` is Go's reflect one layer down, and its bridge follows one rule:
**mirror `reflect`'s hand-owns over the SAME golib machinery, so the two layers cannot disagree**
— `valueInterface` mirrors `packInterfaceValue`, `rtype.PkgPath` answers `GoReflect.GoPackagePath`,
and `AssignableTo` runs Go's own literal body over bridged `implements` +
`haveIdenticalUnderlyingType` exactly as `reflect`'s did (the identity walk's helpers are compact
mirrors in `type_impl.cs`, reading the same `GoFields`/`TryFuncShape`/`GoImplements` projections).
The suite validates with every row matched and none disclosed, the chan-direction cargo having retired
its last three disclosures<!-- 30/30 matched, 0 disclosed, 2 skip-parity; cargo 2026-08-20 -->, and closing it surfaced
five rules that belong to EVERY consumer of the bridge, not to reflectlite:

- **Field order is Go DECLARATION order, not CLR metadata order.** The converter declares each embed
  where Go declares it, so the two agree for its own emission. In older converted code go2cs-gen mints an
  embed's `ʗ` backing field in a GENERATED partial, and partial parts concatenate — so a struct whose Go
  declaration embeds first carries its embed LAST in metadata. `GoFields` (and therefore the
  offsets table, `Field(i)`, fmt's `%v` walk, json's member order) therefore reorders by the generator's
  ALL-FIELDS constructor, whose parameters carry the declaration order — applied exactly when an
  embed is present and the parameter names form a bijection with the projected field names.
  (`GoStructLayoutTests.FieldOrder_IsGoDeclarationOrder_NotMetadataOrder`.)
- **Go's UNEXPORTED-method rule joined the structural implements probe.** Two same-named
  unexported methods from different packages are DIFFERENT methods, so `ast.Expr`'s `exprNode()`
  marker is satisfiable only from `go/ast` — `StructurallyImplements` compares the interface
  method's declaring package against the candidate extension method's declaring package class
  (`GoReflect.GoPackageClassPath`; a `-tests` whitebox bridge class carries the production
  [GoPackage] stamp and counts as the production package). Stated residual: a PROMOTED method's
  candidate is the generator's wrapper in the embedding package, so a cross-package embed
  satisfying a foreign marker interface answers false — the conservative direction.
  (`GoUnexportedMethodPackageTests`.)
- **A nil FUNC crossing into interface space keeps its type** — `GoReflect.CanonicalNilFunc`, the
  delegate-shaped half of the one-nil-encoding rule. A delegate's nil IS `null`: right in every
  func-typed slot, type-erasing inside an interface, where Go packs (type=func-type, value=nil).
  The carrier is minted ONLY at the eface boundary (both packers) and resolved away by every
  read-back path — dynamic type, type assertion (succeeds against exactly its own delegate type
  with the null delegate), marshalling (stores as null), nilness.
  (`PointerNilPredicateTests.CanonicalNilFuncCarriesItsTypeAndResolvesAwayOnEveryReadBack`.)
- **One nilness, one home**: `GoReflect.IsNilGoValue` (moved from reflect's private
  `isNilGoValue`) is the single boxed-value nilness — structural pointer predicate, map
  representational nilness, the generated `== nil` operator probe — read by `reflect.Value.IsNil`,
  reflectlite's mirror, and the interface arm of both.
- **`GoTypeName` grew three arms** the suite measured: a generic INSTANTIATION renders Go's
  bracket form with IMPORT-PATH-qualified arguments (`B[internal/reflectlite_test.A]` — what
  `Name()`'s trim-at-the-last-dot-outside-brackets recovers), an anonymous-INTERFACE lift renders
  structurally exactly as the struct lift does, and a pointer descriptor's dims thread to the
  pointee (`*[10]int`, the same unshifted-cargo rule `Elem()` applies).
  (`GoTypeDefinednessTests`.)

**The `*_impl_test.cs` convention** is the piece that made the export_test surface hand-ownable:
`export_test.go` hands the suite raw `Value{typ, ptr, flag}` construction over descriptor
downcasts — unbridgeable literally — so `Field`/`TField`/`Zero` are registry hand-owns whose
implementation lives in `export_impl_test.cs`, the first TEST-file companion. The `_test.cs`
suffix keeps it under the production csproj's EXISTING test-artifact exclusion (no template
change, no corpus churn); `testConversion` globs `*_impl_test.cs` into the tests project's
compile items and the conversion digest. The companion mirrors `reflect`'s hand-owned
`Value.Field`/`Zero` over `GoFields`/`FieldAliasBox`/`ZeroValueOf`, and `TField` hands the
LITERAL `StructFieldType` the SYNTHESIZED `abi.StructType()` — the specialization section below —
so the type-side and value-side walks read one projection.

(Two converter emission rules come with the closure, guarded by `structFieldEmission_test.go`:
a PARENTHESIZED array field type — `x ([32]int32)` — keeps its `= new(N)` initializer through
`ast.Unparen`, and the delegate lowering's parameter name-stripping shares
`convertToCSResultList`'s rule — a leading token is a name only when it is a plain identifier
that is not a type-leading keyword, so a bare `chan *T` parameter keeps its channel layer.)

## `abi.Type`'s SPECIALIZATIONS are synthesized, not downcast — `StructType()` / `ArrayType()`

Go's `(*structType)(unsafe.Pointer(t))` is the **prefix-downcast** idiom: the linker really allocated a
`structType` and handed out a pointer to its embedded `Type` header, so casting back reaches the
sub-record. The section on `Reinterpret` above names this as the one case the managed arm deliberately
does not cover — nothing sits behind a `ж<abi.Type>` but an `abi.Type` — and these are the two sites
where converted code took that cast anyway.

The failure is not the contained wrong read the address route usually gives. `Reinterpret` correctly
**refuses** to alias managed storage for a reference-bearing pair (aliasing would fabricate object
references), so it fell through to the raw address and read `ΔStructType`'s fields out of the memory
that follows the descriptor's value slot. Probed on `abi.TypeFor[testStringStruct]()`:

```
Fields.Length   8830452760576     <- an address fragment read as a slice length
Fields.Capacity 16                <- the descriptor's OWN Size_, bleeding through the shifted view
```

`m_array` happened to land on a real heap object, so indexing it threw `IndexOutOfRangeException`
rather than access-violating — a caught CLR type-safety break. That is **six of `unique`'s nineteen
rows**, thrown on the first iteration of `unique.buildStructCloneSeq`, and `internal/reflectlite`'s
`NumField`/`Len` read the same garbage.

Both specializations are therefore hand-owned in `internal/abi/type_impl.cs` (registered in
`manualConversionFuncs` as `Type.StructType` / `Type.ArrayType`, so the converter emits a placeholder
comment for the Go bodies) and **synthesized from the descriptor's carried `System.Type`**, exactly as
the descriptor itself is:

| Field | Answer |
|---|---|
| `StructType.Fields[i].Typ` | `synthType` of the projected Go field type, dims-stamped from the declaring zero instance |
| `StructType.Fields[i].Offset` | the field's **Go** (amd64) byte offset |
| `ArrayType.Len` / `.Elem` / `.Slice` | the descriptor's carried array dims, the element descriptor, and `[]T`'s |

The offsets are Go's numbers, not the CLR's — a Go `string` is 16 bytes where `@string` is an 8-byte
reference — and they come from the SAME walk that stamps a descriptor's `Size_` and `Align_`
(`GoReflect.GoFieldOffsets`, `GoSizeOf` and `GoAlignOf` all read one memoized `structLayoutOf` pass),
so a field's `Offset`, its struct's `Size_` and its `Align_` cannot disagree. `unique`'s `cloneSeq` values are the demonstrated consumer:
`struct{ z float64; b string }` → offsets `[8]`, `[2]struct{ a string }` → `[0 16]`, `[3]string` →
`[0 16 32]`, each matching `go test` exactly.

Two things are deliberately **not** invented, following the inverse-atomic rule that a descriptor field whose
read cannot be honored must not be populated to look truthful. A descriptor with no `System.Type`, or
a struct holding a field whose Go size is unknowable (one unknown size makes every later offset a
guess), answers Go's **nil** — which every Go caller already tests. And `StructField.Name` /
`StructType.PkgPath` stay the zero `ΔName`: a `ΔName` is a pointer into the linker's name blob and
every reader of one walks it with `addChecked` raw-address arithmetic, the same route that produced
the garbage above, whereas Go's own `ΔName.Name()` answers `""` for a nil `Bytes` — so the zero value
is a state the format *defines* rather than a fabrication. A named field descriptor already comes
from `reflect`'s hand-owned `rtype.Field` over `GoReflect.GoFields`, and no converted caller of
`abi.StructType` reads a field name.

**`Elem()` and `Key()` are the same idiom one level in, and they are synthesized too.** `Elem()`
downcasts the header to the `sliceType`/`arrayType`/`chanType`/`mapType`/`ptrType` behind it and reads
that record's `Elem` field; `Key()` does it for a `mapType`. They inherited the defect exactly, and
answered **nil** for every slice, array, chan, map and pointer descriptor in the corpus.

Nil is what made this one *fatal* rather than merely wrong. The specializations above return nil for
an unknowable layout and every Go caller tests it — but nothing tests `Elem()`. `reflect`'s
`haveIdenticalType` recurses straight into `nameFor(t)`, which reads the descriptor's carried
`System.Type` and nil-dereferences, so the whole of `ConvertibleTo`/`AssignableTo` died for any
operand that was not a scalar. Both are now hand-owned (`Type.Elem` / `Type.Key` in
`manualConversionFuncs`) over `GoReflect.ElementType` / `KeyType` — the **same** golib resolution
`reflect`'s own hand-owned `rtype.Elem` / `rtype.Key` use one layer up, so the descriptor layer and
the `reflect` layer cannot disagree about what an element type is. The dims cargo threads by the same
rule `rtype.Elem` applies: an array descriptor's element takes the **tail** of `[outer]…[inner]`,
while a pointer's dims are the pointee's already and pass through unshifted. Kinds with no element
still answer Go's nil, which is Go's own answer for them.

The rest of the same defect class has since closed the same way, each when a measured consumer
reached it: `FuncType()` (with `FuncType.InSlice`/`OutSlice`), `Len()`, `MapType()`, `InterfaceType()`,
`ChanDir()`, `Size()` and `TypeFor` are hand-owned in `type_impl.cs` over the carried `System.Type`
(`manualConversionFuncs["internal/abi"]`, where each row records its consumer). A synthesized
`ΔMapType` answers real `Key`/`Elem` and a Go-derived `Group`/`GroupSize`; its `Hasher` is a function
of the seed alone, the honest maximum because the corpus's only caller (`internal/sync`'s hand-owned
`HashTrieMap`) invokes it with a nil address; and the swiss-table slot fields (`SlotSize`, `ElemOff`,
`Flags`) stay zero (`type_impl.cs`).

Guarded by `GolibTests.GoStructLayoutTests` (Go offsets and sizes for the exact shapes `unique`'s
`TestMakeCloneSeq` exercises, plus alignment padding — removing the per-field alignment rounding fails
`FieldOffsets_ApplyGoAlignmentPadding`), and measured by `unique`'s own suite, where three more tests match<!-- 1 -> 4 of 19 -->,
with all six `IndexOutOfRangeException` rows gone and the three `TestHandle` ones moved on to the
`internal/weak` linkname root behind them. `Elem()`/`Key()` are guarded by the
`ReflectConvertAssignable` behavioral test — `ConvertibleTo`/`AssignableTo` across all six
element-bearing kinds, named and unnamed, compared line for line against `go run` — with the golib
resolution they stand on pinned by `GolibTests.PointerNilPredicateTests`'
`ElementAndKeyResolveForEveryKindTheDescriptorMustServe`.

## A managed REFERENCE is a Go pointer, not a Go struct — the reflection bridge's descent rule

`GoReflect.KindOf` classifies a managed `Type` to a Go `reflect.Kind`, and exactly one of those kinds
means *look inside*: `Struct`. `GoSizeOf`, `GoAlignOf` and `IsComparable` all stop at every other
kind, because that is Go's own layout rule — a pointer, slice, map, chan, interface or func field is
a fixed-size header (8/24/8/8/16/8 bytes on amd64) whatever it refers to, and only struct and array
fields recurse. Go can afford that rule because a Go struct containing itself by value is a type Go
itself rejects, so the descent is finite by the source language's own definition.

`KindOf`'s fallback answered `Struct` for any managed **reference** type it did not otherwise
recognize, and that broke the rule in the one direction that matters. The converter emits every Go
struct as a C# **value** type — every `partial class` type declaration in the converted corpus is a
named-POINTER type (`type P *T`), classified `Pointer` structurally before the fallback is reached —
so a reference type arriving there is never a Go struct at all. It
is an opaque managed handle: the backing object a hand-owned shim holds in place of Go's own
representation. Answering `Struct` sent the walks into the CLR's own private fields and from there
into the BCL object graph, which has no rule against cycles:

```
Named -> Mutex -> SemaphoreSlim -> TaskNode -> TaskNode -> ...
```

`sync.Mutex` is the corpus entry point — hand-owned on a lazily-created `SemaphoreSlim` because Go's
runtime sleeping semaphore has no managed form — and `SemaphoreSlim`'s async wait queue is a linked
list, so `TaskNode.Next` is a `TaskNode` and the descent never ends. `go/types`' `TestSizeof` asks
`reflect` for the size of `Named`, which holds a `sync.Mutex`, and the run died there with a
`StackOverflowException`: uncatchable, so it took the whole process and reported the 44 tests
alphabetically after it as **absent** verdicts rather than as one failure.
<!-- 2026-11-15, sqlite-cs W9a: `sync.Mutex` no longer holds a reference. It is Go's two words, `{state int32; sema uint32}`, and its wait queue is named by a handle in `sema` (the section "`sync.Mutex` is Go's eight bytes" below), so it is an ordinary struct to this rule. The rule and its history stand; `sync.RWMutex`'s `RWState` and `sync.WaitGroup`'s `WaitGroupState` are the handles it serves today. 2026-11-18 (P2, .5): `sync.RWMutex` is now Go's own code too (the section "`sync.RWMutex` is Go's own code"), so `WaitGroupState` is the one `sync` handle left. -->

The rule is therefore stated positively: **a managed reference is one pointer word wide and is never
descended into.** `KindOf` reports `Pointer` for it, which is both finite and Go's own answer —
`sync.Mutex` is 8 bytes in Go, and the shim that stands in for it is 8 bytes here, which is why
`go/types`' `Named` computes to Go's exact 112. Termination now rests on a rule that holds in the
target language rather than the source one: only `Struct` and `Array` recurse, `Struct` is answered
for value types alone, and C# forbids a value type from containing itself transitively (CS0523).

The CLR's own primitives are the one exception to CS0523: each is a struct holding one field of its
own type (`System.Char` holds `char m_value`, `System.Int32` holds `int m_value`). So every primitive
must classify as a scalar before the `Struct` arm is reached. `System.Char` was the one that did not.
No Go type converts to it, but a C# lambda whose body returns a bare `'a'` infers `Func<int, char>`,
and a converter defect that dropped a rune literal's cast emitted exactly that.<!-- P2, seat #23 r2 -->
`fmt`'s `%v` of such a value then died in `IsComparable` with an uncatchable `Stack overflow.`.
`KindOf` now reports a `char` as `Uint16`, a UTF-16 code unit, and `GoTypeName` spells it `uint16`.
`GolibTests.ClrPrimitiveKindTests` holds all fourteen primitives to a scalar kind, and checks the
list against the primitives the runtime itself exports.

Two consequences worth carrying:

- **A legal self-referential Go type still gets a real size, not a bail-out.** `type node struct {
  value string; next *node }` terminates at the pointer and answers offsets `[0 16]`, size 24. A
  cycle *detector* would have answered "unknown" here; the classification answers correctly, which
  is why the fix is the classification and not a guard.
- **The depth cap underneath is a safety net, not the algorithm.** `structLayoutOf` refuses to
  recurse past 128 levels and answers "size unknown" (the inverse-atomic rule — a descriptor field that cannot
  be read truthfully stays unpopulated). No legal graph can reach it; tripping it would mean the
  classification is wrong again, and the point is that the next such defect costs a wrong number
  instead of a dead process and a run's worth of unmeasurable verdicts.

Guarded by `GolibTests.GoStructLayoutTests` — `ManagedReferenceField_IsOneWord_NotAStructToDescendInto`,
`CyclicManagedReferenceGraph_Terminates` and `SelfReferentialThroughPointer_IsFiniteAndCorrect`, the
first two of which are guards against a stack overflow no assertion can catch, so reaching the
assert at all is the guard. Measured by `go/types`: verdicts that were absent are present, and every verdict agrees with
`go test`.<!-- 513 verdicts with 44 absent, then 557 of 557 -->

### The VALUE side of the same rule: pointer KIND is not pointer BOX

Classifying the handle `Pointer` settled what the *layout* walks do with it, and left a second
question the *value* walks have to ask before dereferencing one: **is there a slot behind it at
all?** For an opaque handle there is not — what it refers to has no Go representation — so "one word
wide, do not descend into it" is also **"no slot, do not read through it."** The two are one rule
asked at two layers, and only the first half had been stated.

`reflect.Value.Elem` asked the wrong question. It resolved a pointee with `GoReflect.ElementType`
and, on `null`, fell through to a "detached read" through `GoReflect.ReadPointerSlot` — which
classifies the box shape itself and threw `Not a pointer box type: go.sync_package+RWState`. That is
every `reflect.DeepEqual` over a struct holding a `sync` primitive: `DeepEqual` reaches `Pointer`
kind, calls `Elem` on both sides, and dies (`crypto/tls`'s `TestCloneNonFuncFields` is the measured
case, and `sync.Mutex`'s `SemaphoreSlim` gate, `sync.RWMutex`'s `RWState` and `sync.WaitGroup`'s
`WaitGroupState` are all the same shape).

The classification now lives in **one** place — `GoReflect.TryPointerBoxElement`, which
`slotAccessorShape` is refactored onto, so "can I read through this?" and "what will I read?" can
never be answered by two different probes. A caller holding a `Pointer`-kind value asks first;
`reflect.Value.Elem` and its `internal/reflectlite` twin answer the **invalid Value** for a handle,
which is the answer they already give for a nil pointer.

That blindness is deliberate and it is *Go's own answer*, not a concession. Go's `sync.RWMutex` is
state **words**, and a used-then-released lock is back at its zero state, so two of them are deeply
equal — which is exactly what two handles now compare as, whether or not the shim has lazily created
one of them. What the walk still sees is any **real** Go state beside the handle: a `sync.Once` that
has run differs from a fresh one, because `done` is an ordinary field and not part of the handle.
Guarded by `GolibTests.PointerNilPredicateTests` —
`OpaqueManagedHandleIsPointerKindButNotAPointerBox` asserts *both* halves in one test, since either
alone would let the other drift back, and `PointerBoxShapesResolveTheirPointee` pins the positive
side so the fix cannot turn real dereferences into nil — and by the `DeepEqual` behavioral test's
`guarded` struct, which compares a locked-then-released `Mutex`/`RWMutex` pair against `go run`.

## An EMBEDDED field is an embed to `reflect`, tag included — and Go's whole embedding contract reads it

`reflect.StructField.Anonymous` is not a cosmetic flag. It is the signal every Go encoder uses to
decide whether a field's own fields are *flattened* into the enclosing object: `encoding/json`'s
`typeFields`, and the same walk in `encoding/xml`, `encoding/gob` and `text/template`, treat a field
as an embed exactly when `Anonymous` is set and no name tag overrides it.

The bridge left it unpopulated, on the recorded ground that no consumer demanded it. One does.
Reported `false`, every embed became an ORDINARY field named after its type:

```
{"S1":{"X":2},"S2":{"X":4}}      // where Go writes {}
{"S":"B","BugA":{"S":"A"}}       // where Go writes {"S":"B"}
json: unknown field "Level1b"    // where Go reports "extra"
```

It is a real READ, not a reconstruction: the converter declares an embed as a field marked `/*embed*/`, which
go2cs-gen records on the struct, and golib's field projection reads that record as
`GoFieldInfo.Embedded` — the same flag `reflect`'s struct-identity walk already compares (Go's
`haveIdenticalUnderlyingType` ends each field with `tf.Embedded() != vf.Embedded()`).

**An embed's TAG is read like any other field's.** The converter writes the tag as a comment after the
embed's declaration, exactly as it does for a named field, and go2cs-gen records it the same way:

<!-- source: src/tests/Behavioral/ReflectBridgeClosure/main.cs.target:33-38 -->
```csharp
partial struct host {
    public nint Plain;
    /*embed*/ internal inner inner;
    /*embed*/ internal tagged tagged; /*`json:"t"`*/
    public inner Named; /*`json:"n"`*/
}
```

Older converted code declares an embed instead as a partial PROPERTY,
``public partial ref ж<Embed0b> Embed0b { get; } /*`json:"e,omitempty"`*/``, over a backing field
`ʗEmbed0b` that go2cs-gen mints and that carries no tag of its own. For that shape `GoReflect`'s embed arm
asks the PROPERTY first (the declaration) and keeps the field as a fallback. Reading the field alone
reported every such embed untagged — silently, because `""` is the right answer for most embeds — so
`encoding/json`'s `TestMarshalEmbeds` emitted `"Embed0b":{…}` where Go emits `"e":{…}`, and marshalled the
`json:"-"` embed it must omit entirely.

**Field ORDER is Go declaration order.** The converter declares each embed in place, so metadata order is
declaration order. For older converted code, where go2cs-gen declared the embed's backing field in a generated
partial AFTER the declaring part's plain fields (`Host{X; y; Inner; inner; Ptr}` projected as
`X, y, Ptr, Inner, inner`), `GoFields` reorders by the generator's all-fields constructor (see *The reflectlite
MINI-BRIDGE* above; `GoStructLayoutTests.FieldOrder_IsGoDeclarationOrder_NotMetadataOrder`). Guarded by the
`ReflectBridgeClosure` behavioral test, whose embed rows look their fields up BY NAME.
<!-- history: when this section was first written (before the reorder), no measured consumer observed the order:
     encoding/json's dominance rules are decided by DEPTH and tag, never by declaration order, and its one
     order-sensitive test (TestMarshalEmbeds) declares its single plain field first. The section then named
     declaration-order cargo as the remedy; the constructor reorder landed instead, and the converter later declared
     embeds in place (src/go2cs/visitStructType.go:1280 `// declaration order, marked like every other embed:`). The
     legacy property shape: src/core/golib/GoReflect.FieldAccess.cs:602 (`An embed is emitted by the converter as a partial PROPERTY`). -->

## An UNNAMED func type renders STRUCTURALLY, exactly as an unnamed struct does

`GoReflect.TypeNaming` had no delegate handling at all, so a Go func value printed the CLR delegate
family standing in for it — `fmt`'s own `TestSprintf` reads it back:

```
(Action`1)(0x26d47ab)          // was
(func(*testing.T))(0xPTR)      // Go
```

A func type is named or unnamed by the same test every other type uses, and for converted code that
test is exact: a Go DEFINED func type is emitted as its own `delegate` nested in the declaring
`<pkg>_package` class (`http.HandlerFunc`), while an unnamed one lands on a BCL/golib delegate family
(`Action<ж<T>>`, `Func<…>`, the variadic `Funcꓸꓸꓸ`/`Actionꓸꓸꓸ`, or C#'s natural delegate type) that
no converted package declares. So `GoTypeName` renders the second group from `TryFuncShape` in Go's
own format — `func(` inputs `)`, then nothing / ` T` / ` (T, U)` for zero, one and several results,
with a variadic tail written `...T` — and `HasGoName` answers `false` for it, arm for arm, which is
what keeps `Name()` and the descriptor's `TFlagNamed` agreeing with the string.

**The variadic tail is recognized by SHAPE, not by the delegate family's name.** The golib families
carry a name marker and the detection used to rely on it, but a declared `func(string, ...int)` used
as a method group in an `any` position acquires C#'s NATURAL delegate type instead, whose name carries
no marker — so it reported non-variadic and `In(1)` handed back the raw tail type, rendering
``func(string, Span`1)`` in the releases whose tail was a `Span<T>`. A `variadic<T>` parameter cannot
arise any other way in converted code (Go has no such type, and the converter emits one only for a
variadic tail), so testing for it subsumes the name test rather than widening it.
<!-- the shape test: src/core/golib/GoReflect.TypeLayout.cs:2135 `tail.GetGenericTypeDefinition() == typeof(variadic<>);` (wall E moved it from Span<>). -->

Every defined func type, with or without methods, is its own delegate and keeps its name: `%T`,
`Name()` and `String()` answer `main.F`, `"F"` and `"main.F"` for `type F func(string) error`. Until
2026-11-23 a defined methodless func type was rendered inline as its base delegate family, so it
reported the unnamed answer here ([struct-types.md](struct-types.md#every-defined-func-type-declares-its-own-delegate);
the `DefinedFuncTypeIdentity` behavioral test reads these answers against `go run`). Guarded by `ReflectBridgeClosure` (six unnamed shapes and one named,
against `go run`) and `GolibTests.GoReflectBridgeClosureTests`.

## `reflect.Value.Bytes`/`SetBytes` are defined over the element KIND, and they ALIAS

Go's `Bytes()` accepts any slice whose element kind is `Uint8` — `[]byte`, `[]renamedByte` where
`type renamedByte byte`, and a defined slice type over either — plus an addressable byte ARRAY, and it
reaches the storage by re-typing the slice HEADER. `SetBytes` assigns one back the same way. Neither
ever copies, and that is not an implementation detail: `Bytes()` is how a caller *writes into* a
reflected byte slice.

Two of the three slice shapes were already aliased (a raw `slice<byte>` is itself; a defined slice
type over plain byte answers through its `ISlice<byte>` view, which shares its backing). The third — a
DEFINED byte ELEMENT — had no route at all: `slice<renamedByte>` holds a `renamedByte[]` of one-field
wrapper structs, an unrelated instantiation with no conversion to `slice<byte>`, so the catch-all cast
threw `InvalidCastException` out of a core reflect API (`encoding/json`'s `TestSliceOfCustomByte` and
`TestEncodeRenamedByteSlice`; `fmt`'s `%x` of a `[]renamedUint8` and five siblings of one table-driven
test).

The route is `slice<T>.AliasOfElement`, a bridge primitive that re-spells a slice's element type while
carrying its window across unchanged, and its whole safety argument is the gate in front of it: the
two element types must be ONE representation under two Go names — **both value types, both free of
managed references, both exactly one byte wide** — asked of the managed types directly and never
inferred from the definition comment's text. Those are the same three facts the blessed
`ReinterpretAliasesStorage` gate asks of a pointee pair. Under them the two backing objects are
byte-for-byte the same shape and differ only in their method table, and every access golib makes
through a `slice<T>` addresses the data from the STATIC element type and the array's own length field
(`Span<T>`'s array constructor skips its covariance check outright for a value-typed `T`). What the
pun does not survive is a runtime type test on the array OBJECT — `Array.Copy`'s element check,
`backing is byte[]`, `backing.GetType()` — so nothing may reach one through the result, which is why
it is an internal primitive rather than a public conversion.

**`SetBytes` was worse than incomplete, and for a reason with nothing to do with named types.** Its
auto body is `*(*[]byte)(v.ptr) = x`, which converts to a store through
`(ж<slice<byte>>)(uintptr)(v.ptr)` — `v.ptr` is the Go data word this bridge never populates, so the
store went through a box over address 0 and landed nowhere, for EVERY byte slice including a plain
`[]byte`. Silently: `encoding/json`'s `literalStore` decodes base64 into a fresh buffer and hands it
over with exactly this call, so every `[]byte` field decoded as empty and `TestLargeByteSlice`
reported a 2000-byte round trip diverging at byte 0. It is hand-owned now and writes where every other
setter writes, through the addressable Value's aliased box.

A defined array type (`type hash [4]byte`) is a wrapper that makes its array on first use. `Bytes`, `Slice` and
`Slice3` therefore go through `arrayStorage`, which makes the array in the VARIABLE and hands back the `array<T>`
itself: made in the copy `Value.live` returns, it would be lost, and with it everything written through the slice.
(Guarded by the `ReflectDefinedArraySlices` behavioral test.)

## `reflect` copies an array value when it moves it into another slot

In Go an array is a value. `SetMapIndex`, `Send`, `Set`, a `Call` argument and `Interface()` each copy
the array they are given, so the source and the stored value never share memory afterwards. golib's
`array<T>`, and a struct holding one, are .NET structs over a shared `T[]` backing. Copying the struct
copies the reference to the backing, not the elements.

That difference was harmless until whole-array assignment began copying INTO the existing location
(`ж<T>.WriteBoxSlot`'s in-place arm for an `IGoValueAssign` pointee). Since then, a slot that reflect
hands out keeps its backing for life. A `Value` that came from `reflect.New(...).Elem()` therefore
gives away the backing it will keep using. `encoding/gob`'s `decodeMap` decodes each key and element into
one such pair of slots, stores them with `SetMapIndex`, and then clears them with `SetZero` for the
next entry. Every array stored in the map was cleared with them: `TestEndToEnd` decoded
`map[[2]string][2]*float64` elements as nil. `encoding/json` reuses a map element the same way
(`decode.go`, `mapElem`).

The transfer doors now copy an array-owning datum when the source `Value` is addressable
(`transferDatum` and `packInterfaceValue` in `value_impl.cs`). "Array-owning" means an `IArray` that
is not a slice, or a struct stamped `IGoValueClone`. A source that is not addressable already holds
its own copy and is passed through. golib's `map<K,V>` already cloned array keys on insert, so only
map values and the other doors were exposed.

**Allocation.** `Interface()` of an addressable array allocates once, as Go's does. `SetMapIndex`,
`Send`, `Set` and `Call` with an addressable array source allocate once more than Go, which copies
into the destination without a new allocation. golib's `AllocationCounter` sees the copy, so an
`AllocsPerRun` assert over such a call reads one higher than Go. No banked row moved at the cut
(`reflect`, `encoding/json`, `encoding/gob`).

Builtin `copy`, `append(s, t...)` and slice growth have the same sharing for a slice of arrays, and
are not covered here. Guarded by `ReflectArrayStoreCopies` (seven reflect arms, a gob round trip and a
json map of arrays, against `go run`).

## `new(T)` is Go's ZERO value — and for a container kind that means the NIL one

`p := new([]int)` in Go yields a pointer to the zero slice, which is **nil**; likewise
`new(map[K]V)` and `new(chan T)`. golib's container structs each declare a parameterless constructor
that ALLOCATES (`map<K,V>` makes its backing dictionary, `slice<T>` takes the empty array), and
`Activator.CreateInstance<T>` honors a declared parameterless constructor — so `new(T)` handed back a
pointer to a non-nil EMPTY container.

It went unnoticed because the two differ only under `== nil`: `len()` agrees at 0, a range over either
yields nothing, and `encoding/json` marshals them by the same branch. It surfaced where the two
zero-FABRICATION paths finally met. `reflect.Zero`/`New` build a zero through `GoReflect.ZeroValueOf`,
which has always answered the NIL container for these kinds, so

```go
reflect.DeepEqual(new([]any), reflect.New(typ).Interface())
```

compared a nil slice against an empty one and was false — and that comparison is the precondition
`encoding/json`'s whole `TestUnmarshal` table checks before every subtest, which is how one
constructor blocked forty-odd verdicts at once. `builtin.@new<T>` now takes `default(T)` for the
slice/map/chan kinds and keeps running the constructor for every other kind, because that is what
materializes a struct's fixed-size ARRAY fields from the initializers the converter emits into it. The
two rules are one classification now, asked of the same `KindOf`.

Since 2026-11-29 `@new<T>` boxes `GoZero<T>()` and runs no constructor through reflection. `GoZero`
answers the nil container and the reference zero for those kinds, and builds a struct whose constructor
builds something (a fixed array, a channel's direction stamp or chain) through the factory or the
construction hook go2cs-gen writes on it. golib's own `array<T>` and `@string` zeros are `default` now,
a null backing where the constructor allocated an empty one: both read as length 0 and compare equal,
and `NewZeroParityTests` pins each kind.

**Its other half is descriptor cargo.** A POINTER descriptor carries its POINTEE's array dims
unshifted — the rule `Elem()` already applies when it hands them down — but nothing populated it, so
`reflect.TypeOf(new([3]int)).Elem()` described a dimension-LESS array and `reflect.New` of it
allocated a zero-length one, giving the fresh value a different Type from the one it mirrors.
`abi.TypeOf` measures it now, through `GoReflect.PointeeArrayDims`.

## An `unsafe.Pointer` is compared BY ADDRESS, and a container's pointer names its STORAGE

Three separate identity rules meet in Go's own cycle detectors, and all three were wrong in the same
direction — too *fine*, so nothing ever compared equal to itself:

1. **`unsafe.Pointer`.** It is a `ж<uintptr>` whose VALUE is the address, and `ж<T>` compares and
   hashes a heap box by REFERENCE — right for every other pointer (the box IS the storage it names)
   and wrong for this one, which CARRIES an address while the converter mints a fresh box on every
   `uintptr → unsafe.Pointer` conversion. `ж<T>.Equals` is `virtual` for this single override, which
   makes `==`, `Equals` and a map-key lookup answer through one rule; an
   `operator ==(Pointer, Pointer)` would instead have made every existing
   `uintptr == unsafe.Pointer` comparison ambiguous (CS0034, measured in `runtime`'s `map.cs` and
   `mfinal.cs`).
2. **A MAP or SLICE reached through `reflect.Value.UnsafePointer`.** Go answers the STORAGE address —
   the hmap for a map, `&s[0]` for a slice — while the managed value is a HEADER STRUCT, freshly boxed
   on every read out of a slot, so two reads of one Go map tokened differently. The token now comes
   from the backing store (plus the window offset for a slice), which is the same root
   `deepValueEqual` keys its own cycle detection on, so the two walks cannot disagree about what "the
   same map" means.
3. **A struct field of INTERFACE type.** `go2cs-gen`'s memberwise `Equals` compared every member with
   C# `==`, which for an interface or `object` operand is reference identity where Go compares
   interface values by dynamic type and value. Since a struct's `Equals` is also what a map LOOKUP
   calls, such a struct could never be found under a key it had itself been stored under. Those
   members now route through `builtin.AreEqual`, the same relation the converter emits for a bare Go
   `==` between interface operands; `ж<T>`, named-pointer wrappers and delegates keep `==`, because
   pointer identity IS Go's pointer relation and a struct holding a func is not comparable in Go at
   all.

`encoding/json`'s encoder needs all three: it keys `e.ptrSeen` on `v.Interface()` for a pointer, on
`v.UnsafePointer()` for a map, and on `struct{ ptr any; len int }` for a slice. With any of them
answering by identity the lookup never matched an entry it had itself stored, no cycle was detected,
and `Marshal` of a self-referential value recursed until the process died — `0xc00000fd`, which is
uncatchable and takes every verdict the run had not yet produced with it. Go returns
`UnsupportedValueError: encountered a cycle`.

## A map ENTRY is a SLOT — its Value is typed by the map's ELEMENT type, never by what it holds

Every Value the bridge hands out of a container is *slot-derived*: a struct field, a slice element, an
array element, a func result and a `MapIndex` lookup all build their Value from the **declared** type
of the place the value sits (`makeTypedValue`), not from the object found there (`makeReflectValue`,
which is Go's rule only for `ValueOf` and interface `Elem`, where the type genuinely does come from the
value). The distinction is invisible until the slot holds nothing: a null read through the declared
type is a VALID nil Value of that type, while the same null read dynamically is the **invalid zero
Value** — a different thing entirely, and the one Go reserves for "this slot does not exist".

`deepValueEqual`'s map arm was the last read that skipped it. It walks the backing `Dictionary`
directly — it must, because golib keeps a nil KEY in a side slot no iterator can see — and it built
each entry's Value from the stored object. That is harmless while both sides spell nil the same way,
and the two sides do not:

```go
want := map[string]*Small{"19": {Tag: "tag19"}, "20": nil}  // literal: the entry physically holds C# null
json.Unmarshal(data, &got)                                  // decoded: the reflective write stores the canonical nil box
reflect.DeepEqual(got, want)                                // false — invalid Value vs valid nil pointer
```

Two spellings of one nil is not itself a defect: `packInterfaceValue` re-encodes a null pointer slot as
`ж<T>.NilBox` precisely so a typed nil survives being handed out as an interface, and the write path has
always stored that box. A type-blind READ is what makes them observably different — and in the same
stroke it makes a nil element compare EQUAL to a missing key, since both answer the invalid Value.
Typing the entry by `Elem()` of the map's own type collapses both: two nil elements meet at the kind's
nil rule (pointer — neither box is a real address; interface — `IsNil() == IsNil()`), a missing key
still fails on `Contains`, and a nil element still separates from a present non-nil one.

It is the whole of `encoding/json`'s last divergence. `TestUnmarshal` rows **#56–#63** decode into the
40-field `All` fixture and compare with one top-level `DeepEqual`; `Marshal` of both sides produced
**byte-identical** JSON, so nothing in the failure text pointed at a field. A field-by-field walk did:
`All.MapP` — `map[string]*Small{"19": …, "20": nil}` — reported false **at the map** while every element
compared equal beneath it, because that walk re-boxed each element through `Interface()` and so
re-entered the dynamic path on both sides. A container's verdict disagreeing with its own contents' is
the signature of a slot read that lost its type, and it is worth recognizing on sight: the same
discrepancy named the FUNC arm of this very function earlier (see *Manually-Converted Declarations*).

Guarded by `ReflectBridgeClosure`'s *map nil element* rows — a map built through `SetMapIndex` compared
against the same map written as a literal, both directions, plus the separations that must survive (a
nil element vs a different key, vs a present non-nil element) and the interface-valued flavour, where a
nil entry is the nil interface rather than a typed nil.

## A NaN map key is never equal to anything, itself included

BCL `Double.Equals` reports NaN equal to NaN, deliberately, so that a NaN stored in a collection can
be found again. Go applies `==` unchanged, so a NaN key is equal to nothing: `m[NaN] = 1` twice stores
TWO entries, and neither can ever be read back or deleted. `fmt`'s own `TestSprintf` reads the
difference out of `%v` of a map — `map[NaN:1]` against Go's `map[NaN:1 NaN:1]`.

`GoEqualityComparer.ForKeys` therefore supplies a per-representation, non-boxing comparer for the four
float representations, whose entire implementation is `==` — because C#'s float `==` IS the IEEE
relation Go's map applies. The hash is the type's own, except for a NaN, which gets a random one each
time, as in Go (`runtime.f64hash`). With one hash for every NaN, all of them shared a bucket and n
stores took time in n squared: Go's `test/maplinear.go`, which stores 30,000 and more, did not finish. Scoped to
the raw representations: a NAMED float type's wrapper, and a struct or array that CONTAINS a float,
still compare through their generated equality and inherit the BCL rule. No measured consumer reaches
those, and covering them would mean routing every struct-keyed map through the reflective relation.

## A COMPLEX constant expression must be FOLDED — .NET's mixed operators are not Go's arithmetic

The float sibling of this rule (see *Named Numeric Types and Constant Contexts*) folds a constant
expression only where a named untyped const forces it, on the stated ground that a pure-literal float
constant "computes exactly in C# double, so its readable operator form is kept". That ground does not
hold for COMPLEX, and the counter-example is ordinary: .NET's mixed real/complex operators are not
Go's constant arithmetic and are not even IEEE. `Complex.operator -(double, Complex)` computes the
imaginary part as `-right.Imaginary` rather than `left.Imaginary - right.Imaginary`, so

<!-- illustration: not converter output -->
```csharp
1230000D - 0D.i()      // imaginary -0
```

where Go — which folds the untyped expression in exact rational arithmetic, and an exact zero has no
sign — yields `+0`. `fmt`'s `TestSprintf` reads the sign back out: `%#12.5g` of `1230000 - 0i` printed
`-0.0000i` against Go's `+0.0000i`.

So the rule is stated the way Go states it: a complex-kind constant operator expression HAS an exact
value and is emitted as that value, through the same `exactComplexConstString` a complex const
DECLARATION already uses. Keyed on `constant.Complex` — go/constant normalizes a real-valued result to
an Int/Float kind, so a real-only expression in a complex context is left to the float and integer
folds above it. Deliberately no `/* <gofmt> */` annotation, unlike the float fold: the folded text
re-renders in the same `re + imi` shape `convBasicLit` already emits, so the common case (`3 + 4i` →
`3F + 4F.i()`) is byte-identical to the operator rendering it replaces, and only the cases where the
two genuinely disagree move.

## Realizing the runtime TIMER contract (`Sleep` / `newTimer` / `stopTimer` / `resetTimer`)

`time`'s four timer entry points have no Go body — they are `//go:linkname`'d into `runtime/time.go` — so the converter emits them as bodyless `partial`s that the [`PartialStubGenerator`](source-generators.md#source-generators) fills with `NotImplementedException`. A stub throw on a timer path is uniquely destructive: it lands on whichever goroutine touched the timer, and an unrecovered panic in *any* goroutine terminates the process, so every package that so much as called `time.Sleep` once was unreachable. `time_impl.cs` supplies the four bodies (the same supplemental-companion mechanism as `math_impl.cs` and the clock reads above it), and the model is a single `_impl.cs` region over golib's `GoTimer` service — no converter change.

**Service model: one heap, one thread — golib's `GoTimer`.** Go keeps every runtime timer in one kind of heap, whether `time.Sleep`, a `Timer`, a `Ticker` or an I/O deadline armed it. The managed model has one heap too: golib's `GoTimer`, served by one background thread, which `internal/poll`'s deadlines also use. Each real-clock timer owns one `GoTimer` (its `engine`), armed exactly while `when > 0`, and a `Sleep` arms its own thread's. One thread is sufficient *and* ordering-faithful for a specific reason: the only two callbacks package `time` ever installs are `sendTime` (a **non-blocking** channel send) and `goFunc` (which only starts a goroutine), so no timer callback can occupy the service thread and delay a later deadline, which is `GoTimer`'s contract. Callbacks run with the timer lock released, in deadline order. A `synctest` bubble's fake timers stay on the bubble's own heap, on the bubble's clock. Real timers and I/O deadlines share the one heap, so a deadline and a timer due at the same instant are ordered by it.<!-- history: until D3 (2026-10-19) time ran a second heap and service thread of its own beside GoTimer; internal/poll's deadlines moved onto GoTimer in D2. -->

**Precision: the same OS object Go uses.** `System.Threading.Timer` is *not* the mechanism, because its resolution is the Windows timer tick — measured at ~15 ms on Windows, which would make a 1 ms Go timer fire 15× late and let two timers less than a tick apart fire **out of order**. `GoTimer`'s service thread instead waits on a Windows high-resolution waitable timer (`CreateWaitableTimerExW` + `CREATE_WAITABLE_TIMER_HIGH_RESOLUTION`, golib's `GoHighResolutionTimer`), which is precisely what the Go runtime creates for its own sub-tick sleeps (`runtime/os_windows.go` `createHighResTimer`/`usleep`); a `Sleep` parks its thread on an event that thread's own `GoTimer` sets, so it inherits the same precision. The wait is driven off the same monotonic source `runtimeNano()` reads, so timer deadlines stay coherent with `Now()`/`Since`/`Sub`; a truncation in the 100 ns due-time unit can only wake early, and a firing that finds its deadline not yet reached is dropped and re-armed (`Sleep` re-arms until the clock has passed its deadline), preserving Go's "at least `d`" guarantee. Where no high-resolution timer exists — linux and darwin — `GoTimer` waits in libc `nanosleep` slices, which sleep to the microsecond where the managed waits count milliseconds. The interop is `[LibraryImport]` over `nint` and `ref long`, and the binding is where the migration to it cost the most: the source generator marshals no `SafeHandle` and guesses at no `bool`, so the handle's reference count is taken visibly in `Arm` and both `bool`s carry an explicit `UnmanagedType.Bool`. Before the timers moved onto `GoTimer` that binding lived in `time_impl.cs` and needed `/unsafe`, which `time`'s converted emission does not, so the file carried a [`[module: go.GoRequiresUnsafe]`](#a-hand-owned-file-can-declare-that-it-needs-unsafe) declaration; it now lives in golib, which is compiled unsafe anyway, and the declaration went with it. See [Syscall-boundary P/Invokes are source-generated](#every-pinvoke-is-source-generated).

**Hidden state keyed by BOX IDENTITY.** Go's `runtime.timeTimer` carries the timer state in fields *after* the two `time` can see — sleep.go's "extra fields after the channel, reserved for the runtime and inaccessible to users". The managed equivalent hangs a `runtimeTimer` record (`when`/`period`/`f`/`arg`/`gen`) off the `ж<Timer>` box's **reference identity** through a `ConditionalWeakTable`: `stopTimer`/`resetTimer` are always handed the very box `newTimer` returned. Weak-keyed, so an unreferenced `Timer` stays collectible (Go 1.23 recovers unreferenced timers) — while an *armed* timer's state is independently kept alive by `GoTimer`'s heap, which holds its engine and the engine its record, which is what makes a bare `time.After(d)`, whose `Timer` is dropped on the spot and only the channel kept, still fire.

**The Stop/Reset contract and the fire race.** Both report `when > 0` — Go's `timer.stop`/`timer.modify` compute `pending` exactly that way — so *pending* means armed and not yet fired, and `when` doubles as the arm marker (0 = stopped, or a one-shot that fired). Every change to `when` moves the timer's `GoTimer` to match — re-armed in place by a `Reset`, removed by a `Stop` — so a real timer is on the heap at most once (Go repositions its entry in place too). A `synctest` bubble's fake timers keep a generation counter instead: their heap entries carry the generation they were queued with, and a `Stop` or `Reset` cancels an already-queued fake firing **without** removing it (Go leaves the stale entry too, marked `timerModified`/`timerZombie`). One lock guards every timer field — Go's finer-grained per-timer + per-P scheme exists to scale across Ps — and `GoTimer`'s own heap lock is only ever taken inside it, so a `Stop`/`Reset` racing the firing callback can neither double-fire nor lose a re-arm: `GoTimer` may still run a callback it took off its heap just before the `Stop` or `Reset`, and that callback re-reads `when` under the lock and drops the firing when the arm it was for is gone (`when` 0) or queued again (`when` past the clock). A `Ticker` re-arms by **whole periods** past a late firing (`next = when + period*(1 + delay/period)`), which keeps the tick *phase* aligned to the original schedule instead of drifting; combined with `sendTime`'s non-blocking send onto the cap-1 channel, a receiver too slow to keep up therefore **loses** ticks rather than seeing them queue — Go's documented "adjust the time interval or drop ticks to make up for slow receivers".

**ONE firing per timer per pass — a firing reads the clock exactly once.** Each firing samples `now` once, under the timer lock, and decides and re-arms from that single value; `GoTimer`'s pass fixes its batch of due timers before any callback runs, and a timer is on its heap at most once, so a periodic re-arm waits for the next pass. A bubble's check samples its fake clock once and threads it through the whole drain. That is the invariant, not an optimization, and Go does the same for the same reason: the scheduler samples the clock in `timers.check` and hands it down through `timers.run(now)` to `timer.unlockAndRun(now)`, never re-reading it inside a pass. The consequence is a theorem rather than a heuristic — *within one service pass every timer fires at most once*. A one-shot leaves the heap with `when` cleared; a periodic timer is re-armed to `next = when + period*(1 + delay/period)` with `delay = now - when >= 0`, and writing `delay = q*period + r` for `0 <= r < period` gives `next = when + period*(1 + q) = now + (period - r)`, which `r < period` makes **strictly greater than `now`** — so the re-peek always takes the "not yet due" branch and the drain ends. It holds for every period, down to 1 ns. Re-reading the clock per iteration breaks the theorem (a real defect this model once had<!-- recorded r36, fixed r39 -->): the advanced `when` lands one nanosecond ahead, a freshly read `now` has already passed it, and the same ticker fires again — for as long as consecutive reads of the ~100 ns monotonic source keep advancing. The burst is invisible while nobody is receiving (the non-blocking send onto a cap-1 channel drops all but one) but `time`'s own `TestChan` *is* receiving: the two stale values an async ticker is allowed became three or more, and `noTick` reported "extra tick" in **all three** `asynctimerchan` modes — which the then-standing asynchronous-timer-channel divergence (now implemented, below), scoped to the sync mode, never explained. The invariant does not rate-limit: a pass fires each due timer once and then waits until the new head deadline, which for a fast ticker is already past, so the wait returns at once and the next pass fires it again — exactly as Go's scheduler calls `check` again with a fresh `now`. The bound is on re-firing *within* a pass, which is what "drop ticks to make up for slow receivers" means. Nor can it delay anything: `next` depends on `now` only through the non-decreasing floor `delay/period`, so one read can only make the re-arm deadline smaller or equal, and `GoTimer` computes each wait from a fresh clock — no timer can wake later than the per-iteration version would have woken it, and when `delay < period` (the common case) the deadline is identical either way. A timer coming due *during* a pass waits for the next one and that is not a delay either, because the head of the heap is the minimum `when` among armed timers, so the deadline is already past by the end of the pass and the next pass starts at once. Real timers match Go at the two places a single-batch drain does not. Each firing is decided in its own callback under the timer lock, as Go's `check` releases the timer-set lock around *each* callback and re-validates between them, so a `Stop` landing mid-pass cancels the firings after it; and a real timer has one heap entry, repositioned in place, as Go's does. A bubble's fake timers keep the older shape, and the fidelity claim should not be read past them: a bubble's check commits its whole batch under one lock hold and then runs it, and its heap keeps one entry per *arm*, reclaiming a dead entry only when it reaches the head; in synchronous mode the `seq` check restores the mid-pass cancellation for its chan timers. A standing constraint follows from the same arithmetic: at the instant a ticker is stopped or reset at most **two** of its ticks can exist — one buffered, one committed but not yet sent. In *synchronous* mode both are now revoked outright (the drain takes the first, the `seq` check the second — see the next entry), so the guarantee no longer rests on that count; in `asynctimerchan={1,2}` it still does, and two is exactly what `drainAsync` drains, so the margin there is zero and any later change that lets two ticks for one timer be committed before their callbacks run re-breaks `noTick` in those modes without touching `time_impl.cs`.

**`tick.cs` is hand-owned, and revertibly so.** Go builds a `Ticker` by reinterpreting the `*Timer` the runtime returned — `(*Ticker)(unsafe.Pointer(newTimer(…)))`, plus the mirror-image casts in `Ticker.Stop`/`Reset` — because "Ticker and Timer have the same layout". Converted literally those three reinterprets **compile but cannot work**: each is a managed-box `uintptr` round-trip whose address escapes its `fixed` pin, and nothing references the `ж<Timer>` `newTimer` produced, so the ticker's storage is collected at the next GC (the retained-pointer worst case of a corpus-wide hazard)<!-- docs/phase4/FINDING-managed-box-uintptr-lifetime.md (internal record) -->. Pinning is not available either — `Ticker` holds a `channel<Time>`, a managed reference, and `GCHandle.Alloc(…, Pinned)` rejects a type containing references — so the raw-address model has no sound form here. The file (marked `[module: go.GoManualConversion]`, whole-file) builds the `Ticker` directly and addresses its timer by box identity, which is the standing managed-referent rule at the top of this section; every doc comment and the struct declaration are the converted output verbatim, and the file should be **deleted** in favor of its `tick.cs.auto` sibling the moment a general managed-reinterpret capability lands.

**Synchronous timer channels — the property, and the two mechanisms that keep it (#37196).** Go 1.23 made a chan-based `Timer`/`Ticker` channel *synchronous*, and the name describes a guarantee rather than a plumbing change: the channel is still created as `make(chan Time, 1)` — a tick can be produced with nobody receiving — and what changed is that its owner may take a tick **back**. The whole proposal is one sentence: *a `Stop` or `Reset` prevents any tick generated before the call from being received after it.* Equivalently, every value a receive on `t.C` observes was committed **after** the most recent `Stop`/`Reset`, so there are no stale values and the pre-1.23 "drain `t.C` when `Stop` returned false" idiom is unnecessary. Two consequences are directly observable: `Stop`/`Reset` report `pending == true` when they **revoke** an unreceived tick, not only when the timer was still armed; and `len(t.C)`/`cap(t.C)` are **0**, because a buffered value the next `Stop` may confiscate must not be advertised.

The guarantee needs three mechanisms — two of Go's, at the same two layers, plus one this model needs because it fires eagerly where Go fires lazily. **(1) Send lock + sequence, in `time_impl.cs`** — Go's `timer.sendLock`/`timer.seq`. A firing is decided under the heap lock but must be delivered with it released, so a `Stop`/`Reset` can land in between; the service pass therefore only *offers* a tick. It captures `seq` when it commits the firing (exactly where Go's `unlockAndRun` copies `t.seq` under `t.mu`), then takes that timer's `sendLock` and re-checks — a mismatch means a `Stop`/`Reset` intervened and the offer is **abandoned** (Go expresses the same thing by replacing `f` with a no-op). `Stop`/`Reset` bump `seq` while holding `sendLock`, so every offer is wholly before them or wholly after; it cannot straddle. `seq` is deliberately *not* the heap generation `gen`: `gen` is bumped by a firing as well, which is what makes it the heap's liveness token, and a delivery check has to survive its own firing. **(2) Buffer drain, in golib** — `channel<T>.DrainBuffer()`, Go's `runtime.timerchandrain`: the `seq` check stops offers not yet sent, and a tick *already in the buffer* is revoked by emptying it. Both `Stop` and `Reset` drain, and either reports `pending` true when it discarded something. **(3) The `offered` flag, with no Go counterpart.** Mechanisms 1 and 2 revoke correctly but cannot between them *answer* correctly: in the very window mechanism 1 exists to cover, the tick is in neither place a `Stop` looks — `when` is already 0 and the buffer is still empty — so `Stop` would revoke the tick and then report that there had been none. Go never reaches that state, because a sync-mode chan timer nobody is receiving from is not in a heap at all (`timer.needsAdd` requires `t.blocked > 0`) and therefore never fires; eager firing is what opens the window, so eager firing is what has to close it. `offered` is set under the heap lock where the firing is committed, cleared under `sendLock` where it resolves, and read by `Stop`/`Reset`, which hold both. Together the three cover every place a tick can be: scheduled, committed-but-unsent, or buffered. A tick handed **directly** to a parked receiver is none of them — but that receive already committed, and it committed while the sender held `sendLock`, hence strictly before the `Stop` waiting on that lock could return; the guarantee is about ticks received *after* the call, so a direct hand-off falls inside it rather than being an exception.

The channel side is a general hook, not a `time` special case: golib gains `IChannelTimer` (Go's `hchan.timer`), a channel installs its owner with `AttachTimer` before the timer is armed, and `channel<T>.Capacity`/`Length` return 0 while the owner answers `HidesBuffer` — asked **live**, because `GODEBUG=asynctimerchan` selects the model at every observation, exactly as `runtime.chanlen`/`chancap` re-read the setting. `IsUnbuffered` deliberately still reports the *physical* shape (a timer channel's send does not rendezvous), since Go exposes only `cap()`.

Two places are deliberately **not** Go. Upstream `Stop` drains after releasing `sendLock` and `Reset` drains before releasing it; this holds `sendLock` across the drain in **both**, because Go can afford the looser order only thanks to lazy heaping (a sync-mode chan timer is in a heap only while a receiver is blocked on it, so nothing can produce a tick between `Stop`'s unlock and its drain) and this model's service thread is always live and always eager — a `Reset` racing another goroutine's `Stop` could otherwise have its fresh tick drained by the `Stop`. And Go fires a sync-mode chan timer **lazily** (`runtime.maybeRunChan`, at receive time) where this fires eagerly from the service heap; that is what mechanism 3 exists for, and *with* it `Stop`'s answer is the same either way — but eager firing still costs Go 1.23's early GC of unreferenced timers, since an armed timer stays reachable from the service heap. `GODEBUG=asynctimerchan` selects the model as upstream: `0` (default) synchronous, `1` pre-1.23 asynchronous (package `time`'s own `syncTimer` withholds the channel, so none is ever registered), `2` asynchronous semantics over a registered channel — and modes 1 and 2 run the pre-existing model unchanged, every branch being gated on the live setting. Measured on `time`'s own `TestChan`: all six subtests (`asynctimerchan={0,1,2}` × Timer/Ticker) pass, where before only `{1,2}` did. Guarded end-to-end by the `SyncTimerChannel` behavioral project, whose stdout is byte-compared against `go run`: `Stop`/`Reset` `pending` after a fire, no stale tick, `len`/`cap` 0, `AfterFunc` untouched, and three things a single-shot test cannot see: 200 `Reset`-to-imminent timers that must still deliver (the counter-property that keeps the drain honest), 600 ticker `Stop`/`Reset`-vs-firing races that must revoke exactly nothing, and two 600-timer batches armed against ONE absolute deadline and stopped/reset at that instant, every one of which must report `pending`. The last is what exposed mechanism 3's absence, and it only samples the window because the batch and the caller's sleep share a deadline — give each timer its own relative duration and the caller wakes milliseconds after the last tick has already landed, so the window is never entered and a broken implementation passes.

**Reach.** Timers gate many stdlib suites. `encoding/base64`'s `TestDecoderIssue3577` and four of `internal/singleflight`'s five tests flip to passing on this alone; `singleflight`'s fifth needs 1000 *simultaneously parked* goroutines, which was the separately-documented cooperative-scheduler limitation in golib's `goǃ` (a goroutine was a ThreadPool work item and held its thread while parked, so the 256-thread floor bounded how many could be parked at once), not a timer issue. A goroutine now runs on a thread of its own, reused across goroutines by golib's `GoroutineThreadPool`, which removes that bound (`src/core/golib/runtime/GoroutineThreadPool.cs`).<!-- design: docs/phase4/DESIGN-cooperative-scheduler.md (internal record) -->

## The runtime's PROCESS-CONTROL surface: implement the CONTRACT, never the mechanism

`runtime`'s public control API — `GC`, `GOMAXPROCS`, `SetDefaultGOMAXPROCS`, `Gosched`, `Stack`, `ReadMemStats`,
`LockOSThread`/`UnlockOSThread` — converts faithfully and **compiles**, then dies on its first call.
Each body drives machinery that has no managed counterpart: `GC()` → `gcStart` → `acquirem` →
`getg()`; `GOMAXPROCS(n)` → `stopTheWorldGC` → `semacquire` → `getg()`; `Gosched()` →
`mcall(gosched_m)`. `getg` and `mcall` are Go **compiler intrinsics** — a register read and a stack
switch — so the [`PartialStubGenerator`](source-generators.md#source-generators) filled them with a throw (`getg`
is realized; see *Two assembly primitives* below), and the throw landed wherever the caller ran. On a
goroutine (a managed thread) that is an unhandled exception and
**terminates the process**: sync's suite lost 28 of its 51 tests to one such throw.

The rule is the one sync's `Mutex`/`notifyList` established: **where a Go mechanism has no managed
counterpart but its public contract does, reimplement the CONTRACT at the API boundary and never
emulate the mechanism.** Synthesizing a plausible `g`/`m` so the converted scheduler can walk it buys
nothing — the code underneath still wants a real run queue, a real heap and real stacks. The eight
declarations above are dropped from emission by the type-level registry
(`manualConversionFuncs["runtime"]`) and answered in a hand-owned `runtime/managed_impl.cs`;
everything below them stays auto-converted and simply becomes unreachable.

| Go API | Managed realization | Divergence |
|---|---|---|
| `Gosched()` | `Thread.Yield()` by default; under async twins, a park: the goroutine gives its pool thread to another | none — same "offer the rest of the slice, then continue" contract |
| `GOMAXPROCS(n)` | remembered value; `n < 1` queries. It starts as Go's `schedinit` starts it: the `GOMAXPROCS` environment variable when it parses as a positive number (which marks the setting custom), and otherwise Go's default for `NumCPU`. `NumCPU` is `getCPUCount()`, the CPUs the operating system lets the process run on, read once at start-up as `osinit` reads it. Neither reads `DOTNET_PROCESSOR_COUNT` or .NET's `Environment.ProcessorCount`: a converted program answers as the Go program does on the same machine, and `GOMAXPROCS` is the cap it honours (.NET still sizes its own thread pool by `DOTNET_PROCESSOR_COUNT`) | with the default threads, does **not** cap parallelism — the CLR schedules goroutine threads; with async twins and `GO2CS_MN=1` it sets how many goroutines run at once, as in Go ([Async twins](../AsyncTwins.md)). The universal save/restore idiom `defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(n))` is exactly right |
| `SetDefaultGOMAXPROCS()` | Go's body over the remembered value: it sets `defaultGOMAXPROCS(0)`, the CPUs the process may run on, which on linux is lowered to the cgroup's CPU limit (rounded up, at least 2; the cgroup is opened at start-up, after `parsedebugvars`, as `schedinit`'s `defaultGOMAXPROCSInit` does). `GOMAXPROCS(n)` marks the setting custom, as Go's does, and this clears the mark | none in the value. Go's automatic update runs as Go's does: the managed sysmon tick re-reads `defaultGOMAXPROCS(0)` at most once a second while the setting is not custom, and a changed value is set with the world stopped, so the process follows a change of its CPU affinity or its cgroup's CPU limit (`GODEBUG=updatemaxprocs=0` turns it off; `GOMAXPROCS(n)` waits for a read in flight, and always wins). One difference in cost: Go's sysmon parks while every P is idle, so an idle Go program runs no check, while the managed tick keeps checking, about 0.1 ms of CPU a second once warm on a linux box (2026-11-18). The converted body set `newprocs` for a `startTheWorldWithSema` that never runs, so before 2026-11-17 the call changed nothing, and before 2026-11-18 the value followed a change only when the program called this |
| `GC()` | blocking compacting collect → `WaitForPendingFinalizers` → collect → **`GcPauseRecorder.Drain()`** | none observable; the second pass reclaims what finalizers released, which is the state a completed Go cycle leaves. The drain is what makes `NumGC` current on return |
| `Stack(buf, all)` | a Go-shaped traceback rendered from the managed stack into `buf`; `all` enumerates every live goroutine | see *`runtime.Stack` renders a GO-shaped traceback* and *`runtime.Stack(all: true)`* below |
| `ReadMemStats(m)` | `GC.GetTotalMemory`/`GetTotalAllocatedBytes` + one `GcPauseRecorder` snapshot | allocator-internal fields (`Mallocs`/`Frees`/`HeapObjects`/`BySize`) and `GCCPUFraction` stay **zero** rather than invented; the pause history, `LastGC`, `PauseTotalNs`, `NumGC`, `NumForcedGC` and `HeapReleased` are **real** (see below). `runtime/metrics.Read` reports the same reading |
| `LockOSThread`/`UnlockOSThread` | Go's bodies: a lock count, the nesting overflow panic, and a goroutine that exits locked retires its thread | with the default threads a goroutine already *is* a managed thread, so the pin itself holds unconditionally; under async twins a locked goroutine also takes its thread out of the shared pool until it unlocks |

`Stack` had one divergence that looked like a bug: Go keeps the panicking frames alive until the
panic completes, so `debug.Stack()` called from a deferred function *during* a panic shows the
panicking stack, while a CLR exception pops those frames before the `finally` that runs the defers
(sync's `TestOnceFuncPanicTraceback`). golib now snapshots the panic's origin and `Stack` puts its frames
back where Go has them — see *`runtime.Stack` renders a GO-shaped traceback* below.

**`runtime/debug`'s knobs are the same rule one package over.** `runtime/debug/stubs.go` declares
`setGCPercent`/`setMemoryLimit`/`setMaxStack`/`setMaxThreads`/`setPanicOnFault`/`readGCStats`/
`freeOSMemory` with no body ("Implemented in package runtime"), bound by the Go linker to a runtime
function carrying the matching `//go:linkname … runtime/debug.<name>` **PUSH**. go2cs has no
cross-assembly linker, so each became a throwing stub — `debug.SetGCPercent`, the first line of
sync's `TestPool`. Forwarding to the converted runtime bodies would not help (they take the mheap
lock on the system stack and wait on a mark cycle), so `runtime/debug/stubs_impl.cs` answers the
contracts: the tuning knobs keep Go's documented GET/SET semantics (remember, return the previous
value, negative = query where Go says so) and have no effect on collection; `freeOSMemory` is a real
compacting collect; `setPanicOnFault` is `[ThreadStatic]` because it is per-goroutine in Go;
`readGCStats` reports a **real** per-pause history in the exact packed layout `ReadGCStats` unpacks.
`WriteHeapDump`/`SetTraceback`/`runtime_setCrashFD` are inert, matching a binary built without
heap-dump support. `modinfo` returns the program's build info, composed by golib's `GoModInfoAttribute` from
the module lines the converter stamps on a `main` project (or a test host registers when it starts) and the
build settings the program knows, so `ReadBuildInfo` reports it as Go's does
([summary](../ConversionStrategies.md#package-conversion)).
<!-- src/core/golib/GoModInfoAttribute.cs:111 `public static @string Compose(string goos, string goarch, bool cgoEnabled)`;
     the converter's stamp: src/go2cs/buildInfoStamp.go:41 `func programModInfo(importPath, modulePath string, dependencies []thirdPartyModule, sums map[string]string) string {`. -->

**Two of those knobs forward to runtime.**<!-- moved back to runtime 2026-09-28 (M1) --> `setGCPercent` and
`setMemoryLimit` forward to runtime's own bodies through two public crossings
(`SetGCPercentManaged`, `SetMemoryLimitManaged`). Once `systemstack` was `fn()` and the heap lock
managed, those bodies run as written; `gcWaitOnMark` returns at once with no mark phase. So GOGC and
GOMEMLIMIT have Go's one home, `gcController`, and `runtime/metrics`' `/gc/gogc:percent` and
`/gc/gomemlimit:bytes` read the values the knobs set. `gcController` starts from the environment as
Go's `gcinit` does: `goenvs_impl.cs`'s module initializer, schedinit's slot, fills `envs` and then
runs `gcinitController`, in Go's order and in one initializer, because C# does not order two. The
knobs still have no effect on the CLR's collection.

**Two assembly primitives DO have exact managed forms** (`runtime/stubs_impl.cs`).
`systemstack(fn)` is `fn()` — Go's own contract already says that a caller already on a system stack
"calls fn directly and returns", and in the managed model there is one stack per goroutine and no g0
to switch to, so that is the only branch. `procyield(n)` spins through `procyieldAsm`, which is
`Thread.SpinWait((int)n)` (Go 1.26 gave `procyield` a Go body over that assembly half). `getg()` is
realized too, as a thread-static g/m pair minted per goroutine with every field it cannot honor left
zero (no P, no g0, no stack bounds), so a reader that needs those still dies one frame later rather than
operating on a fabricated descriptor. `mcall` and the rest of `runtime/stubs.go`'s scheduler primitives
deliberately keep throwing: a loud, locatable failure beats a fake.

**`runtime.breakpoint` traps the way Go's does** (`runtime/stubs_impl.cs`). Go's body is one trap
instruction. With a debugger attached the debugger takes it and the program resumes, so the managed
body is `Debugger.Break()` in that case. With none, Go's trap is fatal: the runtime writes a report and
exits 2. The managed body writes the report's first line, measured with go1.24.13 and re-checked on linux/amd64 with
go1.26.10 (`SIGTRAP: trace
trap` on linux and darwin; `fatal error: fault` on windows, where the trap is a Go exception that `sigpanic` has no case for), and exits 2. The PC, register and
traceback lines that follow in Go's report are machine addresses with no managed counterpart, so they are
not reproduced. Guarded by the `Phase5Breakpoint` behavioral test, which compares exit status, stdout and
the first stderr line against `go run` on each OS.

**`internal/coverage/cfile.getCovCounterList` returns Go's coverage-off value** (`emit_impl.cs`).
runtime pushes it (`runtime/covercounter.go`) with a body that walks every module's linker-placed counter
section, starting from an empty, non-nil slice. A converted program is never built with `-cover`, so
Go's walk returns that empty slice, and the companion returns the same. The push stays out of
`linknamePushTargets`, which already records that the section walk is not something the managed model
runs. `runtime/coverage.ClearCounters` therefore returns Go's `program not built with -cover`, and the
other four `runtime/coverage` functions keep returning their own errors before they would reach it.
Guarded by the `Phase5CoverageAPIs` behavioral test (all five functions, output-compared).

**`internal/runtime/atomic` is the native half of that split and gets a real conversion, not a
stub** (`atomic_impl.cs`). Its ~40 declarations are all `.s` files, but they are plain memory atomics
over native scalars, and the CLR has an exact equivalent: `Xadd*`→`Interlocked.Add` (both return the
NEW value), `Xchg*`→`Interlocked.Exchange` and `And32`/`Or32`/`And64`/`Or64`→`Interlocked.And`/`Or`
(all return the OLD value), `Cas*`→`CompareExchange`, `Store*`/`StoreRel*`→`Volatile.Write` (a
release store in both models). The 8-bit family is lock-free too: `Xchg8` is the byte
`Interlocked.Exchange` and `And8`/`Or8` are byte `CompareExchange` loops, because the CLR has no
byte-width `Interlocked.And`/`Or`. Every 8-bit op, `Store8` included, must be atomic with respect to
every other on one byte; an `And8`/`Or8` taken under a latch beside a lock-free `Store8` is not, since
a `Store8` landing between the latched read and its write-back is overwritten (guarded by GolibTests'
`AtomicByteStoreRaceTests`). One family has no intrinsic and takes a latch instead: the
`unsafe.Pointer` family (`Casp1`/`StorepNoWB`/`storePointer`/`casPointer` — golib models
`unsafe.Pointer` as a class wrapping a `uintptr`, so a CAS must compare the wrapped NUMBER and swap the
REFERENCE, which no single intrinsic expresses); `Xadduintptr`/`Anduintptr`/`Oruintptr` ride a CAS loop because `Interlocked`
offers `Exchange`/`CompareExchange` for `nuint` but not `Add`/`And`/`Or`. Leaving this package
stubbed poisons everything built on it — `runtime.SetMutexProfileFraction`, an otherwise perfectly
faithful conversion, died on `Store64` (sync's `TestMutex`).

**`unsafe.Pointer(uintptr(0))` must compare equal to `nil`.** The converter bridges every
`unsafe.Pointer`-valued call through `uintptr`, because `unsafe` lives in its own assembly and can
carry no implicit conversion on the core pointer class. golib's round-trip therefore has to preserve
nil in *both* directions, and it did not: `Pointer(uintptr)` produced a non-nil box wrapping 0, and
`(uintptr)ptr` dereferenced a nil-constructed box instead of yielding 0. The symptom was silent and
far away — sync's `poolDequeue` reads each ring slot's `typ` word to decide whether it is free, every
empty slot came back "occupied", `pushHead` returned false forever and `TestPoolDequeue`/
`TestPoolChain` spun. `unsafe.cs` now marks the zero address nil (a protected `ж<T>(value, isNull)`
constructor holds the address *and* the nil flag) and tolerates a nil box on the way out.

**`runtime.Goexit` unwinds the goroutine with a `GoexitException`, and every one of Go's three
properties falls out of machinery that already existed.** Go specifies that Goexit ends the calling
goroutine only: its deferred calls all run, `recover()` inside them returns **nil** (a Goexit is not a
panic, and a defer cannot cancel it), and other goroutines are untouched. The managed form is a golib
`GoexitException` that is deliberately **not** a `PanicException` — `recover()`'s implementation keys
on `PanicException` (the frame's `GoFrame.IsPanic` filter, via `RuntimeErrorPanic.TryAsPanic`), so it
is blind to this type BY CONSTRUCTION and the recover path needs **zero** special handling. The defers
still run because `GoFrame.Run()` sits in a `finally`, draining the defer list during the unwind
exactly as it does for a panic, across frames. Every `go` statement dispatches through one **goroutine root**
(`golib.Goroutine.Start` → `Run`, the single site every `builtin.goǃ` arity overload funnels into),
which catches `GoexitException` and ends that thread silently; a `PanicException` reaching the same
point is deliberately NOT caught and keeps its Go-faithful fatal path (stderr report, exit 2 — guarded
by the `GoroutinePanicExitCode` behavioral test). `runtime.Goexit`'s body is hand-owned in the runtime
package's `managed_impl.cs` (`manualConversionFuncs`), since the converted body drives Go's own
`_panic` record and stack unwinder (`getcallerpc`/`nextDefer`/`goexit1` — all assembly). Guarded by
the `GoexitDefers` behavioral test (defers run across frames, `recover()` sees nil, other goroutines
still run, main continues) and by sync's `TestOnceFuncGoexit`, which this unblocked.

**Goexit from the MAIN goroutine is decided at the call, not statically.** There, Go ends `main` without
returning while the *program continues* running its other goroutines, and dies with `fatal error: no
goroutines (main called runtime.Goexit) - deadlock!` once none can run (or "all goroutines are asleep" when the
ones left are blocked). Which goroutine runs a function is not statically decidable, so the hand-owned
`runtime.Goexit` asks the registry (`Goroutine.Current is { IsMain: true }`) and throws a `GoexitException` marked
`FromMain`. Main has no goroutine root, and an exception nothing catches runs no `finally`, so every deferring frame
catches that exception: `GoFrame.IsPanic` answers it with an internal marker `recover()` cannot read, the frame's
`Run` runs its deferred calls and throws a fresh from-main Goexit from its `finally`. Past the outermost deferring
frame, golib's backstop parks the main thread (`MainGoexit.Park`) until no other goroutine is left, and a deadlock
among the goroutines left is reported, since the dead-program check counts an exited main as blocked.<!-- design: docs/DESIGN-goexit-main.md (internal record) -->
The test host catches it around `TestMain` and parks the same way. Guarded by the
`GoexitFromMain` behavioral test (six arms against `go run`) and GolibTests `MainGoexitTests`. Consequently
`unsupportedRuntimeCapabilities` (`testConversion.go`) no longer lists the `Goexit`-from-main capability: the mechanism remains — a test
whose transitive closure reaches a listed symbol converts as `unsupported`, disclosed by name, the
same gate an unsupported `testing.*` member uses — with `TestUnsupportedRuntimeCapabilityGate` as its
positive control so an empty list cannot masquerade as a working lookup. Add an entry only for
something *provably* unavailable, never merely unimplemented, and scan every validated package for the
symbol first: gating one **removes** tests from a validated package's test run, the mirror of the widening
trap.

**`-test-timeout` is the PACKAGE deadline, and it reaches both sides.** The flag used to bound only the
child *process*, leaving `go test` and the converted host each on its own **10-minute** default — so no
value of it could let a slower-than-Go suite finish. `hash/maphash` self-terminated at the 10-minute default
under `-test-timeout 40m`, reporting its still-running `TestSmhasherAvalanche` as an empty verdict that
reads exactly like a real failure (the very "slow ≠ hung" trap, one layer below where it was known).
The compare/run actions now pass the flag through as `go test -timeout` **and** the host's own
`-timeout`, and kill the child one minute later (`testChildTimeoutGrace`) purely as a safety net — the
in-process deadline must fire first, because it is the side that writes results. Threading it also
exposed that the host's duration parser accepted only a *single* unit, rejecting `time.Duration`'s own
`String()` output (`30m0s` → "invalid Go-style duration", exit 2 before a test ran); it now parses Go's
real grammar, a sequence of decimal-and-unit pairs over ns/us/µs/ms/s/m/h, so `1h30m` works as it does
for `go test`. maphash's C# suite takes minutes where Go's takes seconds, a performance gap, recorded as
such, not a correctness one.<!-- about 15 min against 7.6 s; platform not recorded -->

**The test host treats an escaping `GoexitException` as Go's `tRunner` does**, and each test's
dedicated thread is marked a goroutine (`Goroutine.Enter`) because in Go a test body IS one. Go's
`FailNow` is *specified* as "mark failed, then `runtime.Goexit`", so a Goexit escaping a test body
means the test ended without completing — Go reports `errNilPanicOrGoexit` ("test executed panic(nil)
or runtime.Goexit") against that test. The host logs exactly that text and fails the one test, where
Go additionally panics the whole binary; keeping the run alive leaves the rest of the package
measurable. This is also the path `testing.T.FailNow` fidelity will take.

**An unhandled NON-panic exception on a goroutine fails ONE test instead of killing the host — and
that containment is TEST-HOST-ONLY.** A converted program keeps Go's fidelity (an unhandled failure in
a goroutine is process death), which is golib's default: nothing contains it and it reaches the
AppDomain backstop. A host that runs many independent Go programs in one process is different — the
crash discarded every result not yet written and blanked the tail of the package, so one defect read as
a mass infrastructure wall. `Goroutine.ContainUnhandledExceptions(policy)` lets such a host install a
containment policy, which golib consults through an exception **filter** (never a catch-and-rethrow, so
the uncontained path is bit-for-bit the old behavior — unhandled, stack intact, intervening `finally`
blocks unrun). A panic is never offered to a policy. The host attributes the failure to the right test
with an `AsyncLocal` set on the test thread: it flows with the `ExecutionContext` golib captures when a goroutine
starts and runs the goroutine under (`GoroutineThreadPool` restores the creator's context on the reused thread), so
the attribution survives goroutines spawning goroutines. If the crashed goroutine was the one that would
have unblocked its test, that test now waits for the package timeout — which still writes every result
gathered so far, where the crash wrote none.

**A PANIC on a goroutine still kills the host — but it does not take the run's evidence with it.**
Containment stops at panics deliberately (above), so the fatal path stays: golib's<!-- history: 2026-08-14 -->
backstop writes Go's crash report and exits 2. For a converted PROGRAM that is right and complete —
it is Go's own report ([An unrecovered panic crashes the process Go-style](defer-panic-recover.md#an-unrecovered-panic-crashes-the-process-go-style-report-on-stderr-exit-code-2)). For a host it was the hardest possible diagnostic: no test name, and
every verdict already gathered discarded unwritten. `net/rpc/jsonrpc` is the case that made it
concrete — a `reflect`-allocated `[1]int` reply panicked on an rpc goroutine, the host died, and the
package recorded **0** verdicts where it had been recording 6, so a strictly BETTER corpus read as a
worse one and the one real failure read as three.

`Goroutine.ObserveUnhandledPanic(observer)` is the other half of the containment pair, and it
contains nothing: the observer runs from an exception filter that **always declines**, so the panic
still reaches the backstop with its stack intact and the intervening `finally` blocks unrun —
byte-identical to an unobserved run, which is what keeps Go's fidelity and the differential oracle's
view of it. What the filter buys is the moment BEFORE the unwind. The test host uses it to attribute
the panic to the test whose goroutine it was (the same `AsyncLocal`), report that test's terminal
`fail` carrying the full traceback (`PanicException.StackTrace`, which prefers the panic's ORIGIN over
the frames it unwound through), and flush the result and JUnit files. A goroutine panic now costs the
TAIL of a run rather than all of it — which is also what `go test` shows, since a Go binary that dies
this way has already streamed the verdicts it reached. Guard:
`GolibTests/GoroutineRootPanicTests`, over the root's whole policy — a panic observed and still
escaping, its fault site surviving, a mapped runtime-error panic, a non-panic exception still going to
containment and not to the observer, and `Goexit` reaching neither.

**The unhandled-exception backstop prints the whole exception chain for a NON-panic failure.** A real
panic keeps Go's report shape (`panic: <value>`, Go's panic chain when one panic replaced another, and the
`goroutine N [running]:` traceback, on stderr, exit 2). Anything else is a *defect to
diagnose*, and `ex.Message` alone threw the evidence away: a `TypeInitializationException`'s own
message merely names the type and says "see inner exception", so the actual fault and its stack were
lost (a whole `gob` run's real cause was invisible this way). The backstop now writes `ex.ToString()`
for the non-panic case, carrying the full inner-exception chain and stacks.

## Stop-the-world: the CONTRACT model, and the regions that run without Ps

Go's `stopTheWorld` takes `worldsema` and then stops every P (preempt them all, retake those in
syscalls, wait for `sched.stopwait`); `startTheWorld` restarts them, and the pair records the pause
into `sched`'s four `/sched/pauses` histograms. A dozen runtime entry points stop the world: `GC`,
`GOMAXPROCS`, `ReadMemStats`, `Stack(all)`, `GoroutineProfile`, `debug.WriteHeapDump`,
`trace.Start`, `syscall.AllThreadsSyscall`, and the test exports behind `ReadMemStatsSlow`,
`ReadMetricsSlow`, `CountPagesInUse` and the debug log. There are no Ps here (`m.p` is nil by
construction), so the converted stop died on its first P while holding `worldsema`, and every later
caller parked on the leaked permit.

go2cs uses the **contract model plus managed region bodies**.<!-- owner ruling, 2026-09-28 --> `stopTheWorld` takes
`worldsema` and records a stopping sample; `startTheWorld` records the total sample and releases
`worldsema` with handoff. **Other goroutines are NOT suspended** — the CLR cannot do that safely, and a
real goroutine barrier would be too invasive — so a caller that reads state it expects the world to
hold still reads it live. What the pair keeps is Go's mutual exclusion among stoppers and Go's pause
accounting, which is what `TestSchedPauseMetrics` measures. The stop itself is the acquisition, so the
stopping time is what taking `worldsema` took, and `stoppingCPUTime` is 0. The samples are recorded
through cells boxed once per histogram, so `ReadMemStats` stays allocation-free.

Every stopped-world region the runtime reaches is either **managed** or **refuses by name BEFORE the
world is stopped** — never inside it:

| Region | Realization |
|---|---|
| `flushallmcaches` | a no-op: there are no Ps, so no mcaches to flush |
| the debug log (`dlogImpl`, `printDebugLogImpl`, `printDebugLogPC`) | managed memory in place of `sysAllocOS` reinterprets; the prepend-only logger list is a CAS on its reference slot; a PC is symbolized through the caller records `runtime.Caller` and `FuncForPC` read (`runtime/debuglog_impl.cs`) |
| `readMetricsLocked` | a REVERSED crossing: its caller hands it the raw address of a `[]runtime/metrics.Sample`, a type runtime cannot name, so `runtime/metrics` registers the piece it lacks at module initialization and the values land in the caller's own samples |
| `GoroutineProfile` | the COUNT path is kept, pair and all (`(n, false)` when the slice is too short); the FILL path needs every goroutine's stack and refuses by name before any semaphore |
| `debug.WriteHeapDump` | the pair and a well-formed **minimal** dump: the header, the params record, the EOF tag, and no objects (below) |
| `syscall.AllThreadsSyscall` (linux) | refused before the world: there are no Ms to signal, so a successful stop would run the call on one thread and report success |
| `trace.Start` | golib's managed execution tracer starts inside the pair on every target (`runtime/trace_impl.cs`, flat); a start refused because a trace is running is refused before the world, as Go's is |

**The heap dump is truthful and empty rather than invented.** Go's dump walks its own heap arenas,
spans and goroutine stacks; the managed model has none of them, since the CLR owns the heap. The
params record says what this host can say: pointer byte order and size, no Go arena (`0, 0`),
`GOARCH`, the Go release the corpus was converted from, and `ncpu`. A reader of the Go dump format
sees a valid dump of a heap with nothing in it.

**The leak class has a safety net.** A region that throws while holding `worldsema` or `metricsSema`
would leave it held for every later caller; Go fatals there ("panic during preemptoff"). golib's
`RuntimeErrorPanic.PanicObserved` runs on the throwing goroutine whenever a Go frame's panic filter
examines an exception, before the frames between the throw and the handler unwind, and the runtime
registers the release of both locks there, keyed on the recorded holder. `startTheWorld` and
`metricsUnlock` release only by compare-and-swap on that holder, so a lock is never released twice.

## The GC measurement surface — one recorder, one ring, one snapshot

The recorder is `golib/runtime/GcPauseRecorder.cs`<!-- landed 2026-08-21 -->.
<!-- the design and measurements are in [`docs/phase4/DESIGN-readmemstats-surface.md`](../phase4/DESIGN-readmemstats-surface.md) (internal record, unlinked 2026-10-26, OQ-1) -->
`ReadMemStats`
and `readGCStats` used to answer independently, and both left the per-cycle facts zero — which made
`runtime/debug`'s `TestReadGCStats` fail on two *length* assertions comparing the two surfaces to each
other. The cheap way to make those pass is to report `NumGC = 0` on both; that is refused, because it
would destroy a fact the CLR genuinely measures in order to satisfy an assert. Instead one definition
is applied uniformly — **a Go GC cycle is a CLR gen2 collection**, which is what `NumGC` already meant —
and one recorder supplies the missing half:

* the mechanism is a **resurrecting finalizable sentinel**: an object nothing strongly references,
  whose finalizer records the collection and then calls `GC.ReRegisterForFinalize(this)`, so it wakes
  once per gen2 collection. `GC.RegisterForFullGCNotification` was refused (it requires background GC
  off, process-wide), an in-process EventPipe listener was refused (its events arrive asynchronously, well after the collection)<!-- about 117 ms late, the figure the allocation-count survey above measured -->, and
  polling from each read was refused (it loses every collection between two reads, which is a hole in
  a ring whose slots are indexed by cycle number);
* the ring is written in **Go's own order** — slot `observed % 256`, *then* the counter — so
  `MemStats`' documented "the most recent pause is at `PauseNs[(NumGC+255)%256]`" and `ReadGCStats`'
  backwards walk line up by construction rather than by agreement;
* **`NumGC` is the recorder's count, not `CollectionCount`**, so the two surfaces cannot disagree. It
  can lag the true gen2 count by at most one collection, for at most the finalizer's scheduling
  latency — understating, never inventing — and `runtime.GC()`/`debug.FreeOSMemory()` **drain** the
  recorder before returning, which closes the lag at the one boundary Go's tests read it across;
* **`HeapReleased = max(0, committedHighWater − currentCommitted)`** over `TotalCommittedBytes`. A
  *cumulative* decrease would be monotone; Go documents the field as a current quantity that falls
  when the heap reacquires, and the monotone form drifts upward with every release cycle;<!-- measured about 33.6 MB per cycle; platform not recorded -->
* **`Sys` and `HeapSys` are the committed bytes and the released ones**, and `HeapIdle` is what of them
  holds no object, as in Go, where released memory is still the heap's. So `HeapIdle >= HeapReleased` holds;<!-- since 2026-12-28; before, HeapSys was the committed bytes alone and the relation could fail after a large release -->
* **`StackSys`, `MSpanSys`, `MCacheSys`, `BuckHashSys`, `GCSys` and `OtherSys` are Go's own counters** of what the converted
  runtime took from the system beside the heap, such as the tracer's buffers, and `Sys` is their sum with `HeapSys`, as Go
  documents it. In most programs they are 0;<!-- 2026-12-28 (J534): metrics.Read always read these counters and ReadMemStats did not, so the two disagreed once another test in the same process had used the permanent allocator (hosted golib run, 34,076,160 B) -->
* **`runtime/metrics.Read` takes the same reading** (`runtime`'s `ManagedHeap`), so a metrics client and
  `ReadMemStats` cannot disagree. Go's compute functions stay as converted: the reader puts the reading into the
  `statAggregate` they work from. `/gc/pauses:seconds` holds the pauses whose sum is `PauseTotalNs`, two for each
  collection as in Go; the CLR gives the second as 0 where a blocking collection needed only one. What .NET does not
  measure stays 0 there too: the numbers of objects, and the stack, span and cache memory in use;<!-- 2026-12-28, ⟨OQ-4⟩ of the design: its consumer is Prometheus' client. Go's own structures (consistentHeapStats, gcController) are not filled, since readmemstats_m reads them and TestReadMemStats compares it with a count over Go's spans, of which there are none -->
* **`ReadMemStats` is allocation-free**, and that is a precondition rather than a nicety:
  `net/textproto`'s validated `TestReadMIMEHeaderAllocations` brackets each header read between two
  `ReadMemStats` calls. `GC.GetGCMemoryInfo()` allocates a `GCMemoryInfoData` box per call<!-- 288 B
  measured -->, so the committed/heap-size figures come from the recorder's own per-gen2 sample and the
  ring is copied into the caller's already-allocated `array<T>` backing. Guarded at **zero** by
  `GolibTests.GcMeasurementSurfaceProbes.ReadMemStatsPerCallAllocation`;
* always on, armed from `runtime`'s (and `runtime/debug`'s) module initializer, with a
  `GO2CS_GC_PAUSE_HISTORY=0` escape hatch that restores the pre-recorder answers exactly. Measured
  cost: one finalizer run and one `GetGCMemoryInfo` call per gen2 collection, below the noise floor
  of the collection itself.<!-- against a 1.25-1.64 ms collection; platform not recorded -->

Guarded by `GolibTests.GcPauseHistorySurfaceTests` (the two surfaces held against each other,
`HeapReleased` across a `FreeOSMemory`, `NumForcedGC`, and the refused-fields-stay-zero rule),
`GolibTests.RuntimeMetricsHeapTests`, and the behavioral test `RuntimeMetricsMemory`, which holds `metrics.Read`
against `ReadMemStats` beside Go.

`/sched/threads/total:threads` and `runtime.ThreadCreateProfile` count the threads of the process: the CLR's, with
its collector's and its compiler's, where Go counts the threads its runtime made. Each asks the system on every call,
which takes microseconds on Linux and some milliseconds on Windows. The records of `ThreadCreateProfile` have empty
stacks.

## `iter.Pull`'s coro — a symmetric handoff between two threads, and the goroutine count that had never been wired

**The narrowest cut yet through a scheduler primitive, and the one where the converted code stayed the specification.** `iter.Pull`/`Pull2` are built on two `//go:linkname` entries into the runtime, `newcoro` and `coroswitch` (`iter/iter.go:233–237`). Go describes a coro as *"a special channel that always has a goroutine blocked on it"*: `coroswitch(c)` makes the caller the blocked party and starts the party that was blocked, so control alternates and the two contexts are never runnable at once. `coroswitch_m` implements that by swapping stacks and ending in `gogo`.

**Everything else in `iter` converts faithfully, and that is why the hand-own is four methods rather than a package.** The yield closure, the `yieldNext` handshake, the `done` latch, and the deferred `recover` that turns a panic *or* a `runtime.Goexit` inside the sequence function into a `panicValue` the pulling side re-raises are ordinary Go, and `iter.cs` reproduces them line for line — panic texts (`iter.Pull: next called again before yield`) included. Only the control TRANSFER has no managed counterpart, so the seam is drawn exactly there. The converter already emits the two linkname declarations as bodyless `partial`s, so **no `manualConversionFuncs` entry is needed for them** — there is no Go body to displace — and `core/iter/iter_impl.cs` simply supplies the implementing halves. (Without it the `PartialStubGenerator` fills both with throwing stubs, which is why `iter.Pull` raised `NotImplementedException` on first use.)

The transfer itself is golib's (`go.golib.Coro`), not `iter`'s, because it is a runtime capability: Go declares it in `runtime/coro.go`, and the corpus carries the mechanically converted, permanently dead counterpart at `runtime/coro.cs`, whose body bottoms out in the `mcall`/`getg`/`newproc1`/`gogo` stubs. Four decisions are worth cribbing:

- **A thread and two one-permit semaphores, because the callee is arbitrary converted Go.** The sequence function needs a real stack, which under the CLR means a real thread — the same conclusion `Goroutine` reaches for goroutines. Capacity **one** is the point: a permit is a TURN, not a count, so a second release before the peer consumes the first would mean both sides were runnable, and `SemaphoreSlim` throws rather than letting that pass. The alternatives (an iterator state machine, a `Task`) both require the CALLEE to be written for them.
- **The coro goroutine is a real goroutine, registered before `newcoro` returns.** Go's `newcoro` creates the g synchronously and `NumGoroutine` counts it from that moment — `iter`'s own tests assert one extra goroutine on the statement *after* `Pull` returns. A thread left to register on its own time makes that count race, so `Coro.Start` waits for the handshake. **The exit side is the mirror and matters as much**: the identity is retired BEFORE the caller is released, so a puller can never observe a count that still includes a coro which has finished.
- **Panics and Goexit cross by not being special.** The body runs under `Goroutine.Run` — the same root every `go` statement uses — so a `GoexitException` ends the coro goroutine after its defers have run, a host containment policy still contains an infrastructure failure to one test, and an unrecovered panic keeps Go's fatal path. Nothing is re-implemented. What the caller sees is whatever the body recorded in the closure both sides share, which is Go's own mechanism rather than an emulation of one. The release sits in a `finally` so an escaping panic **crashes rather than hangs**: Go's outcome is process death either way, but a peer parked on a permit nobody will release wedges the run instead of reporting.
- **The token is keyed, not widened.** `iter` declares `type coro struct{}` — an empty struct whose only job is to be a token the two functions agree on. There is nowhere in it to put a rendezvous, and widening it would both diverge from Go's field set and change how `GoZeroSizeFacts` classifies it. A `ConditionalWeakTable` keyed on the `ж<coro>` box leaves the converted type exactly as Go declares it (`new(coro)` mints a fresh `StandardBox` per call, and boxes compare by IDENTITY — the property `sync`'s semaphore table already relies on), and the entry cannot outlive the token.

**`runtime.NumGoroutine` was wired in the same change, and it had never answered truthfully.** Its Go body is `gcount()`, which derives the live count by SUBTRACTION over scheduler state the managed model never populates — `allglen`, less `sched.gFree.n`, less `sched.ngsys`, less each P's `gFree.n`. Every term was zero, and `gcount`'s own `if n < 1 { n = 1 }` floor then turned the nonsense into a plausible-looking constant: **`NumGoroutine()` returned 1 for every program, forever** — exactly the shape of wrong that survives unnoticed, because a single-goroutine program's answer really is 1. golib's `Goroutine` registry had maintained the true count all along (it is what the SIGQUIT dump already printed), so this is a WIRING rather than an approximation: a `manualConversionFuncs` entry displaces the auto body and `managed_impl.cs` returns `Goroutine.Count`. Go's staleness caveat carries over unchanged and for the same reason; `gcount`'s floor does not, since the registry cannot report fewer than the caller's own goroutine.

Guarded on both sides: `iter`'s converted suite validates in full against `go test` (goroutine accounting, double-next/double-yield, panic-through on `next` and on `stop`, Goexit across the boundary, immediate stop), and the `IterPullRendezvous` behavioral test pins the rendezvous semantics against `go run` in the corpus gate — deliberately printing no goroutine counts, since a count is stable in Go only under the stabilization loop that suite uses, and a flaky stdout comparison would fire across the whole corpus rather than in one package.

## `sync.Mutex` is Go's eight bytes, and its wait queue is a handle in the `sema` word

Go's `sync.Mutex` is `{state int32; sema uint32}`. Go code relies on that: sqlite's `lib/mutex.go`
callocs `mutex{sync.Mutex; cnt, id int32; recursive bool}` and reaches it only through
`(*mutex)(unsafe.Pointer(m))`, and libc's pthread mutex overlay holds a `sync.Mutex` in C memory the
same way. The hand-owned `Mutex` held a `SemaphoreSlim` reference, so the native read was refused
("field Mutex is a managed reference"), and no mutex of either library could be taken.

`src/core/sync/mutex.cs` declares Go's fields and nothing else. The two words are in `mu`, as in Go since 1.24:

<!-- attribute-shown: a hand-written file keeps the attribute -->
<!-- illustration: not converter output -->
```csharp
[GoType] [StructLayout(LayoutKind.Explicit, Size = 8)] partial struct Mutex {
    [FieldOffset(0)] internal readonly noCopy _;
    [FieldOffset(0)] internal isync.Mutex mu;
}
```

`mu` is the converted `Mutex` of `internal/sync`. Its own methods are never called: the lock reads and writes its two
words, `state` and `sema`, through .NET's `UnsafeAccessor`, which reaches another assembly's internal field at no
cost.<!-- 2026-12-28 (R, issue 65): the struct held the two words itself, so a print and reflect showed one level less than
Go. -->

* **`state` is the lock.** 0 unlocked, 1 locked, 2 locked and a waiter may be blocked. `Lock` takes
  0 -> 1 with one compare-and-swap, which is Go's fast path. A contended `Lock` swaps in 2 and blocks
  until its swap reads 0. `Unlock` swaps in 0 and wakes the queue only when it read 2. `TryLock` is the
  compare-and-swap alone. An `Unlock` that reads 0 is Go's fatal error, with Go's text.
* **`sema` holds the HANDLE of the mutex's wait queue**, a semaphore in a process-wide table keyed by a
  32-bit number. The handle is a number in the mutex's own bytes. It is not a managed reference and it
  is not derived from an address, so a mutex works the same in the managed heap, on the stack and in C
  memory, and a moving collector does not matter.
* **The queue is held only while a goroutine waits.** A waiter takes the queue before its swap of
  `state` and gives it back once it has the lock; the last waiter out retires the queue, removes it
  from the table and writes 0 back. An idle mutex is eight zero bytes, as Go's is.
* **Retired queues are reused: a contended `Lock` allocates nothing while its thread's stripe has a
  spare queue.** The table is 64 stripes, each under its own monitor, and a handle is its stripe's index
  in the low 6 bits under a 26-bit sequence number. A thread installs every queue it installs in one
  stripe, so threads contending on different mutexes work under different monitors, and a stripe keeps
  every queue it created to hand out again under a new handle. A new handle skips 0 and every handle in
  use, so the sequence can wrap; a queue is emptied of any wakeup sent to it after it was retired before
  it serves another mutex; and a handle that names no queue (bytes the mutex never wrote) is replaced
  like a zero one.
* **What a contended `Lock` does allocate.** Spare queues belong to the stripe, and threads share
  stripes (always, past 64 threads). A `Lock` that has to install a queue allocates one (104 bytes: the
  semaphore and its lock object) when the stripe has no spare, which is when more of that stripe's
  queues are in use at once than ever before: a thread that installed a queue moves on while others are
  still counted on it, so a stripe can have several in the table. So a thread's first install often
  allocates nothing, and one thread can pay for another's peak. A thread's first read of its stripe slot
  allocates 32 bytes, the runtime's storage for a thread-static. A queue in the table has a goroutine
  counted on it, so a stripe never holds more queues than the most goroutines that were ever inside a
  contended `Lock` at one moment on queues it installed, and queues are kept for the life of the
  process. Go's waiter takes its `sudog` from a per-P cache in the same way and allocates one when the
  cache is empty. The mutex this replaced allocated one semaphore (88 bytes) for every `Mutex` ever
  locked, contended or not.
* **`Unlock` keeps at most one wakeup.** A waiter that takes the lock leaves 2 behind, so its `Unlock`
  reaches the queue whether or not anyone waits. The queue needs one wakeup available, not one per
  `Unlock`: whoever takes it swaps `state` again and either gets the lock or leaves 2 for the new
  holder's `Unlock`. A wakeup that reaches a queue now serving another mutex costs that mutex's waiter
  one more look at `state` and nothing else.

**Copies.** Go's vet forbids copying a `Mutex` after first use, but the bytes of a copy work, and they
work here: a copy of a locked mutex is locked, and a copy of an idle mutex is a free mutex with no
queue. One copy differs from Go. A mutex copied WHILE a goroutine waits on it carries the queue's
handle, and until that queue empties a waiter of the copy can take a wakeup meant for the original.
In Go the two wait on different addresses. That copy also reads two words other goroutines are
writing, a known gap.<!-- 2026-11-23 .5 docs pass (P1), UX-7: process term moved out of visible text: "it is recorded on the BOARD" (docs/phase4/BOARD-next-validation-candidates.md). -->

**Where this differs from Go.** Wakeups follow the semaphore's order and a woken waiter competes with
newcomers, as in Go's normal mode; Go's starvation mode is not reproduced. By default a waiter blocks its OS
thread in the semaphore, where Go parks a goroutine and frees its M; under async twins a contended `Lock` parks when its caller is a twin for another reason (a channel, a `select`, a `Sleep`, a call that parks); a caller whose only wait is `Lock` keeps its thread, as does any `Lock` with the block or mutex profile on. An `Unlock` that read 2
takes its stripe's monitor for the lookup. `Unlock` reads the `sema` word after the swap that unlocks,
as Go's own slow path does. Memory that is zeroed and reused as a mutex while a queue it named still
has waiters, or bytes that happen to hold a handle a stripe hands out again after its 26-bit sequence
wraps (about a minute of one stripe installing a queue every microsecond), can name another mutex's
queue; a waiter that takes a wakeup this way looks at `state` again, so the cost is a spurious wakeup,
never a second owner.

**Reflection.** `Mutex` was the first example of an opaque managed handle in the reflection bridge's
descent rule above. It is now an ordinary struct of two 4-byte fields, so `reflect` sizes it by its
fields and reads Go's 8, and `go/types`' `Named` still computes to 112. `sync.WaitGroup`'s
`WaitGroupState` remains a handle.<!-- 2026-11-18 (P2, .5): this read "`sync.RWMutex`'s `RWState` and `sync.WaitGroup`'s `WaitGroupState` remain handles" until RWMutex became Go's own code (the next section). -->

Guarded by `GolibTests.SyncMutexLayoutTests` (the layout, exact counts in native memory at 2, 4 and 8
threads, a handle that names no queue, `TryLock`), `GolibTests.SyncMutexQueueTests` (a copy of an idle
mutex that once contended is its own mutex; a copy of a locked mutex is locked and its unlock frees
only the copy; an idle mutex holds no queue; a wakeup that finds no waiter is kept once; `Unlock`
sends no second wakeup while one waits; a handle in use is not given to a second queue; a wakeup that
arrives after its queue serves another mutex costs one re-check; a contended lock allocates nothing
once its thread has a spare queue; the queues a thread installed at once all serve it again; and exact
counts with queues coming and going, over 8 and over 64 mutexes),
`GolibTests.SyncMutexFastPathTests` (an uncontended pair allocates nothing)
and the `MutexInNativeMemory` behavioral program, which runs sqlite's own shapes over an anonymous
mmap: the fast mutex, the recursive mutex with its owner id written through `&(*mutex)(p).id`,
`TryLock`, the recursive re-entry and a counter in the same native page under 2, 4 and 8 goroutines.

## `sync.RWMutex` is Go's own code, and an empty semaphore bucket is retired

**Nothing in `sync/rwmutex.cs` is hand-owned.** It is the converter's emission of Go's `rwmutex.go`:
`{w Mutex; writerSem, readerSem uint32; readerCount, readerWait atomic.Int32}`, 24 bytes and no managed
reference, the same on all four targets. Readers take Go's fast path, one atomic add on `readerCount`
each way; a writer takes `w` and waits for departing readers on `writerSem`. The blocking runs on what
already existed: `w` is the `sync.Mutex` above, and `runtime_SemacquireRWMutex`, `runtime_SemacquireRWMutexR`
and `runtime_Semrelease` (`runtime_impl.cs`) are golib's `RuntimeSemaphore`, keyed by pointer identity
with the count in the word, as Go keeps it. The reason given above for hand-owning the `sync` primitives,
a sleeping semaphore co-designed with the state machine, is starvation mode's direct handoff; Go's
`RWMutex` never uses it, and all four of its semaphore calls pass `handoff=false`. `RLocker` is Go's
pointer reinterpretation (`Reinterpret<RWMutex, rlocker>`), so the returned `Locker` shares the
RWMutex's storage.

So a copy of a `RWMutex` is a separate lock (a copy of a write-locked one stays write-locked after the
original unlocks), a `RWMutex` lives in C memory, and `reflect` sees its five fields, so `DeepEqual`
tells a held lock from a free one. Until 2026-11-18 it was hand-owned around one managed `RWState`, a
monitor and four counters, and each of those read the other way.

**A semaphore bucket lives only while someone needs it.** `RuntimeSemaphore` keeps a lock and a waiter
queue per word that is in use. It had a `GetOrAdd` and no removal, so a word that ever blocked, or that a
`Release` touched, kept its bucket for the life of the process, and the key, the pointer box, kept the
word's owner alive. Whoever leaves a bucket with an empty queue now retires it under its lock: it marks
the bucket and removes exactly that key and value from the table. A thread that fetched the bucket
before then sees the mark under the same lock and fetches again, so every live bucket is the one the
table holds. A retired bucket is never reused, because a holder of the old reference would take it for
another word's. In Go an address is in its `semaRoot`'s tree only while a goroutine waits on it.

The count changes atomically, as in Go: `Acquire` first takes a permit by compare-and-swap
(`cansemacquire`) and `Release` adds one and then looks the word up (`semrelease1` reads `nwait`), so an
uncontended pair touches no bucket and allocates nothing. Only an acquirer that finds the count at zero
takes a bucket, and it re-reads the count under the bucket's lock after publishing it, so a release whose
add came later finds the bucket and the waiter. A handoff takes the added permit for the waiter by the
same compare-and-swap; if an acquirer took it first, the waiter is only readied and competes again, as in
Go. It competes from the head of the queue when it has waited before: `lifo` reaches the primitive, and
`sync.Mutex` passes it for a re-waiter (`queueLifo`, `waitStartTime != 0`), so a starving Mutex's longest
waiter that loses a handoff to a newcomer is still woken first in the next round<!-- 2026-11-19, P3's review of 7cd3a7d5d4, ruled by COORD: the queue had been FIFO only, so that waiter went behind every later waiter. GolibTests.RuntimeSemaphoreLifoTests. -->. Retiring a bucket on every uncontended pair had cost 240 bytes a pair, and `runtime.ReadMemStats`,
which stops the world on this table and is held to zero allocations, read 240 bytes a call.

Measured on one linux-x64 box with 4 CPUs, against Go 1.26.11 on the same box:

| uncontended | Go 1.26.11 | hand-owned (before) | Go's code (now) |
|---|---|---|---|
| `RLock` + `RUnlock` | 14.8 to 15.8 ns | 64.7 ns | 22.8 ns |
| `Lock` + `Unlock` | 22 to 30 ns | 65.6 ns | 37.9 ns |
| readers only, 4 threads, per pair | 67 to 73 ns | 576 ns | 98.6 ns |

All read 0 bytes a pair. A new `RWMutex` in a heap box allocates once more on its first lock, 120 bytes,
where the hand-own allocated its `RWState` and monitor object. By the generated accessors, those are the
field boxes `readerCount` and the semaphore words are reached through (`ʗp.of`), kept with the RWMutex's
box (inferred from the code, not traced). 10,000 `RWMutex`es that each blocked one reader once leave the semaphore table at its starting
size; without the retire, every such word kept a bucket.

Guarded by `GolibTests.SyncRWMutexLayoutTests` (the layout; a copy of a write-locked and of a read-locked
`RWMutex`; exclusive writers and consistent readers in native memory; `DeepEqual` of a held and a free
lock) and `GolibTests.RuntimeSemaphoreBucketTests` (a word that blocked once keeps no bucket; a release
with no waiter keeps none; an uncontended pair allocates nothing; the owner of a word that blocked once
is collected; exact counts with buckets retiring under 2, 4 and 8 threads). Every arm failed before this
change.

## `sync.Pool` — a managed-reference ring slot, and a thread-affine stand-in for the P pin

`sync.Pool` is the third shape of the same wall, and the most instructive: **the raw-metal type is not
a pointer-in-an-integer, it is the `any` itself.** Go's `poolDequeue` is a lock-free ring of `eface`
slots — the two-word `{type, value}` form of an interface — and its whole ownership protocol hangs on
the TYPE word: a slot is empty **iff** `typ == nil`, and a consumer publishes "done with this slot" by
atomically storing nil into `typ` alone, leaving `val` to be overwritten later. Under the CLR an `any`
is ONE reference, so the literal conversion reinterprets the two-word struct as an `any`
(`Unsafe.As`) and the `typ` word ends up doing double duty as both the type tag and the value. Two
failures follow immediately, and both were observed: a stored value read back through the
reinterpretation surfaces as its own type word (`panic: interface conversion: interface {} is
unsafe.Pointer, not int`), and the empty-slot sentinel — a nil `unsafe.Pointer` — is indistinguishable
from a *stored value of that type*, so `pushHead` and `popTail` disagree about who owns a slot and the
ring corrupts or wedges. `TestPoolChain` took the whole test host down with the panic above, which cost
the 14 tests that sort after it alphabetically.

The fork is confined to the **slot representation** and keeps every other line of Go's algorithm —
the packed `head`/`tail`, the fullness test, the CAS protocol, the single-producer/multi-consumer
contract, and the entire `poolChain` half:

<!-- source: src/core/sync/poolqueue.cs:79-84 -->
<!-- attribute-shown: a hand-written file keeps the attribute -->
<!-- source: src/core/sync/poolqueue.cs:81-86 -->
```csharp
// eface is Go's two-word {type, value} representation of an `any`. Under the CLR an `any` IS a single
// managed reference, so the slot holds that reference directly; see the file header for why the
// two-word form cannot be reinterpreted here.
[GoType] partial struct eface {
    internal any? val;
}
```

`null` is the empty-slot sentinel — a state no stored value can forge — and a private singleton stands
in for Go's typed-nil `dequeueNil(nil)` marker (a slot holding a *nil interface value* must still read
as occupied). That also collapses Go's two-step release into one: with a single word there is nothing
to tear, so **one** `Volatile.Write(ref slot.val, null)` both clears the value and hands the slot back
to the producer, where Go needs a value store followed by a publishing `atomic.StorePointer` on `typ`.
`TestPoolDequeue` proves the release protocol end to end — 2·10⁶ items through a **fixed** 16-element
ring, with the head/tail seeded 500 short of wrapping.

`Pool` itself is a whole-file hand-own for a different reason: its `[P]poolLocal` shard block is
reached by **pointer arithmetic** through an `unsafe.Pointer` (`indexLocal`), which is meaningless when
the block is a managed array, and `procPin` — the thing that gives each shard's dequeue its *single*
producer — has no P to pin to. Go's algorithm survives intact (private slot → the shard's shared chain
→ steal from other shards' tails → the victim cache; `poolCleanup` ageing local → victim → dropped);
three pieces are replaced:

| Go mechanism | Managed realization | Divergence |
|---|---|---|
| `[P]poolLocal` block + `indexLocal` pointer arithmetic | a `poolLocal[]` in the object that `Pool.local` points to, one heap object per shard | the cache-line pad against false sharing is gone — separate objects, nothing to pad |
| `procPin()` → P id, preemption off | **thread-affine** index: a thread draws a sticky id once, in arrival order, folded into the current `GOMAXPROCS`; `procUnpin` has nothing to undo | threads outnumber shards, so two threads CAN share one shard — the one thing a real pin rules out. Closed on Pool's side: the private slot is claimed/taken with a single `Interlocked` step, and the shard's shared-chain HEAD (single-producer by contract) is serialized by a per-shard producer gate. Stealing (`popTail`) stays lock-free, as designed |
| `poolCleanup` at the start of every GC cycle, world stopped | registered with the runtime exactly as Go registers it (`runtime_registerPoolCleanup` → `runtime.GC()` invokes the hook, mirroring `gcStart` → `clearpools`) | narrower trigger: **requested** collections age the pool, automatic CLR collections do not, so a program that never calls `runtime.GC()` retains its cached items longer than Go's would. And the swap runs on the caller's thread, not under STW, so a `Put` racing it can land in a shard that just became a victim and age one cycle early. Both sit inside Pool's contract — *any item may be removed at any time* — so they cost a cache hit, never correctness |

A `Pool` has Go's six fields. `local` points to one object for the life of the pool, which holds the shards of this cycle and
of the last one. `localSize`, `victim` and `victimSize` are set where Go sets them, except that a collection does not
clear them: a pool that a collection emptied shows its old values until its next use.<!-- 2026-12-28 (R, issue 65): until then
the struct was {state, New}. -->

The registration path is worth noting because it is a **general** cross-assembly constraint, not a Pool
detail: sync reaches the runtime through `//go:linkname runtime_registerPoolCleanup`, whose target
`sync_runtime_registerPoolCleanup` the exported-ness rule makes `internal` to the runtime assembly — and
[a linkname forwarder cannot bind an internal target across assemblies](#a-cross-package-golinkname-pull-emits-a-forwarder-not-a-throwing-stub).
A one-line `public` shim in `runtime/managed_impl.cs` is the crossing point, the same remedy
`blockUntilEmptyFinalizerQueue` already uses in `mfinal.cs`.

**What the arc could NOT satisfy, stated precisely.** `TestPoolGC` asserts that after draining a Pool
and collecting, at least `N-1` of `N` finalizers have run — a budget of exactly **one** straggler still
reachable "on stack or elsewhere". A drained Pool here holds nothing (proven with a `WeakReference`
probe: run the drain in its own frame and **zero** of 100 survive), but the test's own frame spends the
budget twice under an **unoptimized** build: the fill loop's `v` keeps the last item, and the JIT's
MinOpts codegen keeps the *discarded* return value of the final `Get()` reachable from the calling
frame for the rest of the method. That second straggler reproduces with no Pool in sight — a factory
whose result is discarded in a loop leaves its last object alive in Debug — and the test passes in
`Release`, where the JIT's liveness is precise. So it is a codegen-liveness divergence of the
Debug-configured CLR, not a Pool defect; the honest classification is the disclosed-divergence class,
not a contortion of the drain order to make one assert land. That class is now
[named and pinned](#codegen-liveness--a-frame-holds-what-go-has-already-dropped) as
`codegen-liveness`, with `TestPoolGC`'s straggler count pinned exactly so a real Pool retention
regression cannot hide behind the disclosure.

## A pointer's REFERENT, not its box, answers every lifetime and identity question

A `ж<T>` is a *pointer*, and go2cs mints them freely: `Ꮡ(s, i)` allocates a fresh box on every call,
and `Ꮡx.of(T.Ꮡfield)` allocates one per field access. The box is therefore an **expression
temporary** whose lifetime says nothing about the storage it names. Anything that asks a question
about the *object* — when does it die, is this the same object — must ask it of the referent.
`INilPointer.ReferentObject` (golib `ж.cs`) is that projection, and `ж<T>` resolves it the way
`Equals` already resolves pointer identity:

| Pointer shape | `ReferentObject` |
|---|---|
| array/slice element (`&s[i]`) | the canonical backing storage (`CanonicalElement` — the `T[]`, never a per-call header/view) |
| struct field (`&x.f`), including a nested `of()` chain | the **root** allocation, resolved recursively through the per-call intermediate boxes |
| standard heap box (`&x`, `new(T)`), whatever the pointee's type | the box itself — it *is* the allocation |
| native alias (a `uintptr` round-trip) | the box itself — the address it wraps names no *managed* allocation, so there is nothing GC-keyed to resolve to (the one place this projection and `Equals`, which identifies such boxes by that address, part company) |

Two consumers depend on it, and both were broken without it:

* **`runtime.SetFinalizer`** keyed its `ConditionalWeakTable` registration on the boxed `obj`. Go
  attaches a finalizer to the *object* a pointer points at — `runtime.SetFinalizer(&buf[0], f)`
  finalizes `buf`'s allocation — so keying on the throwaway `ж<byte>` the argument expression
  allocated registered against a lifetime nothing in the program shared: the finalizer became due
  the moment the box died (or, under a JIT that roots the whole frame, could never become due at
  all). It now keys on the referent, so the registration tracks exactly the allocation Go would
  finalize, and two boxes for the same address correctly share one registration (Go's "finalizer
  already set").
* **`sync.Cond`'s `copyChecker`**, below.

**`Ꮡ(IArray<T>, index)` takes its target BY VALUE, deliberately.** It used to be `in IArray<T>`.
`in` on an *interface* parameter elides no copy — it is already one reference — but it forces the
caller's boxing temp (a `slice<T>`/`array<T>` header is a struct, so every call boxes one) to be
**address-exposed**, and an address-exposed slot is not lifetime-tracked: the JIT reports it live for
the whole enclosing method. One `Ꮡ(s, i)` therefore pinned `s`'s backing array to the caller's frame
until that method *returned*, in fully optimized code. Measured with a `WeakReference` probe against
a `DOTNET_TieredCompilation=0` build: the `in` form leaks the array, the by-value form releases it.

## `sync.Cond`'s copy detector, on reference identity rather than an address

Go's `copyChecker` is a `uintptr` that stores **its own address** and compares:

```go
if uintptr(*c) != uintptr(unsafe.Pointer(c)) &&
   !atomic.CompareAndSwapUintptr((*uintptr)(c), 0, uintptr(unsafe.Pointer(c))) &&
   uintptr(*c) != uintptr(unsafe.Pointer(c)) {
	panic("sync.Cond is copied")
}
```

Neither half survives conversion, and the two failure modes point in opposite directions:

* Storing an **address** is unsound on a moving collector. The GC relocates the box holding the
  `Cond`, so a compaction between two `Wait` calls would leave a stale word in a `Cond` nobody
  copied — a *spuriously panicking* condition variable, which is far worse than no check.
* The auto body is **inert**. The address-of-self operand converts to
  `@unsafe.Pointer.FromRef(ref c)` while the CAS destination converts to `Ꮡ((uintptr)(c))`, which
  boxes a **copy** of the value — so the compare-and-swap writes to a throwaway box, the checker is
  never initialized, and `check()` never panics however often the `Cond` is copied. `TestCondCopy`
  failed with `got <nil>, expect sync.Cond is copied`.

`cond_impl.cs` (registered as `manualConversionFuncs["sync"]["copyChecker.check"]`, so only this one
method is hand-owned — the `copyChecker` type and every `Cond` method stay auto) asks the same
question against the invariant the CLR does guarantee: the checker stores a token derived from its
`ReferentObject`'s GC-stable identity hash. Every `Cond` method reaches its checker as
`Ꮡc.of(Cond.Ꮡchecker)`, whose referent is the *root* allocation holding the `Cond` — the same object
on every access, including for a `Cond` embedded in a larger struct, which is exactly why the
referent projection must recurse. A struct copy carries the ORIGINATING allocation's token into a new
one, which is what `check()` sees.

Two deliberate simplifications, both in the safe direction:

* **No compare-and-swap.** Go needs one because concurrent first-users race to publish the word;
  here every racer computes the *same* token for the same allocation, so an aligned native-word store
  cannot publish a value any racer would disagree with.
* **Identity hashes are not unique**, so a copy between two colliding allocations goes unreported —
  a missed detection, never a false alarm. Likewise, two elements of one backing array both resolve
  to that array, so a copy between them is invisible (an element pointer's identity is the storage
  plus an index the checker has no room for). Recorded, not worked around: Go's own check is
  documented as best-effort.

## `runtime.Stack` renders a GO-shaped traceback, and recovers the panic site

A traceback is **observable output**: Go programs print it on a crash, and Go's own tests grep it by
package-qualified function name (`sync`'s `TestOnceFuncPanicTraceback` looks for
`sync_test.onceFuncPanic`). Two things made the CLR trace unusable for that.

**Frame names.** A converted package's frames live on a `<pkg>_package` class inside namespace `go`,
so the CLR renders `at go.sync_test_package.onceFuncPanic() in …oncefunc_test.cs:line 191` — which
contains `sync_test_package.onceFuncPanic`, never `sync_test.onceFuncPanic`. `Stack` now formats
frames itself, in Go's shape (`<pkg>.<Func>()` then a tab-indented `<file>:<line>`), mapping
`go.<a>.<b>_package` → `<a>/<b>` (Go names a package by its import path, which the namespace mirrors)
and a closure's `<Outer>b__N` on its display class → `Outer.funcN`, Go's own spelling for a function
literal. A frame that is **not** converted Go code — golib, the BCL, the test host — keeps its .NET
name rather than being given an invented Go one. Go ends each position with the call's offset in its
function's machine code (`main.go:28 +0x1d`), and so does `Stack`: the offset is the one into the code the
.NET JIT compiler made, so the number is not Go's. As in Go, an inlined frame has none.

**Frames that already unwound.** Go keeps a panicking goroutine's frames physically on the stack until
the panic completes, so a `debug.Stack()` inside a deferred function shows the panic site; a CLR
exception has unwound them before the `finally`-based defer runs. Worse, *both* ways a panic travels
destroy the trace: re-raising the same instance (`throw ex`) resets `Exception.StackTrace` to the
re-raise point, and Go's re-panic idiom — `defer func(){ p := recover(); panic(p) }()`, which is
precisely how `sync.OnceFunc` replays a panic on every call — creates a brand-new panic in the
deferred frame. So golib snapshots the origin **once**, at the first (innermost, deepest) catch, into
`PanicException.PanicTrace`, and a panic raised while handling another *inherits* it. `GoFrame.Run()`
tracks which panic a deferred sequence is handling in a strictly save/restore-scoped thread-local
(`HandledPanic`, surfaced as `GoFuncRoot.InFlightPanic`) — `recover()` clears `CapturedPanic`, but
Go's traceback keeps showing the panicking frames for the rest of the sequence, and the strict scoping
is what stops the value from ever going stale. `Stack` prints those frames where Go's stack holds them: the
deferred call, `panic()`, the frames the panic was raised in, then the function that deferred the call, at the line of the
call that panicked (`collectLiveFrames`, `splicePanicLines`). They are placed by the rules of the `runtime.Callers` splice
below; a panic those rules refuse is printed after the live frames instead, under a line `panic: <value>`. A recoverer that cuts
the stack at `panic(`, as chi's does, then starts at the function that panicked. (Guarded by `RuntimeCallerFrames`,
`panicframes.go`, output compared with Go.)<!-- 2026-12-24, C4 (claude/c4-day-panic-frames): before, every panic's frames were printed
last, under `panic: <value>`, and the deferring function at its closing brace. --> Cost on
the non-panicking path is zero: the CLR fills the trace at throw time anyway, and nothing is
snapshotted unless a panic is actually caught.

**A panic raised inside an INLINED Go function keeps that function's frame.** Go's traceback records inlined
frames, so it always names the function an explicit `panic` was raised in. The optimizing JIT (the Release,
tiering-off configuration of record) inlines a small Go function into its caller, and the panic's CLR trace then
holds only the caller. The runtime restores the missing frame from the IL alone: when the rest of the faulting
statement holds exactly ONE call, and that callee reaches exactly ONE explicit panic site, the callee's frame is
added between the panic and the caller, at the panic site's position, and the rule chains through further inlined
levels. Anything the IL cannot prove keeps the frames the trace has, and an implicit fault (an integer divide, a
nil dereference) inside an inlinee is not covered, since a statement cannot say which instruction faulted. Nothing
is emitted for this and nothing runs off the panic path. Guarded by GolibTests' `PanicFramesInlinedPanicTests`,
including the controls where the IL names no single callee.
<!-- src/core/runtime/managed_impl.cs:6748 (`INLINED PANIC SITES`), :6756 (`NEVER A GUESS. A frame is added only when the IL proves which one`);
     src/tests/GolibTests/PanicFramesInlinedPanicTests.cs:14 (`AN EXPLICIT PANIC RAISED INSIDE A GO FUNCTION THE JIT INLINED`). -->

## `runtime.Stack(all: true)` enumerates every goroutine, and each one names the wait it is parked on

The `all` flag was **read and ignored**: the header was a literal `goroutine 1 [running]:` and the dump
carried the calling thread alone. Both halves were untrue for any program with more than one
goroutine, and the second was a *contract* violation rather than a cosmetic one — the bracketed word
in a header is Go's **wait reason**, the runtime publishes it at every `gopark`, and Go's own tests
grep it (`runtime/pprof`'s `awaitBlockedGoroutine` builds a regex around
`^goroutine \d+ \[sync\.Mutex\.Lock\]:`; `runtime`'s `TestNumGoroutine` counts headers and requires the
total to equal `NumGoroutine()`).

**Park accounting** is what makes the word answerable. golib's `Goroutine` carries ONE field — a
`WaitReason`, whose `Zero` value *is* "running", so the state and the reason cannot disagree — and
every blocking primitive names its wait around the wait it already performs<!-- docs/phase4/DESIGN-cooperative-scheduler.md §5.3 (internal record) -->:

<!-- illustration: adapted, owed a real excerpt -->
```csharp
using (Goroutine.Park(WaitReason.ChanReceive))
    parked.Park.Wait();                       // the EXISTING primitive, untouched
```

The scope is **accounting only**. It relocates no wait, re-opens no park/claim protocol, and adds no
`goready` side: the waker already signals the primitive and the woken thread un-marks itself when the
scope disposes. Cost is one volatile store to park and one to unpark, no allocation (`ParkScope` is a
`readonly struct`), and nothing per-`ж` or per-object — so there is no corpus-wide byte cost. A thread
with no goroutine identity (a BCL callback, golib's `GoTimer` service thread, the finalizer) gets an
inert scope and writes nothing; a nested park restores the enclosing reason rather than clearing it.

The reasons are Go's own strings, copied verbatim from `runtime2.go`'s `waitReasonStrings`, and the
enum carries only the ones a go2cs park site actually sets — a reason nothing can set is a word no
dump can print. Adopted sites and the reason each names:

| Wait | Reason | Go's counterpart |
|---|---|---|
| channel send / receive | `chan send`, `chan receive` | `gopark(chanparkcommit)` |
| blocked `select` | `select` | `gopark(selparkcommit)` |
| nil-channel op, `select{}` | `chan send (nil chan)`, `chan receive (nil chan)`, `select (no cases)` | same reasons |
| `sync.Mutex.Lock` | `sync.Mutex.Lock` | `internal_sync_runtime_SemacquireMutex` |
| `sync.RWMutex.RLock` / `.Lock` | `sync.RWMutex.RLock`, `sync.RWMutex.Lock` | `sync_runtime_SemacquireRWMutexR` / `RWMutex` |
| `sync.WaitGroup.Wait` | `semacquire` | `sync_runtime_Semacquire` — Go has no `sync.WaitGroup.Wait` reason |
| `sync.Cond.Wait` | `sync.Cond.Wait` | `notifyListWait` → `goparkunlock` |
| `internal/poll` fdMutex | `semacquire` | `poll_runtime_Semacquire` |
| `internal/poll` netpoller | `IO wait` | `netpollblock` |
| `time.Sleep` | `sleep` | `gopark(resetForSleep)` |

**What the dump renders.** The calling goroutine first, with real frames, exactly as before; then one
blank-line-separated block per other live goroutine, in goid order, each with a truthful header — the
id golib's registry minted and the reason its park recorded. Where Go prints the other goroutine's
frames, go2cs prints what the registry knows to be on that stack, in Go's form,
`main.(*worker).loop(...)` over its position. **The CLR has no supported cross-thread stack walk** —
`Thread.Suspend` is gone, and ClrMD or EventPipe would mean a process snapshot per call inside what is
typically a spin loop — so the calls in progress are missing, and the dump ends with a paragraph that
says so: `[go2cs: every stack after the first is partial (it shows the functions known to be on it, not
the calls in progress)]`. The frames are, in this order:

- the function a hand-written wait stands in, where that wait says which one it is
  (`Goroutine.WaitIn`): a subtest that waits in `t.Parallel` shows `testing.(*T).Parallel`, as in Go;
- the function the goroutine started in (`Goroutine.Entry`), which is the last frame of Go's own
  traceback. The converter starts some goroutines in a method of its own, `go f(x, 2)` in a lambda
  that holds the arguments, `go i.M()` in the class that answers for the interface: `startedFunction`
  follows the one call at the end of such a method to the function the statement names;
- `main.main` for the main goroutine, and Go's own name for code outside Go's text,
  `runtime._ExternalCode`, for a thread that a host entered.

Until 2026-12-26 there was one sentence in square brackets instead, `[stack unavailable: ...]`, and a
program that takes a dump apart, as `go.uber.org/goleak` does, stopped on it. In the text of
`runtime.Stack` the note has no line feed at its end: `ginkgo` reads whole lines, and each one that is no
header is a function to it, with a position on the line below. (Guarded by the
`GoroutineDumpParses` behavioral test, which has goleak's parser and ginkgo's.) Capturing a goroutine's OWN stack at
park time is Stage B of the scheduler design, held behind the synthetic-PC registry that would
symbolize it.

Three further limits are stated rather than approximated: `running` covers Go's `_Grunnable` as well
as `_Grunning` (there is no P and no run queue, so a thread waiting for a core is indistinguishable
from one on it); Go's ` (scan)`, `, N minutes` and `, locked to thread` header decorations are omitted
(no GC of ours, no park timestamp, and the lock count `LockOSThread` keeps is not read into the
header); and `NumGoroutine()` and the enumeration are two reads of one registry, so they agree
at rest and can differ while a goroutine is registering or retiring — the same direction as the count's
already-documented early-climb/late-decay. (Guarded by the `GoroutineWaitState` behavioral test — four
goroutines parked on a mutex, a channel receive, a select and a WaitGroup, read back through a
*normalized* reading compared against `go run`, with a negative arm for a reason no goroutine has and a
release arm proving every reason clears; plus `GolibTests`'
`GoroutineParkAccountingTests` for the strings, the nesting, the inert host-thread park, and the
header-count-versus-`NumGoroutine` agreement.)

## EVERY reader of a panic's trace gets the origin — not just `runtime.Stack`

The snapshot above served exactly one consumer. Every *other* reader — the converted-test host, an
unhandled-exception dump, a debugger — asked `Exception.StackTrace` and got the wreckage the section
above describes, because a panic reaches its reporter by being re-raised from `GoFrame.Run()`
(`throw CapturedPanic.Value`, once the deferred sequence declined to recover it) and re-raising a
stored instance resets the trace to the re-raise point. So **every panic in the corpus reported the
same deepest frame — the defer drain — regardless of where it actually faulted.** That reads as
a defect in the defer machinery, and it hid the real one: nine of `time`'s failures were filed as a
shared "nil pointer dereference in the defer drain" when they were one nil-receiver deref in
`Location.lookup` (see the normalization idiom above), invisible until the trace was honest.

Two changes, both at the layer that owns the fact:

1. **`PanicException.StackTrace` reports the panic SITE first, then the frames it unwound through** —
   the closest a CLR exception can come to Go's single uninterrupted traceback. `PanicTrace` already
   held the origin; overriding the property is what lets consumers see it without any of them knowing
   the panic machinery exists. With no origin recorded the base trace is returned unchanged, so the
   override only ever *adds*.
2. **The origin is snapshotted at the ADOPTION POINT, `RuntimeErrorPanic.TryAsPanic`** — the one place
   a .NET exception becomes a Go panic. A mapped runtime error (nil deref, divide by zero) is
   synthesized there and was never thrown at the fault, so only the incoming exception carries those
   frames; once `TryAsPanic` returns, they are gone. Doing it in each *adopter* covered only panics
   that passed through a frame — a function that never defers gets no frame, so its fault
   travelled raw to the reporter, which synthesized a brand-new panic with **no trace at all**. That
   was five of the nine `time` rows: `panic: …` and nothing else.

(Guarded by `GolibTests.PanicTracebackTests`: a synthesized runtime-error panic escaping a `GoFrame`, an
explicit `panic()` surviving the re-raise, the same runtime-error panic adopted with **no** frame
anywhere between fault and reporter, a recovered panic that must not be reported at all, and a panic
with no origin snapshot falling back to its intact base trace. Not a behavioral test: no converted Go
program reads a CLR stack trace, so there is nothing to output-compare — the Go-observable half is
`runtime.Stack`, covered above.)

## `runtime.Callers` / `Frames.Next` walk the managed stack projected to GO-LOGICAL frames

Go's programmatic traceback — `pc := make([]uintptr, N); n := runtime.Callers(skip, pc)` expanded by
`runtime.CallersFrames(pc[:n])` — bottoms out in machinery with **no managed form**: `Callers` →
`callers()` opens with `getcallersp()`/`getcallerpc()` (assembly intrinsics) and hands the raw stack
to the runtime `unwinder`, and `(*Frames).Next` resolves each PC through `findfunc`'s linker-built
`funcInfo` tables. Converted faithfully they compile, then die on the first step — `io`'s
`TestMultiReaderFlatten`/`TestMultiWriterSingleChainFlatten` (relative stack-depth asserts, the
flatten optimization's only observable) threw `getcallersp: … not implemented` from inside
`runtime.Callers` itself.

The fork is the PROCESS-CONTROL one (section above): both API **contracts** — "record the calling
goroutine's frames as opaque PCs" and "expand PCs to function/file/line" — the CLR answers natively,
so `Callers` and `Frames.Next` are hand-owned in `runtime`'s `managed_impl.cs`
(`manualConversionFuncs["runtime"]`) over `System.Diagnostics.StackTrace`, while **`getcallersp`
stays an honest `NotImplementedException` stub**: a caller's stack pointer has no managed answer, so
the chain is severed at the API boundary that does — the same severing rule the reflection bridge
applied at `methodName`. `CallersFrames` itself is pure Go (slice bookkeeping) and stays auto.

What makes the projection *semantically* faithful is the **Go-frame filter**: a managed frame counts
only when it is a function the **Go source declares** — a free function or `this ref` receiver on a
`go.*` `<pkg>_package` class, a method on a struct nested in one, or a function literal (its compiler
display class nests in the same scope). go2cs **dispatch machinery is invisible**, exactly as Go's
interface dispatch adds no frame: generated adapter shells (any `IGoAdapter`) and go2cs-gen's
synthesized forwarders (`[GeneratedCode("go2cs-gen", …)]`, e.g. RecvGenerator's `ж`-overloads) are
dropped, as is everything outside a package class (golib, the BCL, the test host). Without the
filter, one Go-level interface call contributes 2–3 CLR frames and every relative-depth assert is
off; with it, **depth deltas between two `Callers` calls on one goroutine match Go's logical model**
— `io`'s `readDepth == myDepth+2` holds bit-exactly. Absolute depth still reflects the managed
host's own frames below `main`/the test runner, which cancel in any same-goroutine delta.

PC values are **opaque interned tokens** (index+1 into a process-lifetime record table keyed on
module × method-token × IL offset; 0 stays the invalid sentinel), never addresses — stable across
recurrences so pc-equality behaves as in Go, resolvable by any later `CallersFrames` walk, like Go's
permanent PC space. `Frame.Function` uses the Go spelling (`goFrameName`: `io_test.TestCopy`,
`runtime/debug.Stack`, `Outer.funcN` for literals); `Frame.File`/`Line` name the **Go** position the frame
was converted from, read from the converted file's `[assembly: GoPositionMap]` record (the honest
converted-`.cs` position only for a frame with no record — see *What `Caller` can and cannot honor* below); `Frame.Func`
stays nil (contract-permitted) and
`FuncForPC` remains a stub, since a `*runtime.Func` has no managed referent. A PC the runtime never
minted resolves like Go's `!funcInfo.valid()` — skipped, not fatal — and `more` is computed
precisely over the remaining *resolvable* tokens, mirroring Go's two-frame prefetch. Known fidelity
edge, recorded: Go's `<autogenerated>` promoted-method wrappers can occupy PC slots in a raw Go
`Callers` capture, while here **all** synthesized wrappers (Go-side and go2cs-side alike) are
uniformly invisible — refine only if a consumer differential ever lands on it.

**A go/defer THUNK is a wrapper, and is elided.** Go compiles `defer f(args)` and `go f(args)` into a
`deferwrap`/`gowrap` closure marked as a wrapper, and `tracebackPCs` elides it: inside a deferred call,
`runtime.Caller(1)` names the deferring function at its deferreturn line (its closing brace, or the
executed return), and a spawned function's caller is `runtime.goexit`. The converter's thunk lambda is
that closure (`defer(() => where("x"), ref ᒐ)`, `goǃ(ᴛ1 => f(ᴛ1, "c"), v)`), and the converted source
carries no mark on it. The file's `GoPositionMap` record does instead: its seventh argument lists each
thunk by its body's 1-based line and UTF-16 column, which is the lambda's first sequence point. The
Go-frame filter elides a compiler-generated lambda whose first sequence point is a listed site. A Go
func literal is never listed there: the converter emits it as a block lambda, whose first sequence point is
its `{` in a Debug build and its first statement in a Release build, never the expression that follows a
thunk's `=> `, so it cannot sit at a thunk's position even when the Go source puts both on one line. The
behavioral `DeferThunkFrames` (tiering on) and `LineMarkerDeferEndTC0` (tiering off) pin every shape
against `go run`.

**A runtime error names the function that raised it.** Inside a deferred call Go's `runtime.Callers` finds
`runtime.gopanic`, then the runtime functions that called it, then the function that panicked. Each panic golib raises for Go's
runtime carries its kind (`PanicFaultKind`), and `faultFrames` gives that kind's functions and lines:

| Panic | Frames under `runtime.gopanic` |
|---|---|
| `panic(v)` | none |
| nil dereference | `panicmem`, `sigpanic` |
| integer division by zero, negative shift | `panicdivide`, `panicshift` |
| index or slice bound out of range, slice to array | `panicBounds64`, `panicBounds` |
| failed assertion of an empty interface, of one with methods | `panicdottypeE`; `panicdottypeE`, `panicdottypeI` |
| failed assertion to an interface, of a nil interface to one | `getitab`, `typeAssert`; `panicnildottype` |
| write to a nil map | `mapassign` or `mapassign_fast32`, `_fast64`, `_fast64ptr`, `_faststr`, by the key's kind and the element's size |
| send on a closed channel, by a statement or by a `select` | `chansend`, `chansend1`; `chansend`, `selectnbsend`; `selectgo` |
| `close` of a nil or closed channel | `closechan` |
| `make` with a size out of range | `panicmakeslicelen` or `panicmakeslicecap`, `makeslice`; `makechan` |

The rest have no kind, and `Callers` lists no panicking frames for them: a nil map with a struct or array key, an unhashable key, a
comparison of uncomparable values, an `append` past the address space. (Guarded by `RuntimeCallerFrames`, `panicframes.go`; the lines
by repoguard's `TestRootFrameLinesMatchThePinnedGoRoot`.)

**A panic that goes past functions with deferred calls keeps all its frames.** Each such function catches the panic, runs its
deferred calls and raises it again (`GoFrame.Run`), which starts a new .NET trace, so a handler further out saw a trace that began in
the middle: with one `defer mu.Unlock()` between the panic and the handler, `runtime.Callers` listed no panicking frame. The site now
moves on with the panic: the next deferring function's `Run` appends the stretch between the two and becomes the site's owner
(`PanicException.ExtendSite`). It moves only where every step is known: the `Run` that raised the panic again owned the site, and
the new trace starts with that `Run` and its function. So do the sites of the panics beneath it, for a deferred function that recovers
and panics again. It moves the same way through a deferring function that is itself a deferred call, such as an end method that the
caller defers and that defers, recovers and panics again, provided the trace still names the function that the `defer` registered
(a Release build can turn a forwarding call into a tail call, which drops the frame). A panic that a deferred function, a deferred
function literal or `defer panic(v)` raises during a normal return keeps its frames further out too, and so does the report of one
that nothing recovers where no function further out defers: the site then ends at the deferred call, and the crash report reads the
deferring function and its callers from the last re-raise (`crashExtendedSite`, guarded by `CrashDeferringFrames`). One that leaves a
range-over-func loop, a deferred built-in that panics itself, and a deferred method value kept in a variable still list no frames
there. (The deferred forms are guarded by `DeferredPanicStack`, output compared with Go.) Each function passed costs a panic about 3 µs; a normal return costs what it did. (Guarded by `RuntimeCallerFrames`, `panicpath.go`.)<!-- 2026-12-24, C4 (claude/c4-day-panic-frames): only the first three had
frames before (panic, nil dereference, division). -->

**The lines inside a literal that a literal returns.** A function literal whose one statement is a `return` becomes a C# expression
(`(handler next) => (nint n) => { … }`), on the line of the statement around it. What it returns is often another literal, as in
every middleware written in place, and the statements of that one have lines of their own. The collapse drops the position mark of
the `return` alone and keeps those of the returned expression (`returnedWithSentinels`, convFuncLit.go), so `runtime.Caller`,
`log.Lshortfile`, `slog`'s source and a stack read Go's lines there, and a deferred closure in it is recorded as one. (Guarded by
`CallerLineLiteralArgs`, `middleware.go`, output compared with Go, and `TestAReturnedLiteralKeepsItsLines`.)<!-- 2026-12-24, C4
(claude/c4-day-literal-lines): the collapse dropped every mark, so each line inside read the line of the `r.Use(` around it: 21 of the
row's 32 lines were wrong, and the same with 1.26.11.1. Two other rows' records move, and in Go's library only those of test files. -->

**A panic a deferred Go CLOSURE raises shows Go's chain.** When a deferred call panics, the rest of the
deferred sequence runs on top of `runtime.gopanic`, so Go's `runtime.Callers` from inside a later deferred
call, and its crash traceback, read that call, then `gopanic`, then the deferred function that raised the
panic, then the deferring function (`f.func1 | runtime.gopanic | f.func2 | f`, where `func2` raised). The runtime splices that chain where it can prove which
deferred function raised it. A Go func literal handed straight to `defer` is caught first by the deferring
function's own `GoFrame.Run`, exactly as a converter thunk is, and Go prints the closure's frame where it
elides the thunk. So the converter records each such literal in the file's `GoPositionMap` record: its
eighth argument lists the lambda's `{` and its first statement, the first sequence point in each
configuration. A site whose last Go frame is a listed closure is spliced; any other closure is not. The
literal is listed in its plain, parenthesized and argument forms
(`defer((@string v) => { … }, "argument", ref ᒐ)`). It is not listed in the variadic or multi-value spread
forms, where a thunk invokes the literal (`defer((ᴛ1, ᴛ2) => ((Action…)((…) => { … }))(ᴛ1, ᴛ2), …)`), so
the thunk is the deferred function. That chain is not spliced: Go shows the literal's frame there, and this
prints the deferring function alone. A missing splice, never a wrong frame. The same holds for a literal
inside a function hand-converted in a `*_impl.cs`, which the converter does not emit, and for an assembly
whose records predate the eighth argument. The read is the thunk rule's symbol read and shares its
no-symbol-file behavior: no PDB, no splice. Pinned by the behavioral `DeferredClosurePanicChain` against
`go run`, by GolibTests' `DeferredClosureChainTests` (Debug and Release positions, the unrecorded, no-PDB
and thunk refusals), and by the converter's `TestDeferredClosureSitesAreRecordedAndNothingElse`.<!-- B1, 2026-11-05, the BOARD row of 2026-10-24 ("a panic raised by a deferred Go CLOSURE loses its frames", option B): the record half is positionMapOperations.go's markDeferredClosureBody/ClosureSentinelMark; the splice is managed_impl.cs's isRecordedDeferredClosure in spliceableSite. -->

The position is a symbol-file property, so this is the **one symbol read a capture makes**. It is asked
only of a lambda in an assembly whose records list a thunk, and the answer is cached per method: an
assembly with no thunk opens nothing, and the `LazyCallersTests` witness ("a capture opens no symbol
file") holds as written. **With records but no symbol file** — a stripped or trimmed deployment, or
**Native AOT**, which has no PDB at run time — the read answers nothing, the provider's absence is
cached per assembly, and the thunk keeps counting as a Go frame: `runtime.Caller(1)` inside a deferred
call then names the thunk at the `go`/`defer` statement's line rather than the deferring function at its
deferreturn line. Capture neither throws nor slows per call in that case (`DeferThunkFrameTests` pins
both arms). The Native AOT reading is derived from the reader's code path, not measured.<!-- seat #42, 2026-10-29: the thunk elision is runtime's isRecordedThunk; the record half is positionMapOperations.go's thunkBodySentinel/encodeThunkSites. -->

**A deferring frame resolves to its one `GoFrame.Run` call.** The JIT can report a frame suspended in
its `finally { ᒐ.Run(); }` at IL offset 0, outside any statement that holds the call: at
`TieredCompilation=0` for a method-group defer (`defer(where, s, ref ᒐ)`), and under tiering for every
deferring method of `LineMarkerDeferEndTC0`. "The first call after" offset 0 would name the method's
first statement. A method holds exactly one `Run` call, so a frame whose callee is `GoFrame.Run`
resolves to that call wherever it is reported (`calleeSettledCallSite`); a method with two settles
nothing. Pinned by `DeferringFrameRunCallTests`.<!-- seat #42 F2, measured 2026-10-29 on linux Release -->

**A frame over a stack-held local resolves within the JIT's own region.** Where the optimizing C#
compiler keeps a local on the evaluation stack (`dup` where a local would be `ldloc`), no statement
boundary is stack-empty, so the JIT maps only its own boundaries: the instructions the stack is empty at,
and the instruction after a void call. A frame suspended in a call then reports the instruction after the
previous void call, which can be a whole statement before the call. The C# compiler holds the local only
where nothing pins it: one `u8` literal anywhere in the method kept the local in a slot. The suspended call
lies between the reported offset and the next such boundary, read from the IL by one stack-depth pass
(`ilBoundaryOffsets`). Where that region holds exactly one call of the frame's callee, that call is the
answer (`regionSettledCallSite`). The rule fires only where today's reading is provably wrong: it names a
direct `call` of another method, and the statement settle found nothing, zero calls of the callee or more
than one. Any indirect call keeps today's reading, named or in the region: a virtual or interface call, a
`calli` or a delegate `Invoke`. So do zero or two calls of the callee in the region. Tier-0 frames are
exact on a unique match. Optimized frames (tiering off, Tier1, OSR) are partial: the optimized map keeps
fewer boundaries, so the region may not reach the call. The rule can move one wrong line to another,
never a right one to wrong. Pinned by `StackRegionCallSiteTests` and the behavioral
`CallerLineStackLocal`.<!-- seat #55, measured 2026-10-31 on windows Release: CallerLineStackLocal 4 of 6 shapes one line early at master at tier-0, tiering off and Tier1, 6 of 6 right after; CallerLineMultiLine's pkgSlice elements 2 and 3 right at tier-0 after, unchanged at tiering off. -->
One optimized shape it cannot reach: with tiering off, a frame whose reported offset is IL 0, where the
method's first instruction is a constructor `newobj` rather than a call, names no call of its callee in that
region, and a callee the method calls more than once cannot be told apart, so the frame keeps the method's
first line. The behavioral `CallerLineCallSite` reads it at S3, S4 and S5 with tiering off (Go's lines 60, 63
and 65; the converted frame's 47), and reads Go's lines at tier-0 and Tier1.<!-- seat #51 r2, COORD's ruling
2026-10-31: a disclosure, and bending the emission to re-pin the receiver is ruled out (owner). Measured windows
Release at r2 ff8073e372 against master 8b993b7b1d, two readings per config: master's emission reads 9/9 at
tier-0, tiering off and Tier1; #51's, which drops the u8 literals that kept `e` in a local slot, reads S3, S4 and S5
false with tiering off only. The frames report IL 0 (native 810, 1127, 1446); the region [0,7) holds only the E
constructor's newobj; line() is called 9 times and Info twice. At the report, S3's and S4's line() and S5's Info
read 47. -->
A second, at tier-0 only: where a slice literal's elements are calls of one callee, its lowering (`newarr`, then
`dup` and `stelem` per element) keeps the array on the evaluation stack across the whole initializer. The stack is
never empty between the elements, so the initializer is one region holding every element's call, every element's
frame reports the same offset, and the rule settles nothing: each element keeps the literal's first line. Tiering off
reads the same either way, so the configuration of record is unchanged. It shows in `CallerLineMultiLine`'s
`GO2CS_CALLER_LINE_ALL_SHAPES` row, pkgSlice [60 60 60 60] against Go's [60 61 61 62], and in runtime `TestLineNumber`
at the tiered default, where sliceLit[1], [2] and [3] read sliceLit[0]'s line.<!-- seat #54 x #55, COORD's ruling
2026-10-31 (ledger 7191e7bd4c): not in-hop, a disclosure; post-hop, R scouts a per-element spill lowering that keeps
#54's tiering-off gain. Measured windows Release, one axis: the same emission and build, golib's builtin.cs and
SliceLiteral.cs at master 8b993b7b1d (#54, newarr/dup/stelem) against 2334e8949c (before #54, an InlineArray element
ref stored with stind, the stack empty after each element), two readings per config, no spread. pkgSlice, read from
the static constructor's frames by a probe in line() only: #54's frames all report IL 36 (native 213, 252, 294, 336),
its calls of line() sit at 44, 52, 60 and 68, and its boundaries are [0,36,84,106,166], so [36,84) holds four calls
and the settle returns -1; before #54 the boundaries were [0,36,44,58,72,86,100,...], the frames reported 44, 58, 72
and 86, and the settle named 52, 66, 80 and 94, Go's lines. Tiering off, both arms' frames report IL 36: [60 60 60 60]
either way. TestLineNumber at the tiered default: before #54 12 asserts fail and every sliceLit reads Go's line; at
#54 11 fail, with sliceLit[1..3] at firstLine+24 (want +25, +25, +26), while compLit[0].lineA, compLit[0].lineB,
compLit[1].lineA and compLit[2].lineB go wrong to right. Tiering off, #54 takes the row from 17 to the disclosed 12. -->

**The two test-variant suffixes are NOT symmetric — `_internal_test` is stripped, `_test` is kept.**
`goFrameName` derives the reported import path from the emitted namespace plus<!-- history: 2026-08-26 -->
package-class name, and the `-tests` pipeline emits a package's two test variants as two separate
classes: `<pkg>_test_package` for an external suite (`package slog_test`) and
`<pkg>_internal_test_package` for an in-package one (`package slog`). Go treats those two cases
differently, measured against the go1.26.10 toolchain on linux/amd64 rather than reasoned about:<!-- first measured against go1.23.12; re-measured with go1.26.10 at the 2026-10-25 docs review, same names -->

| the test file declares | Go names the frame | why |
|:--|:--|:--|
| `package callerprobe` (internal) | `callerprobe.TestInternalCallerName` | the file is compiled INTO the package under test, so there is no separate package to name |
| `package callerprobe_test` (external) | `callerprobe_test.TestExternalCallerName` | a genuinely separate Go package, and Go spells it |

So `_internal_test` is a go2cs emission detail that must be stripped back off, while `_test` is a
fact about the Go build that must survive. The tempting generalization — strip any trailing `_test`
— is wrong in a way a validated test already measures: `runtime/debug`'s own `TestStack` greps a
rendered traceback for `runtime/debug_test.(*T).ptrmethod`.

The position-map design (§8) records that these two suffix rules<!-- [`DESIGN-position-map.md`](../phase4/DESIGN-position-map.md) (internal record, unlinked 2026-10-26, OQ-1) -->
retire from the FILE half (which is RECORDED, so nothing is derived from a namespace any more) but
"remain necessary and unchanged for the FUNCTION half"; the internal-test half of that rule was
never implemented there, and the leak was **systemic to the `-tests` pipeline rather than
package-specific** — every converted suite that inspects caller info saw it. `log/slog`'s
`logger_test.go` asserts `wantFunc = "log/slog.TestCallDepth"` and got
`log/slog_internal_test.TestCallDepth`; the fix moves that row from 190 to 194 matching verdicts
(`TestCallDepth`, `TestJSONAndTextHandlers` and its `/Source` + `/Source/json` subtests, plus
`TestRecordSource`'s depth-1 case). (Guarded by `GolibTests/CallerFrameTestVariantNamingTests`,
which pins all THREE emitted shapes — production, internal-test, external-test — in one file, so
neither rule can be "fixed" into the other; measured failing-first, the guard reports exactly the
internal-test shape and leaves the other two green.)

**A frame set read at Release + `DOTNET_TieredCompilation=0` is the set of frames the JIT chose to
KEEP — literal-frame naming is inlining-dependent, and at the validation configuration of record the
frame can simply be gone.**<!-- history: 2026-09-04 --> `Frame.Function` can only name a function literal while
that literal's own frame is on the stack, and the CLR's `StackTrace` does not report inlined frames
— the same fact `captureCallers`'s `[MethodImpl(MethodImplOptions.NoInlining)]` pins one layer down.
Tiering is what had been hiding it: a test method runs ONCE, so under default tiering it is jitted at
tier 0, where nothing is inlined and the literal frame is always there. The validation configuration
of record is **Release with tiering off**, i.e. full optimization from the first call — and there a
one-expression lambda is inlined into its enclosing method, leaving the `.funcN` suffix nothing to
attach to. Measured on `CallerFrameTestVariantNamingTests`, one build, both configurations: all
three literal shapes answered the ENCLOSING frame at TC0
(`litguard/probe.recordedOuterLiteralFrame` for a guard wanting `…recordedOuterLiteralFrame.func2`)
and were green under default tiering. The guard now carries
`[MethodImpl(MethodImplOptions.NoInlining)]` on the **lambdas** as well as on the enclosing methods
— an attribute on a lambda expression reaches its synthesized backing method (verified in an
isolated probe: `implFlags=NoInlining`) — so what it measures is the naming rule rather than an
inlining budget.

The naming rule itself is unchanged; what is recorded here is the **reading**. Anything that
consults a frame set at Release+TC0 — a relative-depth assert, a count of host frames, a traceback
grepped for a literal's name — is reading an inlining decision unless every frame it depends on is
pinned, and a frame inlined away is indistinguishable from one the Go-frame filter above declined to
report. In converted code the converter does that pinning: a function on a `runtime.Caller`/`Callers`
path is emitted `partial`, and go2cs-gen writes its declaring part with
`[MethodImpl(MethodImplOptions.NoInlining), DynamicSecurityMethod]` (the second attribute also stops
the CLR from tail-calling it), while a function literal on such a path carries
`[MethodImpl(MethodImplOptions.NoInlining)]` inline — see
[The no-inline mark rides a generated declaring part](source-generators.md#the-no-inline-mark-rides-a-generated-declaring-part).
Same family as reflect's `valueMethodName`, whose faithfully transcribed stack climb was
correct in Debug and could not work in Release, and which was replaced by a `[CallerMemberName]`
thread precisely because a compile-time constant is the one answer no tiering or inlining decision
can move<!-- [`DESIGN-reflection-bridge.md`](../phase4/DESIGN-reflection-bridge.md) (internal record, unlinked 2026-10-26, OQ-1) -->; and the sibling of
the tier-0 liveness rule recorded further down this section, where the same "test methods run once,
so they are jitted at tier 0" fact makes a GC-lifetime local look permanently live. (The literal's
COUNTER is recorded rather than derived — the position-map design, §8 — which is orthogonal to whether the
<!-- [`DESIGN-position-map.md`](../phase4/DESIGN-position-map.md) (internal record, unlinked 2026-10-26, OQ-1) -->
frame exists to be named at all.)

**`runtime.Caller` works by severing the FUNNEL, not by hand-owning another public API.**
Hand-owning only the exported `Callers` (above) would leave<!-- history: 2026-08-07; Callers 2026-07-31 -->
`runtime.Caller` — the far more widely used of the pair — still dead: its auto body calls the
*lower-case* `callers`, and that is the declaration whose first statement is `getcallersp()`. Four
call sites go through it (`Caller`, `mprof`'s profile recorders, `proc`'s `createstack`,
`tracestack`), so `callers` is the single funnel and hand-owning **it** is one entry on
`manualConversionFuncs["runtime"]` that fixes all four — and leaves `Caller` auto-converted and
Go-shaped, which hand-owning `Caller` would not. Go's own comment on the declaration says the same
thing from the other side: "almost identical to `Callers`", linkname'd by the ecosystem, signature
frozen — an API boundary with a managed answer.

The two differ in exactly one way that the managed walk has to encode: `Callers(0, pc)` names *its
own* frame, while `callers(0, pcbuf)` names *its caller's* (Go's body starts the unwinder at
`getcallerpc()`/`getcallersp()`, one frame up). The walk therefore lives in a private
`captureCallers`, and each entry point passes its own frame budget — `Callers` → `skip + 1`,
`callers` → `skip + 2` — because **every hop is itself a Go-source frame by the filter above**: they
are all declared on `runtime_package`, so the walker cannot exclude them structurally. All three
carry `[MethodImpl(MethodImplOptions.NoInlining)]`: the CLR's `StackTrace` does not report inlined
frames where Go's unwinder does (through the compiler's inline trees), so an inlined hop would
silently shift every answer by one. Guarded by the `RuntimeCallerFrames` behavioral test, which
asserts *relations* between frames rather than absolute positions — chiefly that `callerLine()` and
`wrapGrand()` invoked **on one source line** must report the same line, an equality that breaks
under an off-by-one in either direction (positive control: `skip + 1` in `callers` flips three of
its eleven output lines). The suite builds Debug, where nothing is inlined, so the guard was also
run against a **Release** build of the same program — identical output, so the pins hold under the
optimizing JIT and not merely under the one that could not have broken them. `io`'s validated flatten
asserts pass unchanged.<!-- 59/59 at the time -->

**The walk reads the top of the stack, and goes on only when it needs more.** Go stops when the buffer is full, so `runtime.Caller(1)` costs the same at any
depth. .NET's `StackTrace` always takes the whole stack: a log line that asks for its caller paid 650 microseconds 4,000 calls deep. `captureCallers` therefore fills the
internal class that `StackTrace` itself is filled from (`System.Diagnostics.StackFrameHelper`) and sets its bound, which `StackTrace` leaves open. The frames are
made by the same constructor, so they are the same frames. A .NET without one of the members, a program published with Native AOT and a process started with
`GO2CS_WHOLE_STACK=1` take the whole `StackTrace`: the same answer, at the old cost. Guards: GolibTests' `LiveStackTests`, which names a .NET that lacks a member and
compares the two ways frame by frame (literals, goroutines, a panic in progress, thousands of calls deep); the behavioral row `CallersFromDeepDown`, against Go.
<!-- src/core/runtime/livestack_impl.cs (`private sealed class LiveStack`). Measured 2027-01-01 on .NET 10.0.15, linux/amd64. -->

**What `Caller` can and cannot honor.** `pc` is the same opaque interned token `Callers` mints, and
`ok` is exact — including the past-the-stack case, which returns Go's zero values with `ok == false`
rather than inventing a frame. Measured against a Go control on the two things a caller actually
does with a `pc`: `runtime.CallersFrames([]uintptr{pc}).Next()` — the branch `log.Output` takes when
a `pc` is supplied — **resolves** to the same file/line `Caller` returned, while
`runtime.FuncForPC(pc)` returns **nil**, which is Go's own `!funcInfo.valid()` answer rather than an
error or a fabricated `*Func` (the inverse-atomic rule: a `*runtime.Func` has no managed referent, so
none is minted). One fidelity edge in the same probe: `Frame.Function` renders the *emitted* method
name through `goFrameName`, so the program's own top frame reads `main.Main`, not Go's `main.main` —
the same "a candidate's EMITTED name is not always its GO name" class recorded elsewhere.
`file`/`line` name the **Go** position, consistent with `Frame.File`/`Line` above: the converter
emits one `[assembly: GoPositionMap]` record per converted file into its package's `package_info.cs`
(`GoPositionMapAttribute.cs`)<!-- [`DESIGN-position-map.md`](../phase4/DESIGN-position-map.md) (internal record, unlinked 2026-10-26, OQ-1) -->, and the
runtime maps a frame's C# position through it. File and line come from that one record, so a frame
either reports a Go position that exists or, with no record, its honest converted `.cs` position —
never a pair composed from two sources. That serves a test that asserts the *Go* file's own
geometry: `log`'s `TestAll` pins `` `.*/[A-Za-z0-9_\-]+\.go:(63|65):` `` — the `.go` extension and the
exact line numbers of the `Printf`/`Println` calls inside `log_test.go` — and the position map is what
satisfies it. Without it, `log`'s `Lshortfile` prefix reads `log_test.cs:67: hello 23 world`
where Go produces `log_test.go:63: …`; that is not a disclosure candidate, because unlike
`alloc-profile` or `codegen-liveness` it was satisfiable at a layer go2cs owns.

**A `//line` or `/*line*/` comment gives the file and the line, as in Go.** goyacc and other generators write them, so that
an error names the grammar and not the generated parser. Such a comment can name another file or a smaller line, and then two
places of one Go file have one line. The record of such a file therefore has the lines of the file as it stands on disk, plus
one for each such comment above the place, and its ninth argument says what Go reports for them. For a file `main.go` with
`//line gram.y:10` on its line 5 and `/*line :3:1*/` in the middle of its line 8:

<!-- illustration: not converter output -->
```csharp
[assembly: go.GoPositionMap("main.go", "main.cs", "AA0q…", "", "", "11=at/1/1/1", "", "", "1=0:1,7=1:10,10=1:3\ngram.y")]
```

From line 7 of the record on, Go reports file 1, `gram.y`, from its line 10 up; from line 10 on, `gram.y` from line 3 up. File
0 is `main.go` itself. The name is reported as the comment has it, so `gram.y` stays without a folder, and a comment without
a name, `//line :7`, gives `??`. A file whose comments name no file and never go back, such as every file without one, has
the lines Go reports in its record and no ninth argument. In a file that imports `"C"`, the comments that cmd/cgo writes to
name the file itself do not count. (`lineCommentPositions.go`; guarded by the `LineComments` behavioral test.)

A hand-owned (`[module: GoManualConversion]`) file is not converter output, so it gets no generated record and its
frames report their `.cs` positions. The one exception is a goroutine's creator: each hand-owned file that starts a
goroutine with `goǃ(` carries one hand-kept `GoPositionMap` record that maps each such line to the Go line of the `go`
statement it replaces, and maps no other line, so a traceback's `created by` line names the Go position as Go's does.
The guard `TestHandOwnedGoStatementsMapToGo` checks every tracked hand-owned file under `src/core` against the pinned
GOROOT: one record per file, each `goǃ(` line mapped to a Go `go` statement, and every other line left unmapped.
<!-- src/go2cs/internal/repoguard/handOwnedGoStatementPositions_test.go:283 `func TestHandOwnedGoStatementsMapToGo(t *testing.T) {`;
     example: src/core/net/windows/lookup_windows.cs:64 (`[assembly: go.GoPositionMap("net/lookup_windows.go", "lookup_windows.cs",`). -->

**The path is SPELLED Go's way, whichever file it names.** Which source a frame's path points
at and how that path is written are separate questions, and only the first is deferred. Go records
source paths with **forward slashes on every platform**: measured on Windows,
`runtime.Caller`/`CallersFrames` there answer `<GOROOT>/src/runtime/proc.go` with forward slashes, never the
host's native separator. The CLR hands back whatever the PDB holds, which on Windows is
backslash-separated, so without normalization a program would answer `…\log_test.cs` where
Go would have answered `…/log_test.go` — a divergence in the *spelling* on top of the deferred
one in the *target*. `goSourcePath` (`runtime/managed_impl.cs`) applies Go's rule at the two<!-- 2026-08-19 -->
places a frame's file reaches a program — `internCallerFrame`, which every `Caller`/`Callers`/
`CallersFrames` answer is interned through, and `appendGoFrames`, which renders `runtime.Stack`'s
traceback. This is a fidelity fix, not a cosmetic one: the string is observable, Go's own suites
match patterns against it (`flag`'s `TestDefineAfterSet` asserts `` `.*/flag_test.go:.*` ``), and
converted `path/filepath` accepts either separator on Windows exactly as Go's does, so no consumer
pays for the normalization. It also makes `log`'s `Lshortfile` trim work, since that trim looks for
the last `/`. Guarded by `RuntimeCallerFrames` (five assertions across `Caller`, a
`Callers`/`CallersFrames` walk, and a rendered traceback; trivially true on a forward-slash host, so
the guard bites on Windows, where the two spellings differ).

Why the position map is a side-car record rather than `#line` directives: **`#line` by itself does not close it.**
Measured — a `#line 852 "<GOROOT>/src/flag/flag_test.go"` region does make
`StackFrame.GetFileName()`/`GetFileLineNumber()` answer with that file and line, so the PDB route
needs no golib change; but Roslyn **resolves and normalizes the directive's path**, and no spelling
of it survives with forward slashes on Windows (absolute, unix-rooted and relative forms all came
back backslash-separated). `#line` therefore supplies the `.go` extension and the Go line, and the
separator normalization above supplies the rest — the two halves compose, and `#line` does not close
`.*/flag_test.go:.*` on its own. One qualifier measured in the same probe, so the claim is about the
directive and not about Roslyn generally: the **`PathMap` compiler option** *does* emit a
forward-slash path (`-p:PathMap=<GOROOT>\src\=/goroot/` yielded
`/goroot/flag/flag_test.go`), so a `#line` emission could in principle carry the separator itself.
It is the worse instrument for this even so — it is a whole-compilation option that rewrites every
source path in the PDB, the emitted `.cs` positions included; it needs the GOROOT prefix as a
per-package build property; and it does nothing for `runtime.Stack` or for any frame reached without
a directive. `goSourcePath` covers all of those with no build-time configuration, which is why the
separator half is settled at the runtime rather than at the compiler.

Two further costs the arc should be priced with, both measured rather than argued: a CS diagnostic
inside a `#line` region reports its position in the **Go** file
(`…\flag_test.go(854,17): error CS0029`), which relocates every compile diagnostic in the corpus
away from the emitted C# the census workflow reads; and a per-statement emission adds roughly
**28–47%** more lines to a converted file (measured on `flag/flag.cs`, `strings/strings.cs` and
`edwards25519/edwards25519.cs`), interleaved between every statement, against the project's
reads-like-Go goal. The side-car record the arc chose pays neither: it lives in `package_info.cs`, never in
the converted source.

### Package initialization's frames are `init`, `init.funcN` and `init.N`

Go names the frames of package initialization by role, not by the C# member that carries them, and
`goFrameName` (the one site every reader goes through: the traceback and its `created by` line,
`runtime.Callers` / `CallersFrames` / `FuncForPC().Name()`, a func value's name) maps them:

| Go source | Emitted as | Frame name (Go 1.26.10) |
|---|---|---|
| a package-level var initializer | the package class's static constructor (`.cctor`) | `pkg.init` |
| a func literal inside one | a lambda in that static constructor | `pkg.init.func1`, `pkg.init.func2`, … |
| the package's `init` functions | methods `init`, `initΔ1`, `initΔ2`, …: `[GoInit]` in the standard library, plain methods its `ᴛᴛinit` calls outside it | `pkg.init.0`, `pkg.init.1`, `pkg.init.2`, … |
| a func literal inside an `init` function | a lambda in that method | `pkg.init.2.func1` |
<!-- Frame names first measured with Go 1.24.13; re-measured with go1.26.10 on linux/amd64 at the 2026-10-25 docs review
     (main.init, main.init.func1, main.init.0, main.init.1, main.init.2.func1), unchanged. -->

The first two rows are a var built eagerly. A var built on its first read (a `[GoLazy]` holder class; see
[Package-Level Variable Initialization Order](../ConversionStrategies.md#package-level-variable-initialization-order))
runs its initializer from that holder's static constructor instead, and the guards below cover the eager form.

Go numbers `init` functions in the order its compiler sees them — files in filename order, then
declaration order — and the converter's `Δ` counter follows that same order (measured on a three-file
probe), so `initΔK` → `init.K` is exact. Only package initialization is renamed: a module-initializer
method, or, outside the standard library, a static parameterless method of a package class that declares
`ᴛᴛinit` (Go reserves `init` at package scope, so nothing else there is spelled that way). A Go method or
helper spelled `init` keeps its name, and the converter's import hooks (`initᴛᴛimport…`) never match. A variable that
Go's dependency order initializes in a method of its own, `initᴛname`, is in Go's `init` as well.

**What runs the initialization is no frame.** Outside the standard library a package's generated `ᴛᴛinit` runs it, called by
the C# entry point and through `ᴛᴛinitImports`. Go has `runtime.doInit1`, `runtime.doInit` and `runtime.main` there: those are
what `runtime.Callers` answers, with Go's lines, and a printed stack ends at the initializer, as Go's does. Any other
frame in a generated file (`*.g.cs`, `package_init.cs`, `package_info.cs`) has the position `<autogenerated>:1`, Go's own words
for a function its compiler makes, and never the path of the machine that built the program.
<!-- 2026-12-24, C4 (claude/c4-jan-init-frames): at 2f38cb506a a debug.Stack() in an initializer listed main.ᴛᴛinit.func0(), main.ᴛᴛinit() and main.main(),
     each with the full path of a generated file on the machine that built the program; Go's test/fixedbugs/issue29919 stopped on it, and passed with 1.26.11.1.
     The main goroutine's runtime.main beneath main.main: the same day, C5 (claude/c5-callers-below-main), below. -->

Beneath `main.main` stand `runtime.main`, at the line that calls it, and `runtime.goexit`. The walk of the main goroutine adds
them where `main.main` is its bottom frame, so `CallersFrames` answers `more` true with `main.main`, as in Go. A loop that
stops where `more` is false never looks at the last frame: that is how `github.com/sirupsen/logrus` looks for the caller of a
log call, and a call directly in `main` had none. A printed stack ends at `main.main`, as Go's does (row `CallersBelowMain`).

**Limit, stated rather than guarded.** A literal in a var initializer has no recorded counter (it is
outside every function declaration), so its `N` is Roslyn's 0-based lambda ordinal within the static
constructor, plus one. That is exact when a package's var initializers sit in one file; where they span
files, the order Roslyn merges them into the one static constructor and Go's package-wide counter may
differ.

**Guards.** `InitFrameNameTests` (GolibTests) pins each shape against hand-written stand-ins, the
plain init functions of a package class with `ᴛᴛinit` included and the stack beneath them, with a plain method named `init` on a
class without one as the control; the `InitFrameNames` behavioral project compares a program's frame
names, and the stacks of its initialization, with `go run`; repoguard's `TestRootFrameLinesMatchThePinnedGoRoot` holds the lines.

## `codegen-liveness` — a frame holds what Go has already dropped

A second disclosed-divergence class alongside `alloc-profile` (a label since retired in favor of
`deferred`/`structural`; see below), first pinned by `sync` (packages
`TestOnceXGC` ×3 subtests and `TestPoolGC`). Go's GC consults **per-safepoint liveness maps**: a
local dies at its last use, even in the middle of a running function. The CLR's GC info is
conservative in two ways that a GC-lifetime test can see from inside its own frame:

* **Tier-0 / MinOpts codegen reports every frame local live for the whole method.** Every test method
  runs *once*, so it is jitted at tier 0 — in Release as well as Debug — and the pipeline builds the
  test host unoptimized on top of that. Measured: a bare `byte[]` local is still alive after a full
  blocking collect, and becomes collectible under `DOTNET_TieredCompilation=0`.
* **A by-value struct argument larger than a machine word is passed by hidden reference.** A
  `slice<T>` is four words, so the x64 ABI makes the caller materialize a stack temp and pass its
  address — address-exposed, therefore untracked, therefore reported live for the whole frame. This
  one holds in **fully optimized** code, which is what makes it provable rather than a build-flag
  artifact: a probe frame that registers a finalizer on `buf`'s storage releases it (finalizer fires)
  when nothing else touches `buf`, and pins it for the frame's lifetime when the frame merely passes
  `buf` by value to one function.

`TestOnceXGC` is unsatisfiable on the second point *at every layer go2cs owns*: its own body is
`f := fn(buf)`, and both `gcwaitfin()` checks happen inside that frame. `sync.OnceFunc` genuinely
does drop the wrapped function — measured directly, the backing array is released after the first
call — so the disclosure covers the CLR's frame conservatism, not a retention bug. The two real bugs
the investigation *did* find (SetFinalizer keying on the pointer box; `Ꮡ`'s `in` parameter pinning the
array) were fixed at their layers first; only what remained was disclosed.

The class's bar and its standing measurements live with the roster's disclosure classes in
[Validated Test Packages](../ValidatedTestPackages.md), key figures visible and derivations in the
provenance comments beside them. A tier-0 A/B shows the first point above disappears under<!-- 2026-08-30 -->
a Release publish with `DOTNET_TieredCompilation=0`, the default configuration, so no row carries<!-- 2026-09-02 -->
`execution: release-tc0` (`internal/weak` was the first to need it). `sync`'s
three `TestOnceXGC` subtest pins, and how they count toward its Disclosed column, are recorded with the
project's measurement data, and a census derives how `unique`'s GC rows move between matched and
`codegen-liveness` once its subtest names match Go's.
<!-- recorded in [DATA-alloc-pins-rand-sync](../phase4/DATA-alloc-pins-rand-sync.md);
     [CENSUS-type-name-erasure](../phase4/CENSUS-type-name-erasure.md) §8 derives the `unique` move
     (internal records, unlinked 2026-10-26, OQ-1) -->

## `host-limit` — the third disclosed-divergence class: what the test HOST cannot BE

`alloc-profile` (now `deferred`/`structural`) and `codegen-liveness` both name something the managed runtime cannot **measure**.
`host-limit` names something the converted test binary cannot **be** — a property of the deployment
shape rather than of an assertion.
<!-- history: ruled 2026-08-15 and first pinned by os/exec, whose 25 leaf rows under TestCommand and
     TestLookPathWindows carried it (their 2 parents rode the disclosed-parent aggregation rule, carrying no
     failure text of their own). -->

**The founding entry, retired: a relocatable single-file test executable.**<!-- retired 2026-08-27 --> Go's
test binary is statically linked, so a test may copy it and run the copy — `os/exec`'s `installExe`
does exactly that, and both of its `LookPath`/`Command` fixture tables are built on it. A converted
test host was then an **apphost**: a stub bound at build time to a managed assembly of the same base
name that must sit beside it. Copy the one file and hostfxr answered `LibHostAppRootFindFailure` —
`exit status 0x8000809a`, *"The application to execute does not exist"* — which was byte for byte
what the tests reported, and was the pinned signature. Satisfying it meant publishing every
converted test host self-contained single-file (~70 MB and a publish rather than a build, per
package). The `-tests` host publishes that way, so the copy runs, the 27
`os/exec` verdicts pass, and those entries were removed.

**The live entries** name other properties of the shape, and not every one retires through a shape
change. They are in `crypto/tls` (`TestBogoSuite`: BoringSSL's runner spawns the host once per case
inside Go's own 10-minute test-binary wall, and the run is bound by throughput rather than
start-up), `os` (`TestRemoveAllNoFcntl`, linux: a CLR-hosted child's own start-up `fcntl` calls
exceed the test's budget), and `syscall`
(`TestPrlimitFileLimit`, linux: the managed runtime's open-descriptor floor, which no named change
lowers). The roster's `host-limit` class lists each with its measurement and what retires it.

**The bar, and why the class stays narrow.** A `host-limit` entry must pin a **structural** property
of the current deployment shape — provable from how the artifact is built, not from how far an
implementation has got — and never an unimplemented-but-fixable defect. The distinction is the same
one that kept `log` out of the disclosures while it waited: `log`'s `TestAll` wants a `.go:63`
position, and a Go-source position map satisfied it exactly, so it was a deferred capability and no
disclosure (`log` validates on the position map).
Nothing about an apphost's binding is deferred work of that kind; it is what the artifact *is*.

**Why a disclosure rather than a capability gate**, when `unsupportedRuntimeCapabilities` then named
this very capability for `os_test.TestRemoveAllWithExecutedProcess`. The gate arm was built and
measured on `os/exec` first, and it fails on three counts:<!-- recorded in BOARD-next-validation-candidates -->
a gate keys on the
DECLARATION, so it withdrew 40 verdict rows where only 27 were failing, destroying 13 live agreeing
passes; it is self-defeating against a `TestMain` that asserts the whole suite ran, because greening
the suite is what arms that census (`helper command unused: "printpath"`, host exit 1, package
validates at no count); and it hides the very rows whose future passing is the signal the limit has
been lifted. A disclosure keeps every row running, visible and compared, so each entry **retires
itself**: once the shape gains its property the rows start passing, the disclosed count stops
matching, and the sweep fails until the entries are removed, which is how the founding entry left
once the host published single-file and `os/exec`'s rows passed.<!-- history: 2026-08-27 --> No gate entry
withdraws `TestRemoveAllWithExecutedProcess` on the single-file capability (guarded by
`TestNoEntryWithdrawsATestOnTheSingleFileHostCapability`); the test runs and reports a
verdict like any other row.
<!-- history: os's gate entry predated the ruling and outlived the capability, withdrawing
     TestRemoveAllWithExecutedProcess from both runs, until it retired with the withdrawal gate change. -->

## `deferred` and `structural` — the two labels every allocation-count disclosure resolves into

The two labels live in the schema and the roster guard together.<!-- ruled 2026-09-05 by the coordinator, owner-ratified the same day --> They exist because `alloc-profile` had come to carry two different claims under one
word. An `AllocsPerRun`-style assertion measures **Go's escape analysis** — a compiler optimization
the CLR JIT does not perform — rather than a behavioural property: the value written, read or
returned is identical on both sides. So such an assertion is **never disclosed as CLR-structural
merely because it fails today**; but it may be **deferred
against a named plan to reach it**.<!-- history: ruling #1 of 2026-08-02, and its amendment -->

| label | the claim | what the entry must carry |
|---|---|---|
| `deferred` | the CLR **can** meet the assertion in principle | `want`, `reading`, `plan` — all three, or the entry is refused |
| `structural` | **no** managed implementation can meet it, proved in the reason with the object Go keeps off the heap NAMED | no `plan` — naming one contradicts the claim |

**`deferred` is a commitment, not a quieter disclosure.** The plan is a
hard requirement: an entry with no executable plan is refused by the guard, and a plan whose design
record is retired without a replacement fails the row at its next sweep exactly as a regression would.
One plan may serve **many** entries by **mechanism family** — a box minted per address-take, an
element take, an out-parameter, an intermediate buffer in a string conversion — so the requirement is
met by family rather than by a bespoke design per entry.

**The three fields, and why each is required.** `want` is the assertion's own bound, readable without
opening the test. `reading` is the measured current value **with the configuration named**, because a
reading taken at another configuration is not comparable (Release with tiering off is the measurement
of record) and one with no tree named cannot be re-checked. **Nothing compares it with the run yet**<!-- stated 2026-09-23, ledger 03:37 X(5) -->: the loader and check-roster-format's 2c arm only
check that the field is present, so until a sweep-side comparator lands, each deferred
<!-- the comparator of [`DESIGN-allocation-counting.md`](../phase4/DESIGN-allocation-counting.md) §9 (v) (internal record, unlinked 2026-10-26, OQ-1) -->
entry's unit note is compared against its `reading` by hand at every sweep read, and a reading moving
**away** from the want is a finding. Every `reading` therefore LEADS with its per-run figure.
`plan` is the design record and increment that closes it.

**Which instrument's number goes in `reading`.** The converted host's own `AllocsPerRun` value, not a
separate probe's: that is what the assertion measures and what a regression must be measured in. A probe
over golib's own allocation sites counts a **different population** — a defer's delegate, a params
array and an interface box sit outside it — so a design record's ladder and the roster's printed
reading are two numbers, and an entry names both rather than letting either stand for the other.


**A structural FLOOR under a deferrable excess.**<!-- ruled 2026-09-05, from the reflect census --> An
entry can have both at once, and neither label alone is honest about it: `reflect`'s
`TestDeepEqualAllocs` rows want 0 at a signature where boxing a value type into `object` allocates by
construction — a floor of two per run — while the readings run to 53 objects, an excess of ordinary
reducible bridge work. `structural` would bury 51 reducible objects; `deferred` would name a want no
plan can reach. So a **deferred** entry may carry a `floor`: an object count greater than its want,
with a `proof` sketch beside it. Its retirement condition becomes *the host's reading equals the
floor*, and at that point the entry **re-labels `structural`** with the proof already attached and its
plan discharged. The plan requirement is unchanged — the excess is what the plan retires — and a floor
is a CLAIM the census can falsify: a segment reading zero where a floor was predicted retires the
floor, not the entry. Refused: a floor on a `structural` entry (that label claims nothing is
reducible), a floor with no proof, a floor that does not exceed its want (nothing is deferred, so the
entry is simply structural), and a floor beside a want that does not LEAD with its number — refusing
an uncheckable pairing beats guessing which number in a sentence was meant. `floor: 0` means absent,
which is sound because a legal floor is always at least 1.

<!-- The R3 shape, ruled 2026-09-23 (ledger 03:37 X(4) and O2); the 9 kvs exception is COORD's ruling, ledger
     3942e083ad. -->
**The uncounted-budget shape: Go's whole budget lies outside the counted population.** Some asserts budget a NONZERO number of allocations that Go spends entirely on objects
golib's counter never charges -- `log/slog`'s `2 pairs` wants exactly 2, and in Go those are the two
`any` conversions of its non-constant arguments, which the managed side performs as uncounted CLR boxes
(`9 kvs` is the EXCEPTION: its 10 includes one `Record.back` slice that both sides count, so once its
surplus is gone it reads COUNT 1 against an exact 10 and never reaches the BYTES arm; it carries NO
pre-declared end label, and its relabel is decided when it arrives).
Such an entry is
`deferred` on its COUNTED SURPLUS (every counted object is excess, because Go's budget sits outside the
count) and carries a **pre-declared end label of `alloc-count-semantics`**: when the plan has removed
the surplus, the count reads zero while bytes are nonzero, the host takes the BYTES arm, and the entry
relabels to the incomparable-unit class rather than retiring. That end label is declared ONLY for this
shape; no want-0 COUNT entry pre-declares one (a flip to BYTES there is a relabel trigger decided when it
happens), and whether a want-0 BYTES entry with a nameable uncounted residue belongs in
`alloc-count-semantics` is an open question.

**And a THIRD label stays, for a different reason.** `alloc-count-semantics` names an
assertion whose UNIT cannot be measured on the host — `reflect`'s `TestChanAlloc` wants 1 where our
counter is silent and the figure is bytes. That is not a bigger number, it is a different unit, so it
is neither deferrable nor structural. The three live labels are therefore `deferred` (measurable, can
be met, plan), `structural` (measurable, cannot be met, proof) and `alloc-count-semantics` (the unit
cannot be measured, stated). Only the bare `alloc-profile` label retires.

**Enforcement, in two places on purpose.** `loadTestDisclosures` refuses a malformed entry at compare
time, so a broken entry fails the sweep of the row that carries it; `check-roster-format.ps1` reads
**every** committed manifest in one pass, so a mislabelled entry is caught the day it lands rather
than at that row's next re-validation. Both refusals name the missing field. The bare `alloc-profile` label
is **legacy**: it still loads, because rows re-classify at their own next re-validation and never wholesale,
and an over-eager guard would take every unswept row down.

## The process ROOTS a converted program never gets from a Go bootstrap: `runtime.envs`, `os.runtime_rand`

Two of Go's cheapest facts about a running process arrive through machinery conversion cannot carry:
the environment is copied into `runtime.envs` by `goenvs()` during `schedinit`, and the temp-file name
source is `runtime.rand`, a per-M chacha8 PRNG the `os` package reaches by `//go:linkname`. Neither
producer survives — `schedinit` is Go's scheduler bootstrap and go2cs never runs it (every converted
runtime `init` carries the emitted comment *"not run; .NET is the runtime"*), and `runtime.rand` is
one more bodyless assembly declaration the [`PartialStubGenerator`](source-generators.md#source-generators) fills with a
throw. Both are supplied by hand-owned `*_impl.cs` companions with no `.go` counterpart, so a
reconvert never touches them.

**`runtime.envs` — `core/runtime/goenvs_impl.cs`.** `gogetenv`'s first act is to reject a nil
`environ()` with `throw("getenv before env init")`, so an unpopulated `envs` did not degrade the
lookup, it *killed the caller* — and then re-faulted inside its own traceback on the unimplemented
`getcallerpc`, presenting as a crash rather than as a missing value. The reach is not niche:
`runtime.GOROOT()` **is** `gogetenv("GOROOT")`, which is what `internal/testenv.GOROOT` calls, which
is what any Go test needing the toolchain calls (`path/filepath`'s `TestBug3486` is the first
operational hit). A `[ModuleInitializer]` is the faithful stand-in for `schedinit`'s slot — it runs
when the runtime assembly is first touched, before any converted Go code in it, exactly once — and
fills `envs` from `Environment.GetEnvironmentVariables()` in Go's own `"key=value"` wire form, which
is what `gogetenv` scans (`'='` at exactly `len(key)`) and what `syscall.Environ` hands back. The
SNAPSHOT semantics are Go's, not a simplification: `GOROOT`'s doc says *"the GOROOT environment
variable, if set at process start"*, so a later `os.Setenv` neither does nor should appear here.
Note this is the only *read* path that was broken — on Windows `syscall.Environ`/`Getenv` go straight
to `GetEnvironmentStringsW` and never consulted `envs`.

**`defaultGOROOT` is a LINK-TIME constant, so it arrives through its own environment variable.**<!-- history: this entry first read "defaultGOROOT is a LINK-TIME constant and stays empty — a separate, open root", when TestBug3486 skipped where Go passed; the -tests pipeline has since exported the root. --> `runtime.GOROOT()`
falls back to `defaultGOROOT` when the environment does not set `GOROOT`, and Go's is written by
`cmd/link` at build time (measured: with `GOROOT` unset, a real Go binary still answers
`runtime.GOROOT()` as its install directory). A converted assembly has no linker to write it, so the
same module initializer copies it once at start-up from the `GO2CS_DEFAULT_GOROOT` environment
variable (`goenvs_impl.cs`), and the `-tests` pipeline sets that variable, beside `GOROOT` itself, to the
GOROOT it converted from (`testConversion.go`). It is deliberately not the `GOROOT` variable: Go's own
tests run children with `GOROOT=` (runtime/debug's `TestStack`) and expect `runtime.GOROOT()` to fall
back to the link-time root, and an ambient `GOROOT` can name an unrelated Go install. A program
converted with `-trimpath=false` records the GOROOT of its conversion itself, as an untrimmed
`go build` does (`[assembly: go.GoDefaultGoroot("…")]`, stamped through its project file by
`defaultGorootStamp.go`), and that value comes before the variable, which a program started by a test
host inherits. With neither, `defaultGOROOT` stays `""` — exactly Go's own `-trimpath` case,
which `testenv.findGOROOT` handles by walking up from the working directory for `GOROOT/src/go.mod`
and, failing that, **skipping** the test. Fabricating a value at runtime (probing `PATH` for the Go
installation) would invent behavior Go does not have, so nothing does.

**`os.runtime_rand` — `core/os/tempfile_impl.cs`.** The throwing stub took out every `os.CreateTemp`
and `os.MkdirTemp` before either could pick a name, which is what made `io`'s `OffsetWriter` tests
infrastructure-error and what stopped `path/filepath`'s symlink tests from reaching `testenv`'s own
decision to skip them. What Go asks of `runtime.rand` *here* is stated by `tempfile.go` itself —
"a good chance the file doesn't exist yet - keeps the number of tries in TempFile to a minimum" — so
only two properties matter, and statistical quality is not one: the sequence must differ **across
processes** (a fixed seed reintroduces exactly the predictability Go moved away from) and it must be
callable from any goroutine (`CreateTemp` takes no lock). `Random.Shared` answers both — OS-seeded at
first use, every member documented thread-safe — and `NextBytes` fills the full 64 bits rather than
`NextInt64`'s 63, so the value is a faithful `uint64` even though `nextRandom` keeps only the low 32.
It is deliberately **not** a cryptographic source: security against a local attacker comes from
`O_EXCL`/`Mkdir` failing, exactly as in Go.

**Reach, measured** (history: the A/B taken when these two files landed) — an A/B over the two `*_impl.cs` files against one binary, with `path/filepath`
bucketed **per test** because its unrelated `FindFirstFile` root kills the host mid-suite and makes
every later verdict read `C#=""`:

| Package | Effect | What moved |
|:--|:--|:--|
| `io` | four more tests match<!-- 47 / 54 -> 51 / 54 --> | `TestOffsetWriter_Seek`, `TestOffsetWriter_WriteAt` and `TestWriteAt_PositionPriorToBase` (all three `infrastructure-error`: *"runtime_rand: … is not implemented"*), plus `TestOffsetWriter_Write` and its subtests (`fail`) |
| `path/filepath` | thirteen more tests match<!-- 34 / 55 -> 47 / 55 --> | 13 tests, every one of them the same shape: `skip` ↔ `skip` |

`path/filepath`'s entire gain is `testenv.MustHaveSymlink`'s bucket turning into **skips that match
Go's skips** — `runtime_rand` sat under `MustHaveSymlink`'s `os.MkdirTemp` probe, so C# could not
reach the point where Go decides it lacks the symlink privilege. What remained there then was two roots,
neither of them this one: **seven** tests reach the `FindFirstFile` struct-marshalling defect (one
hard `AccessViolation`, six `IndexOutOfRangeException` in `PinnedBuffer` — the same clobbered
`WIN32_FIND_DATAW`), and **one** is `TestBug3486` on `defaultGOROOT` above.

The `envs` half has its own **positive control**: export `GOROOT` into the host's environment and
`TestBug3486` *passes*, nothing else changed. That isolated the residual to the empty link-time
constant rather than to the snapshot; the `-tests` pipeline now exports both `GOROOT` and
`GO2CS_DEFAULT_GOROOT` to the host (above).

## `reflect.ArrayOf` composes a descriptor; it does not reconstruct a linker record

`ArrayOf(n, elem)` builds an array TYPE at run time, for a type no declaration in the program
produced. Go's own body cannot be converted usefully, and it does not degrade: before it assembles
its `arrayType` record (`Str`/`Hash`/`GCData`/`PtrBytes`/`Equal`, plus a `SliceOf` for the record's
`Slice` field) it looks the type up **by name** through `typesByString` → `typelinks()`, the
linker-built type table, which has no managed form and is a `NotImplementedException` stub. So every
call threw whatever it was asked for — `encoding/gob`'s `TestIgnoreDepthLimit` reports it as an
`infrastructure-error` rather than a failure — and the throw says nothing about the request: it is
the reconstruction of a **linker** record, which the managed bridge never needs.

golib's `array<T>` **is** the array type. The one part of a Go array type the managed emission
cannot hold is its LENGTH (C# has no const generic parameter for the `4` in `[4]byte`), and that is
exactly what the descriptor's **dims cargo** already carries for every declared array. So the whole
construction is the `(managed type, dims)` pair `abi.TypeOf` reaches from a live `[n]T` value. The hand-own
`reflect/value_impl.cs` builds it, beside its sibling constructor `PointerTo`:

<!-- source: src/core/reflect/value_impl.cs:4742-4764 -->
```csharp
public static Type ArrayOf(nint length, Type elem) {
    if (length < 0) {
        throw panic("reflect: negative length passed to ArrayOf");
    }
    System.Type? st = elementSysTypeOf(elem);
    …
    nint[]? elemDims = arrayDimsOfReflectType(elem);
    nint[] dims = new nint[1 + (elemDims is null ? 0 : elemDims.Length)];
    dims[0] = length;
    elemDims?.CopyTo(dims, 1);
    …
    return builtOver(abi.synthType(typeof(array<>).MakeGenericType(st), dims), elem);
}
```

**Interning is what makes it a round trip rather than a look-alike.** `canonType` keys the `ΔType`
wrapper on the managed type PLUS the dims rendering, so `ArrayOf(3, TypeOf(byte))` and
`TypeOf([3]byte{})` are the SAME canonical `reflect.Type` **by identity** — and `Len`/`Elem`/`Size`/
`Align`/`String`/`New`/`Zero` then agree because they read one descriptor, not because each was
separately made to agree.

**The dims COMPOSE**, and that is not a nested-array special case. The slot means *what `Elem()`
hands down*: an array consumes the head and passes the tail, while a pointer's and a map's dims pass
through unshifted. So `[n][3]byte` and `[n]*[3]int` are both spelled `[n, 3]`, and each accessor
takes back its own share. Repeated composition is therefore free, which is the shape `gob`'s
depth-limit test builds 101 deep.

What an array has **no slot** to hand down is a map KEY's dims: `abi.Type.Elem` descends those through a POINTER only. A channel's
direction goes into the managed type instead: `elementSysTypeOf` names a `chan<- T` element `SendChanᴅ<T>`, as the converter does for a
declared `[n]chan<- T`, and `abi.synthType` takes it out again where the channel is the type itself
([maps and channels](maps-and-channels.md#a-channels-direction-decides-an-assertion-a-type-switch-and-interface-equality)).

Guarded by the **`ReflectArrayOf`** behavioral test, whose every row is that identity claim. The
registry entry is `manualConversionFuncs["reflect"]["ArrayOf"]` (`manualTypeOperations.go`), which is
what turns the auto body into the placeholder the hand-own fills. Implementing `ArrayOf` alone does
**not** flip `gob`'s last verdict — `TestIgnoreDepthLimit` wraps its 101-deep array in a
`reflect.StructOf`, which is runtime struct synthesis over `System.Reflection.Emit` and a feature arc
of its own (covered in the next section).

The guard's nested rows compare against a declared **variable**. `var x [2][3]uint8` emits as
`new(2, () => new(3))` — the inner dimension is in the initializer, which is the source the bridge
recovers a declared array's length from. The empty literal `[2][3]uint8{}` once emitted as
`new array<uint8>[]{}.array(2)`, whose two elements were `default(array<uint8>)` (length ZERO), so
`reflect.TypeOf(lit).Elem().Len()` answered `0` where Go answers `3`; that converter emission gap,
independent of this hand-own, is closed — the literal now emits
`new array<uint8>[]{}.array(2, () => new(3))` (guarded by the `ArrayLiteralDeclaredLength` behavioral
test).

## `reflect.StructOf` MINTS a CLR value type, and then changes nothing else

`StructOf(fields)` is `ArrayOf`'s sibling one order of magnitude up. `PointerTo` and `ArrayOf` hand
`MakeGenericType` an **existing** managed type, because `ж<T>` and `array<T>` *are* the Go type; a
struct has no generic container to instantiate, so `StructOf` is the one caller that asks for a Go
type nothing declared and a real CLR **value type has to be minted** for it — with
`System.Reflection.Emit`, in golib's `GoStructSynthesis`.

The auto body dies where `ArrayOf`'s does, and one stub earlier than expected: measured, the first
throw is `addReflectOff` (from `runtimeStructField` → `resolveReflectType`), not `typelinks`. That is
the point rather than a detail — **everything past the validation loop is Go's runtime reconstructing
linker output** (`structTypeFixedN` prototypes, GC-program construction, `resolveReflectName` into
the linker's name blob, `unsafe_New`), so which stub is reached first is incidental. Both of
`reflect`'s *own* callers of `StructOf` are themselves such reconstructions — a fake struct
describing a func's argument frame (`initFuncTypes`), and `struct{S structType; U uncommonType; M
[n]Method}` to obtain an rtype followed in memory by a method array — so a hand-own owes them
nothing.

**What makes the mechanism honest is that nothing downstream is new.** Once the CLR type exists,
`abi.synthType` describes it exactly as it describes a converted struct, and `GoFields`,
`structLayoutOf`/`GoFieldOffsets`, `structFieldOf`, `FieldAliasBox`, `ZeroValueOf`,
`haveIdenticalUnderlyingType`, `GoTypeName` and `canonType` all run **unmodified** — not one of them
asks where a `System.Type` came from. A descriptor-only synthetic type would instead have grown a
second path in about ten places, and a green row would then prove the second path rather than the
bridge.

The mint carries five things, and each answers exactly one downstream reader:

<!-- attribute-shown: reflect.StructOf builds a CLR type at run time and puts the attributes on it itself -->
| Emitted | Read by | Why it cannot be dropped |
|:--|:--|:--|
| `[GoType("dyn")]` on the type | `HasGoName`, `GoTypeName` | a `StructOf` result is a Go ANONYMOUS struct: `Name()` must be `""` and `String()` must render structurally |
| a **parameterless constructor** seeding every array-kinded field | `GoReflect.FieldArrayDims` | an array field's Go LENGTH |
| `[GoTag("…")]` on a field | `goTagOf` | `StructField.Tag` |
| `[GoArrayDims]` / `[GoMapKeyDims]` on a field | `FieldStampedDims` / `FieldMapKeyDims` | the pointer-hop and map hops |
| a `ʗ`-prefixed CLR field name | `collectGoFields` | `StructField.Anonymous` |

<!-- attribute-shown: reflect.StructOf builds a CLR type at run time and puts the attributes on it itself -->
**The constructor is the piece that is easy to get backwards, so it is worth stating flatly.**
`collectGoFields` reads an *array* field's dims from a cached **zero instance** —
`Activator.CreateInstance(declaringType)` — because in converted code the converter emits the length
as a field **initializer** (`= new(4)`) that the generated parameterless constructor runs. The
`[GoArrayDims]` stamp is *not* that route: it exists for the pointer and map-element hops, where a
zero instance holds a nil pointer or an empty map and has nothing to measure. A `TypeBuilder` struct
has no field initializers, so **without an emitted constructor every synthesized array field would
report length 0** — silently, `0` being a legal Go length, and mis-sizing the struct as well, since
`structLayoutOf` sizes an array field from the same vector. Both routes are therefore emitted; they
cover disjoint cases, under exactly the rule `fieldCargoDims` applies to declared fields.

**Interning is the contract, not an optimization.** `encoding/gob` keys
`map[reflect.Type]gobType` and `enc.sent map[reflect.Type]typeId` on the result, so a fresh
descriptor per call makes every recursion a cache miss and every mutually recursive type an infinite
regress. Two properties of the shape key are load-bearing:

- it cannot be built from `System.Type`s. `[1]int` and `[2]int` are ONE `array<nint>` and
  `chan<- T` and `chan T` are ONE `channel<T>` — length and direction live only as descriptor cargo —
  so each field contributes its `abi.descriptorDimsKey` rendering, **reused rather than restated**,
  so a shape key and the descriptor it stands for cannot separate the same two types differently;
- the intern holds the **mint**, under a lock rather than a `ConcurrentDictionary` factory.
  `GetOrAdd` runs its factory concurrently and discards the losers' work, but the work here is
  `DefineType`, and a duplicate type name **throws** (measured on a bare probe: 3 of 4 racing threads
  failed).

**`PkgPath` nests.** `GoPackagePath(t)` is `GoPackageClassPath(t.DeclaringType)`, which reads the
declaring class's namespace plus its name with `_package` trimmed — so a struct with an unexported
field is minted **inside** a synthesized container class `<pkg>_package` in namespace
`go.<parent-path>`: `go.encoding.gob_package` for `encoding/gob`. The obvious spelling
`go.encoding.gob.gob_package` is measurably wrong and yields `"encoding/gob/gob"`. The container is
minted only when a field actually carries a `PkgPath`, so the common all-exported case pays nothing.

<!-- attribute-shown: go2cs-gen re-emits it on a lift's generated part, where reflect reads it at run time -->
**`StructOf` answers the program's own struct type when the program declares one.** Go's `StructOf`
looks the new type up among the binary's own types first, so `StructOf(f) == TypeOf(struct{F int}{})` is
`true` and a value it builds asserts to `struct{ F int }`. The intern does the same before it mints: on a
miss it asks `programStructOfShape` for a converter-lifted anonymous struct (a value type marked
`[GoType("dyn")]` with no Go name) whose shape key equals the key it would mint under. The key of each
lift comes from the same field rendering `StructOf` applies to its argument, so the two keys agree exactly
when Go's two types are identical. Only a shape the program does not declare is minted. The one shape
answered before either is `struct{}`, whose managed form golib already declares (`EmptyStruct` *is* Go's
empty struct).

The lookup indexes each assembly that references golib once, on the first `StructOf` call that misses
the intern; a program that never calls `StructOf` never builds it. Before indexing, it loads the program's
reference closure (every assembly a golib-referencing assembly references, framework assemblies aside),
because go2cs loads an imported package's assembly at startup only when the package initializes something:
a package with no init can still be unloaded when `StructOf` first sees its struct type. Loading runs none
of the assembly's code, so Go's init order is unchanged. Where a program lifts one shape
twice, in two contexts, the lift with the ordinal-least assembly-qualified name is the answer, so the
result does not depend on load order; `==` between those two lifts already splits (the cross-context
anonymous-lift identity split). Under trimming the index roots nothing: a lift the trimmer removed has no
values and is not a candidate, so minting is the right answer for it.
<!-- 2026-12-09, R-STRUCTOF-EQ (P4). src/core/reflect/value_impl.cs:5200 `SynthesizeStructType(synth, pkgpath, programStructOfShape)`;
     the resolver overload in src/core/golib/GoStructSynthesis.cs. Until this seat the list below opened with
     "1. Interning is StructOf-local": the lift and the minted type were different CLR types, so == was false
     where Go answers true, while AssignableTo, ConvertibleTo, Convert and assignment already behaved. -->

**A field may name an unexported type of any assembly.** An unexported Go type is `internal` in C#, and the minted type is in an
assembly of its own, which .NET refuses it (a TypeLoadException, "Access is denied"). The library's projects grant that assembly
access (`InternalsVisibleTo`); a program's and a module's project do not. So the minting assembly states the access itself, with
`IgnoresAccessChecksTo` for each assembly whose type a field names, as .NET's `DispatchProxy` does
(`GoStructSynthesis.SharedModuleFor`). `reflect.FuncOf`'s types take the same way. (Guarded by the `ReflectStructOfUnexported`
behavioral test.)

**Narrowings this hand-own ships with, recorded so they are met knowingly:**

1. **A directional-channel field keeps its identity but not its description.** The direction is in
   the shape key, so `struct{C chan<- T}` and `struct{C chan T}` are distinct types; the minted field
   is a plain `channel<T>`, so `Field(i).Type.ChanDir()` answers bidirectional. Carrying it is one
   more seeded field in a constructor that already exists.
2. **Embedded fields with methods panic**, matching Go's own documented gap (*"StructOf currently
   does not support promoted methods of embedded fields"*) — and using Go's exact message wherever
   Go's own condition matches.
3. **The type's own `PkgPath()` and its `StructField.PkgPath` are answered by different rules.**
   `structFieldOf` uses `f.Exported ? "" : GoPackagePath(st)` and is exactly right; `rtype.PkgPath()`
   reads the same call with no `HasGoName` gate, so a synthesized struct that needed a container
   reports a package path for the TYPE where Go answers `""` for an unnamed type. That is
   pre-existing and corpus-wide (every converter-lifted anonymous struct behaves the same way), so it
   is pinned rather than changed here.

Guarded by the **`ReflectStructOf`** behavioral test — the only gate that checks the answer against
Go rather than against our own expectation — by the `structof` rows of **`ReflectNamedArrayIdentity`**
(the program's own type, plain and embedded), by **`ReflectStructOfLateAssembly`** (a type declared only
in a package whose assembly has not loaded yet), by `GolibTests`' `NamedArrayIdentityTests` (the declared
type found, and a shape the program does not declare minted), and by `GolibTests`' `GoStructSynthesisTests`, which
pins the three mechanisms that fail *silently*: the constructor, the shape key, and the `ʗ` prefix.
The last of those is asserted on `.Anonymous` and never on `Type.String()` on purpose: an embedded
field and a same-named regular field render **identically**, so a `String()`-based check could not go
red on the defect it exists to catch. The registry entry is
`manualConversionFuncs["reflect"]["StructOf"]`.

## `reflect.SliceOf` is the same one-liner as `PointerTo`

`SliceOf(elem)` dies in the same `typesByString` → `typelinks()` lookup and needs nothing but the
generic instantiation `typeof(slice<>).MakeGenericType(elem)` — the `PointerTo` shape exactly. The
only decision it carries is what dims to hand the descriptor, and the answer is **none**: a declared
`[]T` descriptor carries `null`, because `abi.TypeOf` measures dims for an ARRAY value and a POINTER's
pointee only. Passing the element's dims through would break the identity that makes the constructed
and the declared type one `reflect.Type`, and would not help either — `rtype.Elem`'s non-pointer,
non-map arm consumes the head of the dims vector, so a one-element vector hands down nothing. So
`SliceOf(ArrayOf(3, byte))` describes `[][3]byte` with the element's length unknown, which is exactly
what `TypeOf([][3]byte{})` reads back today. That residual belongs to the cargo model — a slice type
has no dims slot — not to this constructor.

⚠ Two PRE-EXISTING residuals meet here and neither belongs to this constructor, so the guard
asserts identity and deliberately does not print the name. go2cs renders a dims-less `array<T>` as
`[]T` by design (`GoReflect.TypeNaming`: *"length is not carried on the managed type"*), so
`fmt.Println(reflect.TypeOf([][3]uint8{}))` already prints `[][]uint8` at master, and
`reflect.TypeOf([][3]uint8{}).Elem() == reflect.TypeOf([3]uint8{})` is already `false` — both with no
reflection constructor in sight. One root: a slice type has no dims slot, so nothing survives the
`Elem()` hop. Widening the cargo there is an arc of its own.

## `runtime.Pinner` — a pin BIT keyed by the referent allocation, and Go's two-level cgo walk over managed values

**What the seam is.** Go's `Pinner` makes one promise with two observables. The promise — an object
is "not moved or freed until `Unpin`" — exists so an address can be handed to non-GC-aware code, and
the ADDRESS half is already unconditional in golib: an address is only ever minted by the `ж<T>`
`uintptr`/`void*` conversions, which pin the storage for the box's whole life, and a reachable box is
never freed. So the first hand-own made `Pin`/`Unpin` no-ops — right about the half no test measures
and wrong about the two halves every test does: the **pin bit** (`isPinned`, read by the cgo argument
check) and the **lifetime hold** (a pinned object stays alive until `Unpin`). Meanwhile the converted
`isPinned` nil-dereferenced in `spanOf` (`mheap_.arenas` is never allocated) and the converted
`cgoCheckPointer` returned silently at `debug.cgocheck == 0` — Go's default of 1 is set by
`parsedebugvars` on the `schedinit` path, which the managed host did not run at the time (it now runs
at start-up, in `goenvs_impl.cs`).

**The emitted form.** Five bodies are displaced through `manualConversionFuncs["runtime"]` —
`Pinner.Pin`, `Pinner.Unpin`, `isPinned`, `pinnerGetPinCounter`, `cgoCheckPointer` — into one flat
marked companion, `core/runtime/pinner_impl.cs`; `setPinned`, `unpin`, `pinnerGetPtr`,
`cgoCheckArg` and `cgoCheckUnknownPointer` stay converted and dead behind them (the `mfinal.cs`
"vestigial machinery" precedent). The pin is a COUNT in a `ConditionalWeakTable` keyed by the
pointer's `INilPointer.ReferentObject` — a standard box is its own referent, an element reference's
is its canonical backing, a field reference's is its source allocation — which is Go's per-object
span index one level down: pinning `&sl[0]` pins the whole backing, so `isPinned(&sl[1])` and the
slice header's array word both read pinned, and pinning an interface CELL does not pin the pointer it
holds. The table is weak; the hold is the pinner's own list of referents (Go's `refs`, one level
down), a partial-part field on the converted `pinner` struct so it rides with the box through
resurrection into the leak finalizer, which goes through the hand-owned `SetFinalizer` bridge and
calls the converted `pinnerLeakPanic` variable so a test's swap is observed. No CLR pin is taken, no
byte lands on `ж<T>` (a GolibTests arm asserts the box's field set), and nothing is written into
`ManagedPointerTokens` — that record is weak, per-projection and about the address-take, and
`TestPinnerSimple` takes `unsafe.Pointer(p)` (which registers) BEFORE asserting `!IsPinned`; the
record is only READ, through `Resolve`, for a bare number.

**The cgo check.** `cgoCheckPointer(ptr, arg)` is Go's rule verbatim: every Go pointer word at
level 1 must be pinned, every Go pointer word at level 2 must be pinned, level 3 is not inspected
(`cgoCheckArg` walks the argument's pointee by its `GoType` structure; `cgoCheckUnknownPointer`
reads a pointee's words without descending). A `NativeBox`, a native-backed slice and a number
nothing resolves are not Go pointers; a channel, a map and a closure are Go pointers to unpinnable
heap objects and always fail; a string literal's bytes are a heap `byte[]` here where Go's are
RODATA — the one divergence the runtime suite reaches, disclosed as `runtime-capability` on
`TestPinnerConstStringData`'s exact signature. The check is on by default (Go's `cgocheck=1`, set by
`parsedebugvars` at start-up) and reads `debug.cgocheck` on every call, as Go's does, so a start-time
`GODEBUG=cgocheck=0` disables it.

**One converter shape tolerated.** `internal/fmtsort`'s test init passes
`reflect.ValueOf(ch).UnsafePointer()` to `Pin`, and the converter wraps that `unsafe.Pointer`-typed
call result in `(uintptr)` on its way into the `any` parameter (today the number is then re-wrapped,
`@unsafe.Pointer.OrTypedNil((uintptr)reflect.ValueOf(ch).UnsafePointer())`, so it arrives as an
`unsafe.Pointer` with no retained source) — so `Pin` accepts a bare number, as a `uintptr` or inside such
an `unsafe.Pointer`, as the projected form of a pointer, resolving it through the record and
no-op'ing on a miss. The
accommodation retires with the converter fix.<!-- routed to the Q49 bridge class --> <!-- Design, per-row classification
and the prediction on record: docs/phase4/DESIGN-runtime-pinner.md (internal record). --> Guards: GolibTests
`RuntimePinnerTests` (every "passes" arm followed by the same check with the pin removed, which must
go red), and runtime's own `pinner_test.go` through the `-tests` pipeline.

## A displaced body may re-implement the algorithm, and then its Go source text is pinned

Most displacements replace a body that cannot run under the CLR (a syscall, a reinterpret, an init) with a .NET
seam bound to the Go function's contract. A displacement may instead replace a body that converts correctly
but runs too slowly, with hand-written code computing the same result. That hand-own re-implements the
algorithm, so it is bound to the upstream text as well as to the contract.

The case is fiat-crypto's P-521 field multiply. Its generated body declares more locals than the JIT will
inline into, so every 64-bit multiply, carry add and limb read in it stays a call. The registry displaces
`p521Mul` and `p521Square`, and the converter emits a placeholder for each:

<!-- source: src/core/crypto/internal/fips140/nistec/fiat/p521_fiat64.cs:79-81 -->
```csharp
// go2cs generated this placeholder — func p521Mul is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])

// go2cs generated this placeholder — func p521Square is hand-converted with managed semantics in the package's *_impl.cs ([module: GoManualConversion])
```

`fiat/p521_impl.cs` keeps fiat's signature and contract: Montgomery-domain arguments below p, the fully reduced
product times R⁻¹ out. Its body is a straight-line Montgomery multiply generated by a script kept beside the
measurement record. It is constant time, like fiat's: no loop, no branch, constant limb indexes, carries by
`math/bits`' own formulas, and a masked final subtraction. Square is the same multiply:

<!-- source: src/core/crypto/internal/fips140/nistec/fiat/p521_impl.cs:467-469 -->
```csharp
internal static void p521Square(ref p521MontgomeryDomainFieldElement out1, ref p521MontgomeryDomainFieldElement arg1) {
    p521Mul(ref out1, ref arg1, ref arg1);
}
```

**The Go text is pinned.** A release hop that changes a displaced function keeps the placeholder and the
hand-own compiling, so nothing else would notice that the port still carries the old algorithm. A repoguard
test holds the SHA-256 of each re-implemented Go function's source text, from `func` to its closing brace, at
the pinned toolchain. It fails on any change and names the hand-owned file to re-derive. A doc-comment change
does not fire it. A displacement that is a .NET seam is not pinned, because it follows the contract, not the
text.

**Limits.** The hand-own is checked against an independent oracle, never against itself: big-integer
arithmetic at every boundary fiat's input contract admits, and Go's own output for whole ECDH, ECDSA and
`crypto/elliptic` operations. P-384's fiat multiply has the same shape off the start-up path and is not
displaced.

**The same rule covers the word loops that Go writes in assembly.** RSA spends its time in
`crypto/internal/fips140/bigmod`'s `Nat.montgomeryMul`, and `math/big` in six functions over slices of words: `addVV`,
`subVV`, `lshVU`, `rshVU`, `mulAddVWW` and `addMulVVWW`. go2cs converts Go's portable versions of them, which give the
right numbers, but each word passes through a slice index, a generated struct and a tuple. `bigmod/nat_impl.cs` and
`math/big/arith_decl_impl.cs` hold the same loops over spans. `montgomeryMul` is constant time as in Go: its loops run
over the public size of the modulus, and the last subtraction is chosen by a mask.
<!-- MEASURED linux-x64, Release, .NET 10.0.16, 4 cores, against go1.26.12 (assembly), 2026-12-28, beside the same tree with
     issue 168's rows by ref (nat_noasm.cs) but without nat_impl.cs, best of 12 rounds, 3 runs each in turn: a signature with 2048,
     3072 and 4096 bits 3.6-3.9, 11.0-11.5 and 23.8-24.0 ms before, 3.4-3.5, 9.0-9.6 and 18.9-19.3 after, Go 0.95, 2.95 and 6.0;
     a verification 0.11, 0.52 and 0.85 before, 0.09, 0.19 and 0.32 after, Go 0.03, 0.24 and 0.44. math/big: product of 4,000 bits 13.95
     to 5.8 us (Go 1.4), sum of 60,000 bits 2.77 to 1.14 us, shift 2.1 to 0.54 us, decimal text 2,131 to 998 us. -->
Guards: GolibTests `BigmodDifferentialTests` against .NET's `BigInteger`, the `RsaDeterministicBytes` and
`BigIntWordLoops` behavioral tests, and a source pin for each function.

Guarded by: `TestHandOwnedReimplementationsMatchPinnedGoSource` and its positive control
`TestHandOwnSourcePinScannerFires` (repoguard), GolibTests `P521FieldDifferentialTests`, the `P521CurveBytes`
behavioral test, and `TestManualConversionRegistrationsHaveBodies`.
<!-- Seat claude/h-p521-table, COORD ruling 2026-11-06. Measured on H at 642621b43f (win-x64, runtime 10.0.13):
     the converted p521Mul declares 1,006 locals against the JIT's 512-local inlining cut-off and makes 1,250
     calls per field multiply; a multiply took 2.37 us JIT / 13.7 us ReadyToRun against Go's 190 ns, and the
     P-521 generator-table build 523 ms ReadyToRun against Go's 6 ms. Record and scores:
     docs/phase4/DATA-p521-table.md. -->

## `math.Exp` and `math.Log` have the bits of Go's assembly on amd64

Go writes a few functions of `math` in assembly. go2cs calls Go's portable version for them, which gives the same bits for
`Hypot`, `Floor` and the others, and not for `Exp`: `exp_amd64.s` is another algorithm than `exp`, and the two differ in
the last bit for many arguments. `math/exp_asm_impl.cs` is a port of the assembly, instruction for instruction. Like the
assembly it uses a fused multiply-add where the processor has AVX and FMA and separate operations where it does not, which
differ in the last bit too, so a program reads what Go gives on the same machine. `Pow`, `Sinh`, `Cosh`, `Tanh`, `Erf` and
`Gamma` are built on `Exp`, and follow. (Guarded by the `MathExpBits` behavioral test, which compares the bits on amd64.)

`Log` is one algorithm in both, with the same bits, except for a denormal: `log_amd64.s` reads its exponent from the bits and
gives another number (`Log(5e-324)` is -709.09; the portable version gives -744.44). `math/amd64/log_asm_impl.cs` is a port
of the assembly, so a program reads what Go gives. `Log2` and `Log1p` don't call it with a denormal; `Pow` and `Lgamma` do.
(Guarded by the `MathLogBits` behavioral test.)

## `math.Exp`, `Exp2`, `Log` and `Hypot` have Go's bits on arm64

On arm64 Go computes these four with fused multiply-adds, which round `x*y + z` once: `Exp` and `Exp2` in assembly, `Log` and
`Hypot` because Go's compiler fuses there. .NET never fuses by itself, so the converted functions gave another last digit:
`Hypot(2, 5)` was `5.385164807134505` where Go prints `5.385164807134504`. `math/fused_impl.cs` writes the same fused
operations with `Math.FusedMultiplyAdd`.

The choice is made by the process and not by the build, because Windows on Arm64 runs the windows/amd64 build of the
packages. So `Log`, `Exp2` and `Hypot` themselves are hand-owned (`manualConversionFuncs`), and on amd64 they call what Go
calls there. Go's compiler fuses in other functions of `math` as well; those keep two roundings
([limits](../Limitations.md)). (Guarded by the `MathFusedBits` behavioral test, which compares the bits on every architecture.)

---

[← The standard-library conversion applies `-tags purego`](purego.md) · [Index](README.md) · [Comments →](comments.md)
