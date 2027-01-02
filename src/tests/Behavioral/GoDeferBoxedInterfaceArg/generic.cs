namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct names /*[]@string*/;

partial struct table /*map[@string, nint]*/;

partial struct grid /*[2]@string*/;

internal delegate nint step(nint _);

partial struct pipe /*chan nint*/;

partial struct list<T> /*[]T*/;

internal static channel<bool> done = new channel<bool>(1);

internal static void tell(params ꓸꓸꓸany aʗp) {
    var a = aʗp;

    fmt.Println(a.ꓸꓸꓸ);
    done.ᐸꟷ(true);
}

internal static void plainSlice(slice<@string> xs) { tell("plain", len(xs)); }

internal static void overSlice<T>(slice<T> xs) {
    swap(ref xs[0], ref xs[1]);
    tell("slice", len(xs), (xs[0].ΔCopy()).OrTypedNilOf());
}

internal static void overMap<K, V>(map<K, V> m) { tell("map", len(m)); }

internal static void overArray<T>(/*[2]*/ array<T> a) {
    a = a.Clone();

    tell("array", (a[1].ΔCopy()).OrTypedNilOf());
}

internal static partial void overFunc<T>(Func<T, T> f) {
    T v = builtin.GoZero<T>();
    tell("func", (f(v)).OrTypedNilOf());
}

internal static void overChan<T>(/*<-*/channel<T> c) { tell("chan", cap(c)); }

internal static void overList<T>(list<T> xs) { tell("list", len(xs)); }

internal static void overTwo<T>(slice<T> xs, nint n) { tell("two", len(xs), n); }

internal static (T, nint) withResult<T>(slice<T> xs) {
    tell("result", len(xs));
    return (xs[0].ΔCopy(), len(xs));
}

internal static (names, nint) pair() { return (new names(new @string[]{"p"}.slice()), 7); }

internal static partial void genericCallees() {
    var ns = new names(new @string[]{"a", "b"}.slice());
    var tb = new table(new map<@string, nint>{["k"] = 1});
    ref var a = ref heap<grid>(out var Ꮡa);
    a = new grid(new @string[]{"x", "y"}.array());
    var f = new step([GoFunc("genericCallees.func1")] (nint i) => i + 1);
    var c = new pipe(3);

    goǃ(plainSlice, (slice<@string>)(ns));
    ᐸꟷ(done);
    goǃ(ᴛ1 => overSlice<@string>(ᴛ1), ns);
    ᐸꟷ(done);
    fmt.Println(ns);
    goǃ(ᴛ1 => overMap<@string, nint>(ᴛ1), tb);
    ᐸꟷ(done);
    goǃ(ᴛ1 => overArray<@string>(ᴛ1), a.Clone());
    ᐸꟷ(done);
    goǃ(overFunc, (f is {} fnᴛ1 ? new Func<nint, nint>(fnᴛ1) : null));
    ᐸꟷ(done);
    goǃ(overChan<nint>, ((channel<nint>)(c)).AsRecvOnly());
    ᐸꟷ(done);
    goǃ(ᴛ1 => overList<@string>(ᴛ1), slice<@string>(["l"]));
    ᐸꟷ(done);
    goǃ(ᴛ1 => overTwo<@string>(ᴛ1, 3), ns);
    ᐸꟷ(done);
    goǃ(ᴛ1 => overTwo<@string>(ᴛ1.Item1, ᴛ1.Item2), pair());
    ᐸꟷ(done);
    goǃ(ᴛ1 => withResult<@string>(ᴛ1), ns);
    ᐸꟷ(done);
    goǃ(ᴛ1 => overSlice<@string>(ᴛ1), append(ns, (@string)"c"));
    ᐸꟷ(done);
    var (ᴛ1, ᴛ2) = pair();
    overTwo<@string>(ᴛ1, ᴛ2);
    ᐸꟷ(done);
    overList<nint>(slice<nint>([1, 2, 3]));
    ᐸꟷ(done);

    [GoFunc("genericCallees.func2")] void drop() {
        ᐸꟷ(done);
    }

    var dropʗ1 = drop;
    var nsʗ1 = ns;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCallees.func3")] () => { GoFrame ᒐ = default; try {
        var dropʗ2 = dropʗ1;
        defer(dropʗ2, ref ᒐ);
        defer(ᴛ1 => overSlice<@string>(ᴛ1), nsʗ1, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var dropʗ3 = drop;
    var tbʗ1 = tb;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCallees.func4")] () => { GoFrame ᒐ = default; try {
        var dropʗ4 = dropʗ3;
        defer(dropʗ4, ref ᒐ);
        defer(ᴛ1 => overMap<@string, nint>(ᴛ1), tbʗ1, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var aʗ1 = a;
    var dropʗ5 = drop;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCallees.func5")] () => { GoFrame ᒐ = default; try {
        ref var b = ref heap<grid>(aʗ1.Clone(), out var Ꮡb);
        var dropʗ6 = dropʗ5;
        defer(dropʗ6, ref ᒐ);
        defer(ᴛ1 => overArray<@string>(ᴛ1), b.Clone(), ref ᒐ);
        b[1] = "late";
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var dropʗ7 = drop;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCallees.func6")] () => { GoFrame ᒐ = default; try {
        var dropʗ8 = dropʗ7;
        defer(dropʗ8, ref ᒐ);
        defer(ᴛ1 => overList<@string>(ᴛ1), slice<@string>(["m", "n"]), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var dropʗ9 = drop;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCallees.func7")] () => { GoFrame ᒐ = default; try {
        var dropʗ10 = dropʗ9;
        defer(dropʗ10, ref ᒐ);
        defer(ᴛ1 => overTwo<@string>(ᴛ1.Item1, ᴛ1.Item2), pair(), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var dropʗ11 = drop;
    var nsʗ2 = ns;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCallees.func8")] () => { GoFrame ᒐ = default; try {
        var dropʗ12 = dropʗ11;
        defer(dropʗ12, ref ᒐ);
        defer(ᴛ1 => withResult<@string>(ᴛ1), nsʗ2, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println(ns);
}

} // end main_package
