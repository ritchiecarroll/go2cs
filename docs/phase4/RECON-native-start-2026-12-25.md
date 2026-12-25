# RECON: the start of a Native AOT program (2026-12-25, i9)

> **State: RECORD (2026-12-25), measured and NOT READY.** For January, J98 with J193, J106 and J257. COORD's ruling of
> 2026-12-24: the cure lands whole or not at all. The branch that carries this file, `claude/i9-jan-native-start`, is not
> a seat. Amended with dated blocks, never rewritten.

## The result

Medians of 31 paired rounds, read twice, win-x64, 4 of 24 CPUs, in ms from the start of the process to its end. The two
readings differed by at most 1 ms, and each cell gives the first.

| Program | 1.26.11.1 | 1.26.12.1 packages | part of the cure | whole cure (golib's half is scratch) |
|---|---|---|---|---|
| `PerfStartup`, which prints two lines | 84 | 107 | 19 | 18 |
| a tool with `flag`, `encoding/json`, `regexp` and package variables of its own | 110 | 135 | 135 | 37 |
| the same tool, with one goroutine started in `main` | not measured | 137 | 133 | 38 |

- With the whole cure the tool's peak memory falls from 100 to 35 MB, and its page faults from 29,700 to 9,200.
- Its executable keeps its size, 210 MB.
- "Under 20 ms" is true of the empty program alone. For a real tool the number is about 37 ms.

## The cause

The first time a Native AOT process asks a delegate for its method, .NET builds a sorted table of every method in the
program (`ExecutionEnvironmentImplementation.ComputeLdftnReverseLookup_InvokeMap`). Sampled, that build is most of the
start, in both releases. It is slower in 1.26.12.1 because the table is larger: `__method_to_entrypoint_map` is 12.85 MB
against 9.27 MB in `PerfStartup`.

Every reader of the method builds the table if no earlier one did. So one reader left on the way is enough to pay the
whole price, a moment later. These are the readers met so far, in the order a program meets them:

| Reader | Who meets it | Where |
|---|---|---|
| `chansendpc`, `chanrecvpc` | every program that imports `runtime` | `runtime`'s static constructor, `abi.FuncPCABIInternal` |
| `s_runFinalizers` | every program that imports `os` | `runtime/mfinal.cs` |
| `initProgram` | every program with packages of its own | `golib/builtin.PackageInit.cs` |
| `FieldRefBox.IsReinterpretAccessor` | the tool, when `reflect` hashes an `rtype` | `golib/ж.FieldRefBox.cs` |
| `Goroutine.Start` and its siblings | the first `go` statement | `golib/runtime/Goroutine.cs`, `Goroutine.Multiplexed.cs` |
| `GoFuncCookie` | a func value used as an address (read in the source, not sampled here) | `golib/GoFuncCookie.cs` |

**`DiagnosticMethodInfo.Create` is no way out.** It builds the same table: with it in `initProgram`, 103 of the call's
107 ms were the table. The method must not be asked for at all.

Two other suspects were measured and are not the cause. Method body folding, which 1.26.12.1 turns off: with folding on
the start is 5 ms slower. The concurrent garbage collector, also off: no difference.

## What the branch holds

1. `runtime`'s two variables are built on first read. This is the converter's lazy list with one rule more, and
   `select.cs` and `package_init.cs` on three targets. **The C# was written by script to the converter's form and has to
   be confirmed by a seeded reconvert.**
2. The finalizer queue finds its own start function by name instead of through a delegate. A native probe agrees with Go
   in all its lines: the runner is still the runtime's own in `runtime.NumGoroutine`, in `runtime.Stack` and in the
   goroutine profile.
3. `initProgram(Type, Action)` takes package main's class. The old form stays for programs converted before. **The
   converter does not emit the new form yet** (`packageInitChain.go`, and the two tests that hold its line); the
   measurement edited the emitted line by hand to `builtin.initProgram(typeof(main_package), ᴛᴛinit)`.

"Part of the cure" above is these three. "Whole cure" adds the scratch below, which is **not** on the branch as code.

## What the scratch breaks

- **Goroutines** lose their start function and their creator. Go shows both: a traceback's `created by` line, the
  goroutine profile, and which goroutines `runtime.NumGoroutine` leaves out. A real cure has to keep the delegate and
  read its method on the first question. The classification as a system goroutine is needed at once, at every `go`.
- **`FieldRefBox`** marks golib's own accessors in a weak table and no longer knows them by name. Every place that makes
  such an accessor has to mark it, and one that is forgotten gives a wrong identity in silence.
- **`GoFuncCookie`** is keyed by the delegate and not by its method. Two delegates over one method have to answer one
  number, as in Go.

## Not measured

Linux and macOS. The rows, GolibTests and the converter's suite with any of this. A program that prints a traceback or
writes a goroutine profile, which asks for the method and pays for the table then.

## The JIT and ReadyToRun

These do not build the table, and this cure does not concern them. `PerfStartup` starts 48 ms later under the JIT than
with 1.26.11.1 (281 and 329 ms), and 32 ms later as ReadyToRun (204 and 236 ms). In a trace of the ReadyToRun start the
whole difference lies in the module initializers before `main`, spread thinly:

- `runtime`'s `ᴛInitEnvs` takes 31.3 ms against 17.8. It holds `startGOMAXPROCS`, with `updatemaxprocs.IncNonDefault`
  at 7.5 ms, which did not run in 1.26.11.1. That call comes from the program's `go 1.23.1` line in `go.mod`, which
  turns `updatemaxprocs` off as Go does. A program with a newer line does not make it.
- `syscall`'s initializer takes 6 ms more and `internal/cpu`'s 5 ms more.
- The runtime compiles 2,448 methods in that start against 2,332, and 3,987 against 3,671 under the JIT.

The eager run of every package's initialization in Go's order (suspect b) is not the cause for this program, which has no
packages of its own.

## The scratch, as measured

Lines without context, to apply by hand; every number above was measured on `1e78772c53`.

```diff
diff --git a/src/core/golib/GoFuncCookie.cs b/src/core/golib/GoFuncCookie.cs
--- a/src/core/golib/GoFuncCookie.cs
+++ b/src/core/golib/GoFuncCookie.cs
@@ -78 +78 @@ namespace go;
-    private static readonly Dictionary<RuntimeMethodHandle, StaticFuncRow> s_rowOfMethod = new();
+    private static readonly Dictionary<Delegate, StaticFuncRow> s_rowOfMethod = new();
@@ -166 +166 @@ namespace go;
-                RuntimeMethodHandle method = fn.Method.MethodHandle;
+                Delegate method = fn; // J98 scratch
diff --git a/src/core/golib/GoTypeOps.cs b/src/core/golib/GoTypeOps.cs
--- a/src/core/golib/GoTypeOps.cs
+++ b/src/core/golib/GoTypeOps.cs
@@ -123 +123 @@ public sealed class GoTypeOps<T> : IGoTypeOps, GoTypeOps.IDimsBox, GoTypeOps.INa
-            return new FieldRefBox<T>(root, ж<T>.RootReinterpretRef);
+            return new FieldRefBox<T>(root, ReinterpretMark.Of<FieldRefFunc<T>>(ж<T>.RootReinterpretRef));
@@ -126 +126 @@ public sealed class GoTypeOps<T> : IGoTypeOps, GoTypeOps.IDimsBox, GoTypeOps.INa
-            return new FieldRefBox<T>(box, ж<T>.RootReinterpretRef);
+            return new FieldRefBox<T>(box, ReinterpretMark.Of<FieldRefFunc<T>>(ж<T>.RootReinterpretRef));
diff --git a/src/core/golib/runtime/Goroutine.Multiplexed.cs b/src/core/golib/runtime/Goroutine.Multiplexed.cs
--- a/src/core/golib/runtime/Goroutine.Multiplexed.cs
+++ b/src/core/golib/runtime/Goroutine.Multiplexed.cs
@@ -77 +77 @@ public sealed partial class Goroutine
-        (System.Reflection.MethodBase? creator, int ilOffset) = CreatorOfSite(callerFile, callerLine, GoFuncPair.Underlying(entry).Method);
+        (System.Reflection.MethodBase? creator, int ilOffset) = CreatorOfSite(callerFile, callerLine, null);
@@ -84 +84 @@ public sealed partial class Goroutine
-        Goroutine goroutine = Register(isMain: false, creator, parentId, GoFuncPair.Underlying(entry).Method, s_profileLabels.Value, ilOffset);
+        Goroutine goroutine = Register(isMain: false, creator, parentId, null, s_profileLabels.Value, ilOffset);
diff --git a/src/core/golib/runtime/Goroutine.cs b/src/core/golib/runtime/Goroutine.cs
--- a/src/core/golib/runtime/Goroutine.cs
+++ b/src/core/golib/runtime/Goroutine.cs
@@ -1265,2 +1265,2 @@ namespace go.golib;
-        (System.Reflection.MethodBase? creator, int ilOffset) = CreatorOfSite(callerFile, callerLine, GoFuncPair.Underlying(body).Method);
-        StartWithCreator(body, creator, ilOffset, GoFuncPair.Underlying(body).Method, stack: stack);
+        (System.Reflection.MethodBase? creator, int ilOffset) = CreatorOfSite(callerFile, callerLine, null);
+        StartWithCreator(body, creator, ilOffset, null, stack: stack);
@@ -1295,2 +1295,2 @@ namespace go.golib;
-        (System.Reflection.MethodBase? creator, int ilOffset) = CreatorOfSite(callerFile, callerLine, GoFuncPair.Underlying(entry).Method);
-        StartWithCreator(body, creator, ilOffset, GoFuncPair.Underlying(entry).Method, stack: stack);
+        (System.Reflection.MethodBase? creator, int ilOffset) = CreatorOfSite(callerFile, callerLine, null);
+        StartWithCreator(body, creator, ilOffset, null, stack: stack);
@@ -1343 +1343 @@ namespace go.golib;
-        StartWithCreator(body, creator, System.Diagnostics.StackFrame.OFFSET_UNKNOWN, GoFuncPair.Underlying(body).Method, systemBasis: creator);
+        StartWithCreator(body, creator, System.Diagnostics.StackFrame.OFFSET_UNKNOWN, null, systemBasis: creator);
@@ -1477,0 +1478 @@ namespace go.golib;
+        if (Environment.TickCount64 > 0) return (null, System.Diagnostics.StackFrame.OFFSET_UNKNOWN); // J98 scratch
@@ -1628 +1629 @@ namespace go.golib;
-    internal static void Run(Action body) => Run(body, creator: null, parentId: 0, entry: GoFuncPair.Underlying(body).Method);
+    internal static void Run(Action body) => Run(body, creator: null, parentId: 0, entry: null);
@@ -1631 +1632 @@ namespace go.golib;
-    internal static void Run(Action body, SyncTestBubble? bubble) => Run(body, creator: null, parentId: 0, entry: GoFuncPair.Underlying(body).Method, bubble);
+    internal static void Run(Action body, SyncTestBubble? bubble) => Run(body, creator: null, parentId: 0, entry: null, bubble);
diff --git a/src/core/golib/ж.FieldRefBox.cs b/src/core/golib/ж.FieldRefBox.cs
--- a/src/core/golib/ж.FieldRefBox.cs
+++ b/src/core/golib/ж.FieldRefBox.cs
@@ -765,2 +765,7 @@ internal interface IFirstFieldView
-        fieldId.Method is { Name: nameof(ж<byte>.ReinterpretRef) or nameof(ж<byte>.RootReinterpretRef) or nameof(ж<byte>.UnaliasedRef), DeclaringType: { IsGenericType: true } owner } &&
-        owner.GetGenericTypeDefinition() == typeof(ж<>);
+        ReinterpretMark.Table.TryGetValue(fieldId, out _); // J98 scratch
+}
+
+internal static class ReinterpretMark // J98 scratch
+{
+    internal static readonly System.Runtime.CompilerServices.ConditionalWeakTable<System.Delegate, object> Table = new();
+    internal static T Of<T>(T accessor) where T : System.Delegate { Table.TryAdd(accessor, Table); return accessor; }
diff --git a/src/core/golib/ж.PointerExtensions.cs b/src/core/golib/ж.PointerExtensions.cs
--- a/src/core/golib/ж.PointerExtensions.cs
+++ b/src/core/golib/ж.PointerExtensions.cs
@@ -465 +465 @@ namespace go;
-                return new FieldRefBox<TDst>(root, ж<TDst>.RootReinterpretRef);
+                return new FieldRefBox<TDst>(root, ReinterpretMark.Of<FieldRefFunc<TDst>>(ж<TDst>.RootReinterpretRef));
@@ -475 +475 @@ namespace go;
-            return new FieldRefBox<TDst>(box, ж<T>.ReinterpretRef<TDst>);
+            return new FieldRefBox<TDst>(box, ReinterpretMark.Of<FieldRefFunc<TDst>>(ж<T>.ReinterpretRef<TDst>));
@@ -569 +569 @@ namespace go;
-        return new FieldRefBox<TDst>(box, ж<T>.UnaliasedRef<TDst>);
+        return new FieldRefBox<TDst>(box, ReinterpretMark.Of<FieldRefFunc<TDst>>(ж<T>.UnaliasedRef<TDst>));
@@ -655 +655 @@ namespace go;
-                return new FieldRefBox<TDst>(root, ж<TDst>.RootReinterpretRef);
+                return new FieldRefBox<TDst>(root, ReinterpretMark.Of<FieldRefFunc<TDst>>(ж<TDst>.RootReinterpretRef));
@@ -658 +658 @@ namespace go;
-                return new FieldRefBox<TDst>(container, ж<TDst>.RootReinterpretRef);
+                return new FieldRefBox<TDst>(container, ReinterpretMark.Of<FieldRefFunc<TDst>>(ж<TDst>.RootReinterpretRef));
@@ -734 +734 @@ namespace go;
-            return new FieldRefBox<TDst>(fieldView, ж<TDst>.RootReinterpretRef);
+            return new FieldRefBox<TDst>(fieldView, ReinterpretMark.Of<FieldRefFunc<TDst>>(ж<TDst>.RootReinterpretRef));
@@ -1112 +1112 @@ public abstract partial class ж<T> : IReinterpretSource
-    object IReinterpretSource.ViewOver(object root) => new FieldRefBox<T>(root, RootReinterpretRef);
+    object IReinterpretSource.ViewOver(object root) => new FieldRefBox<T>(root, ReinterpretMark.Of<FieldRefFunc<T>>(RootReinterpretRef));
diff --git a/src/core/golib/ж.cs b/src/core/golib/ж.cs
--- a/src/core/golib/ж.cs
+++ b/src/core/golib/ж.cs
@@ -1383 +1383 @@ public abstract partial class ж<T> : ICorePointer<ж<T>, T>, IEquatable<ж<T>>,
-            return root as ж<T> ?? new FieldRefBox<T>(root, RootReinterpretRef);
+            return root as ж<T> ?? new FieldRefBox<T>(root, ReinterpretMark.Of<FieldRefFunc<T>>(RootReinterpretRef));
@@ -1607 +1607 @@ public abstract partial class ж<T> : ICorePointer<ж<T>, T>, IEquatable<ж<T>>,
-            alias = root as ж<T> ?? new FieldRefBox<T>(root, RootReinterpretRef);
+            alias = root as ж<T> ?? new FieldRefBox<T>(root, ReinterpretMark.Of<FieldRefFunc<T>>(RootReinterpretRef));
```
