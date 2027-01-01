namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct E {
    internal nint n;
}

partial struct P {
    internal nint a, b;
}

internal static nint got;

internal static partial nint viaCallers() {
    var pcs = new slice<uintptr>(8);
    nint n = runtime.Callers(3, pcs);
    var (frame, _) = runtime.CallersFrames(pcs.slice(0, n)).Next();
    return frame.Line;
}

public static partial void Info(this ref E e, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    got = viaCallers();
}

public static partial void Take(this ref E e, P p) { got = viaCallers(); }
public static partial void One(this ref E e, any a) { got = viaCallers(); }
public static partial void Bare(this ref E e) { got = viaCallers(); }
public static partial nint Value(this ref E e, any a) { return viaCallers(); }
internal static partial void takeP(P p) { got = viaCallers(); }
internal static partial void plain(any a) { got = viaCallers(); }

internal static partial void plainV(params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    got = viaCallers();
}

internal static partial nint line() {
    var (_, _, l, _) = runtime.Caller(1);
    return l;
}

internal static void report(@string name, nint have, nint want) {
    fmt.Println(name, have == want);
}

internal static partial void handler(@string name, any a) { got = viaCallers(); }

internal static void spare(@string name, any a) { got = -1; }

internal static slice<Action<@string, any>> handlers = [handler, handler];

internal static partial slice<nint> /*lines*/ overHandlers(@string name, any a) {
    slice<nint> lines = default;

    name += "!"u8;
    foreach (var (_, fn) in range(handlers)) {
        fn(name, a);
        lines = append(lines, got);
    }
    return lines;
}

partial struct step {
    internal Action trigger;
    internal nint more;
}

internal static partial void funcValues() {
    nint @base = line();
    var lines = overHandlers("n", (nint)1);
    report("S10 func value, in a range loop:", lines[0], @base - 12);
    report("S10 func value, second pass:", lines[1], @base - 12);

    foreach (var (_, call) in range(new Actionꓸꓸꓸ<P, Action, Action<@string, any>>[]{
        [MethodImpl(MethodImplOptions.NoInlining), GoFunc("funcValues.func1")] (P p, Action trigger, params variadic<Action<@string, any>> moreʗp) => {
            var more = moreʗp.sslice();
            trigger();
            got = viaCallers() + p.a - p.b + len(more) - 1;
        }
    }.slice())) {
        foreach (var (_, vᴛ1) in range(new step[]{new([GoFunc("funcValues.func2")] () => {
        }, 1)}.slice())) {
            ref var tt = ref heap(new step(), out var Ꮡtt);
            tt = vᴛ1;

            var callʗ1 = call;
            var ttʗ1 = tt;
            func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("funcValues.func3")] () => {
                ref var @out = ref heap<slice<@string>>(out var Ꮡout);
                var p = new P(len(Ꮡout.ValueSlot), ttʗ1.more - 1);
                var more = [GoFunc("funcValues.func3.1")] (@string name, any a) => {
                    Ꮡout.ValueSlot = append(Ꮡout.ValueSlot, name);
                };

                nint lΔ1 = line();
                callʗ1(p, ttʗ1.trigger, more);
                if (ttʗ1.more != 0) {
                    report("S11 func value, variadic, captured:", got, lΔ1 + 1);
                }
                callʗ1(p, ttʗ1.trigger, more);
                lΔ1 = line();
                report("S12 func value, the same call again:", got, lΔ1 - 1);
            })();
        }
    }

    var fn = handlers[0];
    fn("x", new P(1, 2));
    nint l = line();
    report("S13 func value, struct literal arg:", got, l - 1);
    spare("", default);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object looksDeliciousˢ = (@string)"looks delicious"u8;
private static readonly object litˢ = (@string)"lit"u8;

internal static partial void main() {
    var e = Ꮡ(new E());
    nint l = default;

    e.Info(looksDeliciousˢ);
    l = line();
    report("S1 method, variadic, one literal:", got, l - 1);

    plain("x");
    l = line();
    report("S2 func, one converted literal:", got, l - 1);

    e.Bare();
    e.n++;
    var evalᴛ1 = line();
    report("S3 method, no args, then a non-call:", got, evalᴛ1 - 2);

    nint r = e.Value((@string)"y");
    report("S4 method, result used:", r, line() - 1);

    e.Info((@string)"a", (nint)1, 2.5D);
    l = line();
    report("S5 method, variadic, three args:", got, l - 1);

    e.Take(new P(1, 2));
    l = line();
    report("S6 method, struct literal arg:", got, l - 1);

    takeP(new P(3, 4));
    l = line();
    report("S7 func, struct literal arg:", got, l - 1);

    plainV("lit");
    l = line();
    report("S8 func, variadic, one literal:", got, l - 1);

    e.One(litˢ);
    l = line();
    report("S9 method, one literal, not variadic:", got, l - 1);

    funcValues();
}

} // end main_package
