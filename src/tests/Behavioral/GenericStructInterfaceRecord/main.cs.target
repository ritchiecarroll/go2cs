namespace go;

using fmt = fmt_package;
using strconv = strconv_package;

partial class main_package {

partial interface Value<T> {
    (T value, @string etag, error err) Get();
}

partial struct Result<T> {
    public T Value;
    public @string Etag;
    public error Err;
}

public static (T, @string, error) Get<T>(this Result<T> r) { return (r.Value.ΔCopy(), r.Etag, r.Err); }

public static Value<T> Static<T>(T value, @string etag) {
    return new Result<T>(Value: value.ΔCopy(), Etag: etag);
}

partial struct once<T> {
    internal bool done;
    internal Value<T> data;
    internal Result<T> result;
}

internal static partial (T, @string, error) Get<T>(this ref once<T> c) {
    if (!c.done) {
        c.done = true;
        ref var cᴛ1 = ref c.result.Value;
        (var cᴛ2, c.result.Etag, c.result.Err) = c.data.Get();
        global::go.golib.GoValueAssign.CopyInto(ref cᴛ1, cᴛ2);
    }
    return (c.result.Value.ΔCopy(), c.result.Etag, c.result.Err);
}

public static Value<T> Once<T>(Value<T> d) {
    return new onceжValue<T>(Ꮡ(new once<T>(data: d, result: golib.GoTypeArgZero.Of<Result<T>>())));
}

partial struct listMerger<T, V> {
    internal Func<slice<Result<T>>, (V, @string, error)> mergeFn;
    internal slice<Value<T>> delegates;
}

internal static (V, @string, error) Get<T, V>(this ref listMerger<T, V> c) {
    var results = new slice<Result<T>>(len(c.delegates));
    foreach (var (i, d) in range(c.delegates)) {
        ref var resultsᴛ1 = ref results[i].Value;
        (var resultsᴛ2, results[i].Etag, results[i].Err) = d.Get();
        global::go.golib.GoValueAssign.CopyInto(ref resultsᴛ1, resultsᴛ2);
    }
    return c.mergeFn(results);
}

public static Value<V> MergeList<T, V>(Func<slice<Result<T>>, (V, @string, error)> mergeFn, slice<Value<T>> delegates) {
    return new listMergerжValue<T, V>(Ꮡ(new listMerger<T, V>(mergeFn: mergeFn, delegates: delegates)));
}

partial interface Pair<K, E> {
    K Key();
}

internal delegate (E, K) swapFunc<K, E>();

internal static partial E Key<K, E>(this swapFunc<K, E> f) {
    var (e, _) = f();
    return e;
}

public static Pair<E, K> Swap<K, E>(Func<(E, K)> fn) { return new swapFuncᴠPair<K, E>((fn is {} fnᴛ1 ? new swapFunc<K, E>(fnᴛ1) : null)); }

partial struct counter {
    internal nint n;
}

internal static (nint, @string, error) Get(this ref counter c) {
    c.n++;
    var evalᴛ1 = strconv.Itoa(c.n);
    return (c.n, "c" + evalᴛ1, default);
}

internal static void main() {
    var s = Static<nint>(8, "e8");
    var (v, e, err) = s.Get();
    fmt.Println("static:", v, e, err);

    var c = Ꮡ(new counter());
    var o = Once<nint>(new counterжValue(c));
    o.Get();
    (v, e, _) = o.Get();
    fmt.Println("once:", v, e, "calls:", c.n);

    var m = MergeList<nint, @string>([GoFunc("main.func1")] (@string, @string, error) (slice<Result<nint>> rs) => {
        nint sum = 0;
        foreach (var (_, r) in range(rs)) {
            sum += r.Value;
        }
        return ("sum=" + strconv.Itoa(sum), "m", default);
    }, slice<Value<nint>>([s, o]));
    var (sv, se, _) = m.Get();
    fmt.Println("merge:", sv, se);

    fmt.Println("static equal:", AreEqual(Static<nint>(1, "a"), Static<nint>(1, "a")), AreEqual(Static<nint>(1, "a"), Static<nint>(2, "a")));
    fmt.Println("once equal:", AreEqual(o, o), AreEqual(Once<nint>(new counterжValue(c)), Once<nint>(new counterжValue(c))));

    var (_, isResult) = s._<Result<nint>>(ᐧ);
    var (_, isOnce) = o._<ж<once<nint>>>(ᐧ);
    var (_, isMerger) = m._<ж<listMerger<nint, @string>>>(ᐧ);
    fmt.Println("asserts:", isResult, isOnce, isMerger);

    var p = Swap<nint, @string>([GoFunc("main.func2")] () => ("s", 4));
    var (_, isSwap) = p._ᶠ<swapFunc<nint, @string>>(ᐧ);
    fmt.Println("swap:", p.Key(), isSwap);
}

} // end main_package
