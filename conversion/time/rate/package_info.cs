// go2cs code converter defines `global using` statements here for imported type
// aliases as package references are encountered via `import' statements. Exported
// type aliases that need a `global using` declaration will be loaded from the
// referenced package by parsing its 'package_info.cs' source file and reading its
// defined `GoTypeAlias` attributes.

// Package name separator "dot" used in imported type aliases is extended Unicode
// character '\uA4F8' which is a valid character in a C# identifier name. This is
// used to simulate Go's package level type aliases since C# does not yet support
// importing type aliases at a namespace level.

// <ImportedTypeAliases>
using context = go.context_package;
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static go.golang.org.x.time.rate_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// For encountered type alias declarations, e.g., `type Table = map[string]int`,
// go2cs code converter will generate a `global using` statement for the alias in
// the converted source, e.g.: `global using Table = go.map<go.@string, nint>;`.
// Although scope of `global using` is available to all files in the project, all
// converted Go code for the project targets the same package, so `global using`
// statements will effectively have package level scope.

// Additionally, `GoTypeAlias` attributes will be generated here for exported type
// aliases. This allows the type alias to be imported and used from other packages
// when referenced.

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Limiter))]
[assembly: GoFieldAccess(typeof(time_package.Timer))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("golang.org/x/time@v0.15.0/rate/rate.go", "rate.cs", "ABIygoKUAAtQooKCrqKCgqiigoKCqIKqggAGEIKsggAKIoKoggAEFIKClIKClKiCrKKCpoKUgqyigpaEgoKWgoKCkoKmloIAAiaCgqiCroaCgraoooKCgpSClqTIgoKWgoKWgoKUgoKCtqiCyoKsooKUlIKCgpaCqKKClJSCgoKaooKUggAHEJaWgoKolsqCgpaCgqaugoKCqIKCgoKUqoKCppaCpqqCgpQ=", "244-247:1;246-246:1.1", "", "", "204:17")]
[assembly: GoPositionMap("golang.org/x/time@v0.15.0/rate/sometimes.go", "sometimes.cs", "ABRwooKCiIKCpoI=", "", "", "26=Since/1/1/3")]
// </GoSourcePositionMaps>

namespace go.golang.org.x.time;

using static go.golang.org.x.time.rate_package;
using context = go.context_package;
using time = go.time_package;

[GoPackage("rate", ImportPath = "golang.org/x/time/rate")]
public static partial class rate_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial struct Limit {}
    [GoBoxViews] public partial struct Limiter {}
    public partial struct Reservation {}
    public partial struct Sometimes {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(rate_package.Limit)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class rateᴛLimit;
[GoMethodHost(typeof(rate_package.Limiter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class rateᴛLimiter;
[GoMethodHost(typeof(rate_package.Reservation)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class rateᴛReservation;
[GoMethodHost(typeof(rate_package.Sometimes)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class rateᴛSometimes;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class rateᴛLimit {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static time.Duration durationFromTokens(this Limit limit, float64 tokens) => rate_package.durationFromTokens⁔(limit, tokens);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static float64 tokensFromDuration(this Limit limit, time.Duration d) => rate_package.tokensFromDuration⁔(limit, d);
}
partial class rateᴛLimiter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Limit Limit(this ж<Limiter> Ꮡlim) => rate_package.Limit⁔(Ꮡlim);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Burst(this ж<Limiter> Ꮡlim) => rate_package.Burst⁔(Ꮡlim);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static float64 TokensAt(this ж<Limiter> Ꮡlim, time.Time t) => rate_package.TokensAt⁔(Ꮡlim, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static float64 Tokens(this ж<Limiter> Ꮡlim) => rate_package.Tokens⁔(Ꮡlim);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Allow(this ж<Limiter> Ꮡlim) => rate_package.Allow⁔(Ꮡlim);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool AllowN(this ж<Limiter> Ꮡlim, time.Time t, nint n) => rate_package.AllowN⁔(Ꮡlim, t, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Reservation> Reserve(this ж<Limiter> Ꮡlim) => rate_package.Reserve⁔(Ꮡlim);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Reservation> ReserveN(this ж<Limiter> Ꮡlim, time.Time t, nint n) => rate_package.ReserveN⁔(Ꮡlim, t, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error /*err*/ Wait(this ж<Limiter> Ꮡlim, context.Context ctx) => rate_package.Wait⁔(Ꮡlim, ctx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error /*err*/ WaitN(this ж<Limiter> Ꮡlim, context.Context ctx, nint n) => rate_package.WaitN⁔(Ꮡlim, ctx, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error wait(this ж<Limiter> Ꮡlim, context.Context ctx, nint n, time.Time t, Func<time.Duration, (/*<-*/channel<time.Time>, Func<bool>, Action)> newTimer) => rate_package.wait⁔(Ꮡlim, ctx, n, t, newTimer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetLimit(this ж<Limiter> Ꮡlim, Limit newLimit) => rate_package.SetLimit⁔(Ꮡlim, newLimit);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetLimitAt(this ж<Limiter> Ꮡlim, time.Time t, Limit newLimit) => rate_package.SetLimitAt⁔(Ꮡlim, t, newLimit);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetBurst(this ж<Limiter> Ꮡlim, nint newBurst) => rate_package.SetBurst⁔(Ꮡlim, newBurst);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetBurstAt(this ж<Limiter> Ꮡlim, time.Time t, nint newBurst) => rate_package.SetBurstAt⁔(Ꮡlim, t, newBurst);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Reservation reserveN(this ж<Limiter> Ꮡlim, time.Time t, nint n, time.Duration maxFutureReserve) => rate_package.reserveN⁔(Ꮡlim, t, n, maxFutureReserve);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static float64 /*newTokens*/ advance(this ref Limiter lim, time.Time t) => rate_package.advance⁔(ref lim, t);
}
partial class rateᴛReservation {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool OK(this ref Reservation r) => rate_package.OK⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static time.Duration Delay(this ref Reservation r) => rate_package.Delay⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static time.Duration DelayFrom(this ref Reservation r, time.Time t) => rate_package.DelayFrom⁔(ref r, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Cancel(this ж<Reservation> Ꮡr) => rate_package.Cancel⁔(Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void CancelAt(this ж<Reservation> Ꮡr, time.Time t) => rate_package.CancelAt⁔(Ꮡr, t);
}
partial class rateᴛSometimes {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Do(this ж<Sometimes> Ꮡs, Action f) => rate_package.Do⁔(Ꮡs, f);
}
// </MethodForwarders>
