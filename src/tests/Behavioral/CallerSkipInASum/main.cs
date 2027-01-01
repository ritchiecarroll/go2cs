namespace go;

using fmt = fmt_package;
using path = path_package;
using runtime = runtime_package;
using strings = strings_package;
using lib = CallerSkipInASum.lib_package;
using CallerSkipInASum;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

internal static @string name(uintptr pc, @string @file, nint line) {
    return fmt.Sprintf("%s %s:%d"u8, runtime.FuncForPC(pc).Name(), path.Base(@file), line);
}

internal static partial @string where(nint skip) {
    var (pc, @file, line, _) = runtime.Caller(skip + 1);
    return name(pc, @file, line);
}

internal static partial @string first(nint skip) {
    var (pc, @file, line, _) = runtime.Caller(1 + skip);
    return name(pc, @file, line);
}

internal static partial @string less(nint skip) {
    var (pc, @file, line, _) = runtime.Caller(skip - 1);
    return name(pc, @file, line);
}

internal static nint @base = 1;

internal static UntypedInt own => 1;

internal static partial @string both(nint skip) {
    var (pc, @file, line, _) = runtime.Caller((skip + @base - 1) + (nint)own);
    return name(pc, @file, line);
}

internal static partial @string callers(nint skip) {
    var pcs = new slice<uintptr>(1);
    nint n = runtime.Callers(skip + 2, pcs);
    var (frame, _) = runtime.CallersFrames(pcs.slice(0, n)).Next();
    return name(frame.PC, frame.File, frame.Line);
}

internal static partial @string handed(nint skip) {
    @string s = where(skip + 1);
    return s;
}

internal static partial @string twice(nint skip) {
    @string s = handed(skip + 1);
    return s;
}

internal static partial @string local(nint skip) {
    nint depth = skip + 1;
    var (pc, @file, line, _) = runtime.Caller(depth);
    return name(pc, @file, line);
}

internal static partial @string raised(nint skip) {
    skip++;
    var (pc, @file, line, _) = runtime.Caller(skip);
    return name(pc, @file, line);
}

internal static partial @string chosen(bool deep) {
    nint skip = 1;
    if (deep) {
        skip += 1;
    }
    var (pc, @file, line, _) = runtime.Caller(skip);
    return name(pc, @file, line);
}

internal static nint asked() { return 1; }

internal static partial @string called() {
    var (pc, @file, line, _) = runtime.Caller(asked() + 1);
    return name(pc, @file, line);
}

partial struct options {
    internal nint skip;
}
partial struct entry {
    internal ж<options> opts;
}

internal static partial @string write(this entry e) {
    var (pc, @file, line, _) = runtime.Caller(e.opts.skip + 2);
    return name(pc, @file, line);
}

internal static partial @string Info(this entry e) {
    @string s = e.write();
    return s;
}

internal static partial @string given(params ꓸꓸꓸnint skipsʗp) {
    var skips = skipsʗp.sslice();

    @string s = "";
    foreach (var (_, skip) in range(skips)) {
        var (pc, @file, line, _) = runtime.Caller(skip + 1);
        s += name(pc, @file, line) + ";"u8;
    }
    return s;
}

internal static partial @string walk() {
    for (nint i = 1; ; i++) {
        var (pc, @file, line, ok) = runtime.Caller(i);
        if (!ok) {
            return "none";
        }
        @string n = name(pc, @file, line); if (strings.Contains(n, "main.use")) {
            return n.slice(0, strings.Index(n, " "));
        }
    }
}

internal static partial @string trace() {
    @string s = "";
    for (nint i = 1; ; i++) {
        var (pc, _, _, ok) = runtime.Caller(i);
        @string n = runtime.FuncForPC(pc).Name();
        if (!ok || n == "main.main"u8) {
            return s;
        }
        s += strings.TrimPrefix(n, "main.") + " "u8;
    }
}

internal static partial @string looping() {
    @string s = "";
    for (nint i = 0; i < 1; i++) {
        s += trace();
    }
    return s;
}

internal static partial @string loopingAgain() {
    @string s = "";
    for (nint i = 0; i < 1; i++) {
        s += looping();
    }
    return s;
}

internal static partial @string switching(nint n) {
    switch (n) {
    case 0: {
        return trace() + "0"u8;
    }}

    return "";
}

internal static partial @string switchingAgain(nint n) {
    switch (n) {
    case 0: {
        return switching(n) + "0"u8;
    }}

    return "";
}

internal static partial @string nesting() {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("nesting.func1")] @string inner() {
        @string sΔ1 = trace();
        return sΔ1;
    }
    var innerʗ1 = inner;
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("nesting.func2")] @string middle() {
        @string sΔ2 = innerʗ1();
        return sΔ2;
    }
    var middleʗ1 = middle;
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("nesting.func3")] @string outer() {
        @string sΔ3 = middleʗ1();
        return sΔ3;
    }
    @string s = outer();
    return s;
}

internal static partial @string generic<T>(T v, nint skip) {
    var (pc, @file, line, _) = runtime.Caller(skip + 1);
    return name(pc, @file, line);
}

internal static partial @string logWhere() {
    @string s = where(1);
    return s;
}

internal static partial @string logFirst() {
    @string s = first(1);
    return s;
}

internal static partial @string logLess() {
    @string s = less(3);
    return s;
}

internal static partial @string logBoth() {
    @string s = both(1);
    return s;
}

internal static partial @string logCallers() {
    @string s = callers(1);
    return s;
}

internal static partial @string logHanded() {
    @string s = handed(1);
    return s;
}

internal static partial @string logTwice() {
    @string s = twice(1);
    return s;
}

internal static partial @string logLocal() {
    @string s = local(1);
    return s;
}

internal static partial @string logRaised() {
    @string s = raised(1);
    return s;
}

internal static partial @string logChosen() {
    @string s = chosen(true);
    return s;
}

internal static partial @string logCalled() {
    @string s = called();
    return s;
}

internal static partial @string logGiven() {
    @string s = given(1, 0);
    return s;
}

internal static partial @string logWalk() {
    @string s = walk();
    return s;
}

internal static partial @string logGeneric() {
    @string s = generic((@string)"x", 1);
    return s;
}

internal static partial @string logDeeper() {
    @string s = logDeep();
    return s;
}

internal static partial @string logDeep() {
    @string s = where(2);
    return s;
}

internal static partial @string logLib() {
    @string s = lib.Where(1);
    return s;
}

internal static partial @string logAbove() {
    @string s = lib.Above(1);
    return s;
}

internal static partial @string logTrace() {
    @string s = lib.Trace(1);
    return s;
}

internal static Func<@string> valuer = lib.Valuer(2);

internal static partial @string logValuer() {
    @string s = valuer();
    return s;
}

internal static partial @string useWhere() {
    @string s = logWhere();
    return s;
}

internal static partial @string useFirst() {
    @string s = logFirst();
    return s;
}

internal static partial @string useLess() {
    @string s = logLess();
    return s;
}

internal static partial @string useBoth() {
    @string s = logBoth();
    return s;
}

internal static partial @string useCallers() {
    @string s = logCallers();
    return s;
}

internal static partial @string useHanded() {
    @string s = logHanded();
    return s;
}

internal static partial @string useTwice() {
    @string s = logTwice();
    return s;
}

internal static partial @string useLocal() {
    @string s = logLocal();
    return s;
}

internal static partial @string useRaised() {
    @string s = logRaised();
    return s;
}

internal static partial @string useChosen() {
    @string s = logChosen();
    return s;
}

internal static partial @string useCalled() {
    @string s = logCalled();
    return s;
}

internal static partial @string useGiven() {
    @string s = logGiven();
    return s;
}

internal static partial @string useWalk() {
    @string s = logWalk();
    return s;
}

internal static partial @string useGeneric() {
    @string s = logGeneric();
    return s;
}

internal static partial @string useDeeper() {
    @string s = logDeeper();
    return s;
}

internal static partial @string useLib() {
    @string s = logLib();
    return s;
}

internal static partial @string useAbove() {
    @string s = logAbove();
    return s;
}

internal static partial @string useTrace() {
    @string s = logTrace();
    return s;
}

internal static partial @string useValuer() {
    @string s = logValuer();
    return s;
}

internal static partial @string useEntry() {
    @string s = new entry(Ꮡ(new options(0))).Info();
    return s;
}

internal static @string useOwn() {
    @string s = lib.Own();
    return s;
}

internal static @string useOwn2() {
    @string s = lib.Own2();
    return s;
}

internal static @string useOwnUp() {
    @string s = lib.OwnUp();
    return s;
}

internal static @string useInfo() {
    @string s = (Ꮡ(new lib.Logger())).Info();
    return s;
}

internal static @string usePrint() {
    @string s = (Ꮡ(new lib.Logger(Depth: 1))).Print();
    return s;
}

internal static partial @string useLooping() {
    @string s = loopingAgain();
    return s;
}

internal static partial @string useSwitching() {
    @string s = switchingAgain(0);
    return s;
}

internal static partial @string useNesting() {
    @string s = nesting();
    return s;
}

internal partial struct main_uses /*dyn*/ {
    internal @string name;
    internal Func<@string> use;
}

internal static partial void main() {
    var uses = slice<main_uses>([
        new("skip + 1", useWhere), new("1 + skip", useFirst), new("skip - 1", useLess), new("a variable and a constant", useBoth),
        new("runtime.Callers", useCallers), new("handed on", useHanded), new("handed on twice", useTwice), new("a local", useLocal),
        new("skip++", useRaised), new("one of two", useChosen), new("a call", useCalled), new("given", useGiven), new("a walk", useWalk),
        new("generic", useGeneric), new("two frames", useDeeper), new("another package", useLib), new("another package, handed on", useAbove),
        new("another package, runtime.Callers", useTrace), new("a literal's surroundings", useValuer), new("an option", useEntry),
        new("within the package", useOwn), new("within the package, two frames", useOwn2), new("within the package, handed on", useOwnUp),
        new("a field", useInfo), new("a field, two frames", usePrint),
        new("loops on the way", useLooping), new("switches on the way", useSwitching), new("literals on the way", useNesting)
    ]);
    foreach (var (_, u) in range(uses)) {
        var seen = new map<@string, nint>{};
        foreach (var _ᴛ1 in range(30000)) {
            seen[u.use()]++;
        }
        fmt.Println(u.name, seen);
    }
}

} // end main_package
