namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct label {
    internal @string name;
}

internal static @string String(this label l) {
    return l.name;
}

internal static partial (fmt.Stringer, nint) swap(fmt.Stringer s) {
    return (new label(name: "swapped:"u8 + s.String()), 1);
}

internal static partial (@string, @string) declRedeclare(fmt.Stringer sʗp) {
    ref var s = ref heap(sʗp, out var Ꮡs);

    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("declRedeclare.func1")] @string get() => Ꮡs.ValueSlot.String();
    @string before = get();
    (s, var n) = swap(s);
    _ = n;
    @string after = get();
    return (before, after);
}

internal static partial @string /*result*/ declDeferObserver(fmt.Stringer xʗp, fmt.Stringer y) { @string result = default; GoFrame ᒐ = default; try {
    ref var x = ref heap(xʗp, out var Ꮡx);

    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("declDeferObserver.func1")] () => {
        result = "final:"u8 + Ꮡx.ValueSlot.String() + "/"u8 + y.String();
    }, ref ᒐ);
    (x, y) = (y, x);
    (x, var n) = swap(x);
    _ = n;
    result = "";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return result; }

internal static partial @string declClosureWrite(fmt.Stringer sʗp) {
    ref var s = ref heap(sʗp, out var Ꮡs);

    [GoFunc("declClosureWrite.func1")] void set() {
        Ꮡs.ValueSlot = new label(name: "closure-set");
    }
    (s, var n) = swap(s);
    set();
    return fmt.Sprintf("%s n=%d"u8, s.String(), n);
}

internal static partial (@string, @string) litRedeclare(fmt.Stringer seed) {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("litRedeclare.func1")] (@string, @string) f(fmt.Stringer sʗp) {
        ref var s = ref heap(sʗp, out var Ꮡs);
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("litRedeclare.func1.1")] @string get() => Ꮡs.ValueSlot.String();
        @string before = get();
        (s, var n) = swap(s);
        _ = n;
        @string after = get();
        return (before, after);
    }
    return f(seed);
}

internal static partial (nint, nint) declSliceRedeclare(slice<nint> vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    [GoFunc("declSliceRedeclare.func1")] nint sum() {
        nint t = 0;
        foreach (var (_, e) in range(Ꮡv.ValueSlot)) {
            t += e;
        }
        return t;
    }
    nint before = sum();
    (v, var extra) = grow(v);
    nint after = sum() + extra;
    return (before, after);
}

internal static (slice<nint>, nint) grow(slice<nint> v) {
    return (append(v.slice(0, len(v), len(v)), (nint)99), 1);
}

internal static void main() {
    var a = new label(name: "alpha");
    var b = new label(name: "beta");

    var (before, after) = declRedeclare(a);
    fmt.Println("declRedeclare:", before, after);

    fmt.Println("declDeferObserver:", declDeferObserver(a, b));

    fmt.Println("declClosureWrite:", declClosureWrite(b));

    (before, after) = litRedeclare(a);
    fmt.Println("litRedeclare:", before, after);

    var (x, y) = declSliceRedeclare([1, 2, 3]);
    fmt.Println("declSliceRedeclare:", x, y);
}

} // end main_package
