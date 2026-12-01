# Hunt programs: P4, goroutines and the scheduler, go/defer forms, select, loop variables, fatal exits

Go programs from the P4 pre-freeze hunt of 2026-11-30, kept as regression cover. Each program ran under `go`
(go1.26.11) three times, was converted by go2cs at master `0f5284ac67`, built twice (the default build, and with the
M:N scheduler twin, `-p:GoTwinsFor=<name>` run with `GO2CS_MN=1`), and each C# run's stdout, exit code and first
stderr line were compared with the first Go run's. The base column is that comparison; a build failure names the
first compiler error. The last column names the branch whose behavioral row now guards the shape, or the disclosure
that covers it; every such row is output-compared with Go.

Command, for a program `<name>` in `<area>/` (`loopvar/P4HOldMod.go` takes `go 1.21` in its `go.mod`):

```
(cd <area> && go run <name>.go)
mkdir <dir> && cp <area>/<name>.go <dir>/main.go && printf 'module go2cs/<name>\n\ngo 1.26\n' > <dir>/go.mod
go2cs -go2cspath <repo>/src <dir> <dir>
(cd <dir> && dotnet build -c Release -p:GoTargetOS=linux && ./bin/Release/net10.0/<name>)
(cd <dir> && dotnet build -c Release -p:GoTargetOS=linux -p:GoTwinsFor=<name> && GO2CS_MN=1 ./bin/Release/net10.0/<name>)
```

`newcomer/P4WFiles.go` embeds `newcomer/data/`, two small text files written for it. The `newcomer/` programs are
wave 2, the variadic probe is a sizing probe; neither had run at the base when this was committed.

| Program | Exercises | Base `0f5284ac67` | Guarded by |
|---|---|---|---|
| [`P4HGoForms`](go-defer/P4HGoForms.go) | go/defer of value and pointer methods, generics, tuple calls; a deferred closure over a boxed local | CS0103: names a box nothing declares (`Ꮡtʗ1`) | `claude/p1-method-value-binding` |
| [`P4HGoForms2`](go-defer/P4HGoForms2.go) | the same forms without that closure | matches Go, both arms | - |
| [`P4HSpread`](go-defer/P4HSpread.go) | `go sum(c, xs...)`, `defer show(ss...)` | CS9244: the variadic pack as a generic type argument | `claude/p4-go-defer-variadic` |
| [`P4HMN2`](go-defer/P4HMN2.go) | goroutines with a spread call, Goexit, runtime errors | CS9244, as above | `claude/p4-go-defer-variadic` |
| [`P4HMN2b`](go-defer/P4HMN2b.go) | the same without the spread | matches Go, both arms | - |
| [`P4HSelect`](select/P4HSelect.go) | select receive into a map element, `case m["k"], ok = <-e` | CS0206: an indexer as an `out` argument | `claude/p4-go-defer-variadic` |
| [`P4HSelect2`](select/P4HSelect2.go) | the same into a slice element | matches Go, both arms | - |
| [`P4HChan`](scheduler/P4HChan.go) | buffered and closed channels, Goexit, Gosched, NumGoroutine | matches Go, both arms | - |
| [`P4HMN1`](scheduler/P4HMN1.go) | pipelines, sync.Map, Once, RWMutex under GOMAXPROCS | matches Go, both arms | - |
| [`P4HMN3`](scheduler/P4HMN3.go) | LockOSThread, a CPU-bound fan-out | matches Go, both arms | - |
| [`P4HSleepLat`](scheduler/P4HSleepLat.go) | sleep overshoot and goroutine start lag, printed to stderr | stdout matches; stderr is a timing reading | - |
| [`P4HSleepOrder`](scheduler/P4HSleepOrder.go) | output ordered only by sleeps | matches Go, both arms | - |
| [`P4HSleepOrder2`](scheduler/P4HSleepOrder2.go) | the same with 10 ms gaps, 64 rounds | M:N arm flips about one round in ten; default arm 0 of 64 | reported (start lag) |
| [`P4HSleepOrder3`](scheduler/P4HSleepOrder3.go) | the same behind a barrier | matches Go, both arms | - |
| [`P4HInitGo`](scheduler/P4HInitGo.go) | goroutines started from `init` | matches Go, both arms | - |
| [`P4HEmbed`](scheduler/P4HEmbed.go) | an embedded Mutex and Locker, Cond, time.Tick | matches Go, both arms | - |
| [`P4HSync`](sync-time/P4HSync.go) | the sync package: Pool, OnceFunc, OnceValue(s), Cond | matches Go, both arms | - |
| [`P4HTicker`](sync-time/P4HTicker.go) | Ticker, Timer, AfterFunc, Reset and Stop | matches Go, both arms | - |
| [`P4HTimer`](sync-time/P4HTimer.go) | timer channels after expiry, Reset, Stop | matches Go, both arms | - |
| [`P4HContext`](sync-time/P4HContext.go) | context cancel, cause, deadline, AfterFunc | matches Go, both arms | - |
| [`P4HGroup`](sync-time/P4HGroup.go) | an errgroup shape: first error cancels the shared context | matches Go, both arms | - |
| [`P4HCleanup`](sync-time/P4HCleanup.go) | runtime.AddCleanup and SetFinalizer after GC | matches Go, both arms | - |
| [`P4HOldMod`](loopvar/P4HOldMod.go) | a `go 1.21` module: shared loop variables, pre-1.23 timer channels | per-iteration loop variables (`0 1 2`, `7 8 9`); timers act 1.23 | `claude/p4-loopvar-version`; timers: Limitations (no DefaultGODEBUG in plain conversion) |
| [`P4HControl`](loopvar/P4HControl.go) | runtime.Caller inside a range-over-func loop kept as a foreach | names `main.outer` where Go names `main.outer-range1` | `claude/p4-kept-loop-caller-disclosure` (KnownIssues) |
| [`P4HXDeadlock`](fatal/P4HXDeadlock.go) | a WaitGroup nobody releases | Go exits 2 (all goroutines are asleep); C# hangs | Limitations (deadlock detection) |
| [`P4HXDlBoth`](fatal/P4HXDlBoth.go), [`P4HXDlCond`](fatal/P4HXDlCond.go), [`P4HXDlLock`](fatal/P4HXDlLock.go), [`P4HXDlRecv`](fatal/P4HXDlRecv.go), [`P4HXDlWg`](fatal/P4HXDlWg.go) | the same with a mutex, a Cond, a receive, a WaitGroup | hangs, as above | Limitations (deadlock detection) |
| [`P4HXExitG`](fatal/P4HXExitG.go), [`P4HXGoexit`](fatal/P4HXGoexit.go) | os.Exit from a goroutine; Goexit in main | matches Go: exit code and stderr | - |
| [`P4HXPanicErr`](fatal/P4HXPanicErr.go), [`P4HXPanicG`](fatal/P4HXPanicG.go), [`P4HXPanicKinds`](fatal/P4HXPanicKinds.go) | panics in goroutines, error and other values | matches Go: exit code and stderr | - |
| [`P4HXPanicStruct`](fatal/P4HXPanicStruct.go) | a goroutine panics with a struct value | exit code matches; Go prints `(main.pt) <address>`, C# `{5 6}` | reported (cosmetic) |
| [`P4HXRUnlock`](fatal/P4HXRUnlock.go), [`P4HXUnlock`](fatal/P4HXUnlock.go), [`P4HXSelEmpty`](fatal/P4HXSelEmpty.go) | unlock of an unlocked lock; an empty select with other goroutines | matches Go: exit code and stderr | - |
| [`P4VPrivCopy`](variadic/P4VPrivCopy.go) | a variadic callee that keeps, returns, captures or writes its `...T` after `f(s...)` | not run at the base (sizing probe) | - |
| [`P4WJson`](newcomer/P4WJson.go), [`P4WText`](newcomer/P4WText.go) | encoding/json records; a word-frequency tool | matches Go, both arms | - |
| [`P4WCsvXml`](newcomer/P4WCsvXml.go), [`P4WFiles`](newcomer/P4WFiles.go), [`P4WTmpl`](newcomer/P4WTmpl.go) | CSV to XML; a file organizer with embed; text and html templates | not run at the base (wave 2) | - |
