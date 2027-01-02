// builtin.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming
// ReSharper disable BuiltInTypeReferenceStyle
// ReSharper disable UseSymbolAlias
// ReSharper disable StaticMemberInGenericType

using System;
using System.Buffers;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Collections.Immutable;
using System.Diagnostics.CodeAnalysis;
using System.Linq;
using System.Reflection;
using System.Runtime.CompilerServices;
using System.Text;
using System.Text.Unicode;
using System.Threading;
using go.golib;
using static System.Math;
using static go2cs.Symbols;
using TypeExtensions = go.golib.TypeExtensions;

namespace go;

/// <summary>
/// Go's built-in functions, as C# statics — <c>append</c>, <c>len</c>, <c>cap</c>, <c>make</c>,
/// <c>copy</c>, <c>new</c>, <c>delete</c>, <c>panic</c>, <c>recover</c>, <c>print</c> — plus the
/// execution helpers the converter emits around goroutines, deferred calls and recover scopes.
/// Every converted file gets this class through a project-wide <c>using static go.builtin</c>, so a
/// bare <c>len(x)</c> in emitted C# reads exactly as it does in Go.
/// </summary>
/// <remarks>
/// <para>
/// Declared <c>partial</c> so the three combinatorial ARITY LADDERS can live in sibling files —
/// <c>builtin.GoroutineLaunchers.cs</c>, <c>builtin.DeferRegistrations.cs</c> and
/// <c>builtin.FuncExecutionContexts.cs</c> — along with the type-parameter integer conversions in
/// <c>builtin.TypeParamConversions.cs</c>. Those ladders are mechanical repetition, sixteen
/// near-identical rungs each, and burying the real builtin surface underneath ~1,800 lines of them
/// is the only reason this file was ever hard to navigate. <c>partial</c> is source- and
/// binary-compatible: the compiler emits one <c>builtin</c> type either way.
/// </para>
/// <para>
/// Adding a member? Put it HERE if it is a Go builtin or a close relative. Put it in a ladder file
/// only if it is one more rung of that ladder — each of those files states its own extension rule.
/// </para>
/// </remarks>
public static partial class builtin
{
    public const int StackAllocThreshold = 1024; // 1KB

    private static readonly ThreadLocal<bool> s_fallthrough = new();

    // A pooled thread's next goroutine must not start inside another's fallthrough.
    internal static void ResetFallthrough() => s_fallthrough.Value = false;

    [ModuleInitializer]
    internal static void InitializeGoLib()
    {
        // FIRST, before anything can touch System.Console: close the .NET runtime's startup
        // duplicates of the standard descriptors so that Go code closing fd 0/1/2 releases the
        // underlying pipe the way it does in a Go binary. The ordering is part of that fix's
        // safety contract - see builtin.LinuxStdDescriptors.cs (darwin: builtin.DarwinStdDescriptors.cs).
        InitializeLinuxStdDescriptorHygiene();
        InitializeDarwinStdDescriptorHygiene();

        go.golib.MainExit.InstallBackstop(CurrentDomain_UnhandledException);
        Console.OutputEncoding = Console.InputEncoding = Encoding.UTF8;

        // Go's runtime.osinit opts every Windows process into long-path handling before any user
        // code runs; a converted program is an ordinary .NET process and gets nothing of the kind
        // unless golib asks for it here. See builtin.WindowsLongPaths.cs.
        InitializeWindowsLongPaths();

        // The first thread to touch golib is the startup thread; MainThread lends this identity to main's (C46).
        // Registering it makes the main goroutine visible to the live-goroutine registry, as Go's accounting sees it —
        // without marking the thread as being "on a goroutine", which is a different question that
        // only runtime.Goexit asks (golib/runtime/Goroutine.cs).
        //
        // There is deliberately NO ThreadPool.SetMinThreads floor here any more. golib used to raise
        // the pool's minimum to max(4×cores, 256) because goroutines were pool work items and a
        // parked one held a pool thread, so a burst of parked goroutines could starve the
        // not-yet-started goroutine that would unblock them. That floor called itself "a mitigation,
        // not a scheduler", and its premise is now gone: goroutines get dedicated threads
        // (Goroutine.Start), so nothing Go-semantic parks on the pool and there is no shortfall to
        // pre-warm. The floor was also process-GLOBAL — it distorted the host, timer callbacks and
        // every other .NET consumer of the pool for a problem none of them had. The pool goes back
        // to being .NET's utility, at .NET's defaults.
        Goroutine.RegisterMainGoroutine();
        return;

        [MethodImpl(MethodImplOptions.Synchronized)]
        static void CurrentDomain_UnhandledException(object sender, UnhandledExceptionEventArgs e)
        {
            Exception? ex = e.ExceptionObject as Exception;

            // Match Go: an unrecovered panic in any goroutine reports on stderr and terminates the
            // process with exit code 2 — never stdout / exit 0, which polluted compared output and
            // signaled false success to callers (shells, CI, the Phase-4 differential oracle).
            //
            // The unwrap covers a .NET exception that MAPS to a Go runtime panic (an unrecovered
            // integer divide by zero, a nil dereference) and one that arrives WRAPPED by machinery
            // it travelled through — Task.Wait's AggregateException, reflection's
            // TargetInvocationException. A Go panic is a Go panic whatever wrapped it in transit,
            // and reporting the wrapper instead is what made an escaped panic print a CLR dump.
            // Go's fatal errors (exit 2, no recover), ahead of the panic path, which would print the .NET exception: a map
            // that two goroutines used at once (FatalReport.ConcurrentMapFault says how), and a Debug golib's deadlock.
            if (go.golib.FatalReport.ConcurrentMapFault(ex) is { } mapFault)
                go.golib.FatalReport.Fatal(mapFault, userFault: true);
            else if (ex is go.golib.GoFatalException fatal)
                go.golib.FatalReport.ReportDeadlock(fatal.Text);

            if (CrashReport.TryUnwrapPanic(ex, out PanicException? panic, out Exception? thrown))
            {
                // Go's gopanic, once the defers have run out: "If we're tracing, flush the current
                // generation to make the trace more readable" (runtime/panic.go), before anything is
                // printed. The advance returns once the trace's reader has taken the generation, so a
                // program tracing to stdout (runtime's TestCrashWhileTracing child) gets a complete
                // generation out before it dies. Like Go's, it would wait forever for a reader that is
                // itself the panicking goroutine.
                if (go.golib.ExecutionTracer.Enabled)
                    go.golib.ExecutionTracer.Advance(stop: false);

                // Go's crash report, in Go's own format: the panic value, a blank line, the
                // goroutine header, and the Go-spelled traceback — plus a copy to the descriptor
                // debug.SetCrashOutput configured, if any. See CrashReport and
                // docs/phase4/DESIGN-crash-report.md. This used to be the first line alone.
                CrashReport.Report(panic, thrown);
            }
            else if (ex is not null)
            {
                // NOT a Go panic — a managed failure escaping converted code, i.e. a defect to
                // diagnose rather than a program behavior to report. Message alone throws away the
                // evidence: a TypeInitializationException's own Message merely names the type and
                // says "see inner exception", so the actual fault and its stack were LOST (a whole
                // gob run's real cause was invisible this way). ToString() carries the full chain.
                // It is a fatal report all the same, so it goes to the crash output too.
                WriteFatalReport(ex + "\n");
            }
            else
            {
                WriteFatalReport($"unhandled exception: {e.ExceptionObject}\n");
            }

            go.golib.MainExit.FatalExit(2);
        }
    }

    private static class Zero<T>
    {
        public static T Default = default!;
    }

    /// <summary>
    /// Predeclared identifier representing the untyped integer ordinal number of the current
    /// const specification in a (usually parenthesized) const declaration.
    /// It is zero-indexed.
    /// </summary>
    public const nint iota = 0;

    /// <summary>
    /// nil is a predeclared identifier representing the zero value for a pointer, channel,
    /// func, interface, map, or slice type.
    /// </summary>
    public static readonly NilType nil = NilType.Default;

    /// <summary>
    /// Defines a true constant used as a discriminator for accessing overloads with
    /// different return types.
    /// </summary>
    /// <remarks>
    /// Common use is for expression-based switch values where focus is
    /// on <c>when</c> conditions and not the value itself.
    /// </remarks>
    public const bool ᐧ = true;

    /// <summary>
    /// Opaque <c>true</c> for a <c>when</c> clause the compiler must NOT fold.
    /// </summary>
    /// <remarks>
    /// A Go expressionless switch may lead with a constant-true case (<c>switch { case true:
    /// ... }</c> - time parseStrictRFC3339 deliberately disabling its strict checks) whose LATER
    /// cases Go compiles as dead code; a foldable <c>when true</c> makes C# reject those cases
    /// outright (CS8120), so the converter emits this marker there instead. A separate marker is
    /// required because the FOLDABILITY of the const <see cref="ᐧ"/> is itself load-bearing:
    /// <c>case ᐧ when ...</c> label patterns need a constant, and an infinite 
    /// <c>for (...; ᐧ ;...)</c> relies on the fold for reachability (CS0161).
    /// </remarks>
    public static readonly bool ᐧᐧ = true;

    /// <summary>
    /// Defines a false constant used as a discriminator for accessing overloads with
    /// different return types.
    /// </summary>
    /// <remarks>
    /// Often used with functions that return a value and a boolean success or error state
    /// as a tuple.
    /// </remarks>
    public const bool ꟷ = false;

    /// <summary>
    /// Defines a nil constant used as a discriminator for accessing overloads with
    /// different return types.
    /// </summary>
    /// <remarks>
    /// Often used with functions that have an operation that will be continued, e.g.:
    /// <c>switch (select(f.ᐸꟷ(x, ꓸꓸꓸ), ᐸꟷ(quit, ꓸꓸꓸ)))</c>
    /// The above channel operations return a <see cref="SelectOp"/> case descriptor that
    /// registers the pending operation with the select.
    /// </remarks>
    public static readonly NilType ꓸꓸꓸ = nil;

    /// <summary>
    /// Instructs a switch case extension call to transfer control to the first
    /// statement of the next case clause in an expression.
    /// </summary>
    /// <remarks>
    /// Note that <c>fallthrough</c> is a reserved Go keyword, so it will not be
    /// used as a variable name.
    /// </remarks>
    public static bool fallthrough
    {
        get
        {
            if (!s_fallthrough.Value)
                return false;

            s_fallthrough.Value = false;
            return true;
        }
        set
        {
            s_fallthrough.Value = value;
        }
    }

    /// <summary>
    /// Runs the converted Go package that declares <paramref name="packageType"/> through its
    /// package initialization, if it has not already run.
    /// </summary>
    /// <param name="packageType">The package's <c>&lt;name&gt;_package</c> class.</param>
    /// <remarks>
    /// Go initializes every imported package before the importing package, whether or not anything
    /// in it is ever referenced — which is the entire point of a BLANK import (<c>import _ "image/png"</c>),
    /// whose only purpose is the imported package's <c>init</c> side effects. A converted Go <c>init</c>
    /// becomes a <c>[GoInit]</c> (i.e. <see cref="ModuleInitializerAttribute"/>) method, and .NET makes
    /// the WEAKER guarantee: a referenced assembly's module constructor runs at first access to
    /// something in that module, so an assembly the program never names is never loaded and its
    /// <c>init</c> never runs. This forces it, and the runtime guarantees a module constructor runs at
    /// most once, so repeated calls (several blank importers of one package) are no-ops.
    /// <para>
    /// Only the module constructor is forced. That is exactly the package's <c>init</c> functions; the
    /// package's own package-level variable initializers are C# static field initializers, which the
    /// CLR still runs lazily at first access to the package class — unchanged from every other import.
    /// </para>
    /// </remarks>
    public static void initPackage(Type packageType)
    {
        RuntimeHelpers.RunModuleConstructor(packageType.Module.ModuleHandle);
    }

    /// <summary>
    /// The receiver of a converter-emitted method-expression WRAPPER (`I.M`, a promoted `(*Outer).M`): Go's
    /// wrapper faults on a nil receiver itself, so this raises that fault as the wrapper's OWN panic
    /// (RuntimeErrorPanic.WrapperNilReceiver), the emitter's marker runtime.Callers keys the wrapper
    /// frame on. A non-nil receiver passes through untouched. For an INTERFACE receiver only a nil
    /// interface (null) faults: a non-nil interface holding a nil *T is a valid call in Go.
    /// </summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static T wrapperRecv<T>(T? recv) where T : class =>
        recv ?? throw RuntimeErrorPanic.WrapperNilReceiver();

    /// <summary>
    /// The pointer form of <see cref="wrapperRecv{T}(T)"/> (a promoted `(*Outer).M`): a nil *Outer is C#'s
    /// null OR a nil box (golib's <c>nil</c> converts to the canonical, non-null <see cref="ж{T}.NilBox"/>).
    /// </summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static ж<T> wrapperRecv<T>(ж<T>? recv) =>
        recv is null || recv.IsNilPointer ? throw RuntimeErrorPanic.WrapperNilReceiver() : recv;

    /// <summary>
    /// The receiver of Go's autogenerated `(*T).M` wrapper for a value method: a nil *T (C#'s null or a nil
    /// box, as for <see cref="wrapperRecv{T}(ж{T})"/>) is Go's panicwrap, raised with Go's own message
    /// (RuntimeErrorPanic.Panicwrap). A non-nil receiver passes through.
    /// </summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static ж<T> panicwrapRecv<T>(ж<T>? recv, string message) =>
        recv is null || recv.IsNilPointer ? throw RuntimeErrorPanic.Panicwrap(message) : recv;

    /// <summary>
    /// Returns a new <see cref="PanicException"/> with the specified <paramref name="state"/>.
    /// </summary>
    /// <param name="state">State of panic exception.</param>
    public static PanicException panic([GoTakesCSharpString] object? state)
    {
        // Go's `panic` takes an `any`, so the value's DYNAMIC TYPE is observable: a recovering
        // comparison (`if p != "x"`), a type assertion (`err.(string)`), and a `case string:` arm
        // all test it. A C# `System.String` reaching here is a Go `string` that never acquired its
        // @string boxing — from a bare literal (`panic("x")`, which the emission deliberately does
        // not u8-suffix) or from a stub returning C# string (baseline fmt.Sprintf). Boxed as
        // System.String it matches nothing on the recover side, which compares against @string:
        // sync's testOncePanicX reported the self-contradictory `want panic x, got x`. Normalizing
        // at this single boxing boundary covers every caller — literal, computed, and hand-owned —
        // where a cast at the emission site could only cover the literal.
        // Go 1.21's panic(nil): recover() observes a *runtime.PanicNilError unless GODEBUG=panicnil=1,
        // which keeps the nil and counts a non-default event. That rule is runtime.gopanic's, and golib
        // sits below the runtime and cannot name PanicNilError, so the runtime registers it here
        // (panicvalues_impl.cs -- the same inversion as RuntimeErrorPanic.IntegerDivideByZeroValue).
        // With no runtime loaded golib's own PanicNilError stands in.
        state ??= NilPanicValue is { } nilPanicValue ? nilPanicValue() : new golib.fallback.runtime_package.PanicNilError();

        // An explicit panic: runtime.Callers splices gopanic straight over its site (PanicFaultKind).
        return new PanicException(state is string s ? (@string)s : state) { FaultKind = PanicFaultKind.Explicit, StringSource = state as string };
    }

    /// <summary>
    /// The value <c>panic(nil)</c> carries -- registered by the runtime package, which owns Go's rule
    /// (a <c>*PanicNilError</c>, or nil under GODEBUG=panicnil=1). Null in a program that never loads the runtime, where golib's
    /// own value stands in.
    /// </summary>
    public static Func<object?>? NilPanicValue { get; set; }

    /// <summary>
    /// Returns the value of the panic being handled by this frame's deferred sequence, if any,
    /// and stops the panic — Go's <c>recover</c>.
    /// </summary>
    /// <returns>Recovered panic state, or <c>null</c> when no panic is in flight.</returns>
    /// <remarks>
    /// Reads the panic the RUNNING deferred sequence may recover (<see cref="GoFrame.Run"/> scopes it),
    /// so it resolves STATICALLY from wherever it is called — which is what lets a deferred closure
    /// recover without holding a handle on the frame that registered it. That scoping is Go's rule
    /// that only a deferred call the panic sequence itself runs can recover: a recover() in the
    /// defers of a deferred function's own normal return reads nil. A panic already recovered reads
    /// nil too, so its sequence's tail knows not to re-raise it (docs/phase4/DESIGN-recover-model.md).
    /// It used to read and clear the one captured-panic slot, which a nested panic overwrote.
    /// <para>
    /// This form is the one a function literal that IS the deferred function calls (`defer func() { recover() }()`),
    /// which is direct by construction. A named function that calls recover passes whether its running call is the
    /// deferred one (<see cref="recover(bool)"/>), and a literal that is not the deferred literal is checked by its
    /// caller (<see cref="recoverChecked"/>): Go's rule that only a function called DIRECTLY by the deferred call
    /// recovers (GoFrame.TakeDeferredCall).
    /// </para>
    /// </remarks>
    public static object? recover()
    {
        GoThreadState state = GoThreadState.Current;
        PanicException? panic = state.RecoverablePanic;

        return panic is null || panic.Recovered ? null : recoverPanic(state, panic);
    }

    private static object? recoverPanic(GoThreadState state, PanicException panic)
    {
        // Go's panicCheck1: a bounds or shift panic raised in package runtime is a fatal error that
        // recover() never sees. Decided here, from the frames the panic carries, never at the raise.
        RuntimePanicCheck.FatalIfRaisedInRuntime(panic);

        panic.Recovered = true;

        // The traceback view (GoFuncRoot.InFlightPanic) falls back to the captured slot, and a
        // recover always cleared it — kept, for exactly the panic being recovered.
        if (ReferenceEquals(state.CapturedPanic, panic))
            state.CapturedPanic = null;

        return panic.State;
    }

    /// <summary>
    /// Go's <c>recover</c> in a named function: recovers only when the running call of that function is the
    /// deferred call itself, and returns nil otherwise (a helper call reads nil, and the panic continues).
    /// </summary>
    /// <param name="calledByDefer">The function's own <c>GoFrame.TakeDeferredCall()</c>, taken on entry.</param>
    /// <returns>Recovered panic state, or <c>null</c>.</returns>
    public static object? recover(bool calledByDefer) => calledByDefer ? recover() : null;

    /// <summary>
    /// Go's <c>recover</c> in a function literal that is not itself the deferred literal (it reaches its deferred
    /// call through a func value): recovers only when the literal is the deferred call.
    /// </summary>
    /// <returns>Recovered panic state, or <c>null</c>.</returns>
    /// <remarks>
    /// The rare form: a literal deferred directly needs no check (<see cref="recover()"/>), and a named function
    /// passes its own flag (<see cref="recover(bool)"/>). Here the caller is read from the stack, and only while a
    /// panic is waiting to be recovered, so a call with nothing to recover pays nothing. NoInlining keeps this frame,
    /// which GoFrame.IsTheDeferredCall counts from.
    /// </remarks>
    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    public static object? recoverChecked()
    {
        PanicException? panic = GoThreadState.Current.RecoverablePanic;

        if (panic is null || panic.Recovered)
            return null;

        return GoFrame.IsTheDeferredCall(panic) ? recover() : null;
    }

    /// <summary>
    /// The call Go's <c>defer recover()</c> defers. It counts as a call by the function that writes the statement, so
    /// it stops the panic that function was deferred by, and never a panic of the function's own.
    /// </summary>
    /// <param name="calledByDefer">
    /// Whether the running call of that function is the deferred one: a named function's own
    /// <c>GoFrame.TakeDeferredCall()</c>, and always so for the deferred literal.
    /// </param>
    /// <returns>The call to register.</returns>
    /// <remarks>
    /// The panic is read here, at the <c>defer</c>: once the function's own deferred calls run,
    /// <see cref="GoFrame.Run"/> has put its own panic, or none, in that place.
    /// </remarks>
    [EditorBrowsable(EditorBrowsableState.Never)] public static Action deferredRecover(bool calledByDefer = true)
    {
        if (!calledByDefer || GoThreadState.Current.RecoverablePanic is not { Recovered: false } panic)
            return static () => { };

        return () =>
        {
            GoThreadState state = GoThreadState.Current;

            if (!panic.Recovered && state.RecoverablePanic is null or { Recovered: true })
                recoverPanic(state, panic);
        };
    }

    /// <summary>
    /// <see cref="deferredRecover"/> in a function literal that is not itself the deferred literal, whose caller is
    /// read from the stack as <see cref="recoverChecked"/> reads it.
    /// </summary>
    /// <returns>The call to register.</returns>
    [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
    [EditorBrowsable(EditorBrowsableState.Never)] public static Action deferredRecoverChecked() =>
        deferredRecover(GoThreadState.Current.RecoverablePanic is { Recovered: false } panic &&
                        GoFrame.IsTheDeferredCall(panic));

    /// <summary>
    /// Appends elements to the end of a slice. If it has sufficient capacity, the destination is
    /// resliced to accommodate the new elements. If it does not, a new underlying array will be
    /// allocated.
    /// </summary>
    /// <param name="slice">Destination slice pointer.</param>
    /// <param name="elems">Elements to append.</param>
    /// <returns>New slice with specified values appended.</returns>
    /// <remarks>
    /// Append returns the updated slice. It is therefore necessary to store the result of append,
    /// often in the variable holding the slice itself:
    /// <code>
    /// slice = append(slice, elem1, elem2)
    /// slice = append(slice, anotherSlice...)
    /// </code>
    /// </remarks>
    public static slice<T> append<T>(in slice<T> slice, params T[] elems)
    {
        return go.slice<T>.Append(slice, elems);
    }

    /// <summary>
    /// Appends elements to the end of a slice. If it has sufficient capacity, the destination is
    /// resliced to accommodate the new elements. If it does not, a new underlying array will be
    /// allocated.
    /// </summary>
    /// <typeparam name="T">Type of slice.</typeparam>
    /// <param name="slice">Destination slice pointer.</param>
    /// <param name="elems">Elements to append.</param>
    /// <returns>New slice with specified values appended.</returns>
    /// <remarks>
    /// Append returns the updated slice. It is therefore necessary to store the result of append,
    /// often in the variable holding the slice itself:
    /// <code>
    /// slice = append(slice, elem1, elem2)
    /// slice = append(slice, anotherSlice...)
    /// </code>
    /// <para>
    /// Lowest priority: whenever a <see cref="slice{T}"/> overload also applies, this one is set aside.
    /// Without that, <c>append(nums, 4, 5)</c> on a <c>slice&lt;nint&gt;</c> was CS0121: the C# int literals
    /// inferred <c>T = int</c> here, an exact match for the elements, while every <see cref="slice{T}"/>
    /// overload matched the slice exactly. The priority changes only calls that were that ambiguity: a call
    /// this overload binds alone (a first argument typed <see cref="ISlice"/>) still binds it. Measured
    /// 2026-10-16 by marking it obsolete: no call in go2cs-stdlib.slnx or go2cs.slnx bound it.
    /// </para>
    /// </remarks>
    [OverloadResolutionPriority(-1)]
    public static slice<T> append<T>(ISlice slice, params T[] elems)
    {
        return (slice<T>)slice.Append(elems.Cast<object>().ToArray())!;
    }

    /// <summary>
    /// Appends elements to the end of a slice. If it has sufficient capacity, the destination is
    /// resliced to accommodate the new elements. If it does not, a new underlying array will be
    /// allocated.
    /// </summary>
    /// <typeparam name="T">Type of slice.</typeparam>
    /// <param name="slice">Destination slice pointer.</param>
    /// <param name="elems">Elements to append.</param>
    /// <returns>New slice with specified values appended.</returns>
    /// <remarks>
    /// Append returns the updated slice. It is therefore necessary to store the result of append,
    /// often in the variable holding the slice itself:
    /// <code>
    /// slice = append(slice, elem1, elem2)
    /// slice = append(slice, anotherSlice...)
    /// </code>
    /// </remarks>
    public static slice<T> append<T>(slice<T> slice, params T[] elems)
    {
        return go.slice<T>.Append(slice, elems);
    }

    /// <summary>
    /// Appends elements to the end of a slice. If it has sufficient capacity, the destination is
    /// resliced to accommodate the new elements. If it does not, a new underlying array will be
    /// allocated.
    /// </summary>
    /// <typeparam name="T">Type of slice.</typeparam>
    /// <param name="slice">Destination slice pointer.</param>
    /// <param name="elems">Elements to append.</param>
    /// <returns>New slice with specified values appended.</returns>
    /// <remarks>
    /// Append returns the updated slice. It is therefore necessary to store the result of append,
    /// often in the variable holding the slice itself:
    /// <code>
    /// slice = append(slice, elem1, elem2)
    /// slice = append(slice, anotherSlice...)
    /// </code>
    /// </remarks>
    public static slice<T> append<T>(slice<T> slice, params Span<T> elems)
    {
        return go.slice<T>.Append(slice, elems);
    }

    /// <summary>
    /// A spread operand's pack (<c>append(s, v.ꓸꓸꓸ)</c>, golib's <see cref="variadic{T}"/>): append only reads
    /// it, so its elements are appended as they stand.
    /// </summary>
    public static slice<T> append<T>(slice<T> slice, variadic<T> elems)
    {
        return go.slice<T>.Append(slice, elems.Elements);
    }

    /// <summary>
    /// The read-only twin of the span form above: Go's <c>append(b, s...)</c> with a STRING operand,
    /// whose spread is a <see cref="ReadOnlySpan{T}"/> because no view of a string's bytes may be
    /// writable (see <see cref="@string.ToSpan"/>).
    /// </summary>
    /// <remarks>
    /// It has to exist on the concrete <see cref="slice{T}"/>. Without it the only overload taking a
    /// read-only span is the CONSTRAINED <c>append&lt;S, T&gt;(S, params ReadOnlySpan&lt;T&gt;)</c>, which
    /// C# binds with <c>S = slice&lt;T&gt;</c>, and its <c>new slice&lt;T&gt;(s)</c> boxes the struct: a 56-byte
    /// object per call that AllocationCounter never sees. Measured when the string views went read-only:
    /// strings.Builder.WriteString's <c>append(b.buf, s...)</c> read +56 B/run on TestBuilderAllocs and
    /// TestBuilderGrowSizeclasses, and bytes' TestWriteAppend +5,600 B/run, all at unchanged counts.
    /// </remarks>
    public static slice<T> append<T>(slice<T> slice, params ReadOnlySpan<T> elems)
    {
        return go.slice<T>.Append(slice, elems);
    }

    /// <summary>
    /// Appends a whole slice's elements — Go's <c>append(s, t...)</c> with a slice-typed spread
    /// operand, the spread riding on the NAME (<c>appendꓸꓸꓸ(s, t)</c>, the same glyph the operand
    /// spread and the variadic delegate families already use). The operand arrives AS THE SLICE IT
    /// IS rather than projected to a <see cref="Span{T}"/> at the call boundary (the
    /// slice-shaped-spread arc): lengths stay <c>nint</c> end to end, and a window no span can
    /// express meets Go's own <c>len out of range</c> panic instead of a span-construction
    /// failure. A DISTINCT name by design: sharing <c>append</c>'s overload set re-entered the
    /// params/betterness thicket the C#14 flip re-tiled (measured CS0121 against the
    /// constrained span twin), and the converter alone mints these calls.
    /// </summary>
    /// <typeparam name="T">Type of slice.</typeparam>
    /// <param name="slice">Destination slice pointer.</param>
    /// <param name="elems">Slice whose elements are appended.</param>
    /// <returns>New slice with specified values appended.</returns>
    public static slice<T> appendꓸꓸꓸ<T>(slice<T> slice, ISlice<T> elems)
    {
        return go.slice<T>.Append(slice, elems);
    }

    /// <summary>
    /// The exact twin of the spread above for a <see cref="slice{T}"/> operand, which takes the operand as
    /// the slice it is. Without it a slice operand binds the <see cref="ISlice{T}"/> form, whose interface
    /// parameter BOXES the struct: 56 B per call that AllocationCounter never sees, on every converted
    /// <c>append(s, t...)</c>. Go 1.26's bytes TestReplace read it as 56 objects per run for
    /// <c>append([]byte(nil), s...)</c>, which allocates nothing in Go. A named slice (a go2cs-gen wrapper)
    /// binds here too, through its implicit conversion to <see cref="slice{T}"/> (a view of the same window).
    /// </summary>
    public static slice<T> appendꓸꓸꓸ<T>(slice<T> slice, in slice<T> elems)
    {
        return go.slice<T>.AppendWindow(slice, elems);
    }

    /// <summary>
    /// The stack-view twin of the spread above: <c>append(s, v...)</c> where <c>v</c> is a variadic
    /// pack the converter kept as an <see cref="sslice{T}"/> (REC-C §A, pass-through). The pack's
    /// elements go across as the span they already are, so nothing is copied to reach here; the
    /// growth, the in-place arm and the allocation count are <see cref="slice{T}.Append(in slice{T}, ReadOnlySpan{T})"/>'s.
    /// Without this exact overload the ISlice form above would still bind, through sslice's
    /// ALLOCATING implicit conversion to slice&lt;T&gt; -- the very copy the view exists to avoid.
    /// </summary>
    public static slice<T> appendꓸꓸꓸ<T>(slice<T> slice, in sslice<T> elems)
    {
        return go.slice<T>.AppendSpread(slice, elems.ToSpan());
    }

    /// <summary>
    /// Appends runes to the end of a byte slice. If it has sufficient capacity, the destination is
    /// resliced to accommodate the new elements. If it does not, a new underlying array will be
    /// allocated.
    /// </summary>
    /// <param name="slice">Destination slice pointer.</param>
    /// <param name="elems">Elements to append.</param>
    /// <returns>New slice with specified values appended.</returns>
    /// <remarks>
    /// Append returns the updated slice. It is therefore necessary to store the result of append,
    /// often in the variable holding the slice itself:
    /// <code>
    /// slice = append(slice, elem1, elem2)
    /// slice = append(slice, anotherSlice...)
    /// </code>
    /// </remarks>
    public static slice<byte> append(slice<byte> slice, params ReadOnlySpan<rune> elems)
    {
        return go.slice<byte>.Append(slice, elems.ToUTF8Bytes());
    }

    /// <summary>
    /// Converts a span of runes to a UTF-8 byte array.
    /// </summary>
    /// <param name="runes">Runes to convert to bytes.</param>
    /// <returns>byte array representing UTF-8 encoding of runes.</returns>
    /// <exception cref="InvalidOperationException">Buffer too small for UTF-8 encoding.</exception>
    public static byte[] ToUTF8Bytes(this in ReadOnlySpan<rune> runes)
    {
        // Estimate buffer size (4 bytes per rune as worst case)
        int estimatedBytes = runes.Length * 4;
        
        Span<byte> buffer = estimatedBytes <= StackAllocThreshold ?
            stackalloc byte[estimatedBytes] :
            AllocationCounter.NewArray<byte>(estimatedBytes);

        int bytesWritten = 0;

        foreach (rune value in runes)
        {
            // Go encodes an invalid rune (surrogate or out of range) as U+FFFD (RuneError, 3 bytes)
            // rather than failing — e.g. string([]rune{0xD800}) is "�"; the explicit int-to-Rune
            // conversion threw for exactly those values.
            if (!Rune.TryCreate(value, out Rune codePoint))
                codePoint = Rune.ReplacementChar;

            // Encoding not expected to fail given 4x buffer
            if (!codePoint.TryEncodeToUtf8(buffer[bytesWritten..], out int runeBytes))
                throw new InvalidOperationException("Buffer too small for UTF-8 encoding");

            bytesWritten += runeBytes;
        }

        return AllocationCounter.CopyOf<byte>(buffer[..bytesWritten]);
    }

    /// <summary>
    /// Gets the length of the <paramref name="array"/> (same as len(array)).
    /// </summary>
    /// <param name="array">Target array pointer.</param>
    /// <returns>The length of the <paramref name="array"/>.</returns>
    public static nint cap<T>(in array<T> array)
    {
        return array.Length;
    }

    /// <summary>
    /// Gets the length of the <paramref name="array"/> (same as len(array)).
    /// </summary>
    /// <param name="array">Target array pointer.</param>
    /// <returns>The length of the <paramref name="array"/>.</returns>
    public static nint cap(IArray array)
    {
        return array.Length;
    }

    /// <summary>
    /// Gets the maximum length the <paramref name="slice"/> can reach when resliced.
    /// </summary>
    /// <param name="slice">Target slice pointer.</param>
    /// <returns>The capacity of the <paramref name="slice"/>.</returns>
    public static nint cap<T>(in slice<T> slice)
    {
        return slice.Capacity;
    }

    /// <summary>
    /// Gets the maximum length the stack-only <paramref name="slice"/> can reach when resliced.
    /// </summary>
    /// <param name="slice">Target stack slice.</param>
    /// <returns>The capacity of the <paramref name="slice"/>.</returns>
    public static nint cap<T>(in sslice<T> slice)
    {
        return slice.Capacity;
    }

    /// <summary>
    /// Gets the maximum length the <paramref name="slice"/> can reach when resliced.
    /// </summary>
    /// <param name="slice">Target slice pointer.</param>
    /// <returns>The capacity of the <paramref name="slice"/>.</returns>
    public static nint cap(ISlice slice)
    {
        return slice.Capacity;
    }

    /// <summary>
    /// Gets the maximum length the <paramref name="slice"/> can reach when resliced, for a NAMED slice
    /// type or a <c>~[]E</c> type parameter, without boxing it.
    /// </summary>
    /// <param name="slice">Target slice.</param>
    /// <returns>The capacity of the <paramref name="slice"/>.</returns>
    /// <remarks>
    /// <inheritdoc cref="len{TSlice}(in TSlice)" path="/remarks"/>
    /// </remarks>
    public static nint cap<TSlice>(in TSlice slice) where TSlice : ISlice
    {
        return slice.Capacity;
    }

    /// <summary>
    /// Gets the maximum capacity of the <paramref name="channel"/>.
    /// </summary>
    /// <param name="channel">Target channel.</param>
    /// <returns>The capacity of the <paramref name="channel"/>.</returns>
    public static nint cap<T>(in channel<T> channel)
    {
        return channel.Capacity;
    }

    /// <summary>
    /// Gets the maximum capacity of the <paramref name="channel"/>.
    /// </summary>
    /// <param name="channel">Target channel.</param>
    /// <returns>The capacity of the <paramref name="channel"/>.</returns>
    public static nint cap(IChannel channel)
    {
        return channel.Capacity;
    }

    /// <summary>
    /// Closes the channel.
    /// </summary>
    /// <param name="channel">Target channel.</param>
    public static void close<T>(in channel<T> channel)
    {
        // An "in" parameter works here because the close method operates on channel structure's
        // private class-based member references, not on value types
        // ReSharper disable once PossiblyImpureMethodCallOnReadonlyVariable
        channel.Close();
    }

    /// <summary>
    /// Removes an item from channel.
    /// </summary>
    /// <param name="channel">Target channel.</param>
    /// <returns>Received value.</returns>
    /// <remarks>
    /// <para>
    /// If the channel is empty, method will block the current thread until a value is sent to the channel.
    /// </para>
    /// <para>
    /// Defines a Go style channel <see cref="channel{T}.Receive()"/>> operation.
    /// </para>
    /// </remarks>
    public static T ᐸꟷ<T>(channel<T> channel)
    {
        return channel.Receive();
    }

    /// <summary>
    /// Removes an item from channel.
    /// </summary>
    /// <param name="channel">Target channel.</param>
    /// <param name="_">Overload discriminator for different return type, <see cref="ꟷ"/>.</param>
    /// <returns>
    /// Received value and boolean result reporting whether the communication succeeded which is
    /// <c>true</c> if the value received was delivered by a successful send operation ; otherwise,
    /// <c>false</c> if a zero value generated because the channel is closed and empty.
    /// </returns>
    /// <remarks>
    /// <para>
    /// If the channel is empty, method will block the current thread until a value is sent to the channel.
    /// </para>
    /// <para>
    /// Defines a Go style channel <see cref="channel{T}.Receive()"/>> operation.
    /// </para>
    /// </remarks>
    public static (T val, bool ok) ᐸꟷ<T>(channel<T> channel, bool _)
    {
        return channel.Receive(_);
    }

    /// <summary>
    /// Gets the select-case descriptor registering a receive on the channel.
    /// </summary>
    /// <param name="channel">Target channel.</param>
    /// <param name="_">Overload discriminator for different return type, <see cref="ꓸꓸꓸ"/>.</param>
    /// <returns>Receive-case descriptor for <see cref="select"/>.</returns>
    /// <remarks>
    /// Defines a Go style channel <see cref="channel{T}.Receiving"/> select registration.
    /// </remarks>
    public static SelectOp ᐸꟷ<T>(channel<T> channel, NilType _)
    {
        return channel.Receiving;
    }

    /// <summary>
    /// Executes a blocking Go <c>select</c> over the registered channel <paramref name="ops"/>:
    /// commits exactly ONE ready case — chosen uniformly at random when several are ready — or
    /// parks until one becomes ready.
    /// </summary>
    /// <param name="ops">Registered send/receive case descriptors, in case order.</param>
    /// <returns>Ordinal of the single case that fired.</returns>
    /// <remarks>
    /// A committed receive's value is handed to the winning case's guard
    /// (<c>case N when ch.ꟷᐳ(out v):</c>) through a per-thread pending-frame stack the guard pops
    /// (a stack so a select nested in the guard's target expression cannot destroy the outer
    /// commit). Nil-channel cases are never ready; a send case on a closed channel panics.
    /// </remarks>
    public static int select(params SelectOp[] ops)
    {
        return SelectRuntime.Run(ops);
    }

    /// <summary>
    /// Executes a non-blocking Go <c>select</c> (the <c>default:</c> form) over the registered
    /// channel <paramref name="ops"/>: commits exactly ONE ready case — chosen uniformly at random
    /// when several are ready — or returns -1 (the default sentinel) so the emitted switch's
    /// <c>default:</c> label runs.
    /// </summary>
    /// <param name="ops">Registered send/receive case descriptors, in case order.</param>
    /// <returns>Ordinal of the single case that fired, or -1 when no case was ready.</returns>
    /// <remarks>
    /// Shares <see cref="select"/>'s poll pass (same locking and pollorder) but never parks. A
    /// committed receive's value crosses to the winning case's guard through the same per-thread
    /// pending-frame stack; a send case on a closed channel panics even though a default exists
    /// (Go semantics).
    /// </remarks>
    public static int trySelect(params SelectOp[] ops)
    {
        return SelectRuntime.TryRun(ops);
    }

    /// <summary>
    /// Enumerates over a range of integers.
    /// </summary>
    /// <param name="n">Number of integers to enumerate.</param>
    /// <returns>Enumerable range of integers.</returns>
    /// <remarks>
    /// Yields <see cref="nint"/> values (Go's <c>int</c>, the type of a range-over-int index in
    /// <c>for i := range n</c>) so a <c>var i</c> loop variable infers <c>nint</c> rather than a C#
    /// <c>int</c> — the latter subtly diverges from Go's index type and makes downstream generic calls
    /// like <c>append(s, i)</c> ambiguous. Producing values 0..n-1 (and no iterations when n &lt;= 0)
    /// matches Go's integer-range semantics exactly. The result is a struct (<see cref="RangeOverInt{T}"/>), so the
    /// loop allocates nothing, as Go's does.
    /// </remarks>
    public static RangeOverInt<nint> range(nint n)
    {
        return new RangeOverInt<nint>(n);
    }

    /// <summary>
    /// Enumerates over a range of integers whose operand is a C# <see cref="int"/>.
    /// </summary>
    /// <param name="n">Number of integers to enumerate.</param>
    /// <returns>Enumerable range of <see cref="nint"/> values — Go's <c>int</c>.</returns>
    /// <remarks>
    /// An <see cref="int"/>-typed operand in emitted code is a Go untyped integer CONSTANT
    /// (<c>for i := range 3</c>); a Go <c>int</c> expression already renders as <c>nint</c>, and every
    /// other Go integer width is emitted with an explicit type argument on <see cref="range{T}(T)"/>.
    /// So this overload means "a C# int operand is Go's int", and it exists to keep the constant case
    /// on <see cref="nint"/>: without it the generic below is an IDENTITY match for an <c>int</c>
    /// argument where <see cref="range(nint)"/> needs an implicit numeric conversion, so the generic
    /// wins outright and <c>for i := range 3</c> starts yielding <see cref="int"/> — the exact
    /// divergence <c>Tests/Behavioral/RangeIntIndexAppend</c> guards (a <c>var i</c> of the wrong
    /// width made <c>append(s, i)</c> ambiguous, CS0121). Measured, not reasoned: the generic really
    /// does take the literal, so the tie-break that prefers a non-generic candidate never applies.
    /// </remarks>
    public static RangeOverInt<nint> range(int n)
    {
        return range((nint)n);
    }

    /// <summary>
    /// Enumerates over a range of integers of any Go integer type.
    /// </summary>
    /// <typeparam name="T">Integer type of the range operand.</typeparam>
    /// <param name="n">Number of integers to enumerate.</param>
    /// <returns>Enumerable range of <typeparamref name="T"/> values.</returns>
    /// <remarks>
    /// Go's range-over-integer accepts ANY integer type, not just <c>int</c>, and gives the iteration
    /// variable THAT type — <c>for i := range n</c> over a <c>uintptr</c> yields <c>uintptr</c> values.
    /// This overload is that general case. The converter names <typeparamref name="T"/> EXPLICITLY at
    /// every such site (<c>range&lt;uintptr&gt;(n)</c>), which is what keeps the widths that share a
    /// CLR type distinct: Go's <c>rune</c> and C#'s <c>int</c> are one type here, so an inferred call
    /// could not tell <c>for i := range r</c> (yields <c>rune</c>) from <c>for i := range 3</c>
    /// (yields Go's <c>int</c>). Producing values 0..n-1 (and no iterations when n &lt;= 0) matches
    /// Go's integer-range semantics exactly.
    /// <para>
    /// The constraint is the OPERATOR pair the loop actually uses, not <c>IBinaryInteger&lt;T&gt;</c>:
    /// golib's own <see cref="uintptr"/> is a hand-written struct that implements the generic-math
    /// OPERATOR interfaces but not the <c>INumberBase</c> hierarchy, and <c>uintptr</c> is exactly
    /// the type <c>for range atyp.Len</c> ranges over. <c>default(T)</c> is the zero of every Go
    /// integer type, so no <c>T.Zero</c> — and therefore no <c>INumberBase</c> — is needed.
    /// </para>
    /// </remarks>
    public static RangeOverInt<T> range<T>(T n) where T : struct, System.Numerics.IComparisonOperators<T, T, bool>, System.Numerics.IIncrementOperators<T>
    {
        return new RangeOverInt<T>(n);
    }

    /// <summary>
    /// Enumerates over a yield function.
    /// </summary>
    /// <param name="enumerator">Yield function.</param>
    /// <returns>Enumerable range of values.</returns>
    public static IEnumerable<object> range(Action<Func<bool>> enumerator)
    {
        return range<object>(e =>
        {
            // ReSharper disable once UnusedParameter.Local
            bool yielder(object _) => e(null!);
            enumerator(() => yielder(null!));
        });
    }

    /// <summary>
    /// Enumerates over a yield function.
    /// </summary>
    /// <typeparam name="T">Type of enumeration.</typeparam>
    /// <param name="enumerator">Yield function.</param>
    /// <returns>Enumerable range of values.</returns>
    public static IEnumerable<T> range<T>(Action<Func<T, bool>> enumerator)
    {
        return new YieldFunctionEnumerable<T>(enumerator);
    }

    /// <summary>
    /// Enumerates over a two-value yield function (Go's `for k, v := range seq2` on an
    /// iter.Seq2-shaped func) by adapting the pair into the tuple-typed yield machinery.
    /// </summary>
    /// <typeparam name="T1">First enumeration type.</typeparam>
    /// <typeparam name="T2">Second enumeration type.</typeparam>
    /// <param name="enumerator">Two-value yield function.</param>
    /// <returns>Enumerable range of value pairs.</returns>
    public static IEnumerable<(T1, T2)> range<T1, T2>(Action<Func<T1, T2, bool>> enumerator)
    {
        return new YieldFunctionEnumerable<(T1, T2)>(yield => enumerator((k, v) => yield((k, v))));
    }

    /// <summary>
    /// Constructs a complex value from two floating-point values.
    /// </summary>
    /// <param name="realPart">Real-part of complex value.</param>
    /// <param name="imaginaryPart">Imaginary-part of complex value.</param>
    /// <returns>New complex value from specified <paramref name="realPart"/> and <paramref name="imaginaryPart"/>.</returns>
    public static complex64 complex(float32 realPart, float32 imaginaryPart)
    {
        return new complex64(realPart, imaginaryPart);
    }

    /// <summary>
    /// Constructs a complex value from two floating-point values.
    /// </summary>
    /// <param name="realPart">Real-part of complex value.</param>
    /// <param name="imaginaryPart">Imaginary-part of complex value.</param>
    /// <returns>New complex value from specified <paramref name="realPart"/> and <paramref name="imaginaryPart"/>.</returns>
    public static complex128 complex(float64 realPart, float64 imaginaryPart)
    {
        return new complex128(realPart, imaginaryPart);
    }

    /// <summary>
    /// Copies elements from a source array into a destination array.
    /// </summary>
    /// <param name="dst">Destination array.</param>
    /// <param name="src">Source array.</param>
    /// <returns>
    /// The number of elements copied, which will be the minimum of len(src) and len(dst).
    /// </returns>
    public static nint copy<T1, T2>(in array<T1> dst, in array<T2> src)
    {
        return copy(dst.Slice(0, dst.Length), src.Slice(0, src.Length));
    }

    /// <summary>
    /// Copies elements from a source array pointer into a destination array pointer.
    /// </summary>
    /// <param name="dst">Destination array pointer.</param>
    /// <param name="src">Source array pointer.</param>
    /// <returns>
    /// The number of elements copied, which will be the minimum of len(src) and len(dst).
    /// </returns>
    public static nint copy<T1, T2>(in ж<array<T1>> dst, in ж<array<T2>> src)
    {
        ArgumentNullException.ThrowIfNull((object?)dst);
        ArgumentNullException.ThrowIfNull((object?)src);

        return copy(dst.Value, src.Value);
    }

    /// <summary>
    /// Copies elements from a source array pointer into a destination array.
    /// </summary>
    /// <param name="dst">Destination array pointer.</param>
    /// <param name="src">Source array.</param>
    /// <returns>
    /// The number of elements copied, which will be the minimum of len(src) and len(dst).
    /// </returns>
    public static nint copy<T1, T2>(in ж<array<T1>> dst, in array<T2> src)
    {
        ArgumentNullException.ThrowIfNull((object?)dst);

        return copy(dst.Value, src);
    }

    /// <summary>
    /// Copies elements from a source array into a destination array pointer.
    /// </summary>
    /// <param name="dst">Destination array.</param>
    /// <param name="src">Source array pointer.</param>
    /// <returns>
    /// The number of elements copied, which will be the minimum of len(src) and len(dst).
    /// </returns>
    public static nint copy<T1, T2>(in array<T1> dst, in ж<array<T2>> src)
    {
        ArgumentNullException.ThrowIfNull((object?)src);

        return copy(dst, src.Value);
    }

    /// <summary>
    /// Copies elements from a source <see cref="ISlice{T}"/> into a destination slice.
    /// </summary>
    /// <param name="dst">Destination slice.</param>
    /// <param name="src">Source slice implementation (e.g., a defined type over a slice, like Go's <c>type pMask []uint32</c>).</param>
    /// <returns>
    /// The number of elements copied, which will be the minimum of len(src) and len(dst).
    /// </returns>
    /// <remarks>
    /// A named slice type (`[GoType("[]uint32")]` wrapper) implements <see cref="ISlice{T}"/> but is not a
    /// <see cref="slice{T}"/>, so generic inference cannot bind the slice/slice overload from it (CS1503 —
    /// runtime <c>copy(nidlepMask, idlepMask)</c>, idlepMask a <c>pMask</c>). The source window comes from the
    /// interface's <see cref="IArray{T}.ToSpan"/>, which views the wrapper's underlying storage — no copy.
    /// A genuine <see cref="slice{T}"/> source still binds the more specific slice/slice overload.
    /// </remarks>
    public static nint copy<T1, T2>(in slice<T1> dst, ISlice<T2> src)
    {
        nint min = Min(dst.Length, src.Length);

        if (ZeroSizeCopy<T1, T2>())
            return min;

        if (min > 0)
        {
            // Same-type sources copy via the window spans: ToSpan() views each side's true slice
            // window (indexing with an added Low here would double-offset — both indexers are
            // window-relative), and Span.CopyTo has memmove semantics, so an overlapping src/dst
            // (Go permits overlap in copy) transfers correctly.
            if (src is ISlice<T1> same)
            {
                CopyElements<T1>(same, dst, min);
            }
            else
            {
                for (nint i = 0; i < min; i++)
                    dst[i] = ConvertElement<T1>(src[i]!);
            }
        }

        return min;
    }

    /// <summary>
    /// Copy from a variadic pack the converter kept as a stack view (REC-C §A, copy source):
    /// <c>copy(dst, v)</c> reads the pack's own storage, which is what Go's copy reads. Go requires
    /// identical element types, so one type parameter is the whole surface; the span copy has
    /// memmove semantics, so an overlapping source and destination transfer correctly.
    /// </summary>
    public static nint copy<T>(in slice<T> dst, in sslice<T> src)
    {
        nint min = Min(dst.Length, src.Length);

        if (min > 0 && !ZeroSizeCopy<T, T>())
            GoElementCopy.CopyInto<T>(src.ToSpan()[..(int)min], dst.SpanOf(min));

        return min;
    }

    /// <summary>
    /// <see cref="copy{T}(in slice{T}, in sslice{T})"/> for a constrained or named-slice destination.
    /// </summary>
    public static nint copy<T>(ISlice<T> dst, in sslice<T> src)
    {
        nint min = Min(dst.Length, src.Length);

        if (min > 0 && !ZeroSizeCopy<T, T>())
            GoElementCopy.CopyInto<T>(src.ToSpan()[..(int)min], SpanOf(dst, min));

        return min;
    }

    /// <summary>
    /// Copies elements from a source slice into a destination slice.
    /// The source and destination may overlap.
    /// </summary>
    /// <param name="dst">Destination slice.</param>
    /// <param name="src">Source slice.</param>
    /// <returns>
    /// The number of elements copied, which will be the minimum of len(src) and len(dst).
    /// </returns>
    public static nint copy<T1, T2>(in slice<T1> dst, in slice<T2> src)
    {
        nint min = Min(dst.Length, src.Length);

        if (ZeroSizeCopy<T1, T2>())
            return min;

        if (min > 0)
        {
            if (typeof(T1) == typeof(T2))
            {
                // The identical-element case, which is the ONLY one converted Go emits — Go's
                // `copy` requires the element types to match. The test folds at JIT time, so this
                // arm compiles to exactly one span copy and the fork below disappears from the
                // dominant path: native-to-native and native-to-managed transfers vectorize
                // instead of walking element by element, and the managed case reaches the same
                // Buffer.Memmove Array.Copy would have. Overlap stays correct either way (Go
                // permits it in copy, and CopyTo has memmove semantics).
                //
                // The Span<T2>→Span<T1> re-spelling is a reinterpret of the span header, not of
                // the data: the two are the same runtime type here, which is exactly what the
                // guard establishes and what MemoryMarshal.Cast cannot express on unconstrained
                // type parameters.
                //
                // An element that owns array storage is copied element by element instead
                // (GoElementCopy.CopyInto), so the two slices never share an inner array; that test
                // folds at JIT time too.
                //
                // A slice of C memory of a C struct that holds a pointer word (slice<T>.IsNativeStructWindow) has no
                // span: copy out of one decodes its elements, and copy into one is refused by name, since a whole
                // element store would write managed references where C keeps words.
                if (dst.IsNativeStructWindow)
                    throw go.slice<T1>.StructWindowRefusal("copy into");

                // More elements than a span holds: both sides are native windows, which alone are that long.
                if (GoSliceLimit.LongerThanAnySpan(min) && !src.IsNativeStructWindow)
                {
                    go.slice<T1>.MoveNative(dst, Unsafe.As<slice<T2>, slice<T1>>(ref Unsafe.AsRef(in src)), min);
                    return min;
                }

                Span<T2> source = src.IsNativeStructWindow ? src.NativeStructValues().AsSpan(0, (int)min) : src.SpanOf(min);

                GoElementCopy.CopyInto<T1>(Unsafe.As<Span<T2>, Span<T1>>(ref source), dst.SpanOf(min));
            }
            else if (typeof(T1).IsAssignableFrom(typeof(T2)))
            {
                if (dst.IsNativeBacked || src.IsNativeBacked)
                {
                    // A native window exists only for unmanaged elements (the creation door
                    // enforces it), and assignability between distinct value types means identical
                    // representation — Unsafe.As re-spells each element without a copy-through-
                    // object, and the spans read/write the mapping itself (slice.ToSpan is the
                    // design's discriminant-once point). The generic parameters are unconstrained,
                    // which is what rules out the single AsBytes block copy here.
                    Span<T2> source = src.SpanOf(min);
                    Span<T1> destination = dst.SpanOf(min);

                    for (int i = 0; i < source.Length; i++)
                        destination[i] = Unsafe.As<T2, T1>(ref source[i]);
                }
                else
                {
                    Array.Copy(src.m_array, src.Low, dst.m_array, dst.Low, min);
                }
            }
            else
            {
                // Both indexers are window-relative (each adds its own Low and bounds-checks
                // against Length), so adding Low here double-offsets — the rule the ISlice
                // overload above states. Guarded by GolibTests.SliceCopyWindowTests.
                for (nint i = 0; i < min; i++)
                    dst[i] = ConvertElement<T1>(src[i]!);
            }
        }

        return min;
    }

    /// <summary>
    /// Copies elements from a source slice pointer into a destination slice pointer.
    /// The source and destination may overlap.
    /// </summary>
    /// <param name="dst">Destination slice pointer.</param>
    /// <param name="src">Source slice pointer.</param>
    /// <returns>
    /// The number of elements copied, which will be the minimum of len(src) and len(dst).
    /// </returns>
    public static nint copy<T1, T2>(in ж<slice<T1>> dst, in ж<slice<T2>> src)
    {
        ArgumentNullException.ThrowIfNull((object?)dst);
        ArgumentNullException.ThrowIfNull((object?)src);

        return copy(dst.Value, src.Value);
    }

    /// <summary>
    /// Copies elements from a source slice pointer into a destination slice.
    /// The source and destination may overlap.
    /// </summary>
    /// <param name="dst">Destination slice pointer.</param>
    /// <param name="src">Source slice.</param>
    /// <returns>
    /// The number of elements copied, which will be the minimum of len(src) and len(dst).
    /// </returns>
    public static nint copy<T1, T2>(in ж<slice<T1>> dst, in slice<T2> src)
    {
        ArgumentNullException.ThrowIfNull((object?)dst);

        return copy(dst.Value, src);
    }

    /// <summary>
    /// Copies elements from a source slice into a destination slice pointer.
    /// The source and destination may overlap.
    /// </summary>
    /// <param name="dst">Destination slice.</param>
    /// <param name="src">Source slice pointer.</param>
    /// <returns>
    /// The number of elements copied, which will be the minimum of len(src) and len(dst).
    /// </returns>
    public static nint copy<T1, T2>(in slice<T1> dst, in ж<slice<T2>> src)
    {
        ArgumentNullException.ThrowIfNull((object?)src);

        return copy(dst, src.Value);
    }

    /// <summary>
    /// Copies elements from a source slice into a destination slice.
    /// The source and destination may overlap.
    /// </summary>
    /// <param name="dst">Destination slice.</param>
    /// <param name="src">Source slice.</param>
    /// <returns>
    /// The number of elements copied, which will be the minimum of len(src) and len(dst).
    /// </returns>
    /// <remarks>
    /// As a special case, it also will copy bytes from a string to a slice of bytes.
    /// </remarks>
    public static nint copy(in slice<byte> dst, in @string src)
    {
        // Go's `copy(b, s)` is ONE copy and no allocation. Binding the implicit
        // `slice<byte>(@string)` operator here cost two of each: that operator materializes a
        // charged full-LENGTH copy of the string's bytes — it must, since a slice is writable and
        // a string backing must never become so — and the slice/slice copy then copied a second
        // time into dst, even when dst was far shorter than the string. `strings.Reader.Read`
        // binds this overload once per Read with the whole remaining tail, so every
        // `strings.NewReader` consumer paid a full-tail allocation per read.
        //
        // The string is immutable and dst's window span already serves both backings, so the
        // bytes go straight across. CopyTo's memmove semantics cover the one case where the two
        // could share storage (a transient alias), which is the same guarantee Go's copy gives.
        nint min = Min(dst.Length, (nint)src.Length);

        if (min > 0)
            src.Bytes[..(int)min].CopyTo(dst.SpanOf(min));

        return min;
    }

    /// <summary>
    /// Copies elements into a destination held as a constrained slice type parameter
    /// (<c>S ~[]E</c> boxed to its <see cref="ISlice{T}"/> constraint). The box wraps the same
    /// backing array, so writes through the interface land in the caller's storage; source and
    /// destination may overlap (span CopyTo has memmove semantics). Concrete
    /// <see cref="slice{T}"/> arguments still bind the exact overloads above.
    /// </summary>
    /// <param name="dst">Destination slice view.</param>
    /// <param name="src">Source slice view.</param>
    /// <returns>The number of elements copied — min of len(src) and len(dst).</returns>
    public static nint copy<T1, T2>(ISlice<T1> dst, ISlice<T2> src)
    {
        nint min = Min(dst.Length, src.Length);

        if (ZeroSizeCopy<T1, T2>())
            return min;

        if (min > 0)
        {
            if (src is ISlice<T1> same)
            {
                CopyElements<T1>(same, dst, min);
            }
            else
            {
                for (nint i = 0; i < min; i++)
                    dst[i] = ConvertElement<T1>(src[i]!);
            }
        }

        return min;
    }

    // The element conversion behind every `copy` fallback arm. Those arms run only when the source
    // element type is NOT assignable to the destination's, which converted Go never produces (Go's
    // `copy` requires identical element types) — they serve hand-written and interop callers, and
    // that is why the defect below survived: no corpus gate reaches them.
    //
    // TypeExtensions.ConvertToType answers the Go representation of what the value ALREADY is, so
    // its boxed result unboxes to T only when the two element types agreed to begin with (a named
    // numeric wrapper and its underlying, say — the case the arms were written against). A
    // genuinely different element type, which is the only way to arrive here, needs a conversion
    // TOWARD T, or the unbox throws InvalidCastException. The `is T` test keeps the original
    // no-conversion path exact and pays for ChangeType only where the direct unbox could not have
    // worked at all; the arm already boxes per element, so this is not the per-element allocation
    // the NumericConversions header warns against introducing.
    /// <summary>
    /// Whether a <c>copy</c> between these element types moves nothing because the elements occupy no
    /// storage — Go's <c>copy</c> is <c>memmove(dst, src, n * elemSize)</c>, which for a zero-size
    /// element is a memmove of zero bytes that still RETURNS <c>n</c>.
    /// </summary>
    /// <remarks>
    /// The return value is the whole observable result there, so every <c>copy</c> overload answers it
    /// from the length arithmetic it has already done and never reaches for storage: a zero-size slice
    /// may be longer than any array or span, so the span path would raise the ceiling panic
    /// (<c>slice&lt;T&gt;.ToSpan</c>) on a copy Go performs for free. Both sides are tested because a
    /// mixed pair — which converted Go cannot produce, since Go's <c>copy</c> requires identical
    /// element types — would still owe a real conversion. Folded per closed pair, so no ordinary copy
    /// pays for the test.
    /// </remarks>
    private static bool ZeroSizeCopy<T1, T2>()
    {
        return GoZeroSizeFacts<T1>.IsZeroSize && GoZeroSizeFacts<T2>.IsZeroSize;
    }

    // The slice<T> a view longer than any span is over: a native window (a mapped file), under its own name or a defined
    // type's. False for every other view, whose length a span has.
    private static bool LongWindow<T>(IArray<T> view, out slice<T> window)
    {
        bool isLong = GoSliceLimit.LongerThanAnySpan(view.Length);
        window = isLong ? new slice<T>((ISlice<T>)view) : default;
        return isLong;
    }

    // The span over the first `count` elements of a view, which may be longer than a span itself.
    internal static Span<T> SpanOf<T>(IArray<T> view, nint count) =>
        LongWindow(view, out slice<T> window) ? window.SpanOf(count) : view.ToSpan()[..(int)count];

    // copy's transfer between two views of one element type.
    internal static void CopyElements<T>(IArray<T> src, IArray<T> dst, nint count)
    {
        if (GoSliceLimit.LongerThanAnySpan(count))
            go.slice<T>.MoveNative(new slice<T>((ISlice<T>)dst), new slice<T>((ISlice<T>)src), count);
        else
            GoElementCopy.CopyInto<T>(SpanOf(src, count), SpanOf(dst, count));
    }

    // &x[i] past the Int32 index an element box has: only a native window is that long, and its elements have addresses.
    internal static ж<T> FarElement<T>(IArray<T> view, nint index) =>
        Ꮡ(new slice<T>((ISlice<T>)view), index);

    private static T ConvertElement<T>(object element)
    {
        object converted = TypeExtensions.ConvertToType((IConvertible)element);

        return converted is T value ? value : (T)Convert.ChangeType(converted, typeof(T));
    }

    /// <summary>
    /// Copies string bytes into a destination held as a constrained slice type parameter
    /// (<c>S ~[]byte</c> boxed to <see cref="ISlice{T}"/> of byte).
    /// </summary>
    /// <param name="dst">Destination byte-slice view.</param>
    /// <param name="src">Source string.</param>
    /// <returns>The number of bytes copied.</returns>
    public static nint copy(ISlice<byte> dst, in @string src)
    {
        // Same de-allocation as the slice<byte> overload above; the interface box wraps the
        // caller's own backing, so its window span is the destination.
        nint min = Min(dst.Length, (nint)src.Length);

        if (min > 0)
            src.Bytes[..(int)min].CopyTo(SpanOf(dst, min));

        return min;
    }

    /// <summary>
    /// Copies elements from a source slice pointer into a destination slice.
    /// The source and destination may overlap.
    /// </summary>
    /// <param name="dst">Destination slice pointer.</param>
    /// <param name="src">Source slice.</param>
    /// <returns>
    /// The number of elements copied, which will be the minimum of len(src) and len(dst).
    /// </returns>
    /// <remarks>
    /// As a special case, it also will copy bytes from a string to a slice of bytes.
    /// </remarks>
    public static nint copy(in ж<slice<byte>> dst, in @string src)
    {
        ArgumentNullException.ThrowIfNull((object?)dst);

        return copy(dst.Value, src);
    }

    /// <summary>
    /// Deletes the element with the specified key from the map. If m is nil or there is no such element, delete is a no-op.
    /// </summary>
    /// <param name="map">Target map.</param>
    /// <param name="key">Key to remove.</param>
    public static void delete<TKey, TValue>(map<TKey, TValue> map, TKey key) where TKey : notnull
    {
        map.Remove(key);
    }

    /// <summary>
    /// Deletes a key from a map held as a constrained map type parameter (<c>M ~map[K]V</c>,
    /// boxed to its <see cref="IMap{TKey, TValue}"/> constraint — the maps package's
    /// DeleteFunc). Key and value types infer from the interface conversion.
    /// </summary>
    /// <param name="map">Map view.</param>
    /// <param name="key">Key to delete.</param>
    public static void delete<TKey, TValue>(IMap<TKey, TValue> map, TKey key) where TKey : notnull
    {
        map.Remove(key);
    }

    /// <summary>
    /// Zeros all elements of a slice (the Go 1.21 <c>clear</c> built-in). The length and capacity are
    /// unchanged; only the element values are reset to the zero value of T.
    /// </summary>
    /// <param name="slice">Target slice.</param>
    /// <summary>
    /// Zeroes the elements of a slice held as a constrained slice type parameter
    /// (<c>S ~[]E</c> boxed to its <see cref="ISlice{T}"/> constraint) — the boxed view
    /// aliases the caller's backing array.
    /// </summary>
    public static void clear<T>(ISlice<T> slice)
    {
        // A zero-size element has one value and it IS the zero value, so clearing is complete before
        // it starts — and asking for the span would be asking for storage the slice does not own.
        if (GoZeroSizeFacts<T>.IsZeroSize)
            return;

        if (LongWindow(slice, out slice<T> window))
            window.ClearNative(0);
        else
            clear(slice.ToSpan());
    }

    /// <summary>
    /// Sub-slices a value held as a constrained slice type parameter (<c>S ~[]E</c>) to the END of
    /// its window — Go's <c>s[low:]</c> — PRESERVING its type: a sub-slice of a named slice type
    /// yields the same named type sharing the same backing storage. The converter emits the type
    /// arguments explicitly (T is constraint-only and C# cannot infer it).
    /// </summary>
    /// <param name="s">Constrained slice value.</param>
    /// <param name="low">Low bound. Every value is a real bound; a negative one panics like Go.</param>
    /// <returns>The sub-slice, as the same constrained type.</returns>
    /// <remarks>
    /// <para>
    /// <b>This overload exists so that no bound is ever a SENTINEL.</b> The omitted-high form used to
    /// travel as <c>high = -1</c> through the three-argument method, which made <c>s[i:]</c> and
    /// <c>s[i:-1]</c> the identical call — and the same convention on <c>low</c> was worse, because
    /// the method clamped EVERY negative low to 0 rather than only the sentinel. Go panics for a
    /// negative index, so `slices.Insert(s, -1, …)` and `slices.Replace(s, -1, 2, …)` — whose whole
    /// bodies begin with the bounds-check expressions `_ = s[i:]` and `_ = s[i:j]` — silently
    /// succeeded where Go's own tests require a panic (slices' TestInsertPanics, TestReplacePanics).
    /// </para>
    /// <para>
    /// The omitted LOW needed no overload: Go's <c>s[:high]</c> IS <c>s[0:high]</c>, so the converter
    /// emits the 0 and the ambiguity disappears at the source. A three-index expression cannot omit
    /// its high bound at all (Go's grammar requires it), so <see cref="subslice3{S, T}"/> takes three
    /// real bounds and needs no companion.
    /// </para>
    /// </remarks>
    public static S subslice<S, T>(S s, nint low) where S : ISlice<T>, ISliceWrap<S, T>
    {
        slice<T> window = new(s);

        return S.Wrap(window.Reslice(low, window.Length));
    }

    /// <summary>
    /// Sub-slices a value held as a constrained slice type parameter (<c>S ~[]E</c>) — Go's
    /// <c>s[low:high]</c> — PRESERVING its type. Both bounds are real; see the two-argument
    /// <see cref="subslice{S, T}(S, nint)"/> remarks for why neither is a sentinel.
    /// </summary>
    /// <param name="s">Constrained slice value.</param>
    /// <param name="low">Low bound.</param>
    /// <param name="high">High bound.</param>
    /// <returns>The sub-slice, as the same constrained type.</returns>
    public static S subslice<S, T>(S s, nint low, nint high) where S : ISlice<T>, ISliceWrap<S, T>
    {
        slice<T> window = new(s);

        // Reslice, not the `slice()` extension: the extension carries golib's own -1 defaulting
        // convention, which would re-open the collision this overload pair closes.
        return S.Wrap(window.Reslice(low, high));
    }

    /// <summary>
    /// Appends elements to a value held as a constrained slice type parameter (<c>S ~[]E</c>),
    /// PRESERVING its type — Go's <c>append(s, items...)</c> on a named slice type yields the
    /// same named type (S infers from the first argument, T from the element span).
    /// </summary>
    /// <param name="s">Constrained slice value.</param>
    /// <param name="items">Elements to append.</param>
    /// <returns>The appended slice, as the same constrained type.</returns>
    /// <summary>
    /// Span twin of the constrained append below: a spread of another constrained value
    /// (`append(s, v.ꓸꓸꓸ)`) yields Span&lt;T&gt;, for which the legacy `params T[]` candidate wins
    /// betterness with T = Span&lt;E&gt; (a ref struct as a type argument — CS9244); the exact Span
    /// normal form wins instead.
    /// </summary>
    public static S append<S, T>(S s, params Span<T> items) where S : ISlice<T>, ISliceWrap<S, T>
    {
        return S.Wrap(go.slice<T>.Append(new slice<T>(s), items));
    }

    /// <summary>
    /// The constrained form for a spread operand's pack (golib's <see cref="variadic{T}"/>), whose element type the
    /// span form above could not infer through the pack's conversion.
    /// </summary>
    public static S append<S, T>(S s, variadic<T> items) where S : ISlice<T>, ISliceWrap<S, T>
    {
        return S.Wrap(go.slice<T>.Append(new slice<T>(s), items.Elements));
    }

    /// <summary>
    /// Slice-shaped twin of the constrained append: a spread whose operand is itself
    /// slice-shaped (<c>append(s, v...)</c> in a generic body over <c>S ~[]E</c>) passes the
    /// operand AS A SLICE instead of projecting it through the interface's spread property to a
    /// <see cref="Span{T}"/> — the slice-shaped-spread arc's constrained form. Both type
    /// arguments are EXPLICIT at the emission (<c>T</c> cannot be inferred from <c>S</c>'s
    /// constraint surface), and the name carries the spread for the same reason as the
    /// <c>slice&lt;T&gt;</c> form above.
    /// </summary>
    public static S appendꓸꓸꓸ<S, T>(S s, ISlice<T> items) where S : ISlice<T>, ISliceWrap<S, T>
    {
        return S.Wrap(go.slice<T>.Append(new slice<T>(s), items));
    }

    /// <summary>
    /// The constrained form's stack-view twin; see <see cref="appendꓸꓸꓸ{T}(slice{T}, in sslice{T})"/>.
    /// </summary>
    public static S appendꓸꓸꓸ<S, T>(S s, in sslice<T> items) where S : ISlice<T>, ISliceWrap<S, T>
    {
        return S.Wrap(go.slice<T>.AppendSpread(new slice<T>(s), items.ToSpan()));
    }

    /// <summary>
    /// The n zero elements of Go's <c>make([]T, n)</c>, as the operand of a spread that consumes them
    /// at once -- <c>append(x, make([]T, n)...)</c>, which Go's compiler grows in place (extendslice)
    /// without ever allocating the make. A length and nothing else: no backing exists to allocate.
    /// Only <see cref="makeꓸꓸꓸ{T}(nint)"/> constructs one, and only the appendꓸꓸꓸ overloads below
    /// consume it, so converted code never names the type.
    /// </summary>
    [EditorBrowsable(EditorBrowsableState.Never)] public readonly struct ZeroElements<T>
    {
        internal readonly nint Length;

        internal ZeroElements(nint length) => Length = length;
    }

    /// <summary>
    /// <c>make([]T, n)</c> written as the operand of an append spread: <c>append(x, make([]T, n)...)</c>
    /// is emitted <c>appendꓸꓸꓸ(x, makeꓸꓸꓸ&lt;T&gt;(n))</c> -- the spread glyph rides on make as it rides on
    /// append -- and allocates at most once, as in Go (REC-C §B). A negative length panics with Go's own message
    /// (extendslice). Any other is a matter of the growth, since no make is allocated: a mapped file has room for more
    /// elements than a .NET array can have.
    /// </summary>
    public static ZeroElements<T> makeꓸꓸꓸ<T>(nint length)
    {
        if (length < 0)
            throw RuntimeErrorPanic.MakeSliceLenOutOfRange();

        return new ZeroElements<T>(length);
    }

    /// <summary>
    /// <c>append(x, make([]T, n)...)</c>: grow x by n zero elements (see <see cref="makeꓸꓸꓸ{T}(nint)"/>).
    /// </summary>
    public static slice<T> appendꓸꓸꓸ<T>(slice<T> slice, ZeroElements<T> elems)
    {
        return go.slice<T>.AppendZeroed(slice, elems.Length);
    }

    /// <summary>
    /// The constrained form of <see cref="appendꓸꓸꓸ{T}(slice{T}, ZeroElements{T})"/>.
    /// </summary>
    public static S appendꓸꓸꓸ<S, T>(S s, ZeroElements<T> elems) where S : ISlice<T>, ISliceWrap<S, T>
    {
        return S.Wrap(go.slice<T>.AppendZeroed(new slice<T>(s), elems.Length));
    }

    /// <summary>
    /// Full (3-index) sub-slice of a constrained slice type parameter, preserving its type —
    /// Go's <c>s[low:high:max]</c> on a named slice type. All three bounds are real: Go's grammar
    /// requires the high bound in a full slice expression, and the converter emits <c>0</c> for an
    /// omitted low, so this method has no defaults to apply and no sentinel to mistake for one
    /// (see <see cref="subslice{S, T}(S, nint)"/>).
    /// </summary>
    public static S subslice3<S, T>(S s, nint low, nint high, nint max) where S : ISlice<T>, ISliceWrap<S, T>
    {
        return S.Wrap(new slice<T>(s).Reslice(low, high, max));
    }

    public static S append<S, T>(S s, params ReadOnlySpan<T> items) where S : ISlice<T>, ISliceWrap<S, T>
    {
        // Route to the core slice Append directly — a recursive `append(...)` call would resolve
        // back to THIS overload (slice<T> itself satisfies the constraints), so it would be
        // infinite recursion.
        //
        // The items go across as the span they already are. This used to call items.ToArray(),
        // allocating and copying a whole array per constrained append purely because the core
        // Append took Span; it takes ReadOnlySpan now, and its body never wanted the wider access.
        slice<T> result = go.slice<T>.Append(new slice<T>(s), items);
        return S.Wrap(result);
    }

    public static void clear<T>(slice<T> slice)
    {
        // See the ISlice overload: zero-size elements are already their own zero value.
        if (GoZeroSizeFacts<T>.IsZeroSize)
            return;

        // A slice of C memory of a C struct that holds a pointer word has no span to clear (slice<T>.IsNativeStructWindow).
        if (slice.IsNativeStructWindow)
            throw go.slice<T>.StructWindowRefusal("clear");

        if (GoSliceLimit.LongerThanAnySpan(slice.Length))
            slice.ClearNative(0);
        else
            clear(slice.ToSpan());
    }

    /// <summary>
    /// Zeros all elements of a span — the Go 1.21 <c>clear</c> built-in applied to a slice backed by a
    /// span (e.g. a <c>(*[N]T)(ptr)[:n]</c> unsafe array view).
    /// </summary>
    /// <param name="span">Target span.</param>
    public static void clear<T>(Span<T> span)
    {
        // An element whose Go zero value must be BUILT cannot be zeroed by Span.Clear (which fills
        // `default`) — see GoZero. The check is a per-T constant, so every ordinary element type
        // keeps the vectorized clear.
        if (ZeroFacts<T>.IsDefault)
        {
            span.Clear();
            return;
        }

        // Each in its own storage, as Go's clear writes the zeros: a view taken from an element beforehand still names it.
        GoElementCopy.ZeroInPlace(span);
    }

    /// <summary>
    /// Gets the Go ZERO VALUE for <typeparamref name="T"/>, shaped like <paramref name="template"/>.
    /// </summary>
    /// <typeparam name="T">Type whose Go zero value is wanted.</typeparam>
    /// <param name="template">An existing value of that type, consulted ONLY for run-time shape.</param>
    /// <returns>The Go zero value of <typeparamref name="T"/>.</returns>
    /// <remarks>
    /// <para>
    /// <c>default(T)</c> is the Go zero value for almost everything, but NOT for the two emitted
    /// shapes whose zero value has to be built:
    /// </para>
    /// <list type="bullet">
    /// <item>a fixed-size <see cref="array{T}"/> (<see cref="IGoZeroShaped"/>) — its Go length lives
    /// only in the instance, so <c>default</c> yields a LENGTH-ZERO array; and</item>
    /// <item>a converted Go struct, whose generated parameterless constructor is what runs the field
    /// initializers allocating its fixed-array fields and promoted-embed boxes — <c>default</c> skips
    /// it. Calling that constructor is always correct: it is exactly what the converter emits for
    /// <c>var x T</c>, and for a plain struct it is <c>default</c>.</item>
    /// </list>
    /// <para>
    /// This is the RUN-TIME half of zero-value construction. The converter's <c>arrayZeroValueArgs</c>
    /// and go2cs-gen's <c>AppendZeroValueInitializers</c> build a zero value where the shape is known
    /// statically from the Go type; this one recovers the shape from a value that already carries it,
    /// which is what a built-in like <see cref="clear{T}(slice{T})"/> is handed. Centralizing it here
    /// is what keeps each NEW consumer from re-opening the zero-value-construction defect class.
    /// </para>
    /// </remarks>
    public static T GoZero<T>(T template)
    {
        // Hoisted per closed T, so the overwhelmingly common case folds to a constant `default`.
        if (ZeroFacts<T>.IsDefault)
            return default!;

        // Not default, so T is a shaped golib value or a converted struct carrying its generated construction hook
        // (trim stage 3b: no Activator, so nothing asks a type parameter for its constructor).
        return template is IGoZeroShaped shaped ? (T)shaped.GoZeroLike() : (T)((IGoZeroConstructed)template!).GoZeroNew();
    }

    /// <summary>
    /// Gets the Go zero value of <typeparamref name="T"/> where there is no instance to take its shape from: a map
    /// read that misses, a receive from a closed channel, a failed comma-ok type assertion, and a generic
    /// <c>var z T</c> or named result.
    /// </summary>
    /// <typeparam name="T">Type whose Go zero value is wanted.</typeparam>
    /// <returns>The Go zero value of <typeparamref name="T"/>.</returns>
    /// <remarks>
    /// <para>
    /// <c>default(T)</c> is the Go zero value for everything EXCEPT a converted struct whose zero must be
    /// CONSTRUCTED: a fixed-size array field (whose length lives only in the instance) or a promoted-embed box,
    /// directly or through a nested field. For each such struct go2cs-gen registers a factory in a module
    /// initializer (<see cref="GoZeroFactory{T}"/>), so this is a static lookup: no reflection, and no trimming
    /// annotation on <typeparamref name="T"/>, which would otherwise cascade onto every generic declaration that
    /// reaches here (the GoZero ruling of 2026-09-28, measured).
    /// </para>
    /// <para>
    /// A GENERIC needy struct cannot be registered (a module initializer cannot name an open generic). Until trim
    /// stage 3b its zero stayed <c>default</c> here (the residual the ruling stated); its generated part now
    /// carries <see cref="IGoZeroConstructed"/>, which names its own closed instantiation, and a type no factory
    /// registers is built through that. GolibTests' GoZeroResidualTests pins both halves.
    /// </para>
    /// <para>
    /// The bare fixed array PANICS BY NAME: when <typeparamref name="T"/> is itself an <see cref="array{T}"/> (not a
    /// struct holding one), its Go length is not in its C# type and nothing registers a factory, so a zero built here
    /// would have LENGTH 0 where Go's zero <c>[N]E</c> has N elements. The converter emits this call for the zero of a
    /// type parameter that no array-dims companion sizes (a method of a generic type, or a generic function without a
    /// companion), so the panic is that zero refusing to be silently short (src/go2cs/arrayTypeArgZero.go). The test
    /// folds away per closed <typeparamref name="T"/>: a reference type never reaches it, and a value type reads one
    /// static readonly bool. golib's own callers whose zero may be an array and must not refuse (a map miss, a receive
    /// from a closed channel, a failed type assertion, an address-taken local) call <see cref="GoZeroUnchecked{T}()"/>.
    /// The template overload above has no such gap, because the array it is handed carries its length.
    /// </para>
    /// </remarks>
    public static T GoZero<T>() =>
        typeof(T).IsValueType && UnsizedZero<T>.IsArray && !ShortArrayZeroAllowed ? throw UnsizedZeroRefusal() : GoZeroUnchecked<T>();

    /// <summary>
    /// Whether the zero of a type parameter whose type argument is an array is a length-0 array instead of a refusal: what
    /// go2cs 1.26.11.1 built. Off, and set by <c>GO2CS_SHORT_ARRAY_ZERO=1</c> for a program that ran under that release
    /// because it never reads such a zero (a cache's <c>var zero V</c> beside <c>false</c>). Only an array reads it.
    /// </summary>
    internal static bool ShortArrayZeroAllowed = Environment.GetEnvironmentVariable("GO2CS_SHORT_ARRAY_ZERO") == "1";

    /// <summary>
    /// The zero value of <typeparamref name="TZero"/>, a struct that holds type parameter <typeparamref name="T1"/> by
    /// value (<c>var c Cell[T]</c> in a generic body). Panics by name when <typeparamref name="T1"/> is an
    /// <see cref="array{T}"/>, as <see cref="GoZero{T}()"/> does for a bare one: the struct's field would be a short
    /// array.
    /// </summary>
    /// <typeparam name="TZero">The struct type whose zero value is built.</typeparam>
    /// <typeparam name="T1">The type parameter it holds.</typeparam>
    /// <returns>The Go zero value of <typeparamref name="TZero"/>.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static TZero GoZero<TZero, T1>()
    {
        UnsizedZero<T1>.Check();
        return GoZeroUnchecked<TZero>();
    }

    /// <summary>The form of <see cref="GoZero{TZero, T1}()"/> for a struct that holds two type parameters.</summary>
    /// <typeparam name="TZero">The struct type whose zero value is built.</typeparam>
    /// <typeparam name="T1">The first type parameter it holds.</typeparam>
    /// <typeparam name="T2">The second type parameter it holds.</typeparam>
    /// <returns>The Go zero value of <typeparamref name="TZero"/>.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static TZero GoZero<TZero, T1, T2>()
    {
        UnsizedZero<T1>.Check();
        UnsizedZero<T2>.Check();
        return GoZeroUnchecked<TZero>();
    }

    /// <summary>The form of <see cref="GoZero{TZero, T1}()"/> for a struct that holds three type parameters.</summary>
    /// <typeparam name="TZero">The struct type whose zero value is built.</typeparam>
    /// <typeparam name="T1">The first type parameter it holds.</typeparam>
    /// <typeparam name="T2">The second type parameter it holds.</typeparam>
    /// <typeparam name="T3">The third type parameter it holds.</typeparam>
    /// <returns>The Go zero value of <typeparamref name="TZero"/>.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static TZero GoZero<TZero, T1, T2, T3>()
    {
        UnsizedZero<T1>.Check();
        UnsizedZero<T2>.Check();
        UnsizedZero<T3>.Check();
        return GoZeroUnchecked<TZero>();
    }

    /// <summary>
    /// <see cref="GoZero{T}()"/> without its refusal: <c>default(array&lt;E&gt;)</c>, length 0, for a bare array
    /// <typeparamref name="T"/>. For golib's own callers whose zero must not panic; see <see cref="GoZero{T}()"/>.
    /// </summary>
    /// <typeparam name="T">Type whose Go zero value is wanted.</typeparam>
    /// <returns>The Go zero value of <typeparamref name="T"/>, short for a bare array.</returns>
    internal static T GoZeroUnchecked<T>() =>
        GoZeroFactory<T>.Create is { } create ? create() :
        ZeroFacts<T>.IsConstructed ? ConstructedZero<T>() :
        default!;

    // The bare-array test behind GoZero's refusal, per closed T. A NAMED array type converts to a generated wrapper
    // that knows its own length, so only array<E> is short.
    private static class UnsizedZero<T>
    {
        internal static readonly bool IsArray = typeof(T).IsGenericType && typeof(T).GetGenericTypeDefinition() == typeof(array<>);

        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        internal static void Check()
        {
            if (typeof(T).IsValueType && IsArray && !ShortArrayZeroAllowed)
                throw UnsizedZeroRefusal();
        }
    }

    /// <summary>
    /// Whether <typeparamref name="T"/> is an <see cref="array{T}"/>, whose length its C# type does not say. The first two
    /// tests are intrinsics, so only a value type that holds references reads the static.
    /// </summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal static bool IsUnnamedArray<T>() =>
        typeof(T).IsValueType && RuntimeHelpers.IsReferenceOrContainsReferences<T>() && UnsizedZero<T>.IsArray;

    /// <summary>The panic <see cref="GoZero{T}()"/> raises for a bare array <typeparamref name="T"/>.</summary>
    internal static PanicException UnsizedZeroRefusal<T>() => UnsizedZeroRefusal();

    private static PanicException UnsizedZeroRefusal() => panic(
        "go2cs: the zero value of a type parameter whose type argument is an array has no length in C#: " +
        "give the array a name (type cell [2]int), or put it in a struct, and use that type as the type " +
        "argument (see Known issues)");

    // Whether zero is GoZero<T>() for a bare array T, so that calling it panics: a map that knows the length does not ask it.
    internal static bool UnsizedZeroRefuses<T>(Func<T> zero) => UnsizedZero<T>.IsArray && zero == RefusingZero<T>.Factory;

    // Apart from UnsizedZero, whose statics every zero of a type parameter reads: only an array T needs the delegate.
    private static class RefusingZero<T>
    {
        internal static readonly Func<T> Factory = GoZero<T>;
    }

    // A constructed zero with no factory yet: the package's factories are registered on the first such ask
    // (GoDeferredRegistrations.ZeroFactories), and a generic struct, which has none, is built through its hook.
    private static T ConstructedZero<T>() =>
        GoDeferredRegistrations.ZeroFactories.RunFor(typeof(T)) && GoZeroFactory<T>.Create is { } create ? create() :
        (T)((IGoZeroConstructed)(object)default(T)!).GoZeroNew();

    /// <summary>
    /// Determines whether <c>default(T)</c> is already the Go zero value for <typeparamref name="T"/>
    /// — the per-T fact behind <see cref="GoZero{T}"/>, exposed for containers that fill their own
    /// backing (see <see cref="array{T}"/>).
    /// </summary>
    internal static bool ZeroIsDefault<T>()
    {
        return ZeroFacts<T>.IsDefault;
    }

    /// <summary>
    /// Whether the Go zero value of <typeparamref name="T"/> is one its constructor builds, a per-T constant: never for a
    /// fixed-size <see cref="array{T}"/>, whose length no constructor of its type knows. See <see cref="GoTypeArgZero"/>.
    /// </summary>
    internal static bool ZeroIsConstructed<T>() => ZeroFacts<T>.IsConstructed;

    // Per-closed-generic classification of how T's Go zero value is produced. Same shape (and same
    // reasoning) as AssertFacts<T> below: the answer is an immutable fact about the type, and reading
    // it as a static field lets the JIT fold the test to a constant for the closed instantiation.
    private static class ZeroFacts<T>
    {
        // A converted struct whose constructor builds what `default` skips carries go2cs-gen's construction hook. The hook
        // says that the constructor MAY build something: a generic struct that holds its type parameter by value carries
        // it for every type argument, and a struct type defined over another always does. So one zero is built and its bits
        // are asked, once per closed T: Box<nint> and a wrapper of plain fields are `default` everywhere below.
        internal static readonly bool IsConstructed =
            typeof(T).IsValueType && default(T) is IGoZeroConstructed hook && !IsAllZero((T)hook.GoZeroNew());

        private static bool IsAllZero(T zero) => GoElementCopy.IsUnwritten(ref zero);

        internal static readonly bool IsDefault = Classify();

        private static bool Classify()
        {
            Type type = typeof(T);

            // Every reference type's Go zero value is nil.
            if (!type.IsValueType)
                return true;

            // A fixed-size array's Go length is INSTANCE state, never type state.
            if (typeof(IGoZeroShaped).IsAssignableFrom(type))
                return false;

            // A converted Go struct whose constructor builds something (a fixed-array field, an embed box, a needy
            // value field, a directional channel's stamp) carries the hook; every other struct golib meets, converted
            // or not (@string, slice<T>, map<K,V>, a struct with no initializers), is zeroed by `default`. Until trim
            // stage 3b this asked the type for its parameterless constructor and ran it through Activator, which a
            // trimmer cannot follow from T; GolibTests' GoZeroConstructionGuardTests checks the two answers agree for
            // every converted struct the host loads.
            return !IsConstructed;
        }
    }

    /// <summary>
    /// Removes all entries from a map (the Go 1.21 <c>clear</c> built-in applied to a map). Clearing a
    /// nil map is a no-op.
    /// </summary>
    /// <param name="map">Target map.</param>
    public static void clear<TKey, TValue>(map<TKey, TValue> map) where TKey : notnull
    {
        map.Clear();
    }

    /// <summary>
    /// Removes all entries from a NAMED map type's value (the Go 1.21 <c>clear</c> built-in applied
    /// to a named map, e.g. <c>clear(h)</c> on an <c>http.Header</c>) — the generated wrapper
    /// implements <see cref="IMap{TKey, TValue}"/> and forwards to the shared underlying map, so
    /// clearing through the boxed view empties the caller's storage. Clearing a nil map is a no-op.
    /// </summary>
    /// <param name="map">Named-map value to clear.</param>
    public static void clear<TKey, TValue>(IMap<TKey, TValue> map) where TKey : notnull
    {
        // Spelled through ICollection rather than as a bare `map.Clear()`: IMap{TKey, TValue}
        // inherits a Clear from BOTH IMap and ICollection{KeyValuePair{,}}, so the unqualified call
        // is CS0121-ambiguous. Both name the same operation on the same storage — this picks one
        // rather than widening the interface, which would force every generated named-map wrapper
        // to declare a Clear of its own.
        ((ICollection<KeyValuePair<TKey, TValue>>)map).Clear();
    }

    /// <summary>
    /// Returns a shallow clone of a map held as a boxed <c>any</c> — the runtime intrinsic Go
    /// implements as <c>runtime.mapclone</c> and links into <c>maps.clone</c> (the un-generic
    /// worker behind <c>maps.Clone</c>). The argument arrives boxed (an <c>any</c> wrapping a
    /// <see cref="map{TKey, TValue}"/> or a named-map wrapper); the returned <c>any</c> wraps a
    /// fresh map with the same key/value pairs and an INDEPENDENT backing store, so mutating the
    /// clone does not affect the original. A nil map clones to a nil map. Dispatch flows through
    /// <see cref="IMap.CloneMap"/> so the concrete key/value types are recovered without reflection.
    /// </summary>
    /// <param name="m">Boxed map value to clone.</param>
    /// <returns>A boxed independent clone of <paramref name="m"/>.</returns>
    public static any mapclone(any m)
    {
        return m is IMap source ? source.CloneMap() : m;
    }

    // Go's integer DIVISION and REMAINDER for a signed int, int32 or int64 where the divisor may be -1
    // and the dividend may be the most negative value. See quo(nint, nint) for why.

    /// <summary>
    /// Go's <c>a / b</c> on a signed integer: truncated toward zero, and <c>MinInt / -1</c> is
    /// <c>MinInt</c>.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Go's spec wraps the one overflowing quotient, the most negative value divided by -1, to that
    /// same value, with no panic. .NET throws <see cref="OverflowException"/> instead, and that is not
    /// a Go panic: a deferred <c>recover()</c> cannot see it, so the program dies. Division by zero
    /// still throws <see cref="DivideByZeroException"/>, which golib reports as Go's integer
    /// divide-by-zero panic.
    /// </para>
    /// <para>
    /// The converter emits <c>quo</c> only where the overflow is possible: the divisor is not a
    /// constant (a constant -1 is folded when converting, any other constant cannot overflow) and the
    /// dividend is not a constant other than the most negative value, nor <c>len</c> or <c>cap</c>
    /// (never negative). Everywhere else the plain operator stays. A named integer type carries the
    /// same rule inside its generated operator instead.
    /// </para>
    /// </remarks>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static nint quo(nint a, nint b) => b == -1 ? unchecked(-a) : a / b;

    /// <inheritdoc cref="quo(nint, nint)"/>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static int32 quo(int32 a, int32 b) => b == -1 ? unchecked(-a) : a / b;

    /// <inheritdoc cref="quo(nint, nint)"/>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static int64 quo(int64 a, int64 b) => b == -1 ? unchecked(-a) : a / b;

    /// <summary>
    /// Go's <c>a % b</c> on a signed integer: the sign of <c>a</c>, and <c>MinInt % -1</c> is 0.
    /// </summary>
    /// <remarks>
    /// Go's spec makes any value modulo -1 zero, the most negative value included. .NET throws
    /// <see cref="OverflowException"/> for <c>MinInt % -1</c>, and that is not a Go panic: a deferred
    /// <c>recover()</c> cannot see it, so the program dies. A zero divisor still throws
    /// <see cref="DivideByZeroException"/>, which golib reports as Go's integer divide-by-zero panic.
    /// The converter emits <c>rem</c> exactly where it emits <see cref="quo(nint, nint)"/>.
    /// </remarks>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static nint rem(nint a, nint b) => b == -1 ? 0 : a % b;

    /// <inheritdoc cref="rem(nint, nint)"/>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static int32 rem(int32 a, int32 b) => b == -1 ? 0 : a % b;

    /// <inheritdoc cref="rem(nint, nint)"/>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static int64 rem(int64 a, int64 b) => b == -1 ? 0 : a % b;

    /// <summary>
    /// Go's <c>a / b</c> over a type parameter whose type set holds a signed int, int32 or int64:
    /// <see cref="quo(nint, nint)"/> when <typeparamref name="T"/> is one of those,
    /// <see cref="quo(complex128, complex128)"/> for complex128, the type's own division otherwise.
    /// </summary>
    /// <remarks>
    /// A generic body divides through <see cref="System.Numerics.IDivisionOperators{TSelf, TOther, TResult}"/>, which
    /// for <c>long</c>, <c>int</c> and <c>nint</c> is .NET's throwing division. The type tests are
    /// JIT-time constants for a value-type <typeparamref name="T"/>, so each instantiation compiles to
    /// one of the arms with no boxing. A narrower or unsigned type cannot overflow here (C# promotes
    /// the narrower ones), and a named integer type carries the rule in its generated operator.
    /// </remarks>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static T quo<T>(T a, T b) where T : System.Numerics.IDivisionOperators<T, T, T>
    {
        if (typeof(T) == typeof(int64))
            return (T)(object)quo((int64)(object)a!, (int64)(object)b!);

        if (typeof(T) == typeof(int32))
            return (T)(object)quo((int32)(object)a!, (int32)(object)b!);

        if (typeof(T) == typeof(nint))
            return (T)(object)quo((nint)(object)a!, (nint)(object)b!);

        // complex128 is System.Numerics.Complex, whose operator does not divide as Go does
        // (see quo(complex128, complex128)); complex64's own operator already routes there.
        if (typeof(T) == typeof(complex128))
            return (T)(object)quo((complex128)(object)a!, (complex128)(object)b!);

        return a / b;
    }

    /// <summary>
    /// Go's <c>a % b</c> over a type parameter whose type set holds a signed int, int32 or int64:
    /// <see cref="rem(nint, nint)"/> when <typeparamref name="T"/> is one of those, the type's own
    /// remainder otherwise.
    /// </summary>
    /// <remarks>See <see cref="quo{T}(T, T)"/>.</remarks>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static T rem<T>(T a, T b) where T : System.Numerics.IModulusOperators<T, T, T>
    {
        if (typeof(T) == typeof(int64))
            return (T)(object)rem((int64)(object)a!, (int64)(object)b!);

        if (typeof(T) == typeof(int32))
            return (T)(object)rem((int32)(object)a!, (int32)(object)b!);

        if (typeof(T) == typeof(nint))
            return (T)(object)rem((nint)(object)a!, (nint)(object)b!);

        return a % b;
    }

    // Go's compound `x /= b` and `x %= b` on a target that cannot be read twice without effect (`*p`,
    // `a[f()]`, `a[i+1]`, `f().x`): a `ref this` twin, so the target is evaluated ONCE -- a field, a
    // local, a pointer's value and golib's ref-returning element indexers all bind -- exactly as the
    // guarded compound shift's LshAssign/RshAssign are. A map element has no ref, so its twins take
    // the map and the key, which is again evaluated once. Each delegates to quo/rem above.

    /// <summary>Go's <c>x /= b</c> on a signed integer target evaluated once; see <see cref="quo(nint, nint)"/>.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static void QuoAssign(ref this nint x, nint b) => x = quo(x, b);

    /// <inheritdoc cref="QuoAssign(ref nint, nint)"/>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static void QuoAssign(ref this int32 x, int32 b) => x = quo(x, b);

    /// <inheritdoc cref="QuoAssign(ref nint, nint)"/>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static void QuoAssign(ref this int64 x, int64 b) => x = quo(x, b);

    /// <summary>Go's <c>x %= b</c> on a signed integer target evaluated once; see <see cref="rem(nint, nint)"/>.</summary>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static void RemAssign(ref this nint x, nint b) => x = rem(x, b);

    /// <inheritdoc cref="RemAssign(ref nint, nint)"/>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static void RemAssign(ref this int32 x, int32 b) => x = rem(x, b);

    /// <inheritdoc cref="RemAssign(ref nint, nint)"/>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static void RemAssign(ref this int64 x, int64 b) => x = rem(x, b);

    /// <summary>Go's <c>m[key] /= b</c> with the key evaluated once; see <see cref="quo(nint, nint)"/>.</summary>
    public static void QuoAssign<TKey>(this IMap<TKey, nint> m, TKey key, nint b) where TKey : notnull => m[key] = quo(m[key], b);

    /// <inheritdoc cref="QuoAssign{TKey}(IMap{TKey, nint}, TKey, nint)"/>
    public static void QuoAssign<TKey>(this IMap<TKey, int32> m, TKey key, int32 b) where TKey : notnull => m[key] = quo(m[key], b);

    /// <inheritdoc cref="QuoAssign{TKey}(IMap{TKey, nint}, TKey, nint)"/>
    public static void QuoAssign<TKey>(this IMap<TKey, int64> m, TKey key, int64 b) where TKey : notnull => m[key] = quo(m[key], b);

    /// <summary>Go's <c>m[key] %= b</c> with the key evaluated once; see <see cref="rem(nint, nint)"/>.</summary>
    public static void RemAssign<TKey>(this IMap<TKey, nint> m, TKey key, nint b) where TKey : notnull => m[key] = rem(m[key], b);

    /// <inheritdoc cref="RemAssign{TKey}(IMap{TKey, nint}, TKey, nint)"/>
    public static void RemAssign<TKey>(this IMap<TKey, int32> m, TKey key, int32 b) where TKey : notnull => m[key] = rem(m[key], b);

    /// <inheritdoc cref="RemAssign{TKey}(IMap{TKey, nint}, TKey, nint)"/>
    public static void RemAssign<TKey>(this IMap<TKey, int64> m, TKey key, int64 b) where TKey : notnull => m[key] = rem(m[key], b);

    /// <summary>
    /// Returns the smaller of two values via comparison operators — the form a constrained type
    /// parameter satisfies (Go's <c>cmp.Ordered</c> lifts to IComparisonOperators; such a
    /// parameter has no IComparable&lt;T&gt; conversion). Exact two-argument calls on
    /// operator-capable types prefer this normal form over the params overload below.
    /// </summary>
    /// <param name="x">First value (Go requires at least one argument).</param>
    /// <param name="y">Second value.</param>
    /// <returns>The minimum of <paramref name="x"/> and <paramref name="y"/>, NaN if either is NaN.</returns>
    /// <remarks>
    /// The NaN arm is Go's own rule, not a courtesy: the spec states that <c>min</c>/<c>max</c> yield
    /// NaN when ANY argument is a NaN. C#'s comparison operators answer <c>false</c> for every
    /// comparison involving a NaN, so the bare <c>x &lt; y ? x : y</c> this replaced silently returned
    /// the NON-NaN side whenever the NaN sat on the left (`min(NaN, 1)` answered 1). Only <c>x</c>
    /// needs the test: when <c>y</c> is the NaN, <c>x &lt; y</c> is already false and <c>y</c> — the NaN
    /// — is what comes back. Measured by slices' <c>TestMinMaxNaNs</c>, which replaces each element of a
    /// float64 slice with NaN in turn and requires both <c>Min</c> and <c>Max</c> to propagate it.
    /// <see cref="OrderedFacts{T}"/>.IsFloating is a static readonly per-T constant, so the whole arm
    /// folds away for every integer instantiation and the integer path keeps the codegen it had.
    /// </remarks>
    public static T min<T>(T x, T y) where T : System.Numerics.IComparisonOperators<T, T, bool>
    {
        if (OrderedFacts<T>.IsFloating)
        {
            if (OrderedFacts<T>.IsNaN(in x))
                return x;

            // SIGNED ZERO, Go's other floating rule: -0 and +0 compare equal, so the bare ternary
            // answered whichever sat on the RIGHT (runtime's TestMinFloat: "min(-0, 0) = 0, want -0").
            // An equal pair takes the negative one; for any other equal pair both sides are one value.
            if (x == y)
                return OrderedFacts<T>.IsNegative(in x) ? x : y;
        }

        return x < y ? x : y;
    }

    /// <summary>
    /// Returns the smallest value among its ordered arguments (the Go 1.21 <c>min</c> built-in) — the
    /// form a three-or-more-argument call binds, and the form a type with <see cref="IComparable{T}"/>
    /// but no comparison operators binds at two.
    /// </summary>
    /// <param name="x">First value (Go requires at least one argument).</param>
    /// <param name="y">Remaining values to compare.</param>
    /// <returns>The minimum of <paramref name="x"/> and <paramref name="y"/>, NaN if any is NaN.</returns>
    /// <remarks>
    /// <see cref="IComparable{T}"/> ordering sorts NaN BELOW every other value, which happens to be
    /// Go's answer for <c>min</c> and is the opposite of Go's answer for <c>max</c> — so the NaN rule
    /// is applied explicitly here rather than inherited from the total order, and both overloads carry
    /// the same arm. (The remark this replaced claimed the total order matched Go for both; it does
    /// not, and <c>max</c> was wrong.)
    /// </remarks>
    public static T min<T>(T x, params ReadOnlySpan<T> y) where T : IComparable<T>
    {
        T result = x;

        if (OrderedFacts<T>.IsFloating)
        {
            if (OrderedFacts<T>.IsNaN(in x))
                return x;

            foreach (T value in y)
            {
                if (OrderedFacts<T>.IsNaN(in value))
                    return value;

                // -0 and +0 CompareTo equal: the tie goes to the negative zero (see the two-argument form).
                int order = value.CompareTo(result);

                if (order < 0 || order == 0 && OrderedFacts<T>.IsNegative(in value))
                    result = value;
            }

            return result;
        }

        foreach (T value in y)
        {
            if (value.CompareTo(result) < 0)
                result = value;
        }

        return result;
    }

    /// <summary>
    /// Returns the larger of two values via comparison operators — see the two-argument
    /// <see cref="builtin.min{T}(T, T)"/> remarks, NaN rule included.
    /// </summary>
    /// <param name="x">First value (Go requires at least one argument).</param>
    /// <param name="y">Second value.</param>
    /// <returns>The maximum of <paramref name="x"/> and <paramref name="y"/>, NaN if either is NaN.</returns>
    public static T max<T>(T x, T y) where T : System.Numerics.IComparisonOperators<T, T, bool>
    {
        if (OrderedFacts<T>.IsFloating)
        {
            if (OrderedFacts<T>.IsNaN(in x))
                return x;

            // SIGNED ZERO -- see min: an equal pair takes the NON-negative one (Go: max(-0.0, 0.0) = 0.0).
            if (x == y)
                return OrderedFacts<T>.IsNegative(in x) ? y : x;
        }

        return x > y ? x : y;
    }

    /// <summary>
    /// Returns the largest value among its ordered arguments (the Go 1.21 <c>max</c> built-in) — see
    /// the params <see cref="builtin.min{T}(T, ReadOnlySpan{T})"/> remarks.
    /// </summary>
    /// <param name="x">First value (Go requires at least one argument).</param>
    /// <param name="y">Remaining values to compare.</param>
    /// <returns>The maximum of <paramref name="x"/> and <paramref name="y"/>, NaN if any is NaN.</returns>
    public static T max<T>(T x, params ReadOnlySpan<T> y) where T : IComparable<T>
    {
        T result = x;

        if (OrderedFacts<T>.IsFloating)
        {
            if (OrderedFacts<T>.IsNaN(in x))
                return x;

            foreach (T value in y)
            {
                if (OrderedFacts<T>.IsNaN(in value))
                    return value;

                // -0 and +0 CompareTo equal: the tie goes to the NON-negative zero (see the two-argument form).
                int order = value.CompareTo(result);

                if (order > 0 || order == 0 && OrderedFacts<T>.IsNegative(in result))
                    result = value;
            }

            return result;
        }

        foreach (T value in y)
        {
            if (value.CompareTo(result) > 0)
                result = value;
        }

        return result;
    }

    /// <summary>
    /// The walk of <see cref="OrderedFacts{T}"/>, here so that it is compiled once (GenericSharedCodeTests).
    /// </summary>
    private static class OrderedFacts
    {
        [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2070", Justification = GoTypeRegistry.RegisteredTypeJustification)]
        internal static int Classify(Type type)
        {
            if (type == typeof(double))
                return 8;

            if (type == typeof(float))
                return 4;

            if (!type.IsValueType || type.IsPrimitive || type.IsEnum)
                return 0;

            // A generated numeric wrapper carries exactly one instance field, its underlying value.
            FieldInfo[] fields = type.GetFields(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic);

            return fields.Length == 1 ? Classify(fields[0].FieldType) : 0;
        }
    }

    /// <summary>
    /// The per-<typeparamref name="T"/> facts Go's <c>min</c>/<c>max</c> need about an ORDERED type:
    /// whether its value set contains a NaN, and how to recognize one.
    /// </summary>
    /// <remarks>
    /// <para>
    /// Go's <c>cmp.Ordered</c> admits <c>~float32 | ~float64</c>, so the floating kinds arrive both as
    /// the BCL primitives and as the generated <c>[GoType("num:floatNN")]</c> wrapper a NAMED Go float
    /// becomes. The wrapper is a single-instance-field struct over its underlying — the shape
    /// <c>NumericTypeTemplate</c> emits — so the classification walks that one field rather than
    /// parsing the attribute's definition string, which is what makes a wrapper-over-a-wrapper resolve
    /// for free.
    /// </para>
    /// <para>
    /// <b>Why not <c>x != x</c>:</b> the operator overloads could ask that (their constraint extends
    /// <see cref="System.Numerics.IEqualityOperators{T, T, TResult}"/>), but the params overloads
    /// cannot — <see cref="IComparable{T}"/> has no operators, and neither <c>CompareTo</c> nor
    /// <c>Equals</c> can see a NaN: <c>double.NaN.CompareTo(double.NaN)</c> is 0 and
    /// <c>double.NaN.Equals(double.NaN)</c> is true, both by BCL design. One mechanism serving all four
    /// overloads is what keeps the family from answering the same question two ways.
    /// </para>
    /// <para>
    /// The re-spelling is the blessed same-representation reinterpret, not a general cast: it runs only
    /// after the classification has established that <typeparamref name="T"/> is a value type whose
    /// single field chain ends at the primitive AND that the two are the same width, which is the same
    /// pair of facts <c>slice&lt;T&gt;.AliasOfElement</c>'s caller establishes before re-spelling a
    /// backing array.
    /// </para>
    /// </remarks>
    internal static class OrderedFacts<T>
    {
        // 8 = double, 4 = float, 0 = not a floating kind. A single field so the JIT folds both the
        // IsFloating gate and the width switch inside IsNaN per closed T.
        //
        // Same width or no reinterpret: a wrapper that padded or laid itself out explicitly is not one
        // representation under two names, and answering NaN off its first bytes would be a guess.
        // Reporting "not floating" there costs Go's NaN rule for a type nothing emits; reporting a
        // wrong NaN would corrupt every comparison it touched.
        private static readonly int s_floatWidth =
            OrderedFacts.Classify(typeof(T)) is int width && width != 0 && Unsafe.SizeOf<T>() == width ? width : 0;

        internal static readonly bool IsFloating = s_floatWidth != 0;

        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        internal static bool IsNaN(in T value)
        {
            return s_floatWidth switch
            {
                8 => double.IsNaN(Unsafe.As<T, double>(ref Unsafe.AsRef(in value))),
                4 => float.IsNaN(Unsafe.As<T, float>(ref Unsafe.AsRef(in value))),
                _ => false
            };
        }

        // The sign bit, which is the only thing separating -0 from +0: they compare EQUAL, so min/max
        // break that tie by it (Go's spec: max(-0.0, 0.0) = 0.0, min(-0.0, 0.0) = -0.0).
        [MethodImpl(MethodImplOptions.AggressiveInlining)]
        internal static bool IsNegative(in T value)
        {
            return s_floatWidth switch
            {
                8 => double.IsNegative(Unsafe.As<T, double>(ref Unsafe.AsRef(in value))),
                4 => float.IsNegative(Unsafe.As<T, float>(ref Unsafe.AsRef(in value))),
                _ => false
            };
        }
    }

    /// <summary>
    /// Gets the imaginary part of the complex number <paramref name="c"/>.
    /// </summary>
    /// <param name="c">Complex number.</param>
    /// <returns>Imaginary part of the complex number <paramref name="c"/>.</returns>
    public static float imag(complex64 c)
    {
        return c.Imaginary;
    }

    /// <summary>
    /// Gets the imaginary part of the complex number <paramref name="c"/>.
    /// </summary>
    /// <param name="c">Complex number.</param>
    /// <returns>Imaginary part of the complex number <paramref name="c"/>.</returns>
    public static double imag(complex128 c)
    {
        return c.Imaginary;
    }

    /// <summary>
    /// Gets the real part of the complex number <paramref name="c"/>.
    /// </summary>
    /// <param name="c">Complex number.</param>
    /// <returns>Real part of the complex number <paramref name="c"/>.</returns>
    public static float real(complex64 c)
    {
        return c.Real;
    }

    /// <summary>
    /// Gets the real part of the complex number <paramref name="c"/>.
    /// </summary>
    /// <param name="c">Complex number.</param>
    /// <returns>Real part of the complex number <paramref name="c"/>.</returns>
    public static double real(complex128 c)
    {
        return c.Real;
    }

    /// <summary>
    /// Gets the length of the <paramref name="array"/>.
    /// </summary>
    /// <param name="array">Target array.</param>
    /// <returns>The length of the <paramref name="array"/>.</returns>
    public static nint len<T>(in array<T> array)
    {
        return array.Length;
    }

    /// <summary>
    /// Gets the length of the <paramref name="array"/>.
    /// </summary>
    /// <param name="array">Target array.</param>
    /// <returns>The length of the <paramref name="array"/>.</returns>
    public static nint len<T>(T[] array)
    {
        return array.Length;
    }

    /// <summary>
    /// Gets the length of the <paramref name="array"/>.
    /// </summary>
    /// <param name="array">Target array.</param>
    /// <returns>The length of the <paramref name="array"/>.</returns>
    public static nint len(IArray array)
    {
        return array.Length;
    }

    /// <summary>
    /// Gets the length of the <paramref name="array"/>.
    /// </summary>
    /// <param name="array">Target array pointer.</param>
    /// <returns>The length of the <paramref name="array"/>.</returns>
    public static nint len<T>(in ж<array<T>> array)
    {
        return array.Value.Length;
    }

    /// <summary>
    /// Gets the length of the <paramref name="slice"/>.
    /// </summary>
    /// <param name="slice">Target slice.</param>
    /// <returns>The length of the <paramref name="slice"/>.</returns>
    public static nint len<T>(in slice<T> slice)
    {
        return slice.Length;
    }

    /// <summary>
    /// Gets the length of the stack-only <paramref name="slice"/>.
    /// </summary>
    /// <param name="slice">Target stack slice.</param>
    /// <returns>The length of the <paramref name="slice"/>.</returns>
    public static nint len<T>(in sslice<T> slice)
    {
        return slice.Length;
    }

    /// <summary>
    /// Gets the length of the <paramref name="slice"/>.
    /// </summary>
    /// <param name="slice">Target slice.</param>
    /// <returns>The length of the <paramref name="slice"/>.</returns>
    public static nint len(ISlice slice)
    {
        return slice.Length;
    }

    /// <summary>
    /// Gets the length of the <paramref name="slice"/>, for a NAMED slice type or a <c>~[]E</c> type
    /// parameter, without boxing it.
    /// </summary>
    /// <param name="slice">Target slice.</param>
    /// <returns>The length of the <paramref name="slice"/>.</returns>
    /// <remarks>
    /// <para>
    /// A go2cs-gen named slice wrapper (Go's <c>type S []E</c>) cannot bind
    /// <see cref="len{T}(in slice{T})"/>, because generic inference does not consider the wrapper's
    /// implicit conversion to <c>slice&lt;T&gt;</c>. A <c>~[]E</c> type parameter cannot bind it either.
    /// Before this overload the only candidates left were <see cref="len(ISlice)"/> and
    /// <see cref="cap(ISlice)"/>, whose interface parameter BOXES the caller's struct on every call: 56 B
    /// per call at Release with tiering off. math/big's <c>nat</c> paid that on every <c>len</c>/<c>cap</c>
    /// of its multiply, about 94 % of <c>TestMulUnbalanced</c>'s bytes. Constrained like this, the call is
    /// a <c>constrained.</c> direct dispatch on the value type, the same move
    /// <see cref="len{TSeq}(TSeq)"/> makes for <see cref="IByteSeq"/>.
    /// </para>
    /// <para>
    /// The parameter is <c>in</c> on purpose. A type that satisfies both <see cref="ISlice"/> and
    /// <see cref="IByteSeq"/> meets two constrained candidates, and C# prefers the by-value parameter
    /// when two candidates differ only in <c>in</c>. The call therefore resolves to the (equally
    /// non-boxing) <see cref="IByteSeq"/> overload instead of being ambiguous. A concrete
    /// <c>slice&lt;T&gt;</c> still binds its own, more specific overload, and an argument already typed
    /// as <see cref="ISlice"/> still binds the non-generic <see cref="len(ISlice)"/>. Guarded by
    /// <c>NamedSliceLenCapAllocationTests</c> in <c>GolibTests</c>.
    /// </para>
    /// </remarks>
    public static nint len<TSlice>(in TSlice slice) where TSlice : ISlice
    {
        return slice.Length;
    }

    /// <summary>
    /// Gets the length of the byte sequence <paramref name="seq"/> (a `string | []byte`-constrained value).
    /// </summary>
    /// <param name="seq">Target byte sequence.</param>
    /// <returns>The length of the <paramref name="seq"/>.</returns>
    /// <remarks>
    /// Generic so it is only selected for an IByteSeq-constrained type parameter — overload resolution
    /// prefers the non-generic len overloads for a concrete slice/string, avoiding ambiguity with
    /// len(ISlice)/len(@string) when the argument also implements those interfaces.
    /// <para>
    /// The sequence is taken as the CONSTRAINED type parameter, not as the IByteSeq interface: an
    /// interface parameter boxes the caller's struct on every call, and `len(s)` sits in the loop
    /// condition of every union-constrained body (time's parseRFC3339 reaches it eight times per
    /// parse). Constrained like this, the call is a `constrained.` direct dispatch on the value type.
    /// </para>
    /// </remarks>
    public static nint len<TSeq>(TSeq seq) where TSeq : IByteSeq
    {
        return seq.Length;
    }

    /// <summary>
    /// Gets the length of the <paramref name="slice"/>.
    /// </summary>
    /// <param name="slice">Target slice pointer.</param>
    /// <returns>The length of the <paramref name="slice"/>.</returns>
    public static nint len<T>(in ж<slice<T>> slice)
    {
        return slice.Value.Length;
    }

    /// <summary>
    /// Gets the length of the <paramref name="str"/>.
    /// </summary>
    /// <param name="str">Target string.</param>
    /// <returns>The length of the <paramref name="str"/>.</returns>
    public static nint len(in @string str)
    {
        return str.Length;
    }

    /// <summary>
    /// Gets the length of the stack string <paramref name="str"/>.
    /// </summary>
    /// <param name="str">Target stack string.</param>
    /// <returns>The length of the <paramref name="str"/>.</returns>
    public static nint len(in sstring str)
    {
        return str.Length;
    }

    /// <summary>
    /// Gets the length of the <paramref name="str"/>.
    /// </summary>
    /// <param name="str">Target string.</param>
    /// <returns>The length of the <paramref name="str"/>.</returns>
    public static nint len(in ReadOnlySpan<byte> str)
    {
        return str.Length;
    }

    /// <summary>
    /// Gets the length of the <paramref name="str"/>.
    /// </summary>
    /// <param name="str">Target string pointer.</param>
    /// <returns>The length of the <paramref name="str"/>.</returns>
    public static nint len(in ж<@string> str)
    {
        return str.Value.Length;
    }

    /// <summary>
    /// Gets the length of the <paramref name="str"/>.
    /// </summary>
    /// <param name="str">Target string.</param>
    /// <returns>The length of the <paramref name="str"/>.</returns>
    /// <remarks>
    /// Go's <c>len(string)</c> counts UTF-8 bytes, not UTF-16 chars — the two only agree
    /// for pure-ASCII values, so the C# <see cref="string.Length"/> shortcut is wrong for
    /// any multi-byte rune (<c>len("a☺b☻")</c> is 8, not 4).
    /// </remarks>
    public static nint len([GoTakesCSharpString] string str)
    {
        return Encoding.UTF8.GetByteCount(str);
    }

    /// <summary>
    /// Gets the length of the <paramref name="map"/>.
    /// </summary>
    /// <param name="map">Target map.</param>
    /// <returns>The length of the <paramref name="map"/>.</returns>
    public static nint len<TKey, TValue>(in map<TKey, TValue> map) where TKey : notnull
    {
        return map.Count;
    }

    /// <summary>
    /// Gets the length of the <paramref name="map"/>.
    /// </summary>
    /// <param name="map">Target map.</param>
    /// <returns>The length of the <paramref name="map"/>.</returns>
    public static nint len(IMap map)
    {
        return map.Length;
    }

    /// <summary>
    /// Gets the length of the <paramref name="map"/>.
    /// </summary>
    /// <param name="map">Target map pointer.</param>
    /// <returns>The length of the <paramref name="map"/>.</returns>
    public static nint len<TKey, TValue>(in ж<map<TKey, TValue>> map) where TKey : notnull
    {
        return map.Value.Count;
    }

    /// <summary>
    /// Gets the length of the <paramref name="channel"/>.
    /// </summary>
    /// <param name="channel">Target channel.</param>
    /// <returns>The length of the <paramref name="channel"/>.</returns>
    public static nint len<T>(in channel<T> channel)
    {
        return channel.Length;
    }

    /// <summary>
    /// Gets the length of the <paramref name="channel"/>.
    /// </summary>
    /// <param name="channel">Target channel.</param>
    /// <returns>The length of the <paramref name="channel"/>.</returns>
    public static nint len(IChannel channel)
    {
        return channel.Length;
    }

    /// <summary>
    /// Gets the length of the <paramref name="channel"/>.
    /// </summary>
    /// <param name="channel">Target channel.</param>
    /// <returns>The length of the <paramref name="channel"/>.</returns>
    public static nint len<T>(in ж<channel<T>> channel)
    {
        return channel.Value.Length;
    }

    /// <summary>
    /// Allocates and initializes a new object for known types, e.g., <see cref="ISlice{T}"/>,
    /// <see cref="IMap{TKey, TValue}"/>, and <see cref="IChannel"/>.
    /// </summary>
    /// <param name="p1">First integer parameter, commonly for size.</param>
    /// <param name="p2">Second integer parameter, commonly for capacity.</param>
    /// <typeparam name="T">Type of object.</typeparam>
    /// <returns>New object.</returns>
    /// <remarks>The type's own <c>Make</c> answers every call, <c>make(M)</c> and <c>make(S, 0)</c> included.
    /// <c>new T()</c> on a defined map or slice type is its zero value, nil, and Go's <c>make</c> never returns nil.
    /// A <paramref name="p2"/> of -1 stands for no capacity. A call that gives one binds to the overload below; only a
    /// package built against an earlier golib still gives one here.
    /// </remarks>
    [OverloadResolutionPriority(-1)]
    public static T make<T>(nint p1 = 0, nint p2 = -1) where T : ISupportMake<T>, new()
    {
        return T.Make(p1, p2);
    }

    /// <summary>
    /// Allocates and initializes a new object with a given capacity, <c>make(S, n, c)</c>.
    /// </summary>
    /// <param name="p1">Length.</param>
    /// <param name="p2">Capacity, by reference only to make this another signature than the overload above.</param>
    /// <typeparam name="T">Type of object.</typeparam>
    /// <returns>New object.</returns>
    /// <remarks>
    /// The type's <c>Make</c> reads a capacity of -1 as none given, so a given -1 is passed on as -2: Go panics with
    /// <c>makeslice: cap out of range</c> for every negative capacity alike.
    /// </remarks>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static T make<T>(nint p1, in nint p2) where T : ISupportMake<T>, new()
    {
        return T.Make(p1, p2 == -1 ? -2 : p2);
    }

    /// <summary>
    /// Allocates and initializes a new object.
    /// </summary>
    /// <param name="p1">First integer parameter, commonly for size.</param>
    /// <param name="p2">Second integer parameter, commonly for capacity.</param>
    /// <typeparam name="T">Type of object.</typeparam>
    /// <returns>New object.</returns>
    public static T makeǃ<[DynamicallyAccessedMembers(DynamicallyAccessedMemberTypes.PublicConstructors)] T>(nint p1 = 0, nint p2 = -1) where T : new()
    {
        if (p1 == 0 && p2 == -1)
            return new T();

        if (p2 != -1)
            return (T)Activator.CreateInstance(typeof(T), p1, p2)!;

        return (T)Activator.CreateInstance(typeof(T), p1)!;
    }

    /// <summary>
    /// Gets a reference to a zero value instance of type <typeparamref name="T"/>.
    /// </summary>
    /// <typeparam name="T">Target type of reference.</typeparam>
    /// <returns>Reference to a zero value instance of type <typeparamref name="T"/>.</returns>
    public static ref T zero<T>()
    {
        return ref Zero<T>.Default;
    }

    /// <summary>
    /// Gets dereferenced value that <paramref name="source"/> points to.
    /// </summary>
    /// <typeparam name="T">Source type of reference.</typeparam>
    /// <param name="source">Source pointer.</param>
    /// <returns>Dereferenced value that <paramref name="source"/> points to.</returns>
    /// <remarks>
    /// This is equivalent to <c>~source</c> and <c>source.Value</c>.
    /// </remarks>
    public static T ж<T>(in ж<T> source)
    {
        return source.Value;
    }

    /// <summary>
    /// Gets a pointer to a new heap allocated copy of <paramref name="target"/> value.
    /// </summary>
    /// <typeparam name="T">Target type of reference.</typeparam>
    /// <param name="target">Target value.</param>
    /// <returns>Pointer to heap allocated copy of <paramref name="target"/> value.</returns>
    /// <remarks>
    /// <paramref name="target"/> is taken BY VALUE, never <c>in</c>, and cleared once the box holds it. This
    /// method always COPIES into a new box (Go's <c>&amp;T{...}</c>, and through heap an escaping local), so no
    /// caller relies on its argument's address. With <c>in</c>, an rvalue argument (the usual
    /// <c>Ꮡ(new T(...))</c>) was spilled into a hidden local of the CALLER and passed by address, and when this
    /// method was not inlined the JIT reported that local live for the caller's whole frame, keeping every
    /// reference the value held alive after the box dropped it (the dump of crypto/internal/fips140cache's hung
    /// TestCache showed one at [rsp+0x288]). The parameter is cleared for the case where this method IS inlined:
    /// it is then a slot of the caller's frame. Where the caller's copy is passed by its address (Windows), the JIT drops that
    /// clearing, so BoxAndClear does both. Guarded by AddressOfRvalueRootingTests; heap has the same rule for the same reason.
    /// </remarks>
    public static ж<T> Ꮡ<T>(T target)
    {
        // the caller's copy is cleared through its address, and an array over memory is asked for there too
        if (BoxShape<T>.PassedByReference)
            return BoxAndClear(ref target);

        // `(*[N]T)(s)`, s a slice of memory that is no T[]: the array is that memory, and so is the pointer (ArrayMemory.cs)
        if (go.ж<T>.IsArrayPointee && GoArrayShape<T>.Of?.PointerToMemory(ref target) is { } memory)
            return memory;

        // a consumer type's box carries the field-view slot (ж.Views.cs)
        ж<T> box = BoxShape<T>.Slotted ? new SlottedStandardBox<T>(target) : new StandardBox<T>(target);

        // The box holds the value now; drop the parameter's own copy (see remarks).
        target = default!;

        // `&T{}`, and through heap() an escaping local: a Go allocation (GoMemProfile).
        GoMemProfile.Charge<T>(box, 1, GoAllocEntry.NewObject);
        return box;
    }

    /// <summary>
    /// Gets a pointer to slice or array element at <paramref name="index"/>.
    /// </summary>
    /// <typeparam name="T">Target type of reference.</typeparam>
    /// <param name="target">Target value.</param>
    /// <param name="index">Index of element.</param>
    /// <returns>Pointer to slice or array element at <paramref name="index"/>.</returns>
    /// <remarks>
    /// <paramref name="target"/> is deliberately passed BY VALUE, not <c>in</c>. It is an interface
    /// reference — <c>in</c> buys no copy elision — but it forces the caller's boxing temp (a
    /// <c>slice&lt;T&gt;</c>/<c>array&lt;T&gt;</c> header is a struct, so every call boxes one) to be
    /// ADDRESS-EXPOSED, and an address-exposed slot is not lifetime-tracked: the JIT then reports it
    /// live for the whole enclosing method, so a single <c>Ꮡ(s, i)</c> pinned <c>s</c>'s backing
    /// array to the caller's frame until that method RETURNED, even in fully optimized code. Go's
    /// <c>&amp;s[i]</c> keeps the array alive only while the pointer itself is live, which is what
    /// by-value passing restores (measured: the <c>in</c> form leaked the array, the by-value form
    /// releases it).
    /// </remarks>
    public static ж<T> Ꮡ<T>(IArray<T> target, int index)
    {
        CheckElementIndex(index, target.Length);

        // ONE object beyond the box: the caller's boxing temp. A slice<T>/array<T> header is a
        // struct, so `Ꮡ(s, i)` — the only shape the converter emits for Go's `&s[i]` — boxes one on
        // every call. That box is emitted at the CALL SITE rather than inside golib, but this
        // overload is the only thing it can be handed to, so charging it here attributes it exactly.
        // (A caller already holding an IArray<T> reference would be overcharged by one; the
        // converter never emits that shape, and overstating is the safe direction for a budget.)
        //
        // Native-backed slices route to the address box — see the nint overload below.
        if (target is slice<T> view && view.IsNativeBacked)
        {
            unsafe
            {
                nuint address = view.NativeElementAddress(index);
                object? root = NativeSliceAnchors<T>.Of(view);

                return NativeSliceAnchors<T>.SourceAt(root, address) ?? new NativeBox<T>(address, retainedSource: root);
            }
        }

        AllocationCounter.Count();
        return PointerToElement(new ElemRefBox<T>(target, index));
    }

    /// <summary>
    /// Gets a pointer to slice or array element at <paramref name="index"/>.
    /// </summary>
    /// <typeparam name="T">Target type of reference.</typeparam>
    /// <param name="target">Target value.</param>
    /// <param name="index">Index of element.</param>
    /// <returns>Pointer to slice or array element at <paramref name="index"/>.</returns>
    /// <remarks>By value, for the lifetime reason the <see cref="int"/> overload documents.</remarks>
    public static ж<T> Ꮡ<T>(IArray<T> target, nint index)
    {
        CheckElementIndex(index, target.Length);

        // A NATIVE-backed slice element has a real address, and the pointer to it is the
        // address-model box over exactly that address (the design table: (uintptr)Ꮡ(s,i) yields
        // the mapping, which is what Mprotect(b[:n]) hands the kernel). The managed identity
        // machinery (array-index refs, order tokens) exists for storage the GC can move; native
        // memory needs none of it.
        if (target is slice<T> view && view.IsNativeBacked)
        {
            unsafe
            {
                nuint address = view.NativeElementAddress(index);
                object? root = NativeSliceAnchors<T>.Of(view);

                return NativeSliceAnchors<T>.SourceAt(root, address) ?? new NativeBox<T>(address, retainedSource: root);
            }
        }

        if (index > int.MaxValue)
            return FarElement(target, index);

        // The caller's boxing temp, exactly as in the int overload above.
        AllocationCounter.Count();
        return PointerToElement(new ElemRefBox<T>(target, (int)index));
    }

    // A row of an array of arrays that its struct holds inline lies in the struct, and a slice of that array knows its windows alone.
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static ж<T> PointerToElement<T>(ж<T> element) => go.ж<T>.IsArrayPointee ? go.ж<T>.PlaceInMemory(element) : element;

    /// <summary>
    /// Gets a pointer to slice or array element at an UNSIGNED <paramref name="index"/>, checked at its
    /// full value (goPanicIndexU): an index at or past 2^63 must report its unsigned value, which the
    /// <see cref="nint"/> overload would read as negative.
    /// </summary>
    /// <typeparam name="T">Target type of reference.</typeparam>
    /// <param name="target">Target value.</param>
    /// <param name="index">Index of element.</param>
    /// <returns>Pointer to slice or array element at <paramref name="index"/>.</returns>
    public static ж<T> Ꮡ<T>(IArray<T> target, ulong index)
    {
        CheckElementIndex(index, target.Length);
        return Ꮡ(target, (nint)index);
    }

    // Go's &x[i] panics unless 0 <= i < len(x) (goPanicIndex / goPanicIndexU), and the check reads the
    // index at its FULL value, before anything narrows it. Without it a nint index at or past 2^31
    // narrowed to a small one and addressed THAT element, and an index past the LENGTH but inside the
    // capacity addressed an element the slice does not contain; neither panicked.
    private static void CheckElementIndex(nint index, nint length)
    {
        if ((nuint)index >= (nuint)length)
            throw RuntimeErrorPanic.IndexOutOfRange(index, length);
    }

    private static void CheckElementIndex(ulong index, nint length)
    {
        if (index >= (ulong)length)
            throw RuntimeErrorPanic.IndexOutOfRange(index, length);
    }

    // ---- the CONCRETE-header element takes (the os want-zero residue's candidate A, 2026-09-05) ----
    //
    // A slice<T>/array<T> header is a readonly struct, so the IArray<T> overloads above cost the
    // caller a boxing temp (56 B, one counted object) beside the 64 B ElemRefBox on EVERY `&s[i]`:
    // the os row's two element sites read 120 B / 2 objects each (SUB-Q5's per-frame probe). These
    // overloads take the header itself, so nothing boxes: overload resolution prefers the identity
    // conversion over the boxing one, every existing `Ꮡ(s, i)` site binds here with no emission
    // change, and the take charges ONE object — the box — through ElemRefBox's own ctor.
    //
    // BY VALUE, not `in`, for the reason the interface overload's remark records: an
    // address-exposed header is reported live for the whole caller and pinned its backing array
    // to the frame; a 32-byte struct copy is the price and it is not an allocation. The
    // native-backed slice arm is unchanged. A NAMED slice/array type (a go2cs-gen struct wrapper
    // implementing ISlice<T>/IArray<T>) still binds the interface overloads and keeps its temp —
    // a constrained generic form cannot infer T from the wrapper — stated as the residual.

    /// <summary>
    /// Gets a pointer to slice element at <paramref name="index"/> without boxing the header.
    /// </summary>
    /// <typeparam name="T">Target type of reference.</typeparam>
    /// <param name="target">Target slice.</param>
    /// <param name="index">Index of element.</param>
    /// <returns>Pointer to slice element at <paramref name="index"/>.</returns>
    public static ж<T> Ꮡ<T>(slice<T> target, int index)
    {
        CheckElementIndex(index, target.Length);
        return ElementAddressUnchecked(target, index);
    }

    /// <summary>
    /// Gets a pointer to slice element at <paramref name="index"/> WITHOUT Go's index check, for the
    /// runtime-level addressing Go itself does unchecked: <c>unsafe.SliceData(s)</c> is
    /// <c>&amp;s[:1][0]</c>, the underlying array's first element even when <c>len(s)</c> is 0 and
    /// <c>cap(s)</c> is not. Converted code never calls this; Go's <c>&amp;s[i]</c> is
    /// <see cref="Ꮡ{T}(slice{T}, int)"/>, which panics unless <c>0 &lt;= i &lt; len(s)</c>.
    /// </summary>
    /// <typeparam name="T">Target type of reference.</typeparam>
    /// <param name="target">Target slice.</param>
    /// <param name="index">Index of element, relative to the slice's window.</param>
    /// <returns>Pointer to slice element at <paramref name="index"/>.</returns>
    public static ж<T> ElementAddressUnchecked<T>(slice<T> target, int index)
    {
        if (target.IsNativeBacked)
        {
            unsafe
            {
                // Unchecked here too: the length-checked NativeElementAddress refused SliceData over an
                // empty native window.
                nuint address = target.NativeElementAddressUnchecked(index);
                object? root = NativeSliceAnchors<T>.Of(target);

                return NativeSliceAnchors<T>.SourceAt(root, address) ?? new NativeBox<T>(address, retainedSource: root);
            }
        }

        // A ZERO-CAPACITY slice has no underlying element to name: Go's SliceData answers "a non-nil
        // pointer to an unspecified memory address" there (zerobase, for a make), and an element box
        // at the slice's low index would name a slot past the end of its backing, faulting on the
        // first read or conversion. The shared per-type element is that non-nil address.
        if (target.Capacity == 0)
            return GoZeroCapacityElement<T>.Element;

        // ONE object: the box (charged in its ctor). No header temp exists to charge.
        return PointerToElement(new ElemRefBox<T>(target, index));
    }

    /// <summary>
    /// Gets a pointer to slice element at <paramref name="index"/> without boxing the header.
    /// </summary>
    /// <typeparam name="T">Target type of reference.</typeparam>
    /// <param name="target">Target slice.</param>
    /// <param name="index">Index of element.</param>
    /// <returns>Pointer to slice element at <paramref name="index"/>.</returns>
    public static ж<T> Ꮡ<T>(slice<T> target, nint index)
    {
        CheckElementIndex(index, target.Length);

        if (target.IsNativeBacked)
        {
            unsafe
            {
                nuint address = target.NativeElementAddress(index);
                object? root = NativeSliceAnchors<T>.Of(target);

                return NativeSliceAnchors<T>.SourceAt(root, address) ?? new NativeBox<T>(address, retainedSource: root);
            }
        }

        return PointerToElement(new ElemRefBox<T>(target, (int)index));
    }

    /// <summary>
    /// Gets a pointer to slice element at an UNSIGNED <paramref name="index"/>, checked at its full
    /// value, without boxing the header.
    /// </summary>
    /// <typeparam name="T">Target type of reference.</typeparam>
    /// <param name="target">Target slice.</param>
    /// <param name="index">Index of element.</param>
    /// <returns>Pointer to slice element at <paramref name="index"/>.</returns>
    public static ж<T> Ꮡ<T>(slice<T> target, ulong index)
    {
        CheckElementIndex(index, target.Length);
        return Ꮡ(target, (nint)index);
    }

    /// <summary>
    /// Gets a pointer to array element at <paramref name="index"/> without boxing the header.
    /// </summary>
    /// <typeparam name="T">Target type of reference.</typeparam>
    /// <param name="target">Target array.</param>
    /// <param name="index">Index of element.</param>
    /// <returns>Pointer to array element at <paramref name="index"/>.</returns>
    public static ж<T> Ꮡ<T>(array<T> target, int index)
    {
        CheckElementIndex(index, target.Length);
        return PointerToElement(ElemRefBox<T>.OfArrayElement(target, index));
    }

    /// <summary>
    /// Gets a pointer to array element at <paramref name="index"/> without boxing the header.
    /// </summary>
    /// <typeparam name="T">Target type of reference.</typeparam>
    /// <param name="target">Target array.</param>
    /// <param name="index">Index of element.</param>
    /// <returns>Pointer to array element at <paramref name="index"/>.</returns>
    public static ж<T> Ꮡ<T>(array<T> target, nint index)
    {
        CheckElementIndex(index, target.Length);
        return PointerToElement(ElemRefBox<T>.OfArrayElement(target, (int)index));
    }

    /// <summary>
    /// Gets a pointer to array element at an UNSIGNED <paramref name="index"/>, checked at its full
    /// value, without boxing the header.
    /// </summary>
    /// <typeparam name="T">Target type of reference.</typeparam>
    /// <param name="target">Target array.</param>
    /// <param name="index">Index of element.</param>
    /// <returns>Pointer to array element at <paramref name="index"/>.</returns>
    public static ж<T> Ꮡ<T>(array<T> target, ulong index)
    {
        CheckElementIndex(index, target.Length);
        return PointerToElement(ElemRefBox<T>.OfArrayElement(target, (int)index));
    }

    // ---- the ELEMENT-ADDRESS COMPARE (1.26.10.2 seat #10, docs/phase4/DESIGN-element-address-compare.md) ----
    //
    // Go's `&x[i] == &y[j]` compares two interior pointers and allocates nothing; `Ꮡ(x, i) == Ꮡ(y, j)` mints two
    // element boxes to answer it. When BOTH operands of a compare are element address-ofs the converter emits each
    // as Ꮡelem, which checks the index exactly as Ꮡ does (Go panics on an out-of-range &x[i] even inside a
    // compare, left operand first) and returns the element's identity as a value (ElementAddress<T>).
    //
    // Deliberately NO IArray<T> overload: a named slice or array wrapper reaches these through its implicit
    // conversion to slice<T> (with the element type written, Ꮡelem<E>, since C# inference ignores user-defined
    // conversions) or through `.Value` to array<T>. An IArray<T> overload would bind a wrapper by boxing it,
    // which is the allocation this exists to remove, and would make an explicit-E call ambiguous for a wrapper
    // that converts to both slice<T> and array<T> (CS0121).

    /// <summary>
    /// Go's <c>&amp;x[i]</c> as an operand of <c>==</c> or <c>!=</c>: the identity of slice element
    /// <paramref name="index"/>, with Go's index check and no allocation.
    /// </summary>
    /// <typeparam name="T">Element type.</typeparam>
    /// <param name="target">Target slice.</param>
    /// <param name="index">Index of element.</param>
    /// <returns>The element's address identity.</returns>
    public static ElementAddress<T> Ꮡelem<T>(slice<T> target, int index)
    {
        CheckElementIndex(index, target.Length);
        return ElementAddress<T>.OfSlice(target, index);
    }

    /// <inheritdoc cref="Ꮡelem{T}(slice{T}, int)"/>
    public static ElementAddress<T> Ꮡelem<T>(slice<T> target, nint index)
    {
        CheckElementIndex(index, target.Length);
        return ElementAddress<T>.OfSlice(target, index);
    }

    /// <inheritdoc cref="Ꮡelem{T}(slice{T}, int)"/>
    public static ElementAddress<T> Ꮡelem<T>(slice<T> target, ulong index)
    {
        CheckElementIndex(index, target.Length);
        return ElementAddress<T>.OfSlice(target, (nint)index);
    }

    /// <summary>
    /// Go's <c>&amp;a[i]</c> as an operand of <c>==</c> or <c>!=</c>: the identity of array element
    /// <paramref name="index"/>, with Go's index check and no allocation.
    /// </summary>
    /// <typeparam name="T">Element type.</typeparam>
    /// <param name="target">Target array.</param>
    /// <param name="index">Index of element.</param>
    /// <returns>The element's address identity.</returns>
    public static ElementAddress<T> Ꮡelem<T>(array<T> target, int index)
    {
        CheckElementIndex(index, target.Length);
        return ElementAddress<T>.OfArray(target, index);
    }

    /// <inheritdoc cref="Ꮡelem{T}(array{T}, int)"/>
    public static ElementAddress<T> Ꮡelem<T>(array<T> target, nint index)
    {
        CheckElementIndex(index, target.Length);
        return ElementAddress<T>.OfArray(target, index);
    }

    /// <inheritdoc cref="Ꮡelem{T}(array{T}, int)"/>
    public static ElementAddress<T> Ꮡelem<T>(array<T> target, ulong index)
    {
        CheckElementIndex(index, target.Length);
        return ElementAddress<T>.OfArray(target, (nint)index);
    }

    /// <summary>
    /// Go's <c>"…"[i]</c>: a byte of a string LITERAL, which the converter renders as a
    /// <c>ReadOnlySpan&lt;byte&gt;</c> (<c>"…"u8</c>). The span's own indexer takes an int and throws
    /// a CLR <see cref="IndexOutOfRangeException"/> that <c>recover()</c> cannot see; this checks the
    /// index at its full value first and panics with Go's runtime error. Nothing is allocated: a
    /// <c>(@string)</c> of the literal would copy it on every call (image/jpeg's tables are hot).
    /// </summary>
    /// <param name="literal">The string literal's bytes.</param>
    /// <param name="index">Index of the byte.</param>
    /// <returns>The byte at <paramref name="index"/>.</returns>
    public static byte LiteralByteAt(ReadOnlySpan<byte> literal, nint index)
    {
        CheckElementIndex(index, literal.Length);
        return literal[(int)index];
    }

    /// <summary>
    /// Go's <c>"…"[i]</c> at an UNSIGNED index, checked at its full value (goPanicIndexU).
    /// </summary>
    /// <param name="literal">The string literal's bytes.</param>
    /// <param name="index">Index of the byte.</param>
    /// <returns>The byte at <paramref name="index"/>.</returns>
    public static byte LiteralByteAt(ReadOnlySpan<byte> literal, ulong index)
    {
        CheckElementIndex(index, literal.Length);
        return literal[(int)index];
    }

    /// <summary>
    /// Creates a pointer to an ARRAY that names NATIVE memory -- Go's <c>*[N]T</c> over storage the
    /// GC does not own.
    /// </summary>
    /// <typeparam name="T">Element type of the pointed-at array.</typeparam>
    /// <param name="address">Base address of the native block. Zero is the nil pointer.</param>
    /// <param name="length">Element count, the <c>N</c> of the Go type.</param>
    /// <returns>A pointer to array over <paramref name="address"/>.</returns>
    /// <remarks>
    /// <para>
    /// The one caller is CONVERTER EMISSION, for Go's write-barrier-dodging store into a slot whose
    /// static type is a pointer to array:
    /// </para>
    /// <code language="go">
    ///     *(*uintptr)(unsafe.Pointer(&amp;p.chunks[c.l1()])) = uintptr(r)
    /// </code>
    /// <para>
    /// Go stores a raw address into a pointer slot to keep the write off the write barrier. Punching
    /// that address through a <c>uintptr</c> view of the slot writes a raw word where a managed
    /// reference belongs, and the next read of the slot reinterprets element bytes as an
    /// <see cref="array{T}"/> header -- a garbage <c>T[]</c>, and a fault with no managed frame to
    /// name it. MINTING the pointer instead is what makes the slot readable, which is the whole of
    /// Q58's write half.
    /// </para>
    /// <para>
    /// It is a door on <c>builtin</c> rather than a call to the box's own internal creator so the
    /// emission compiles in ANY converted assembly. The alternative -- naming the golib type
    /// directly -- happens to compile today because golib grants <c>InternalsVisibleTo("go.runtime")</c>
    /// and the shape's only site in the pinned GOROOT is in runtime; an emission rule that is correct
    /// only in one assembly is a trap for whichever package meets the shape next.
    /// </para>
    /// </remarks>
    public static ж<array<T>> NativeArrayPointer<T>(nuint address, nint length) => NativeArrayPointer<T>(address, length, null);

    // The same door for a window that keeps a root: an array field of a struct viewed over Go memory
    // (FieldRefBox.NativeArrayWindow). Only the bare-element kind keeps it; the shadow and pointer-word kinds are
    // unchanged, and keep nothing as before.
    // heldStill: the caller found address inside an object that a pin holds still for this pointer (unsafe.Slice).
    internal static ж<array<T>> NativeArrayPointer<T>(nuint address, nint length, object? retainedSource, bool heldStill = false)
    {
        if (ShadowArrayBox<T>.Needed)
        {
            // A C struct the converter marked (GoCgoStructAttribute), over memory the Go runtime did not allocate, is a
            // native struct window at Go's stride (docs/phase4/DESIGN-array-pointer-doors.md 23.8): NativeArrayBox's
            // view is slice<T>.OverNativeStructMemory, and its elements are reached through their boxes.
            if (address != 0 && !GoOsMemory.Owns(address) && CgoStructWindow<T>.Admitted)
                return NativeArrayBox<T>.Over(address, length, retainedSource);

            // A POINTER element over memory the Go runtime did not allocate is a foreign address, read from its
            // word (G's ruling, 2026-10-19; see NativePointerArrayBox and GoOsMemory). Ownership is asked FIRST, so
            // the runtime's own arena never reaches the door, which is E's registered opener (NativeArrayOpeners).
            if (address != 0 && !GoOsMemory.Owns(address) && ForeignPointerElement<T>.Type is { } element)
            {
                // The number of a Go value that holds pointers (GoHeapNumbers.cs): those are .NET references, not C's words.
                // The block it notes is large, and a Go byte buffer can lie in it. A view over such a buffer brings what holds
                // it still, and .NET pins no object with references in it, so its bytes are read as before.
                if (GoHeapNumbers.Has(address) && !heldStill && !(NativeDerivation.HeldSource(retainedSource) is { } held and not FieldHold && held.HoldsAddress(address)))
                    throw new PanicException((@string)$"go2cs: a view of {GoReflect.GoTypeName(typeof(T))} elements at a number that names Go memory: a Go value that holds pointers has no fixed address here, so its uintptr cannot be converted back; keep the unsafe.Pointer, or use unsafe.Slice(&s[0], n)");

                return (ж<array<T>>)NativeArrayOpeners.OpenPointerArray(element, address, length);
            }

            // Any other reference-bearing element cannot alias native bytes: its elements live in a managed store
            // that SHADOWS the block, whose address stays the pointer's (A16; see ShadowArrayBox). Over foreign
            // memory that store refuses every read by name.
            return ShadowArrayBox<T>.Over(address, length);
        }

        return NativeArrayBox<T>.Over(address, length, retainedSource);
    }

    // Whether T is a marked C struct that a native struct window can carry: decided once per T.
    private static class CgoStructWindow<T>
    {
        internal static readonly bool Admitted = NativeStructMarshal.IsCgoStruct(typeof(T)) && NativeStructMarshal.CgoValueDecodeRefusal(typeof(T)) is null;
    }

    // E for a pointer element T = ж<E>, else null: a pure type query, decided once per T.
    private static class ForeignPointerElement<T>
    {
        internal static readonly Type? Type =
            typeof(T).IsGenericType && typeof(T).GetGenericTypeDefinition() == typeof(ж<>) ? typeof(T).GetGenericArguments()[0] : null;
    }

    /// <summary>
    /// Creates a pointer to an ARRAY that views a FIELD of a struct living in NATIVE memory -- Go's
    /// <c>(*[N]T)(unsafe.Pointer(&amp;p.f))</c> where <c>f</c>'s type is not <c>T</c> -- or answers
    /// <c>null</c> when the field's root does not name native memory.
    /// </summary>
    /// <typeparam name="T">Element type of the pointed-at array.</typeparam>
    /// <param name="field">The field reference the conversion takes the address of, <c>p.of(S.Ꮡf)</c>.</param>
    /// <param name="length">Element count, the <c>N</c> of the Go type.</param>
    /// <returns>A pointer to array over the field's native bytes, or <c>null</c> for a root that is not native.</returns>
    /// <remarks>
    /// <para>
    /// The converter emits the unsafe package's helper, which calls this door and falls back to the raw-address
    /// route when it answers null (docs/phase4/DESIGN-native-array-view.md, the LookupServicePort door):
    /// </para>
    /// <code language="cs">
    ///     @unsafe.ArrayPointer&lt;byte&gt;.Of(Ꮡsa.of(RawSockaddrInet4.ᏑPort), 2)
    /// </code>
    /// <para>
    /// The raw route fails twice over a native root. It builds an array view that native memory cannot back,
    /// which the floor refuses by name; and the address it would view is the field's CLR SLOT -- the native
    /// base plus the field's CLR offset. A converted struct carrying an <c>array&lt;&gt;</c> field holds
    /// managed references, so the CLR lays it out automatically and that offset is not Go's: darwin's
    /// <c>RawSockaddrInet4</c> keeps Port at CLR offset 0 where libc wrote it at 2. The view here is taken at
    /// the field's GO offset, from the struct's Go layout, over the existing native array door, so no managed
    /// struct is laid over the native bytes at all.
    /// </para>
    /// <para>
    /// The offset is resolved HERE, at run time, rather than folded into the emission: a Go offset is a
    /// property of the target, and a literal would make one source file emit three ways (runtime's
    /// <c>m.cheaprand</c> sits at three different offsets across windows, linux and darwin).
    /// </para>
    /// <para>
    /// A managed or nil root, or a Go layout that cannot be known, answers <c>null</c>: the emission then
    /// takes today's route unchanged.
    /// </para>
    /// </remarks>
    public static ж<array<T>>? NativeFieldArrayPointer<T>(INilPointer? field, nint length)
    {
        // A field view of a native box IS a native box at the field's Go offset (ж.of), so its own root address is
        // the field's; a one-hop field reference still answers through NativeGoFieldAddress.
        nuint address = field switch
        {
            INativeRooted { NativeGoFieldAddress: var fieldAddress and not 0 } => fieldAddress,
            INativeRooted { NativeRootAddress: var rootAddress and not 0 } => rootAddress,
            _ => 0
        };

        // A field of a view over Go memory keeps that view, as the field door's own window does (NativeArrayWindow).
        return address == 0 ? null : NativeArrayPointer<T>(address, length, NativeDerivation.Kept(field));
    }

    /// <summary>
    /// Creates a new heap allocated instance of the zero value for type <typeparamref name="T"/>.
    /// </summary>
    /// <param name="pointer">Out reference to pointer to heap allocated zero value.</param>
    /// <typeparam name="T">Target type of reference.</typeparam>
    /// <returns>Reference to heap allocated instance of the zero value for type <typeparamref name="T"/>.</returns>
    /// <remarks>
    /// This is a convenience function to allow default local struct ref and <see cref="ж{T}"/>
    /// to be created in a single call, e.g.:
    /// <code language="cs">
    ///     ref var v = ref heap(out ж&lt;Vertex&gt; Ꮡv);
    /// </code>
    /// </remarks>
    public static ref T heap<T>(out ж<T> pointer)
    {
        // GoZero, not `default`: this is how the converter declares an address-taken or closure-written local
        // (`var z T` in generic code, iter.Pull's state), so a needy T must get its constructed zero here too.
        pointer = Ꮡ<T>(GoZeroUnchecked<T>());
        // ValueSlot, not Value: the box was just allocated, so it is structurally a non-nil pointer —
        // the Value getter's nil-pointer-dereference check is always spurious here. For a value-type T
        // this is identical to Value; for a reference-type T (a heap-boxed pointer/slice/map local whose
        // zero value is null) it avoids a spurious panic when establishing the ref-local alias.
        return ref pointer.ValueSlot;
    }

    /// <summary>
    /// Creates a new heap allocated instance of the zero value for type <typeparamref name="T"/> whose
    /// pointer carries the Go array dimensions of <typeparamref name="T"/>'s element chain.
    /// </summary>
    /// <param name="pointer">Out reference to pointer to heap allocated zero value.</param>
    /// <param name="dims">The Go array lengths along <typeparamref name="T"/>'s element chain, outermost first.</param>
    /// <typeparam name="T">Target type of reference: a slice, map or channel with arrays on its element chain.</typeparam>
    /// <returns>Reference to heap allocated instance of the zero value for type <typeparamref name="T"/>.</returns>
    /// <remarks>
    /// The converter emits this form, and only this form, for an address-taken zero-value local whose
    /// type holds an array under a slice, map or channel: <c>var s [][4]int32</c> becomes
    /// <c>heap&lt;slice&lt;array&lt;int32&gt;&gt;&gt;(out var Ꮡs, 4L)</c>. The zero value is nil, so nothing
    /// in it can say 4, and <c>array&lt;int32&gt;</c> cannot either: the box carries it, for
    /// <c>reflect.TypeOf(&amp;s)</c> and for encoding/gob decoding into <c>&amp;s</c>
    /// (slice-array-addr-dims M2, ruled 2026-12-07T07:20Z). With no dims it is
    /// <see cref="heap{T}(out ж{T})"/>.
    /// </remarks>
    [EditorBrowsable(EditorBrowsableState.Never)] public static ref T heap<T>(out ж<T> pointer, params long[] dims)
    {
        pointer = dimsBoxOf(GoZeroUnchecked<T>(), dims);
        return ref pointer.ValueSlot;
    }

    // The zero-value box for heap(out, dims) and @newOfDims: an ArrayDimsBox when there are dims and the type's box
    // carries no view slot (a slotted box is a struct consumer's, and the stamp is emitted for container pointees).
    private static ж<T> dimsBoxOf<T>(T value, long[]? dims)
    {
        ж<T> box = dims is { Length: > 0 } && !BoxShape<T>.Slotted ? new ArrayDimsBox<T>(value, dims) :
            BoxShape<T>.Slotted ? new SlottedStandardBox<T>(value) : new StandardBox<T>(value);

        // `&T{}` / `new(T)` of an escaping zero: a Go allocation (GoMemProfile), charged as Ꮡ and @new charge it.
        GoMemProfile.Charge<T>(box, 1, GoAllocEntry.NewObject);
        return box;
    }

    /// <summary>
    /// Creates a new heap allocated copy of existing <paramref name="target"/> value.
    /// </summary>
    /// <typeparam name="T">Target type of reference.</typeparam>
    /// <param name="target">Target value.</param>
    /// <param name="pointer">Out reference to pointer to heap allocated copy of <paramref name="target"/> value.</param>
    /// <returns>Reference to heap allocated copy of <paramref name="target"/> value.</returns>
    /// <remarks>
    /// This is a convenience function to allow local struct ref and <see cref="ж{T}"/>
    /// to be created in a single call, e.g.:
    /// <code language="cs">
    ///     ref var v = ref heap(new Vertex(40.68433, -74.39967), out var Ꮡv);
    /// </code>
    /// <para>
    /// <paramref name="target"/> is taken BY VALUE, never <c>in</c>. The converter folds a heap-boxed Go
    /// <c>x := rhs</c> into this one call, and its rhs is usually an rvalue. An <c>in</c> parameter needs an
    /// address, so the compiler would spill that rvalue into a hidden local of the CALLER and pass the local's
    /// address. That local is never cleared, and when this method is not inlined the JIT reports it live for the
    /// caller's whole frame, so the initial value outlives a later <c>x = nil</c>. Go collects it and C# did
    /// not: crypto/internal/fips140cache's TestCache waited on exactly that and hung (1.26.10.2 freeze; guarded
    /// by GolibTests' HeapInitRootingTests). The copy into the box below happens either way.
    /// </para>
    /// <para>
    /// By value is not enough on its own, so the parameter is CLEARED once the box holds the value. When this
    /// method is inlined, <paramref name="target"/> becomes a slot of the caller's frame, and <c>Ꮡ</c> took
    /// that slot's address while it took <c>in T</c>. When <c>Ꮡ</c> is not inlined in turn (a shared generic in a
    /// large frame, as in TestCache), the slot is address-exposed and reported live for the caller's whole frame:
    /// measured with a dump of the hung test, the key was rooted by exactly that slot (an untracked
    /// <c>rsp+0x1D8</c>, passed by <c>lea</c> to <c>Ꮡ</c>). Ꮡ is by value now too, and the clear stays: any later
    /// by-reference use of the parameter in this body would expose it again.
    /// </para>
    /// </remarks>
    public static ref T heap<T>(T target, out ж<T> pointer)
    {
        pointer = BoxShape<T>.PassedByReference ? BoxAndClear(ref target) : Ꮡ(target);
        // The box holds the value now; drop the parameter's own copy, which an inlined call leaves in the caller's
        // frame as an address-taken slot (see remarks).
        target = default!;
        // ValueSlot, not Value: a freshly allocated box is structurally non-nil, so the Value getter's
        // nil-pointer-dereference check is spurious here (identical to Value for a value-type T; avoids a
        // spurious panic for a reference-type T whose target value is null).
        return ref pointer.ValueSlot;
    }

    /// <summary>
    /// The ж-box arc's eager field/element-address nil check (docs/phase4/DESIGN-zh-box-reduction.md
    /// §3.3, ruling §10.4): validates that <paramref name="target"/> is not a null reference before a
    /// lowered call site derives a field address from it, and hands the same reference back.
    /// </summary>
    /// <typeparam name="T">Referent type.</typeparam>
    /// <param name="target">The base reference a lowered field address is about to be derived from.</param>
    /// <returns>The same reference, guaranteed non-null.</returns>
    /// <remarks>
    /// <para>
    /// Go panics EAGERLY at <c>&amp;e.x</c> when <c>e</c> is nil — before later arguments evaluate,
    /// before the callee is entered. A lowered call site (<c>f(ref nonnil(ref e).x, …)</c>) would
    /// otherwise form an interior reference over a null base, which faults nowhere at formation
    /// (byref arithmetic does not dereference) and surfaces only at the callee's first use — after
    /// side effects Go never runs, catchable by a callee <c>recover</c> that can never fire in Go
    /// (the panel's S-F1 third-behavior refutation). One branch, zero allocation; the throw is the
    /// exact panic <see cref="ж{T}.Value"/> raises for a nil box, so the message and recoverability
    /// are unchanged.
    /// </para>
    /// <para>
    /// The converter elides the wrap where the base provably cannot be a null reference (a value
    /// local, a value parameter, an addressed global's ref property); it emits it where the base is
    /// a pointer's deref alias, whose <see cref="PointerExtensions.DerefOrNull{T}"/> binding is a
    /// null reference exactly when the pointer is nil.
    /// </para>
    /// </remarks>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static ref T nonnil<T>(ref T target)
    {
        if (Unsafe.IsNullRef(ref target))
            throw RuntimeErrorPanic.NilPointerDereference();

        return ref target;
    }

    /// <summary>
    /// Creates a heap allocated pointer reference to a new zero value instance of type.
    /// </summary>
    /// <returns>Pointer to heap allocated zero value of provided type.</returns>
    /// <remarks>
    /// <para>
    /// Go's <c>new(T)</c> is a pointer to the ZERO value of <typeparamref name="T"/>, so the box holds exactly what
    /// <see cref="GoZero{T}()"/> answers: a converted struct whose constructor builds something (a fixed-size array
    /// field, a directional channel's stamp) from its registered factory or its generated hook, and
    /// <c>default</c> for every other type. That is the nil container for a slice, a map and a channel
    /// (<c>p := new([]int); *p == nil</c> in Go), nil for a reference or delegate type, and a zero-initialized
    /// struct otherwise. There is no <c>where T : new()</c> bound, so a delegate type argument like
    /// <c>atomic.Pointer[func()]</c> stays legal, and no reflection, so no trimming annotation on
    /// <typeparamref name="T"/>.
    /// </para>
    /// <para>
    /// golib's own <see cref="array{T}"/> and <see cref="@string"/> declare parameterless constructors that allocate
    /// an EMPTY backing array, which Activator ran before; <c>default</c> leaves that backing null. Both read as length
    /// 0 and compare equal to their default, and the zero a fixed-size <c>[N]E</c> needs is built by
    /// <see cref="GoArrayZero.New{T, TDims}"/>, whose companion carries the length; without one, a bare array
    /// <typeparamref name="T"/> panics by name, as <see cref="GoZero{T}()"/> does.
    /// </para>
    /// </remarks>
    public static ж<T> @new<T>()
    {
        T value = GoZero<T>();

        // the same type gate as Ꮡ<T>(): a consumer type's box carries the field-view slot
        ж<T> box = BoxShape<T>.Slotted ? new SlottedStandardBox<T>(value) : new StandardBox<T>(value);

        // `new(T)`: a Go allocation (GoMemProfile).
        GoMemProfile.Charge<T>(box, 1, GoAllocEntry.NewObject);
        return box;
    }

    /// <summary>
    /// <c>new(T)</c> for a <typeparamref name="T"/> with arrays on its element chain, whose pointer carries their Go
    /// lengths.
    /// </summary>
    /// <param name="dims">The Go array lengths along <typeparamref name="T"/>'s element chain, outermost first.</param>
    /// <typeparam name="T">A slice, map or channel with arrays on its element chain.</typeparam>
    /// <returns>A pointer to a new zero value of <typeparamref name="T"/>.</returns>
    /// <remarks>
    /// The converter emits <c>@newOfDims&lt;slice&lt;array&lt;int32&gt;&gt;&gt;(4L)</c> for <c>new([][4]int32)</c>: the zero
    /// value is nil, so only the pointer can carry the length (slice-array-addr-dims M2, ruled 2026-12-07T07:20Z). A
    /// distinct NAME rather than an overload, because <see cref="@new{T}(object[])"/> already takes a params list. With
    /// no dims it is <see cref="@new{T}()"/>.
    /// </remarks>
    [EditorBrowsable(EditorBrowsableState.Never)] public static ж<T> @newOfDims<T>(params long[] dims)
    {
        return dimsBoxOf(GoZero<T>(), dims);
    }

    /// <summary>
    /// <c>new(S)</c> of a struct that holds type parameter <typeparamref name="T1"/> by value. Panics by name when
    /// <typeparamref name="T1"/> is an <see cref="array{T}"/>; see <see cref="GoZero{TZero, T1}()"/>.
    /// </summary>
    /// <typeparam name="TZero">The struct type.</typeparam>
    /// <typeparam name="T1">The type parameter it holds.</typeparam>
    /// <returns>The box <see cref="@new{T}()"/> returns.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static ж<TZero> @new<TZero, T1>()
    {
        UnsizedZero<T1>.Check();
        return @new<TZero>();
    }

    /// <summary>The form of <see cref="@new{TZero, T1}()"/> for a struct that holds two type parameters.</summary>
    /// <typeparam name="TZero">The struct type.</typeparam>
    /// <typeparam name="T1">The first type parameter it holds.</typeparam>
    /// <typeparam name="T2">The second type parameter it holds.</typeparam>
    /// <returns>The box <see cref="@new{T}()"/> returns.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static ж<TZero> @new<TZero, T1, T2>()
    {
        UnsizedZero<T1>.Check();
        UnsizedZero<T2>.Check();
        return @new<TZero>();
    }

    /// <summary>The form of <see cref="@new{TZero, T1}()"/> for a struct that holds three type parameters.</summary>
    /// <typeparam name="TZero">The struct type.</typeparam>
    /// <typeparam name="T1">The first type parameter it holds.</typeparam>
    /// <typeparam name="T2">The second type parameter it holds.</typeparam>
    /// <typeparam name="T3">The third type parameter it holds.</typeparam>
    /// <returns>The box <see cref="@new{T}()"/> returns.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static ж<TZero> @new<TZero, T1, T2, T3>()
    {
        UnsizedZero<T1>.Check();
        UnsizedZero<T2>.Check();
        UnsizedZero<T3>.Check();
        return @new<TZero>();
    }

    // Until 2026-11-28 `new(T)` built its zero with Activator.CreateInstance<T>(), carving the slice, map and chan
    // kinds and reference types out to `default` (GoNewZero<T>, which asked GoReflect.KindOf: an allocating
    // container constructor made `new([]any)` a non-nil EMPTY slice, which reflect.DeepEqual against reflect.New's
    // zero exposed in encoding/json's TestUnmarshal table). GoZero<T> answers the same nil containers and builds a
    // needy struct the same way, without the DynamicallyAccessedMembers annotation Activator needed (IL2091 at every
    // generic caller, P2's numeric-caster census, COORD 2026-11-28 option A).

    /// <summary>
    /// Creates a new reference for <typeparamref name="T"/>.
    /// </summary>
    /// <typeparam name="T">Target type of reference.</typeparam>
    /// <param name="inputs">Constructor parameters.</param>
    /// <returns>New reference for <typeparamref name="T"/>.</returns>
    public static ж<T> @new<[DynamicallyAccessedMembers(DynamicallyAccessedMemberTypes.PublicConstructors)] T>(params object[] inputs)
    {
        // Activator returns its result as object, so a value-type T arrives BOXED and is then
        // unboxed into the box below — one object beyond what the ж constructor charges. The
        // caller's params array and the boxes of its arguments are emitted at the call site and,
        // like every other compiler-emitted allocation in converted code, are not charged.
        AllocationCounter.Count();
        ж<T> box = new StandardBox<T>((T)Activator.CreateInstance(typeof(T), inputs)!);

        // `new(T)`: a Go allocation (GoMemProfile).
        GoMemProfile.Charge<T>(box, 1, GoAllocEntry.NewObject);
        return box;
    }

    /// <summary>
    /// Formats arguments in an implementation-specific way and writes the result to standard-error.
    /// </summary>
    /// <param name="args">Arguments to display.</param>
    /// <remarks>
    /// The arguments are written back to back, with NO separator: gc lowers <c>print(a, b)</c> to one
    /// runtime printer call per argument, so Go writes <c>ab</c>. Only <c>println</c> separates them.
    /// </remarks>
    public static void print(params object[] args)
    {
        emitPrint(args, separate: false);
    }

    /// <summary>
    /// Formats arguments in an implementation-specific way and writes the result to standard-error along with a new line.
    /// </summary>
    /// <param name="args">Arguments to display.</param>
    /// <remarks>
    /// The terminator is a bare <c>\n</c> on every OS, as Go's runtime printer writes it — never
    /// <c>WriteLine</c>, whose CRLF on Windows breaks a Go test matching <c>"...\n"</c> in a child's
    /// output (crypto/internal/fips140test's TestCASTPasses failed 24 verdicts on exactly that).
    /// </remarks>
    public static void println(params object[] args)
    {
        emitPrint(args, separate: true);
    }

    // The runtime's printer: printlock, gwrite per chunk, printunlock.
    internal interface IPrintSink
    {
        void Lock();

        void Write(ReadOnlySpan<byte> bytes);

        void Unlock();
    }

    /// <summary>
    /// The runtime's printer, registered by the runtime package's module initializer (print fidelity,
    /// ruling 2026-09-30 R1). As in Go, every package's print then runs through the runtime, so it
    /// reaches the runtime's print backlog (recordForPanic) and a goroutine's writebuf capture. Null
    /// until the runtime is loaded, and then print writes Console.Error as it always did.
    /// </summary>
    internal static IPrintSink? PrintSink;

    // Go's printer formats each argument into a STACK buffer and allocates nothing (runtime/print.go),
    // so a formatted argument is encoded through this bounded stack buffer, chunk by chunk.
    private const int PrintChunkBytes = 512;

    // The bytes gc's printer writes, under ONE lock as Go holds printlock across a print statement: an
    // @string argument contributes its OWN bytes (invalid UTF-8 included, as Go writes them), anything
    // else its formatted text. println separates with one space and ends with a bare \n.
    private static void emitPrint(object[] args, bool separate)
    {
        if (Volatile.Read(ref PrintSink) is not { } sink)
        {
            Console.Error.Write(separate ? string.Join(" ", args.Select(printArg)) + "\n" : string.Concat(args.Select(printArg)));
            return;
        }

        Span<byte> buffer = stackalloc byte[PrintChunkBytes];

        sink.Lock();

        try
        {
            for (int i = 0; i < args.Length; i++)
            {
                if (separate && i > 0)
                    sink.Write(" "u8);

                if (args[i] is @string text)
                    sink.Write(text.ToSpan());
                else if (args[i] is IRuntimePrintable printable)
                    printable.RuntimePrint(); // runtime.hex and runtime.quoted: printhex and printquoted
                else
                    writePrintText(sink, printArg(args[i]).AsSpan(), buffer);
            }

            if (separate)
                sink.Write("\n"u8);
        }
        finally
        {
            sink.Unlock();
        }
    }

    // Encodes text as UTF-8 through the stack buffer. Utf8.FromUtf16 stops a too-small destination at a
    // whole rune, so no rune splits across two writes.
    private static void writePrintText(IPrintSink sink, ReadOnlySpan<char> text, Span<byte> buffer)
    {
        while (true)
        {
            OperationStatus status = Utf8.FromUtf16(text, buffer, out int read, out int written);

            sink.Write(buffer[..written]);

            if (status != OperationStatus.DestinationTooSmall)
                return;

            text = text[read..];
        }
    }

    // The Console.Error writer last examined, whether it writes to the process's standard error, and
    // the raw stream WriteStandardError writes Go's bytes to while it is current. The stream is opened
    // per WRITER (Console.OpenStandardError duplicates descriptor 2 when opened), so a host that points
    // descriptor 2 elsewhere and installs a new console writer gets a stream to the new target. A
    // program that never replaces Console.Error opens it once. It is the console stream, which writes
    // with write(2) and so shares the descriptor's file offset with Console.Error's own stream; a
    // FileStream over descriptor 2 would write positionally and could overwrite interleaved output.
    private sealed record StandardErrorState(System.IO.TextWriter Writer, System.IO.Stream? Raw);

    private static StandardErrorState? s_standardError;

    /// <summary>
    /// Writes bytes where the runtime's writeErr writes them (print fidelity S2): RAW BYTES to the
    /// process's standard error when Console.Error is the writer .NET made for it, and UTF-8 text to
    /// Console.Error when a host replaced it (a test host's capture, Console.SetError).
    /// </summary>
    /// <remarks>
    /// ORDER: Console.Error is flushed before a raw write, so a raw write never overtakes text a program
    /// wrote through Console.Error that the writer still holds. The test for "the writer .NET made"
    /// reads the synchronized wrapper's inner writer: a StreamWriter over the console's own stream.
    /// Where that cannot be read (a trimmed build), the answer is "replaced", which is the text path:
    /// safe, only not byte-exact for invalid UTF-8.
    /// </remarks>
    internal static void WriteStandardError(ReadOnlySpan<byte> bytes)
    {
        System.IO.TextWriter error = Console.Error;
        StandardErrorState? state = Volatile.Read(ref s_standardError);

        if (state is null || !ReferenceEquals(state.Writer, error))
        {
            state = new StandardErrorState(error, IsProcessStandardError(error) ? Console.OpenStandardError() : null);
            Volatile.Write(ref s_standardError, state);
        }

        if (state.Raw is not { } raw)
        {
            error.Write(Encoding.UTF8.GetString(bytes));
            return;
        }

        error.Flush();
        raw.Write(bytes);
        raw.Flush();
    }

    // Console.Error is a TextWriter.Synchronized wrapper; its private _out is the writer it guards. The dependency keeps
    // that BCL field in a trimmed publish (trim stage 1, docs/PLAN-golib-full-trim.md); were it missing, the answer is
    // the conservative one, "not the process's stderr", which writes through the TextWriter as before this existed.
    // The trimmer reads the type name as a documentation ID, so the nested type is TextWriter.SyncTextWriter.
    [DynamicDependency("_out", "System.IO.TextWriter.SyncTextWriter", "System.Private.CoreLib")]
    [UnconditionalSuppressMessage("Trimming", "IL2075",
        Justification = "The writer is the BCL's SyncTextWriter, whose _out the DynamicDependency on this method keeps.")]
    private static bool IsProcessStandardError(System.IO.TextWriter error)
    {
        object inner = error.GetType().GetField("_out", BindingFlags.NonPublic | BindingFlags.Instance)?.GetValue(error) ?? error;

        return inner is System.IO.StreamWriter { BaseStream: var stream } &&
               stream.GetType().DeclaringType?.Name == "ConsolePal";
    }

    // Formats a single print/println argument the way gc's runtime printer does where the BCL
    // rendering diverges: a bool prints lowercase true/false (bool.ToString() yields True/False), a
    // basic value prints its runtime-printer text (GoPrintText), and a nil interface prints its
    // two zero words, "(0x0,0x0)", where arg.ToString() threw a Go nil dereference out of println.
    private static string? printArg(object? arg)
    {
        return arg switch
        {
            null => "(0x0,0x0)",
            bool value => value ? "true" : "false",
            // A pointer prints its ADDRESS whatever its methods: gc's printpointer never calls String().
            IPrintPointer pointer => GoPrintText.NilText(arg) ?? pointer.PrintPointer(),
            _ => GoPrintText.NilText(arg) ?? GoPrintText.Text(arg) ?? arg.ToString()
        };
    }

    /// <summary>
    /// Exits application with a fatal error.
    /// </summary>
    /// <param name="message">Fatal error message.</param>
    /// <param name="code">Application exit code.</param>
    public static void fatal(string message, nint code = 1)
    {
        if (!string.IsNullOrEmpty(message))
            message = $"fatal error: {message}";

    #if DEBUG
        throw new InvalidOperationException($"{message} [{code}]");
    #else
        // A bare "\n", as Go's runtime writes "fatal error: ..." on every OS (see println). Go's checkdead reports a
        // deadlock through its fatal, so this goes to the crash output too.
        WriteFatalReport(message + "\n");
        go.golib.MainExit.Exit((int)code);
    #endif
    }

    /// <summary>
    /// Writes a fatal report Go would write to standard error AND to the descriptor <c>debug.SetCrashOutput</c>
    /// configured: Go copies every fatal report there while the runtime is dying (a panic, a throw, a deadlock), and
    /// golib's <see cref="go.golib.CrashReport"/>, <see cref="go.golib.FatalReport"/> and <see cref="go.golib.MainGoexit"/>
    /// already do. stderr goes first and is guarded on its own: a failing stderr must not cost the crash file its copy.
    /// </summary>
    internal static void WriteFatalReport(string report)
    {
        try
        {
            Console.Error.Write(report);
            Console.Error.Flush();
        }
        catch (Exception)
        {
        }

        go.golib.CrashReport.WriteToCrashOutput(report);
    }

    // ** Type Assertion Functions **

    /// <summary>
    /// Type asserts <paramref name="target"/> object as type <typeparamref name="T"/>.
    /// </summary>
    /// <typeparam name="T">Desired type for <paramref name="target"/>.</typeparam>
    /// <param name="target">Source value to type assert.</param>
    /// <returns><paramref name="target"/> value cast as <typeparamref name="T"/>, if successful.</returns>
    [OverloadResolutionPriority(1), EditorBrowsable(EditorBrowsableState.Never)]
    public static T _<[DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] T>(this object target, StatedType _ = default)
    {
        if (ExactHit(target, out T hit))
            return hit;

        target = NamedTypeValue.Stated<T>(target)!;

        if (TryTypeAssert(target, out T value))
            return value;

        // A shell over a null func keeps its carrier: the panic names the func type, not a nil interface.
        while (target is IInterfaceAdapter interfaceAdapter)
            target = (interfaceAdapter.Value ?? GoReflect.NilFuncOf(interfaceAdapter))!;

        throw RuntimeErrorPanic.TypeAssertion(typeof(object), target, typeof(T));
    }

    // A Go assertion to a concrete type yields a COPY of the dynamic value. An array, or a struct holding one, is a C#
    // struct over storage the boxed value keeps, so the unboxed copy shared it: `k := j.([2]int); k[1] = 7` changed j.
    // Such a T takes its clone (GoValueAssign.Copy, the rule a Go array copy uses for its elements). The test
    // is a per-T constant: a reference T folds it away even in a shared generic body, so every other assert is as was.
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    internal static T AssertedCopy<T>(T value) => global::go.golib.GoValueAssign.Copy(value);

    // The head of every `x.(T)`: a HIT it can prove cheaply, or false to send the assertion to TryTypeAssert's body. It
    // inlines into the four _<T> entry points. The two returning T do NOT inline into their callers: for a reference T
    // (every pointer and every interface) such an entry runs as ONE shared body, where `is T`, typeof(T) and each per-T
    // static is a runtime lookup, so the hit still pays it. Inlining those made T exact at the call site (11.84 to 3.91 ns
    // a hit, tiering off, a micro-benchmark), and checkdemo lost +12 s, +17% (a split measurement, 2026-11-21; ruled out,
    // 29a075a00e; not reproduced for the comma-ok pair, 2026-12-13). The comma-ok pair _<T>(object, ᐧ) and _<T>(object,
    // out T) DO inline: checkdemo, AOT -0.67% (DATA-aot-lane.md section 11, on branch claude/i9-aot-lane, 2026-12-13).
    //
    // It answers only what the body would answer, and only where that is cheap to prove:
    //  - a concrete T other than object: `target is T`. No adapter is ever a concrete Go type, so this is the body's
    //    own `case T`; a raw string asserted to @string, a typed nil func and every miss fall through.
    //  - an interface T on a RAW value (not an adapter, not a typed nil func): `target is T`, then the itab slot.
    //    An adapter falls through because the body unwraps it first: the Go dynamic value is the one it wraps,
    //    even when the adapter implements T itself.
    // `any` (object) is neither, so it always takes the body, which unwraps an interface adapter to its value.
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static bool ExactHit<T>(object? target, out T value)
    {
        if (!AssertHit(target, out value))
            return false;

        // The assertions of code converted now name one Go type. A value whose own is stated beside it, a []<-chan int asserted to
        // []chan int, is no hit though it is a T (DeclaredType). Until a program states one, this is the test of one static, and the rest
        // stays out of the code that inlines this.
        return !GoReflect.CarriersInUse || !IsOtherType(target, ref value);
    }

    [MethodImpl(MethodImplOptions.NoInlining)]
    private static bool IsOtherType<T>(object? target, ref T value)
    {
        if (!DeclaredType.IsOther<T>(target))
            return false;

        value = default!;
        return true;
    }

    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    private static bool AssertHit<T>(object? target, out T value)
    {
        if (!typeof(T).IsInterface)
        {
            if (typeof(T) != typeof(object) && target is T typed && IsExactFunc(typed))
            {
                value = AssertedCopy(typed);
                return true;
            }
        }
        else if (target is not null and not IGoAdapter and not NilFuncValue and not NamedTypeValue)
        {
            if (target is T direct)
            {
                value = direct;
                return true;
            }

            if (Itab<T>.TryGetResolver(target.GetType(), AdapterRegistry.Epoch, out Func<object, object>? resolve) &&
                resolve is not null && resolve(target) is T resolved)
            {
                value = resolved;
                return true;
            }
        }

        value = default!;
        return false;
    }

    /// <summary>
    /// Core non-throwing type assertion of <paramref name="target"/> object as type <typeparamref name="T"/>.
    /// </summary>
    /// <typeparam name="T">Desired type for <paramref name="target"/>.</typeparam>
    /// <param name="target">Source value to type assert.</param>
    /// <param name="value">Value cast as <typeparamref name="T"/>, if successful; otherwise <c>default</c>.</param>
    /// <returns><c>true</c> if type assertion was successful; otherwise, <c>false</c>.</returns>
    /// <remarks>
    /// This is the dispatch point for emitted type-switch case guards (<c>case {} ᴛ0 when
    /// ᴛ0._&lt;Iface&gt;(out var x):</c>), where a MISS is the normal control flow — it must not
    /// throw on the failure path.
    /// </remarks>
    private static bool TryTypeAssert<[DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] T>(object? target, out T value)
    {
        // An int or a string is what it is: no wrapper, and never turned into another type that is no interface. It is
        // answered before the probe below, which looks through every interface of such a value before it says no.
        if (target is nint or @string && !AssertFacts<T>.IsInterface)
        {
            if (target is T same)
            {
                value = same;
                return true;
            }

            value = default!;
            return false;
        }

        // One IGoAdapter probe gates BOTH adapter tiers — this unwrap loop and the IжAdapter match
        // below — so an ordinary Go value settles "not a wrapper" with a single failing interface
        // test instead of one per kind (see IGoAdapter). Re-read after each unwrap, since what an
        // adapter yields need not be one itself.
        bool isAdapter = target is IGoAdapter;

        // A shell over a null func is no nil interface: it stands for the typed nil func it was built
        // from (GoReflect.NilFuncOf), which the carrier arm below answers by its type. Only a null
        // Value asks, so an unwrap that finds a value costs nothing more.
        while (isAdapter && target is IInterfaceAdapter interfaceAdapter)
        {
            target = interfaceAdapter.Value ?? GoReflect.NilFuncOf(interfaceAdapter);
            isAdapter = target is IGoAdapter;
        }

        // A nil interface asserts as a failure, never a match (Go: 'v, ok := nil.(T)' is ok=false)
        if (target is null)
        {
            value = default!;
            return false;
        }

        // A slice, a map, a channel, an array, a pointer or a declared struct has one C# type, so a value that is neither of that
        // type nor a wrapper is no such value: the common miss of a type switch, answered before the questions below, none of
        // which it meets.
        if (!isAdapter && AssertFacts<T>.HasOneForm && target is not T and not NamedTypeValue and not string)
        {
            value = default!;
            return false;
        }

        // The per-T facts are fields (AssertFacts<T>), so no Type is materialised here: typeof(T) in a shared generic
        // body is a run-time handle lookup and conversion, paid by every assert that reaches this body (AssertHit misses).
        if (AssertFacts<T>.IsGoString && target is string str)
        {
            value = (T)(object)new @string(str);
            return true;
        }

        if (target is T typedTarget && IsExactFunc(typedTarget))
        {
            value = AssertedCopy(typedTarget);
            return true;
        }

        Type typeOfT = AssertFacts<T>.Type;

        // A value adapter over a null func that is not itself a T stands for its typed nil func too
        // (GoReflect.NilFuncOf): asserted to its own func type or to ANOTHER interface, the carried
        // type answers, exactly as it does for the carrier. Behind the adapter probe, so a value
        // that is no adapter pays nothing.
        if (isAdapter && target is IValueAdapter { Value: null } && GoReflect.NilFuncOf(target) is { } behind)
        {
            target = behind;
            isAdapter = false;
        }

        // The CANONICAL NIL FUNC (GoReflect.CanonicalNilFunc — a nil func packed into interface
        // space) asserts to exactly its own delegate type, yielding Go's nil func: success with
        // the null delegate. Placed BELOW the `case T` arm so an assert to `any`/object keeps the
        // carrier in interface space.
        //
        // An INTERFACE target is answered by the carried type's method set: Go's (type=Fn, value=nil)
        // satisfies every interface a NAMED func type's methods do, and a method that never reads its
        // receiver runs on it — fmt's `p.arg.(Stringer)` on a nil `Fn` with `String() string` prints
        // "String(fn)" (fmt's TestSprintf). An unnamed func type has no methods and still misses.
        // Every other target type is Go's failed assertion.
        if (target is NilFuncValue nilFunc)
        {
            if (nilFunc.Type == typeOfT)
            {
                value = default!;
                return true;
            }

            if (AssertFacts<T>.IsInterface && TryAdaptNilFunc<T>(nilFunc.Type, out value))
                return true;

            value = default!;

            if (GoReflect.IsBuiltOverCarrier(nilFunc.Type) && GoReflect.StoredTypeOf(nilFunc.Type) == typeOfT)
                return nilFunc.Declared || !GoReflect.NamesInterface(nilFunc.Type) ? true : throw NamedTypeValue.Undecided(nilFunc.Type, typeOfT);

            return false;
        }

        // A value of a type that reflect built over a defined interface type. No such type has a name or a method, so
        // the one type that it can be asserted to is its own, and that is not told from the type that stores it.
        if (target is NamedTypeValue named)
        {
            // The assertion, or the type switch, has found the type already.
            if (!ReferenceEquals(NamedTypeValue.Taken(named), named))
                return TryTypeAssert(named.Value, out value);

            if (named.Refuted is null && named.Value is T || named.IsUndecided(typeOfT))
                throw named.Undecided();

            value = default!;
            return false;
        }

        // An interface value created from a Go POINTER (`var s Iface = &t`) is a generated
        // IжAdapter wrapping the receiver box; a type assert back to the pointer type
        // (`s.(*T)`, targeting ж<T>) unwraps the adapter to the original box, matching
        // Go's interface-holds-the-pointer semantics. Kept BELOW the two matches above: an
        // adapter that is itself a T resolves as that T, exactly as the switch ordering did.
        if (isAdapter && target is IжAdapter { Box: T box })
        {
            value = box;
            return true;
        }

        // An interface value created from a VALUE of a struct this assembly cannot partial (one
        // declared in ANOTHER assembly, or a named-func delegate) is a generated IValueAdapter
        // wrapping a copy; a type assert back to the struct type (`s.(T)`) unwraps to that copy,
        // which is the interface value's Go dynamic value. Same placement and reasoning as the
        // pointer tier above.
        if (isAdapter && target is IValueAdapter { Value: T wrapped } && IsExactFunc(wrapped))
        {
            value = AssertedCopy(wrapped);
            return true;
        }

        // A wrapped NULL delegate never reaches here: the pattern above cannot see it (a C# type
        // pattern excludes null by design), so it resolved above, as the typed nil func it stands
        // for (`f, ok := handler.(HandlerFunc)` is ok=true, f=nil for a typed-nil-in-interface).

        if (AssertFacts<T>.IsInterface)
        {
            // The Go DYNAMIC VALUE, never the wrapper. A pointer-sourced interface value is a
            // generated IжAdapter standing in for the *T it wraps — the adapter class itself
            // carries NONE of T's methods, so probing the adapter never matches: a pointer-sourced
            // error could not assert to any dyn interface, and errors.Is's
            // `err.(interface{ Is(error) bool })` silently failed for every wrapped error. Unwrap
            // to the receiver box so every tier below sees the box's (= *T's) method set.
            // Null-guarded: an adapter holding a nil *T keeps the adapter view, since no
            // dispatchable receiver exists to build an implementation over.
            // Gated on the same probe as the tiers above — only an IGoAdapter can be an IжAdapter
            // or an IValueAdapter, so this is equivalent and costs an ordinary interface assert one
            // less failing test. A VALUE adapter unwraps for the same reason: the adapter class
            // carries only the ONE interface it was generated for, so probing it can never resolve
            // the wrapped struct's other interfaces (image's color.Color value could not assert to
            // any dyn interface, and `ColorModel().(color.Palette)` failed for image/gif).
            object subject = isAdapter ? UnwrapAdapter(target) : target;
            Type subjectType = subject.GetType();
            int epoch = AdapterRegistry.Epoch;

            // Go's itab cache: ONE entry per (dynamic type, interface), whichever tier produced it.
            // Everything below this block is the FILL, and runs at most once per pair per epoch.
            if (Itab<T>.TryGetResolver(subjectType, epoch, out Func<object, object>? resolve))
            {
                if (resolve is not null && resolve(subject) is T resolved)
                {
                    value = resolved;
                    return true;
                }

                value = default!;
                return false;
            }

            // NAMED-interface resolution by Go METHOD-SET semantics: a raw receiver box (ж<X>)
            // matches an interface that *X implements — re-wrap it in the generated pointer
            // adapter its module initializer registered. An IжAdapter asserting to a DIFFERENT
            // interface re-wraps its box the same way (Go re-derives the target interface from
            // the dynamic type *X). This nominal tier keeps its precedence over the shell tier.
            if (AdapterRegistry.TryGetAdapterFactory(subjectType, typeOfT, out Func<object, object>? nominal) &&
                nominal(subject) is T nominalValue)
            {
                Itab<T>.Record(subjectType, epoch, nominal);
                value = nominalValue;
                return true;
            }

            // The structural probe matched but no compile-time adapter exists for the pair. For a
            // NAMED interface that is the case the GoImplement recorders CANNOT cover — a dynamic
            // type in an assembly converted after the interface's own (io/fs before os) — and for
            // an ANONYMOUS one it is the normal case, since a Go type never nominally implements an
            // interface literal. Both are answered the same way: build the implementation at run
            // time from the shells go2cs-gen emitted beside the interface. This tier fires only
            // where the tier above answered MISS, so it cannot regress an assertion that already
            // resolved.
            if (Implements<T>(subject) && AdapterBinder.TryCreate(subject, typeOfT, out object? shell) && shell is T shellValue)
            {
                // Read the decision back from AdapterRegistry — the durable record — rather than
                // forming a second one, so the projection can never disagree with it. If the
                // read-back finds nothing the pair simply stays undecided and is re-formed on next
                // use, which is what the previous per-interface projection did too.
                if (AdapterRegistry.TryGetShellFactory(subjectType, typeOfT, out Func<object, object>? shellFactory) && shellFactory is not null)
                    Itab<T>.Record(subjectType, epoch, shellFactory);

                value = shellValue;
                return true;
            }

            // A decided MISS is memoized exactly like a hit — building a shell costs ~1 µs and fmt
            // probes three interfaces per formatted value, so the negative is what keeps the runtime
            // tier off the hot path. Recording null (rather than reading a factory back) is also
            // what makes the miss STABLE: a factory that exists but throws its binding failure out
            // of construction answers false here, and reading that factory back would have made the
            // NEXT assert re-throw instead of answering false again.
            Itab<T>.Record(subjectType, epoch, null);
            value = default!;
            return false;
        }

        // `v.(O)` in a generic function whose O is a constraint proxy: O is Go's *T, so the pointer v holds matches and
        // goes back into a proxy of its own.
        if (ConstraintProxy<T>.Wrap is { } wrap)
            return wrap(isAdapter ? UnwrapAdapter(target) : target, out value);

        // Two lifts of one anonymous struct type are one Go type (GoReflect.AnonymousStructs.cs). An assert to a NAMED
        // struct — the ordinary `v, ok := x.(T)` — is already decided a MISS here. Testing that from
        // the hoisted per-T fact keeps the miss off IsDynamicType, whose custom-attribute lookup is
        // ~780 ns and 368 bytes a call: PerfIface's assert misses 4 of every 6 iterations and that
        // one call was ~99% of the benchmark's runtime.
        if (AssertFacts<T>.IsValueType && AssertFacts<T>.IsDynamic)
        {
            Type targetType = target.GetType();

            if (targetType.IsValueType && GoReflect.AreIdenticalAnonymousStructs(targetType, typeOfT))
            {
                // Create a new instance of the asserted type — held BOXED for the copy:
                // FieldInfo.SetValue on an unboxed struct mutates a fresh transient box per
                // call and the writes vanish (the copy came back all zeros).
                // typeof(T), not typeOfT: the trim analyzer follows T's member annotations from typeof(T), and not
                // through AssertFacts<T>.Type, a field.
                object newInstance = Activator.CreateInstance(typeof(T))!;

                GoReflect.CopyAnonymousStruct(target, newInstance);

                value = AssertedCopy((T)newInstance);
                return true;
            }
        }

        value = default!;
        return false;
    }

    // Resolves a typed nil func (NilFuncValue) against INTERFACE T by the delegate type it carries --
    // with the value null, the type is all that is left to resolve by -- through the two tiers a
    // non-nil func value takes above: the nominal adapter registered for the pair, then the
    // structural shell over the type's Go method set. Both wrap the NULL delegate, which is Go's
    // receiver for the call. Not projected into Itab<T>: that cache resolves a live subject by its own
    // type, and each tier already memoizes its per-pair decision.
    private static bool TryAdaptNilFunc<T>(Type delegateType, out T value)
    {
        if (AdapterRegistry.TryGetAdapterFactory(delegateType, typeof(T), out Func<object, object>? nominal) &&
            nominal(null!) is T nominalValue)
        {
            value = nominalValue;
            return true;
        }

        if (Cache<T>.Implements(delegateType) &&
            AdapterBinder.TryCreate(null, delegateType, typeof(T), out object? shell) && shell is T shellValue)
        {
            value = shellValue;
            return true;
        }

        value = default!;
        return false;
    }

    // Per-closed-generic facts about the asserted type. typeof(T).IsInterface and .IsValueType are
    // RuntimeType property CALLS on the assert hot path; hoisting them here turns each into a static
    // field read the JIT folds to a constant for the closed instantiation. Same shape (and same
    // reasoning) as Cache<TInterface> below.
    private static class AssertFacts<T>
    {
        internal static readonly Type Type = typeof(T);
        internal static readonly bool IsGoString = typeof(T) == typeof(@string);
        internal static readonly bool IsInterface = typeof(T).IsInterface;
        internal static readonly bool IsValueType = typeof(T).IsValueType;
        internal static readonly bool IsDynamic = typeof(T).IsDynamicType();

        // A value of this Go type is of this one C# type, or in a wrapper. An anonymous struct is lifted more than once.
        internal static readonly bool HasOneForm = IsValueType && !IsDynamic || typeof(T).IsGenericType && typeof(T).GetGenericTypeDefinition() is var shape &&
            (shape == typeof(slice<>) || shape == typeof(map<,>) || shape == typeof(array<>) || shape == typeof(channel<>) || shape == typeof(ж<>));
    }

    private static bool TakesOneArgument(ConstructorInfo constructor) => constructor.GetParameters().Length == 1;

    // Wraps the box a constraint proxy T is over (`plainжnamerᴾ`, go2cs-gen's ConstraintProxyImplTemplate) in a T; null where
    // T is no proxy. The proxy is the only adapter class a type argument names, and its constructor takes the box. Its package
    // registers it for trimming; where one built before that lost the constructor, the assertion panics by name: a miss would
    // be a wrong answer.
    private static class ConstraintProxy<[DynamicallyAccessedMembers(DynamicallyAccessedMemberTypes.PublicConstructors)] T>
    {
        internal delegate bool Wrapper(object target, out T value);

        internal static readonly Wrapper? Wrap = Find();

        private static Wrapper? Find()
        {
            if (typeof(T).IsInterface || typeof(T).IsValueType || !typeof(IжAdapter).IsAssignableFrom(typeof(T)))
                return null;

            ConstructorInfo? constructor = typeof(T).GetConstructors().FirstOrDefault(TakesOneArgument);

            if (constructor is null)
                return static (object _, out T _) => throw panic(
                    $"go2cs: cannot assert to {typeof(T)}, the class that stands for a pointer type argument: its constructor was " +
                    "removed by trimming. Convert the package that declares it with the current go2cs, or publish with TrimMode=partial");

            Type boxType = constructor.GetParameters()[0].ParameterType;

            return (object target, out T value) =>
            {
                bool matches = boxType.IsInstanceOfType(target);
                value = matches ? (T)constructor.Invoke([target]) : default!;
                return matches;
            };
        }
    }

    // Go's itab cache, projected per closed interface: ONE entry per (dynamic type, interface),
    // whichever tier produced it — a registered nominal adapter factory, a runtime duck-typing shell
    // factory, or null for a decided MISS. It replaces consulting the nominal (Type, Type) registry
    // and a separate per-interface shell memo in sequence on every assert, which cost two dictionary
    // lookups (the first of which could never hit for a shell-resolved pair) and three GetType()
    // calls. AdapterRegistry remains the authoritative durable record — every decision is FORMED
    // there and only projected here.
    private static class Itab<TInterface>
    {
        // Dynamic type + resolver + the registration epoch they were decided under, published as ONE
        // immutable object. Two separate static fields could be observed TORN across threads — type
        // A paired with resolver B would silently construct the WRONG implementation — and carrying
        // the epoch inside the entry lets a late registration invalidate every entry at once with no
        // clearing step that could race a concurrent fill (a stale entry is simply never matched,
        // and is overwritten the next time its pair is formed).
        private sealed class Entry(int epoch, Type type, Func<object, object>? resolve)
        {
            internal readonly int Epoch = epoch;
            internal readonly Type Type = type;
            internal readonly Func<object, object>? Resolve = resolve;
        }

        private static readonly ConcurrentDictionary<Type, Entry> s_entries = [];

        // Monomorphic slot in front of the dictionary: an assert site is overwhelmingly single-typed,
        // the same locality assumption Go's compiler-emitted per-site type checks rely on. A hit is a
        // static field read, an int compare and a reference compare; a miss costs one extra reference
        // compare before the dictionary.
        private static Entry? s_last;

        public static bool TryGetResolver(Type dynamicType, int epoch, out Func<object, object>? resolve)
        {
            Entry? last = Volatile.Read(ref s_last);

            if (last is not null && last.Epoch == epoch && ReferenceEquals(last.Type, dynamicType))
            {
                resolve = last.Resolve;
                return true;
            }

            if (s_entries.TryGetValue(dynamicType, out Entry? entry) && entry.Epoch == epoch)
            {
                Volatile.Write(ref s_last, entry);
                resolve = entry.Resolve;
                return true;
            }

            resolve = null;
            return false;
        }

        public static void Record(Type dynamicType, int epoch, Func<object, object>? resolve)
        {
            Entry entry = new(epoch, dynamicType, resolve);
            s_entries[dynamicType] = entry;
            Volatile.Write(ref s_last, entry);
        }
    }

    // Open generic definition of TryTypeAssert<T>, resolved once for the runtime-Type-driven
    // overload below (the two TryTypeAssert members are disambiguated by generic arity).
    private static readonly MethodInfo s_tryTypeAssertDefinition = typeof(builtin)
        .GetMethods(BindingFlags.NonPublic | BindingFlags.Static)
        .Single(static method => method.Name == nameof(TryTypeAssert) && method.IsGenericMethodDefinition);

    private static readonly ConcurrentDictionary<Type, MethodInfo> s_tryTypeAssertByType = new();

    /// <summary>
    /// Non-generic type assertion of <paramref name="target"/> to a runtime-only interface
    /// <paramref name="type"/>, with the full duck-typed machinery of the generic form.
    /// </summary>
    /// <param name="target">Source value to type assert.</param>
    /// <param name="type">Target interface type, known only at run time.</param>
    /// <param name="value">Asserted value implementing <paramref name="type"/>, if successful.</param>
    /// <returns><c>true</c> if the assertion succeeded; otherwise, <c>false</c>.</returns>
    /// <remarks>
    /// The reflection bridge's <c>Value.Set</c> into an interface-typed destination only knows the
    /// destination interface as a <see cref="Type"/> — this routes it through the same assert
    /// machinery emitted <c>_&lt;T&gt;</c> sites use, so reflection and direct asserts can never
    /// disagree about a method set. See docs/phase4/DESIGN-reflection-bridge.md.
    /// </remarks>
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2060", Justification = GoTypeRegistry.RegisteredGenericJustification)]
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = global::go.GoTypeRegistry.AotReferenceTypeJustification)]
    public static bool TryTypeAssert(object? target, Type type, [NotNullWhen(true)] out object? value)
    {
        MethodInfo closedAssert = s_tryTypeAssertByType.GetOrAdd(type, static assertedType =>
            s_tryTypeAssertDefinition.MakeGenericMethod(assertedType));

        object?[] args = [target, null];
        bool matched = (bool)closedAssert.Invoke(null, BindingFlags.DoNotWrapExceptions, null, args, null)!;

        value = matched ? args[1] : null;
        return matched && value is not null;
    }

    /// <summary>
    /// Attempts type assert of <paramref name="target"/> object as type <typeparamref name="T"/>.
    /// </summary>
    /// <typeparam name="T">Desired type for <paramref name="target"/>.</typeparam>
    /// <param name="target">Source value to type assert.</param>
    /// <param name="_">Overload discriminator for different return type, <see cref="ꟷ"/>.</param>
    /// <returns>Tuple of <paramref name="target"/> value cast as <typeparamref name="T"/> and success boolean.</returns>
    [OverloadResolutionPriority(1), EditorBrowsable(EditorBrowsableState.Never)]
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static (T?, bool) _<[DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] T>(this object target, bool _, StatedType __ = default)
    {
        if (ExactHit(target, out T hit))
            return (hit, true);

        return TryTypeAssert(NamedTypeValue.Stated<T>(target), out T? value) ? (value, true) : (GoZeroUnchecked<T>(), false);
    }

    /// <summary>
    /// Attempts type assert of <paramref name="target"/> object as type <typeparamref name="T"/>.
    /// </summary>
    /// <typeparam name="T">Desired type for <paramref name="target"/>.</typeparam>
    /// <param name="target">Source value to type assert.</param>
    /// <param name="value">Value cast as <typeparamref name="T"/>, if successful; otherwise <c>default</c>.</param>
    /// <returns><c>true</c> if type assertion was successful; otherwise, <c>false</c>.</returns>
    [OverloadResolutionPriority(1), EditorBrowsable(EditorBrowsableState.Never)]
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static bool _<[DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] T>(this object target, out T? value, StatedType _ = default)
    {
        if (ExactHit(target, out value) || TryTypeAssert(NamedTypeValue.Stated<T>(target), out value))
            return true;

        value = GoZeroUnchecked<T>();
        return false;
    }

    /// <summary>
    /// Gets common Go type for given <paramref name="target"/>.
    /// </summary>
    /// <param name="target">Target value.</param>
    /// <returns>Common Go type for given <paramref name="target"/>.</returns>
    /// <remarks>
    /// This is the type-switch operand (<c>switch v.(type)</c> emits <c>switch (v.type())</c>):
    /// the value it returns is what the emitted C# <c>case</c> patterns match against, so it must
    /// surface the Go DYNAMIC value, not the C#-only wrapper classes the runtime uses to carry it.
    /// </remarks>
    public static object type(this object target) => SwitchValue(target);

    private static object SwitchValue(object target)
    {
        // The commonest values are no adapter, and an exact type is one compare to test. The probe below
        // looks through every interface of such a value before it says no, and nint and @string have many.
        if (target is nint or @string)
            return target;

        // Both adapter tiers below are gated on ONE IGoAdapter probe: an ordinary Go value is
        // neither kind, and settling that with a single failing interface test rather than one per
        // kind is what keeps a type switch off the ~3 ns-per-probe cost (see IGoAdapter).
        if (target is IGoAdapter)
        {
            // The commonest adapter first: a pointer's, as nearly every error is one.
            if (target is IжAdapter { Box: { } box })
                return box;

            // Go interface-to-interface assignment preserves the original dynamic value — unwrap the
            // generated interface adapters so case patterns see that value (mirrors the type-assert
            // machinery in _<T>).
            while (target is IInterfaceAdapter { Value: not null } interfaceAdapter)
                target = interfaceAdapter.Value;

            // An interface value created from a Go POINTER (`var s Iface = &t`) is a generated
            // IжAdapter wrapping the receiver box — its Go dynamic type is the pointer itself,
            // so a `case *T:` label (emitted `case ж<T> t:`) must match the box. One created from
            // a VALUE this assembly cannot partial is a generated IValueAdapter wrapping a copy,
            // whose Go dynamic type is the struct — so `case color.NRGBA:` must match that copy.
            // A nil *T held in an interface unwraps to the shared ж<T>.NilBox, which the adapter's ctor
            // puts in place of a null box: `case *T:` matches it with a nil t, as in Go (TypeSwitchNilPointer),
            // and `case null:` (Go `case nil:`) does not, since such an interface value is NOT nil.
            target = UnwrapAdapter(target);
        }

        // Infer common go type as needed
        return target is string str ? new @string(str) : target;
    }

    /// <summary>
    /// The operand of a type switch in code converted now, <see cref="type(object)"/> with the Go type that is stated beside a value
    /// (<see cref="DeclaredType"/>): <c>case slice&lt;channel&lt;nint&gt;&gt;</c> is <c>[]chan int</c> alone, and no <c>[]&lt;-chan int</c>.
    /// </summary>
    /// <param name="target">Target value.</param>
    /// <param name="_">Stands for code that a go2cs that states its types converted.</param>
    [OverloadResolutionPriority(1), EditorBrowsable(EditorBrowsableState.Never)]
    public static object type(this object target, StatedType _ = default)
    {
        object operand = SwitchValue(target);

        return GoReflect.CarriersInUse ? NamedTypeValue.SwitchOperand(operand) : operand;
    }

    /// <summary>
    /// Gets the Go DYNAMIC VALUE a generated interface-implementation adapter stands in for: the
    /// receiver box of a POINTER-sourced adapter, or the wrapped copy of a VALUE-sourced one.
    /// </summary>
    /// <remarks>
    /// Returns <paramref name="target"/> unchanged when it carries neither — an adapter holding a
    /// nil <c>*T</c> keeps the adapter view, since no dispatchable receiver exists to stand in for
    /// it. Callers gate this behind one <see cref="IGoAdapter"/> probe, so an ordinary Go value
    /// never reaches it (see <see cref="IGoAdapter"/> for why that gate matters).
    /// </remarks>
    private static object UnwrapAdapter(object target)
    {
        return target switch
        {
            IжAdapter { Box: not null } pointerAdapter => pointerAdapter.Box,
            IValueAdapter { Value: not null } valueAdapter => valueAdapter.Value,
            _ => target
        };
    }

    // ** Conversion Functions **

    /// <summary>
    /// Converts C# <paramref name="source"/> array to Go <see cref="go.slice{T}"/>.
    /// </summary>
    /// <typeparam name="T">Type of array.</typeparam>
    /// <param name="source">C# source array.</param>
    /// <returns>Go <see cref="go.slice{T}"/> wrapper for C# <paramref name="source"/> array.</returns>
    /// <remarks>
    /// <para>
    /// This is also the overload a Go slice literal binds: the converter writes <c>[]int{1, 2, 3}</c> as
    /// <c>slice&lt;nint&gt;([1, 2, 3])</c>, and the collection expression becomes the fresh array this wraps, so the
    /// slice is never nil, has <c>len == cap</c>, and shares no elements with another evaluation. The array is the
    /// compiler's own <c>new T[]{…}</c>, not charged to <see cref="AllocationCounter"/>, as the earlier
    /// <c>new T[]{…}.slice()</c> form's was not; an empty literal is the shared zero-length array, empty and not nil.
    /// </para>
    /// <para>
    /// The priority is what binds a collection expression here: C# prefers <see cref="ReadOnlySpan{T}"/> to an
    /// array for one, and a span target lowers to an inline stack buffer whose element stores the optimizing JIT
    /// maps to no IL offset of their own, so a call inside an element lost its own Go line (runtime.Caller; seat
    /// #54). An array target lowers to <c>newarr</c> and one <c>stelem</c> per element, which keeps them. Priority
    /// only orders this type's overloads, and every other argument that converts to <c>T[]</c> already bound this
    /// one, so no other call moves.
    /// </para>
    /// </remarks>
    [OverloadResolutionPriority(1)]
    public static slice<T> slice<T>(T[] source)
    {
        return source;
    }

    /// <summary>
    /// Converts a C# read-only <paramref name="source"/> span to a Go <see cref="go.slice{T}"/> over a
    /// detached copy of its elements.
    /// </summary>
    /// <typeparam name="T">Element type.</typeparam>
    /// <param name="source">C# source span — most importantly a <c>"…"u8</c> literal (a zero-allocation
    /// static ROM <see cref="ReadOnlySpan{T}"/>).</param>
    /// <returns>Go <see cref="go.slice{T}"/> holding a copy of <paramref name="source"/>.</returns>
    /// <remarks>
    /// This is the emission for a <c>[]byte("…")</c> conversion of a plain-text string literal: the
    /// <c>u8</c> ROM span feeds the slice directly (<c>slice&lt;byte&gt;("…"u8)</c>), skipping the
    /// intermediate heap <see cref="@string"/> the older <c>slice&lt;byte&gt;((@string)"…")</c> form
    /// allocated. Not ambiguous with the <c>T[]</c> overload above: a <c>u8</c> literal is a span (exact
    /// match here), an <see cref="@string"/> converts to <c>byte[]</c> (exact match there) but not to a
    /// span, and a <c>byte[]</c> binds the array overload.
    /// </remarks>
    public static slice<T> slice<T>(ReadOnlySpan<T> source)
    {
        return new slice<T>(source);
    }

    /// <summary>
    /// Converts C# <paramref name="source"/> array to a Go <see cref="go.array{T}"/> over it.
    /// </summary>
    /// <typeparam name="T">Element type.</typeparam>
    /// <param name="source">C# source array, which the result keeps as its backing.</param>
    /// <returns>Go <see cref="go.array{T}"/> over <paramref name="source"/>.</returns>
    /// <remarks>
    /// This is the overload a Go array literal binds: the converter writes <c>[3]int{1, 2, 3}</c> as
    /// <c>array&lt;nint&gt;([1, 2, 3])</c>, the array form of <c>slice&lt;nint&gt;([1, 2, 3])</c>. The collection
    /// expression becomes the fresh <c>T[]</c> this wraps, so no two evaluations share elements, and the target is an
    /// array rather than a span for the reason the <c>slice</c> overload gives: a call inside an element keeps its own
    /// Go line. It builds the same value as the earlier <c>new T[]{…}.array()</c> form, which stays for the shapes
    /// the converter does not write this way (a named array type's constructor, a keyed or sparse literal, an array
    /// of arrays, an element whose zero value must be constructed).
    /// </remarks>
    public static array<T> array<T>(T[] source)
    {
        return new array<T>(source);
    }

    /// <summary>
    /// Converts C# <paramref name="source"/> array to a Go <see cref="go.array{T}"/> of
    /// <paramref name="length"/> elements, zero-filled past the elements <paramref name="source"/> holds.
    /// </summary>
    /// <typeparam name="T">Element type.</typeparam>
    /// <param name="length">The Go array type's declared length.</param>
    /// <param name="source">The elements the literal writes, fewer than <paramref name="length"/>.</param>
    /// <returns>Go <see cref="go.array{T}"/> of <paramref name="length"/> elements.</returns>
    /// <remarks>
    /// This is the overload a SHORT Go array literal binds: <c>[8]byte{1, 2}</c> is
    /// <c>array&lt;byte&gt;(8, [1, 2])</c>, 1, 2 and six zeros, as Go zero-fills the rest. It pads as the
    /// <c>.array(length)</c> projection does, and only for an element whose <c>default(T)</c> is the Go zero value;
    /// an element whose zero value must be constructed keeps the projection that takes an element factory.
    /// </remarks>
    [EditorBrowsable(EditorBrowsableState.Never)] public static array<T> array<T>(nint length, T[] source)
    {
        return source.array(checked((int)length));
    }

    /// <summary>
    /// Projects a slice's elements into a widened target type via the supplied conversion.
    /// </summary>
    /// <typeparam name="T">Source element type.</typeparam>
    /// <typeparam name="TWide">Widened target element type, e.g., an interface type.</typeparam>
    /// <param name="source">Source slice.</param>
    /// <param name="conv">Element widening conversion.</param>
    /// <returns>New <see cref="go.slice{T}"/> of <typeparamref name="TWide"/> over the projected elements.</returns>
    /// <remarks>
    /// This is the emission for a Go generic call whose interface-constrained type argument is a
    /// pointer type — <c>walkList(v, n.Names)</c> instantiating <c>walkList[N Node]</c> with
    /// <c>N=*Ident</c>: the C# <c>ж&lt;Ident&gt;</c> box does not implement the interface (its
    /// generated pointer adapter does), so the slice is projected element-wise through the
    /// adapter. Only the slice header is copied; elements alias the original objects through the
    /// shared boxes.
    /// <para>
    /// It is also the emission for a string ↔ byte/rune-slice CONVERSION whose element type is a
    /// DEFINED type — <c>[]Uint8("hello")</c>, <c>string(b)</c> over a <c>[]myByte</c>. There
    /// <c>slice&lt;byte&gt;</c> and <c>slice&lt;myByte&gt;</c> are unrelated generic instantiations
    /// with no conversion between them, so the elements are projected one at a time through the
    /// element wrapper's own operator. "Widen" is the wrong word for the narrowing direction, but
    /// the operation is the same one and a second primitive would only duplicate it; Go's
    /// string↔slice conversion always materializes fresh storage, so the copy is faithful there.
    /// </para>
    /// </remarks>
    public static slice<TWide> widen<T, TWide>(slice<T> source, Func<T, TWide> conv)
    {
        // Preserve the source's nil-vs-empty identity: only a NIL source projects to nil — a
        // non-nil empty slice projects to a non-nil empty (the old zero-length early return
        // manufactured nil from an empty, observable through `== nil` in the instantiated callee).
        if (source == nil)
            return default;

        // A fresh backing either way, so it is charged. For a string <-> defined-byte CONVERSION it is
        // the object Go's own stringtoslicebyte / slicebytetostring allocates; for an adapter
        // PROJECTION Go shares the backing and allocates nothing, so there the count reads one object
        // above Go's, which is real allocation behavior and belongs in the number.
        TWide[] result = AllocationCounter.NewArray<TWide>(source.Length);

        for (int i = 0; i < source.Length; i++)
            result[i] = conv(source[i]);

        return new slice<TWide>(result);
    }

    /// <summary>
    /// Projects a factory delegate through an element conversion, returning a delegate of the widened type.
    /// </summary>
    /// <typeparam name="T">Source result type.</typeparam>
    /// <typeparam name="TWide">Widened result type, e.g., an interface type.</typeparam>
    /// <param name="source">Source factory.</param>
    /// <param name="conv">Result widening conversion.</param>
    /// <returns>A delegate that calls <paramref name="source"/> and widens its result, or <c>null</c> for a nil source.</returns>
    /// <remarks>
    /// The DELEGATE-RESULT twin of the slice overload above, for a Go generic call whose
    /// interface-constrained type parameter is reached as a func RESULT and instantiated with a pointer
    /// type — <c>hmac.New(sha256.New, key)</c> instantiating <c>New[H fips140.Hash](h func() H, …)</c>
    /// with <c>H=*sha256.Digest</c>: the <c>ж&lt;Digest&gt;</c> box does not implement the constraint
    /// (its generated pointer adapter does), so each call of the factory is widened through the adapter
    /// and the type argument becomes the interface itself. One adapter per invocation; the object is
    /// the same shared box, so Go pointer identity is preserved.
    /// </remarks>
    public static Func<TWide> widen<T, TWide>(Func<T> source, Func<T, TWide> conv)
    {
        // A nil func value stays nil: Go's `h == nil` in the callee must answer as it would have.
        if (source is null)
            return default!;

        return () => conv(source());
    }

    /// <summary>
    /// Widens a Go CONSTRUCTOR's delegate — <c>func(A) (T, error)</c> — so its first result carries the
    /// projected interface while the error passes through untouched.
    /// </summary>
    /// <remarks>
    /// <para>
    /// The constructor-idiom twin of the <c>Func&lt;T&gt;</c> overload above. crypto/mlkem's
    /// <c>testRoundTrip[E encapsulationKey, D decapsulationKey[E]]</c> reaches <c>E</c> through
    /// <c>newEncapsulationKey func([]byte) (E, error)</c>, so the delegate position is
    /// <c>Func&lt;slice&lt;byte&gt;, (E, error)&gt;</c> and the niladic overload cannot express it: the
    /// four call sites rendered the box as the type argument and failed CS0311 ×4.
    /// </para>
    /// <para>
    /// ⚠ The error is NOT converted and NOT inspected. A Go constructor returns its error beside the
    /// value and the callee reads both; widening the value must leave the error exactly as the source
    /// produced it, including a non-nil error beside a zero value.
    /// </para>
    /// <para>
    /// ONE shape, for one measured need. A second arity or a third result waits for a row that reaches
    /// it — guessing the shape here would be machinery for a case no corpus row has.
    /// </para>
    /// </remarks>
    /// <summary>
    /// Widens a NILADIC Go constructor's delegate — <c>func() (T, error)</c> — so its first result
    /// carries the projected interface while the error passes through untouched.
    /// </summary>
    /// <remarks>
    /// <para>
    /// The second half of crypto/mlkem's shape, and the row needs BOTH: <c>testRoundTrip</c> reaches
    /// <c>D</c> through <c>generateKey func() (D, error)</c> (niladic) and <c>E</c> through
    /// <c>newEncapsulationKey func([]byte) (E, error)</c> (one argument). Emitting only the
    /// one-argument form left the niladic positions as method groups the compiler could not convert —
    /// CS0407 ×8, <c>'(ж&lt;DecapsulationKey1024&gt;, error) GenerateKey1024()' has the wrong return
    /// type</c>.
    /// </para>
    /// <para>
    /// ⚠ Distinguished from the <c>Func&lt;T&gt;</c> overload by its PARAMETER type, not its arity, so
    /// the emission passes the type arguments explicitly and resolution is unambiguous:
    /// <c>Func&lt;T&gt;</c> with <c>T=(X, error)</c> and <c>Func&lt;(T, error)&gt;</c> with
    /// <c>T=X</c> are the same closed type, and only the explicit list separates them.
    /// </para>
    /// </remarks>
    public static Func<(TWide, error)> widenResult<T, TWide>(Func<(T, error)> source, Func<T, TWide> conv)
    {
        // A nil func value stays nil, identically to the other overloads.
        if (source is null)
            return default!;

        return () =>
        {
            (T value, error err) = source();
            return (conv(value), err);
        };
    }

    public static Func<A, (TWide, error)> widen<A, T, TWide>(Func<A, (T, error)> source, Func<T, TWide> conv)
    {
        // A nil func value stays nil, identically to the niladic overload: Go's `h == nil` in the
        // callee must answer as it would have.
        if (source is null)
            return default!;

        return a =>
        {
            (T value, error err) = source(a);
            return (conv(value), err);
        };
    }


    /// <summary>
    /// Converts value to a complex64 imaginary number.
    /// </summary>
    /// <param name="imaginary">Value to convert to imaginary.</param>
    /// <returns>New complex number with specified <paramref name="imaginary"/> part and a zero value real part.</returns>
    /// <remarks>
    /// An extension method so converted code renders a Go imaginary literal in postfix form,
    /// e.g. Go <c>3.5i</c> in a complex64 context emits <c>3.5F.i()</c> — member access cannot
    /// be shadowed by a local named <c>i</c>, unlike a bare <c>i(…)</c> call. The static call
    /// form <c>builtin.i(3.5F)</c> remains valid.
    /// </remarks>
    public static complex64 i(this float imaginary)
    {
        return new complex64(0.0F, imaginary);
    }

    /// <summary>
    /// Converts value to a complex128 imaginary number.
    /// </summary>
    /// <param name="imaginary">Value to convert to imaginary.</param>
    /// <returns>New complex number with specified <paramref name="imaginary"/> part and a zero value real part.</returns>
    /// <remarks>
    /// An extension method so converted code renders a Go imaginary literal in postfix form,
    /// e.g. Go <c>3.5i</c> emits <c>3.5D.i()</c> — member access cannot be shadowed by a local
    /// named <c>i</c>, unlike a bare <c>i(…)</c> call. The static call form
    /// <c>builtin.i(3.5D)</c> remains valid.
    /// </remarks>
    public static complex128 i(this double imaginary)
    {
        return new complex128(0.0D, imaginary);
    }

    /// <summary>
    /// Reinterprets the bits of a sized numeric VALUE as another sized numeric type of the same size: Go's
    /// value pun READ <c>*(*U)(unsafe.Pointer(&amp;x))</c> (math.Float64bits' whole body), which Go compiles
    /// to a register move. The converter emits it only for predeclared sized numerics of equal size and
    /// only for a read, so nothing is boxed and nothing is allocated (docs/phase4, the Float*bits seat).
    /// </summary>
    /// <remarks>
    /// A signalling NaN must keep its bits, and an optimizing JIT does not keep them for a CONSTANT: once
    /// bitcast inlines into a caller passing one (Go's <c>math.Float32frombits(0x7f800001)</c>), RyuJIT
    /// constant-folds the cast and holds the float32 result as a double, which QUIETS it (0x7f800001 reads
    /// back 0x7fc00001). That is how validation rows run (Release, tiered compilation off), and it turned
    /// reflect's TestConvertNaNs, TestSignalingNaNArgument and TestSignalingNaNReturn red. A NaN result
    /// is therefore re-cast through <see cref="bitcastNoFold{TSrc, TDst}"/>, which the JIT cannot inline
    /// and so cannot fold. The typeof tests are JIT-time constants per instantiation: a non-float target
    /// compiles to the bare cast, and a float target's common path pays one self-compare, ordered so a
    /// non-NaN result returns first (testing for the NaN first measured slower in a consuming loop). The
    /// float64 arm is not red on x64 net10, where the JIT's double constant keeps its bits; it holds the
    /// same guarantee for the other width. Unsafe.As, an explicit-layout union, BitConverter and a
    /// Vector128 scalar all fold or quiet the same way (measured 2026-09-26, net10 x64); GolibTests
    /// ValuePunBitcastTests holds the constant arms.
    /// </remarks>
    [MethodImpl(MethodImplOptions.AggressiveInlining)]
    public static TDst bitcast<TSrc, TDst>(TSrc value) where TSrc : unmanaged where TDst : unmanaged
    {
        TDst result = Unsafe.BitCast<TSrc, TDst>(value);

        if (typeof(TDst) == typeof(float))
        {
            if (!float.IsNaN(Unsafe.BitCast<TDst, float>(result)))
                return result;

            return bitcastNoFold<TSrc, TDst>(value);
        }

        if (typeof(TDst) == typeof(double))
        {
            if (!double.IsNaN(Unsafe.BitCast<TDst, double>(result)))
                return result;

            return bitcastNoFold<TSrc, TDst>(value);
        }

        return result;
    }

    // bitcast's NaN path: the same cast, out of line, so its argument is never a constant the JIT folds.
    [MethodImpl(MethodImplOptions.NoInlining)]
    private static TDst bitcastNoFold<TSrc, TDst>(TSrc value) where TSrc : unmanaged where TDst : unmanaged
    {
        return Unsafe.BitCast<TSrc, TDst>(value);
    }

    /// <summary>
    /// Creates a TRANSIENT Go string that ALIASES <paramref name="source"/>'s backing bytes without
    /// copying — the go2cs form of the Go compiler's <c>m[string(b)]</c> map-lookup special case
    /// (<c>runtime.slicebytetostringtmp</c>), where the conversion's result provably does not outlive
    /// the expression, so no copy is needed. Zero allocation, matching Go's cost model for the idiom.
    /// </summary>
    /// <param name="source">Byte slice whose backing the transient string aliases.</param>
    /// <returns>A <see cref="go.@string"/> WINDOW over <paramref name="source"/>'s live storage.</returns>
    /// <remarks>
    /// ⚠ The result shares MUTABLE storage with <paramref name="source"/> — @string's immutability
    /// holds only because the value is consumed before the slice can next be written. The converter
    /// emits this solely where Go's compiler applies the same optimization (a map-index READ key,
    /// which is hashed and compared but never retained); every path where the string ESCAPES — a
    /// return, a store, a map WRITE key — keeps the copying conversion. Do not use from hand-written
    /// code unless the value dies within the consuming expression.
    /// </remarks>
    public static @string tmpstring(in slice<byte> source)
    {
        return go.@string.TransientAliasOf(source);
    }

    /// <summary>
    /// Compares two objects for equality.
    /// </summary>
    /// <param name="left">Left object.</param>
    /// <param name="right">Right object.</param>
    /// <returns><c>true</c> if both objects are equal; otherwise, <c>false</c>.</returns>
    /// <remarks>
    /// When both objects being compared are interface references, this method will match Go's behavior for comparing
    /// interfaces , i.e., two interface values are considered equal if they have identical dynamic types and equal
    /// dynamic values or if both have value nil. Since the type being referenced by the interface is not known at
    /// compile time, this method uses reflection to get the equality operator for the type and calls it if available.
    /// If the equality operator is not found, the default <see cref="object.Equals(object, object)"/> method is used.
    /// </remarks>
    /// <summary>
    /// Fast-path generic equality for same-typed operands — the form emitted inside generic
    /// bodies (a `comparable`-constrained Go type parameter erases to no C# constraint, and
    /// `==` on it routes here). For a VALUE-type <typeparamref name="T"/> the JIT specializes
    /// this method per type and devirtualizes <see cref="EqualityComparer{T}.Default"/> to the
    /// type's own <see cref="IEquatable{T}"/> implementation — operator-comparable speed with
    /// no reflection or boxing (golib wrappers emit `operator ==` and `Equals` as consistent
    /// pairs, so semantics match the reflective path). Reference and interface type arguments
    /// delegate to the reflective overload below, preserving its typed-null and runtime-type
    /// semantics; C# prefers the non-generic overload for plain `object` operands, so the
    /// delegation cannot recurse.
    /// </summary>
    /// <returns><c>true</c> if operands are equal; otherwise, <c>false</c>.</returns>
    public static bool AreEqual<T>(T? left, T? right)
    {
        // Go's `==` on floating-point follows IEEE-754: NaN compares unequal to everything,
        // itself included. EqualityComparer instead routes through the type's Equals, which
        // reports NaN equal to NaN (double/float bitwise-style Equals; complex componentwise
        // Equals) — that inverted every generic NaN probe of the `x != x` form (cmp.isNaN,
        // the basis of slices.Sort's NaN-first ordering). The typeof guards are JIT-time
        // constants per value-type instantiation, so each branch compiles to the bare
        // operator compare with the box-cast elided.
        if (typeof(T) == typeof(double))
            return (double)(object)left! == (double)(object)right!;

        if (typeof(T) == typeof(float))
            return (float)(object)left! == (float)(object)right!;

        if (typeof(T) == typeof(complex128))
            return (complex128)(object)left! == (complex128)(object)right!;

        if (typeof(T) == typeof(complex64))
            return (complex64)(object)left! == (complex64)(object)right!;

        // A Go pointer type argument: the nil literal's NilBox and a zero's null are ONE nil (PointerNilIdentity),
        // as ж's own `==` has them. The object overload below must keep them apart, since there they are interface
        // values: a typed nil in an interface is not the nil interface.
        if (PointerNilIdentity<T>.IsPointerType)
        {
            bool leftNil = PointerNilIdentity<T>.IsNil(left), rightNil = PointerNilIdentity<T>.IsNil(right);

            if (leftNil || rightNil)
                return leftNil && rightNil;

            // Two non-nil pointers: the pointer type's own identity rule answers, the one its `==` uses -- ж<T>'s
            // per-kind Equals, or a named pointer's Equals over its box. The object overload below answered the same
            // for a same-kind pair after six adapter probes, two GetType calls and a dictionary read, about 90 ns a
            // compare on the hit path of slices.Contains over []*T (TypeScript's AppendIfUnique). It also matched
            // the two operands by box CLASS, so two kinds naming one address (a native element box and a NativeBox,
            // or two zerobase pointers) were unequal through generic == while equal through ж's ==; Go has one ==.
            return EqualityComparer<T>.Default.Equals(left!, right!);
        }

        if (DefinedEquality.Applies<T>())
            return DefinedEquality.Equal(left!, right!);

        return default(T) is null ?
            AreEqual(left, (object?)right) :
            EqualityComparer<T>.Default.Equals(left!, right!);
    }

    /// <summary>
    /// Compares an interface value with a Go pointer, as Go does: the pointer is converted to an interface first.
    /// </summary>
    /// <param name="left">Interface value.</param>
    /// <param name="right">Pointer.</param>
    /// <returns><c>true</c> if <paramref name="left"/> holds this pointer; otherwise, <c>false</c>.</returns>
    /// <remarks>
    /// A nil pointer in an interface is not the nil interface, so <c>i == p</c> is false for a nil <c>i</c> and a nil
    /// <c>p</c>, and true where <c>i</c> holds a nil pointer of the same type. As a bare <c>null</c> the pointer
    /// has lost its type and the object overload answers both the wrong way around.
    /// </remarks>
    public static bool AreEqual<T>(object? left, ж<T>? right)
    {
        // Pointers of two types are never equal, nil or not. A box of another type needs none of the overload's probes.
        // A value is no box: the first test spares it the search of its interfaces.
        if (left is not ValueType)
        {
            if (left is IжAdapter adapter)
                left = adapter.Box;

            if (left is null || left is not ж<T> && left is IPointerBoxType)
                return false;
        }

        return AreEqual(left, (object)right.OrTypedNil());
    }

    /// <inheritdoc cref="AreEqual{T}(object?, ж{T}?)"/>
    public static bool AreEqual<T>(ж<T>? left, object? right)
    {
        return AreEqual(right, left);
    }

    /// <summary>
    /// Compares two Go pointers: of one type as pointers, of two types as the interfaces that hold them.
    /// </summary>
    /// <param name="left">Left pointer.</param>
    /// <param name="right">Right pointer.</param>
    /// <returns><c>true</c> if both are one pointer; otherwise, <c>false</c>.</returns>
    /// <remarks>
    /// Go code never needs it. Without it C# code that compares pointers of two types is ambiguous between the two
    /// overloads above.
    /// </remarks>
    public static bool AreEqual<TLeft, TRight>(ж<TLeft>? left, ж<TRight>? right)
    {
        return typeof(TLeft) == typeof(TRight) ?
            AreEqual<ж<TLeft>>(left, (ж<TLeft>?)(object?)right) :
            AreEqual((object)left.OrTypedNil(), (object)right.OrTypedNil());
    }

    /// <summary>
    /// Compares an interface value with a string literal, as <c>case "get":</c> does in a switch over an interface.
    /// </summary>
    /// <param name="left">The interface value.</param>
    /// <param name="right">The literal's bytes.</param>
    /// <returns><c>true</c> if <paramref name="left"/> holds a Go <c>string</c> of these bytes; otherwise, <c>false</c>.</returns>
    /// <remarks>
    /// A string or another plain value is answered here, and nothing is allocated for the literal. What may only carry the value,
    /// which is a class, takes the whole comparison. The priority leaves every other argument to the overloads below: a
    /// <c>default</c>, which is how <c>case nil:</c> is written, and an array of bytes convert to both.
    /// </remarks>
    [OverloadResolutionPriority(-1)]
    [EditorBrowsable(EditorBrowsableState.Never)] public static bool AreEqual(object? left, ReadOnlySpan<byte> right)
    {
        if (left is @string text)
            return text == right;

        return left is not (null or ValueType or IPointerStorageKind) && AreEqual(left, (object)new @string(right));
    }

    public static bool AreEqual(object? left, object? right)
    {
        // An interface created from an interface is a generated IInterfaceAdapter wrapping
        // the original interface value; Go compares such interfaces by instance value.
        // Unwrap both sides so the comparison below sees the root values.
        while (left is IInterfaceAdapter leftInterfaceAdapter)
            left = interfaceAdapterValue(leftInterfaceAdapter);

        while (right is IInterfaceAdapter rightInterfaceAdapter)
            right = interfaceAdapterValue(rightInterfaceAdapter);

        // An interface value created from a Go POINTER is a generated IжAdapter wrapping the
        // receiver box; Go compares such interfaces (against each other, or against a raw
        // pointer) by POINTER IDENTITY. Unwrap both sides so the comparison below sees the
        // boxes themselves (ж<T>.Equals is identity-based).
        if (left is IжAdapter leftAdapter)
        {
            // Two reflect.Types of one C# type can be equal though they are two pointers (GoReflect.SharedTypes.cs).
            if (GoReflect.CarriersInUse && left is ISharedGoType leftGoType && right is ISharedGoType rightGoType)
                return GoReflect.AreEqualTypes(leftGoType, rightGoType);

            left = leftAdapter.Box;
        }

        if (right is IжAdapter rightAdapter)
            right = rightAdapter.Box;

        // An interface value created from a VALUE this assembly cannot partial is a generated
        // IValueAdapter wrapping a copy; Go compares it by the DYNAMIC TYPE and value it carries.
        // Unwrap both sides BEFORE the type check below — an adapter compared against the raw
        // struct (image/draw's `got != want` over color.NRGBA) is a type MISMATCH as long as one
        // side is still the wrapper class, so it answered false without ever reaching an Equals.
        // Null-guarded, unlike the pointer tier (whose Box is never null — a generated pointer
        // adapter substitutes ж<T>.NilBox): an adapter over a NIL named-func delegate keeps its
        // wrapper view, so `v == nil` stays FALSE for it exactly as in Go, where an interface
        // holding a nil func value is not a nil interface.
        if (left is IValueAdapter { Value: not null } leftValueAdapter)
            left = leftValueAdapter.Value;

        if (right is IValueAdapter { Value: not null } rightValueAdapter)
            right = rightValueAdapter.Value;

        // Check if both are null
        if (left is null && right is null)
            return true;

        // Check if one is null
        if (left is null || right is null)
            return false;

        // Check if both are the same type. A nil func is a typed value inside an interface that reaches here as a
        // carrier, not as its func type (equalityDynamicType), so it meets the same type match and the same
        // comparability gate as any other func value: Go panics comparing two of one func type, nil or not.
        Type leftType = equalityDynamicType(left), rightType = equalityDynamicType(right);

        // Two values whose Go types are stated beside or around them compare by those. One that is stated beside it (DeclaredType) meets
        // one that says nothing as it did before it had a name: that one may come from generic code, or from an earlier package.
        if (GoReflect.CarriersInUse && ((left as NamedTypeValue)?.Type ?? DeclaredType.Find(left)) is { } leftStated &&
            ((right as NamedTypeValue)?.Type ?? DeclaredType.Find(right)) is { } rightStated)
        {
            if (leftStated != rightStated)
                return false;

            left = (left as NamedTypeValue)?.Value ?? left;
            right = (right as NamedTypeValue)?.Value ?? right;
            leftType = equalityDynamicType(left);
            rightType = equalityDynamicType(right);

            if (!isComparableType(leftType))
                throw RuntimeErrorPanic.ComparingUncomparableType(uncomparableTypeName(leftStated, left));
        }

        // A value of a type that reflect built over a defined interface type (NamedTypeValue), against one of the type that
        // stores it, which the program may have declared under either name: the assertion's refusal holds here too.
        if (leftType != rightType && (left as NamedTypeValue ?? right as NamedTypeValue) is { } named)
        {
            object other = ReferenceEquals(named, left) ? right : left;

            return other is not NamedTypeValue && GoReflect.StoredTypeOf(named.Type) == GoReflect.GoDynamicTypeOf(other) ? throw named.Undecided() : false;
        }

        // Two lifts of one anonymous struct type are one Go type (GoReflect.AnonymousStructs.cs), as the assertion has it.
        bool twoLifts = leftType != rightType;

        // An int or a string against anything else is the common mismatch, and never such a pair: it skips the lookup.
        if (twoLifts && (left is nint or @string || right is nint or @string || !leftType.IsValueType || !rightType.IsValueType ||
            !GoReflect.AreIdenticalAnonymousStructs(leftType, rightType)))
            return PointerBoxes.OnePointer(left, right); // one Go pointer type is held by boxes of several classes

        // Go's `==` on two interface values PANICS when their shared dynamic type has no equal
        // algorithm — "runtime error: comparing uncomparable type map[string]int" — and the C#
        // answered quietly instead.
        // Measured against go1.23.12: a map, slice or func held in an interface; a struct or an
        // array that TRANSITIVELY contains one; and a named type whose underlying type is any of
        // those, which panics under its OWN name (`main.myMap`, not `map[string]int`).
        //
        // ORDERING is load-bearing and mirrors the runtime's, which is also what makes this safe
        // against the ~1,300 emitted call sites: both nil legs and the dynamic-type mismatch above
        // answer WITHOUT panicking (`m == nil` is false, `m == someInt` is false — both verified in
        // Go), so this is reached only once Go itself would have run the type's equal algorithm and
        // found none. The converter emits AreEqual only for a comparison Go's own type checker
        // admitted, so a panic raised here is a panic Go raises too.
        if (!isComparableType(leftType))
            throw RuntimeErrorPanic.ComparingUncomparableType(uncomparableTypeName(leftType, left is NamedTypeValue uncomparable ? uncomparable.Value : left));

        if (left is NamedTypeValue leftNamed && right is NamedTypeValue rightNamed)
            return AreEqual(leftNamed.Value, rightNamed.Value);

        if (twoLifts)
            return GoReflect.AnonymousStructsEqual(left, right);

        // THE TYPED PATH. Both sides are one comparable type here, so the type's own `==` decides, called in
        // compiled code: a generated type (go2cs-gen's struct and inherited-type templates) and golib's own
        // comparable types implement IGoEquatable through their `==`, and a boxed BCL primitive compares with
        // its own operator (IEEE for double, float and Complex: NaN is unequal to itself, as in Go). The
        // reflective operator below remained the route for every one of them and cost 85-156 ns and 144 bytes a
        // compare (P2, linux, Release), on the hit path of `err == io.EOF` and of every Errno test in the
        // poller's retry loops; this path allocates nothing and needs no run-time code, so Native AOT has it.
        // Object.Equals is NOT used: a named float's generated Equals is NaN-equal where its `==` is not.
        if (left is IGoEquatable equatable)
            return GoReflect.CarriersInUse && GoReflect.IsTypePointer(left) ? GoReflect.AreEqualTypePointers(left, right) : equatable.GoEquals(right);

        switch (left)
        {
            case int value: return value == (int)right;
            case long value: return value == (long)right;
            case uint value: return value == (uint)right;
            case ulong value: return value == (ulong)right;
            case nint value: return value == (nint)right;
            case nuint value: return value == (nuint)right;
            case short value: return value == (short)right;
            case ushort value: return value == (ushort)right;
            case byte value: return value == (byte)right;
            case sbyte value: return value == (sbyte)right;
            case bool value: return value == (bool)right;
            case char value: return value == (char)right;
            case double value: return value == (double)right;
            case float value: return value == (float)right;
            case System.Numerics.Complex value: return value == (System.Numerics.Complex)right;
            case string value: return string.Equals(value, (string)right, StringComparison.Ordinal);
        }

        // Anything left reaches its operator by reflection, as every comparison did before the typed path; each is
        // counted (EqualityFallbacks), so a type that should have taken the typed path shows up by name.
        EqualityFallbacks.Record(leftType);

        // Get equality "==" operator for type using reflection,
        // lookup is cached for performance.
        // (This already yields Go's IEEE-754 `==` for boxed floating-point values: on .NET 7+
        // the primitives DECLARE op_Equality — the IEqualityOperators implementation — so the
        // lookup finds the real operator and never falls to double/float.Equals, whose NaN
        // self-equality would diverge from Go. Complex128/complex64 likewise declare
        // componentwise-IEEE operators. Guarded by ReverseSortNaNOrder's boxed-`any` NaN leg.)
        MethodInfo? equalityOperator = leftType.GetEqualityOperator();

        // If equality operator is not found, use default object.Equals
        if (equalityOperator is null)
            return left.Equals(right);

        // Call equality operator.
        //
        // DoNotWrapExceptions is load-bearing, not a micro-optimization: this operator is Go's own
        // equality for the type, so a panic raised INSIDE it is a Go panic and must reach the
        // caller as one. A struct with an interface-typed FIELD is the case that proves it — the
        // generated Equals compares such a field back through AreEqual (TypeGenerator routes it
        // there deliberately, since C# `==` on an interface operand is reference identity), so
        // `struct{ V any }` holding a map panics one frame down, INSIDE this invoke. Left wrapped,
        // reflection delivers a TargetInvocationException instead, which recover() does not match
        // (RuntimeErrorPanic.TryAsPanic adopts PanicException, DivideByZeroException and
        // NullReferenceException — not that wrapper), so the panic escaped every `defer func(){
        // recover() }()` and killed the process where Go recovers cleanly. Measured against
        // go1.23.12: `struct{any=map}` recovers there and, before this flag, exited 2 here with an
        // unrecovered traceback through InterpretedInvoke_Method.
        //
        // The flag is preferred over unwrapping the wrapper afterwards because it keeps ONE
        // exception identity end to end — nothing to re-throw, no stack to lose, and the
        // uncomparable panic minted above propagates as itself whether it is raised in this frame
        // or in a nested one.
        return (bool)equalityOperator.Invoke(null, BindingFlags.DoNotWrapExceptions, null, [left, right], null)!;
    }

    // Comparability is a pure function of the managed Type and immutable for the life of the
    // process, so the field walk GoReflect.StructFieldsComparable performs is done ONCE per type
    // and read back from here afterwards. `==` is a hot path — the corpus emits AreEqual on
    // roughly every `err == io.EOF` in the standard library — and an uncached verdict would
    // re-reflect over a converted struct's fields on every comparison. A ConcurrentDictionary
    // probe is a lock-free read for a present key, which is noise beside the reflective
    // operator Invoke this gate sits immediately in front of.
    //
    // Deliberately delegating to GoReflect.IsComparable rather than restating Go's rule: that
    // method is already the comparability signal the reflection bridge populates abi.Type.Equal
    // from (reflect.Type.Comparable and reflectlite's Comparable both read it), so `==` and
    // reflect answering from ONE definition is what keeps them from drifting apart.
    private static readonly ConcurrentDictionary<Type, bool> s_comparableTypes = [];

    private static bool isComparableType(Type type)
    {
        return s_comparableTypes.GetOrAdd(type, static t => GoReflect.IsComparable(t));
    }

    // The managed type standing for an AreEqual operand's Go dynamic type. A nil func inside an interface arrives as a
    // carrier whose own class is not its type: the canonical NilFuncValue (a func boxed into `any`), or a generated
    // value shell still wrapping its null delegate (AreEqual unwraps only a non-null one). Each answers the func type it
    // carries, so two nil funcs of one type, or a nil and a non-nil one, reach the comparability gate and panic as in
    // Go -- before anything can call a shell's Equals over its null value. GoReflect.GoDynamicTypeOf reads the same two
    // carriers but also canonicalizes pointer box classes, which this type match has never done.
    private static Type equalityDynamicType(object value) => value switch
    {
        NilFuncValue nilFunc => nilFunc.Type,
        NamedTypeValue named => named.Type,
        IValueAdapter { Value: null } shell => GoReflect.ValueAdapterWrappedType(shell.GetType()) ?? shell.GetType(),
        _ => value.GetType()
    };

    // The value an interface adapter stands in for. A runtime shell over a nil func (go2cs-gen's generic shell, closed
    // over the delegate type: what asserting a typed nil func to an interface literal builds) holds a null delegate, and
    // unwrapping it to null would turn Go's typed nil func into the nil interface; it answers the canonical NilFuncValue
    // for its delegate type instead, the encoding a nil func has everywhere else in interface space.
    // The rule itself is GoReflect.NilFuncOf's, shared with the type assertion and reflect.
    private static object? interfaceAdapterValue(IInterfaceAdapter adapter)
    {
        return adapter.Value ?? GoReflect.NilFuncOf(adapter);
    }

    // Go names the offending type in the message exactly as `%T` spells it, and for an ARRAY that
    // includes the length — `[1][]int`, never `[][]int`. A managed array<T> does not carry its
    // length in its Type (only the value knows), so the dims come off the live operand through the
    // same recovery reflect's descriptor synthesis uses. Every other kind is spelled by the type
    // alone. GoReflect.GoTypeName is the renderer rather than builtin.GetGoTypeName because the
    // latter's fallback hands back the RAW managed name for a bare container — `go.slice`1[[...]]`
    // where Go says `[]int` — since a slice is neither a pointer box, an adapter, nor nested in a
    // `<pkg>_package` class.
    private static string uncomparableTypeName(Type type, object value)
    {
        return GoReflect.KindOf(type) == GoReflect.Array ?
            GoReflect.GoTypeName(type, GoReflect.ArrayDimsOfValue(value)) :
            GoReflect.GoTypeName(type);
    }

    /// <summary>
    /// Checks if the specified <paramref name="value"/> implements the specified interface <typeparamref name="TInterface"/>.
    /// </summary>
    /// <typeparam name="TInterface">Interface type to check.</typeparam>
    /// <param name="value">Object to check for interface implementation.</param>
    /// <returns><c>true</c> if the specified <paramref name="value"/> implements the specified interface <typeparamref name="TInterface"/>; otherwise, <c>false</c>.</returns>
    public static bool Implements<TInterface>(object? value)
    {
        while (value is IInterfaceAdapter interfaceAdapter)
            value = interfaceAdapter.Value;

        return value switch
        {
            TInterface => true,
            null => false,
            _ => Cache<TInterface>.Implements(value.GetType())
        };
    }

    /// <summary>
    /// Checks whether a value of the managed type <paramref name="valueType"/> implements the interface
    /// <typeparamref name="TInterface"/>, decided on the TYPE alone, through the same cached method-set probe
    /// <see cref="Implements{TInterface}(object?)"/> uses.
    /// </summary>
    /// <remarks>
    /// For a caller that must answer before it has a value to hand over, and must not allocate one to ask:
    /// reflect.TypeAssert[I] over a concrete Value, whose failing assertion Go answers without allocating.
    /// </remarks>
    /// <typeparam name="TInterface">Interface type to check.</typeparam>
    /// <param name="valueType">Managed type of the value.</param>
    /// <returns><c>true</c> if a value of <paramref name="valueType"/> implements <typeparamref name="TInterface"/>; otherwise, <c>false</c>.</returns>
    public static bool TypeImplements<TInterface>(Type? valueType)
    {
        return valueType is not null && (typeof(TInterface).IsAssignableFrom(valueType) || Cache<TInterface>.Implements(valueType) ||
            AdapterRegistry.TryGetAdapterFactory(valueType, typeof(TInterface), out Func<object, object>? factory));
    }

    // Per-interface structural-implementation cache, reached from the `_ =>` arm of Implements above.
    //
    // KEEP — a dead-code scan will flag this and be wrong. The only call site names the type through a
    // type parameter (`Cache<TInterface>.Implements(...)`), so a search for the literal text
    // "Cache<" finds the definition and one use that reads like part of the same declaration.
    // It is live on the structural duck-typing path every dynamic type assert takes, and the
    // AnonInterfaceSignatureAssert behavioral test exercises it by name.
    //
    // Keying on the CLOSED generic type is the optimization: the JIT specializes a distinct static
    // dictionary per interface, so the run-time check is a single value-Type-keyed lookup with no
    // composite-key hashing and no cross-interface contention — where a shared
    // ConcurrentDictionary<(Type, Type), bool> made every interface share one lock-striped table and
    // hash a tuple on each probe. The value-type dimension stays a dictionary because one
    // Implements<TInterface> instantiation is exercised against many runtime types.
    private static class Cache<TInterface>
    {
        private static readonly ConcurrentDictionary<Type, bool> s_results = [];

        // Run-time structural check (Go duck-typing). Encountered for dynamically defined interface types
        // or when a function checks a private library interface internally. Results are cached, but there
        // is an initial cost for lookup creation.
        // Matches each interface method by NAME *and* SIGNATURE (parameter + return types), scoped to the
        // value's actual Go method set — so `interface{ Unwrap() error }` and `interface{ Unwrap() []error }`
        // stay distinct, and a pointer value ж<X> is not matched against the pointer methods of other types.
        // FUTURE: Consider if there's a way to do this at transpile time for increased performance
        public static bool Implements(Type valueType)
        {
            return s_results.GetOrAdd(valueType, static vt => vt.StructurallyImplements(typeof(TInterface)));
        }
    }

    /// <summary>
    /// Gets the common Go type name for the specified <paramref name="value"/>.
    /// </summary>
    /// <param name="value">Value to evaluate.</param>
    /// <returns>Common Go type name for the specified <paramref name="value"/>.</returns>
    public static string GetGoTypeName(object? value)
    {
        return value switch
        {
            // A typed nil func in interface space (the carrier, or a shell or adapter over a null
            // func) names the func type it carries, never the carrier class or "nil".
            _ when GoReflect.NilFuncOf(value) is { } nilFunc => GetGoTypeName(nilFunc.Type),
            NamedTypeValue named => GetGoTypeName(named.Type),
            // A generated pointer-sourced interface adapter stands in for the *T it wraps —
            // Go's dynamic type is the pointer, never the adapter class.
            IжAdapter adapter => GetGoTypeName(adapter.Box),
            // A value-sourced adapter stands in for the struct copy it wraps.
            IValueAdapter adapter => GetGoTypeName(adapter.Value),
            // An interface-to-interface adapter preserves the original dynamic value.
            IInterfaceAdapter adapter => GetGoTypeName(adapter.Value),
            _ => GetGoTypeName(DeclaredType.Find(value) ?? value?.GetType())
        };
    }

    /// <summary>
    /// Gets the common Go type name for the specified <paramref name="type"/>.
    /// </summary>
    /// <param name="type">Target type</param>
    /// <returns>Common Go type name for the specified <paramref name="type"/>.</returns>
    public static string GetGoTypeName(Type? type)
    {
        if (type is null)
            return "nil";

        // Go's %T spelling, as GoReflect.GoTypeName renders it: Go's int is nint (handled below), so a C# int is
        // Go's int32 (rune included) and a C# byte is Go's uint8 (byte included).
        return Type.GetTypeCode(type) switch
        {
            TypeCode.String => "string",
            TypeCode.Char => "rune",
            TypeCode.Boolean => "bool",
            TypeCode.SByte => "int8",
            TypeCode.Int16 => "int16",
            TypeCode.Int32 => "int32",
            TypeCode.Int64 => "int64",
            TypeCode.Byte => "uint8",
            TypeCode.UInt16 => "uint16",
            TypeCode.UInt32 => "uint32",
            TypeCode.UInt64 => "uint64",
            TypeCode.Single => "float32",
            TypeCode.Double => "float64",
            _ => handleDefault()
        };

        string handleDefault()
        {
            string typeName = type.FullName ?? type.Name;

            switch (typeName)
            {
                case "go.string": return "string";
                case "System.IntPtr": return "int";
                // uintptr is a distinct struct (go.uintptr); a bare System.UIntPtr is Go's uint
                case "System.UIntPtr": return "uint";
                case "go.uintptr": return "uintptr";
                case "System.Numerics.Complex": return "complex128";
                case "go.complex64": return "complex64";
            }

            if (type == typeof(object))
                return "interface {}";

            // A pointer box renders as Go's *T, a generated interface adapter as the Go dynamic
            // type it stands in for, and a converted named type package-qualifies (main.Point) —
            // GoReflect.GoTypeName covers all three; everything else keeps the raw managed name.
            // Fix W with the M exemption: the box test walks the base chain; @unsafe.Pointer keeps
            // its raw-managed-name route here, exactly as today.
            if (!typeof(IUnsafePointer).IsAssignableFrom(type) && GoReflect.TryBoxPointee(type, out Type? _0) ||
                GoReflect.TryAdapterWrappedType(type, out Type? _1, out bool _2) ||
                type.DeclaringType?.Name.EndsWith(PackageSuffix, StringComparison.Ordinal) == true)
            {
                return GoReflect.GoTypeName(type);
            }

            return typeName;
        }
    }

    /// <summary>
    /// Gets the common Go type name for the specified type <typeparamref name="T"/>.
    /// </summary>
    /// <typeparam name="T">Target type.</typeparam>
    /// <returns>Common Go type name for the specified type <typeparamref name="T"/>.</returns>
    public static string GetGoTypeName<T>()
    {
        return GetGoTypeName(typeof(T));
    }

    // Materializes a stack string (sstring) as a heap string (@string) — used at an escape boundary
    // where a converted value must live on the heap (a field, an interface, a return). The implicit
    // sstring-to-@string conversion does the same; str(...) is the explicit form the converter emits
    // where an inferred target slot cannot trigger the implicit conversion on its own.
    public static @string str(sstring value) => value;

    /// <summary>
    /// Converts a span of UTF-8 bytes to a heap allocated <see cref="@string"/>.
    /// </summary>
    /// <param name="value">UTF-8 bytes.</param>
    /// <returns>Heap allocated string.</returns>
    public static @string str(ReadOnlySpan<byte> value) => (@string)value;

    /// <summary>
    /// Type asserts <paramref name="target"/>, whose Go static type is the interface <typeparamref name="TSource"/>, as
    /// type <typeparamref name="T"/>; a failure panics with that source type in the text, as Go's does.
    /// </summary>
    /// <typeparam name="TSource">Static interface type of <paramref name="target"/>.</typeparam>
    /// <typeparam name="T">Desired type for <paramref name="target"/>.</typeparam>
    /// <param name="target">Source value to type assert.</param>
    /// <returns><paramref name="target"/> value cast as <typeparamref name="T"/>, if successful.</returns>
    /// <remarks>
    /// The plain <c>_&lt;T&gt;(this object)</c> form cannot see the static type, so it names the source "interface {}";
    /// Go prints "io.Reader is *os.File, not *bytes.Buffer". A generated overload on each interface, and golib's own for
    /// <c>error</c>, supply the source here, leaving the call site as <c>x._&lt;T&gt;()</c>.
    /// </remarks>
    [OverloadResolutionPriority(1), EditorBrowsable(EditorBrowsableState.Never)]
    public static T _<TSource, [DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] T>(this TSource target, StatedType _ = default)
    {
        if (ExactHit((object?)target, out T hit))
            return hit;

        object? operand = NamedTypeValue.Stated<T>(target);

        if (TryTypeAssert(operand, out T value))
            return value;

        throw RuntimeErrorPanic.TypeAssertion(typeof(TSource), operand, typeof(T));
    }
}
