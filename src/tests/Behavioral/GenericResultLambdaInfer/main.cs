namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

public static Func<T> Once<T>(Func<T> f) {
    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    bool done = default;
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Once[...].func1")] () => {
        if (!done) {
            assign(ref Ꮡv.ValueSlot, f());
            done = true;
        }
        return Ꮡv.ValueSlot.ΔCopy();
    };
}

public static Func<(A, B)> Once2<A, B>(Func<(A, B)> f) {
    ref var a = ref heap(builtin.GoZero<A>(), out var Ꮡa);
    ref var b = ref heap(builtin.GoZero<B>(), out var Ꮡb);
    bool done = default;
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Once2[...].func1")] () => {
        if (!done) {
            (var aᴛ1, var bᴛ1) = f();
            assign(ref Ꮡa.ValueSlot, aᴛ1);
            assign(ref Ꮡb.ValueSlot, bᴛ1);
            done = true;
        }
        return (Ꮡa.ValueSlot.ΔCopy(), Ꮡb.ValueSlot.ΔCopy());
    };
}

internal static partial E reduce<E>(slice<E> xs, Func<E, E, E> combine) {
    var acc = xs[0].ΔCopy();
    foreach (var (_, x) in range(xs[1..])) {
        acc = combine(acc, x);
    }
    return acc;
}

internal static partial E pick<E>(slice<E> xs, Func<E, E, bool> better) {
    var best = xs[0].ΔCopy();
    foreach (var (_, vᴛ1) in range(xs[1..])) {
        var x = vᴛ1.ΔCopy();

        if (better(x, best)) {
            best = x;
        }
    }
    return best;
}

internal static Func<nint> fortyTwo = Once([GoFunc("init.func1")] nint () => 42);

internal static @string describe(any v) {
    if (v == nil) {
        return "<nil>";
    }
    return fmt.Sprintf("%v"u8, v);
}

internal static partial void main() {
    fmt.Println(fortyTwo(), fortyTwo());

    var nilOnce = Once([GoFunc("main.func1")] any () => default);
    fmt.Println(describe(nilOnce()));

    var panicOnce = Once([GoFunc("main.func2")] any () => {
        throw panic("boom");
    });
    var panicOnceʗ1 = panicOnce;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func3.1")] () => {
            fmt.Println("recovered:", describe(recover()));
        }, ref ᒐ);
        panicOnceʗ1();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    var pairOnce = Once2([GoFunc("main.func4")] (any, any) () => (default, default));
    var (p, q) = pairOnce();
    fmt.Println(describe(p), describe(q));

    var both = Once2([GoFunc("main.func5")] (nint, @string) () => (7, "seven"));
    var (n, s) = both();
    fmt.Println(n, s);

    fmt.Println(reduce(slice<nint>([1, 2, 3, 4]), [GoFunc("main.func6")] nint (nint a, nint b) => a + b));
    fmt.Println(reduce(slice<@string>(["a", "b", "c"]), [GoFunc("main.func7")] @string (@string a, @string b) => a + b));

    fmt.Println(pick(slice<nint>([3, 9, 4]), [GoFunc("main.func8")] (nint a, nint b) => a > b));
    fmt.Println(pick(slice<@string>(["pear", "fig", "plum"]), [GoFunc("main.func9")] (@string a, @string b) => len(a) < len(b)));

    definedParameter();
}

public delegate (T, error) Operation<T>();

public static partial (T, error) Retry<T>(nint tries, Operation<T> operation, params ꓸꓸꓸnint waitsʗp) {
    var waits = waitsʗp.sslice();

    foreach (var _ᴛ1 in range(tries - 1)) {
        var (v, err) = operation(); if (err == nil) {
            return (v, default);
        }
    }

    return operation();
}

partial struct point {
    internal nint x, y;
}

internal static void definedParameter() {
    ref var calls = ref heap<nint>(0, out var Ꮡcalls);
    var (p, err) = Retry(3, [GoFunc("definedParameter.func1")] (ж<point>, error) () => {
        Ꮡcalls.Value++; if (Ꮡcalls.Value < 3) {
            return (default, fmt.Errorf("try %d"u8, Ꮡcalls.Value));
        }

        return (Ꮡ(new point(x: Ꮡcalls.Value)), default);
    }, 1, 2);
    fmt.Println(p.x, err);

    (_, err) = Retry(1, [GoFunc("definedParameter.func2")] (any, error) () => (default, fmt.Errorf("always"u8)));
    fmt.Println(err);

    (var n, err) = Retry(1, [GoFunc("definedParameter.func3")] (nint, error) () => (5, default));
    fmt.Printf("%T %v %v\n"u8, n, n, err);

    (var v, err) = Retry(1, [GoFunc("definedParameter.func4")] (any, error) () => (n, default));
    fmt.Printf("%T %v %v\n"u8, v, v, err);
}

} // end main_package
