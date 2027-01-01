namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static void standalone(channel<nint> c) {
    c.ᐸꟷ(1);
L:
    var cᴛ1 = c;
    switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out var v): {
        fmt.Println("standalone: got", v);
        if (v == 1) {
            goto break_L;
        }
        fmt.Println("standalone: not reached");
        break;
    }}
    break_L:;
    fmt.Println("standalone: after select");
}

internal static void inLoop(channel<nint> c) {
    for (nint i = 0; i < 3; i++) {
        c.ᐸꟷ(i);
L:
        var cᴛ1 = c;
        switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
        case 0 when cᴛ1.ꟷᐳ(out var v): {
            if (v == 1) {
                goto break_L;
            }
            fmt.Println("inLoop: got", v);
            break;
        }}
        break_L:;
        fmt.Println("inLoop: after select", i);
    }
}

internal static void nestedSwitch(channel<nint> c) {
    for (nint i = 0; i < 3; i++) {
        c.ᐸꟷ(i);
L:
        var cᴛ1 = c;
        switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
        case 0 when cᴛ1.ꟷᐳ(out var v): {
            switch (v) {
            case 1: {
                goto break_L;
                break;
            }
            default: {
                fmt.Println("nestedSwitch: got", v);
                break;
            }}

            fmt.Println("nestedSwitch: after switch", v);
            break;
        }}
        break_L:;
        fmt.Println("nestedSwitch: after select", i);
    }
}

internal static void withDefault() {
    var c = new channel<nint>(0);
L:
    var cᴛ1 = c;
    switch (builtin.trySelect(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out var v): {
        fmt.Println("withDefault: got", v);
        break;
    }
    default: {
        fmt.Println("withDefault: default");
        goto break_L;
        break;
    }}
    break_L:;
    fmt.Println("withDefault: after select");
}

internal static nint pick(channel<nint> c) {
L:
    var cᴛ1 = c;
    switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out var v): {
        if (v < 0) {
            goto break_L;
        }
        return v;
    }}
    break_L:;
    return -1;
}

internal static nint firstNegative(channel<slice<nint>> c) {
L:
    var cᴛ1 = c;
    switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out var xs): {
        for (nint i = 0; i < len(xs); i++) {
            if (xs[i] < 0) {
                fmt.Println("firstNegative: found", xs[i], "at", i);
                goto break_L;
            }
        }
        return len(xs);
    }}
    break_L:;
    return -1;
}

internal static Action<Func<nint, bool>> count(nint n) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("count.func1")] (Func<nint, bool> yield) => {
        for (nint i = 0; i < n; i++) {
            if (!yield(i)) {
                return;
            }
        }
    };
}

internal static void selectInRangeBody(channel<nint> c) {
    // range over func on a coroutine: body can park
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var i in range(count(3), loopᴛ1)) {
        c.ᐸꟷ(i);
L:
        var cᴛ1 = c;
        switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
        case 0 when cᴛ1.ꟷᐳ(out var v): {
            if (v == 1) {
                goto break_L;
            }
            fmt.Println("selectInRangeBody: got", v);
            break;
        }}
        break_L:;
        fmt.Println("selectInRangeBody: after select", i);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
}

internal static partial nint rangeBodyBreaksSelect(channel<nint> c) {
L:
    var cᴛ1 = c;
    switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out var n): {
        // for i := range count(n)
        var seqᴛ1 = count(n);
        var rangeᴛ1 = new golib.RangeFuncState();
        nint nextᴛ1 = default;
        seqᴛ1([GoFunc("rangeBodyBreaksSelect-range1")] (nint i) => {
            rangeᴛ1.Enter();
            if (i == 2) {
                fmt.Println("rangeBodyBreaksSelect: break L at", i);
                nextᴛ1 = -4;
                return rangeᴛ1.Break();
            }
            fmt.Println("rangeBodyBreaksSelect: body", i);
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
        if (nextᴛ1 == -4) {
            nextᴛ1 = 0;
            goto break_L;
        }
        return n;
    }}
    break_L:;
    return -1;
}

internal static void main() {
    var c = new channel<nint>(1);
    standalone(c);
    inLoop(c);
    nestedSwitch(c);
    withDefault();
    c.ᐸꟷ(5);
    fmt.Println("pick(5) =", pick(c));
    c.ᐸꟷ(-5);
    fmt.Println("pick(-5) =", pick(c));
    var cs = new channel<slice<nint>>(1);
    cs.ᐸꟷ(slice<nint>([1, 2, 3]));
    fmt.Println("firstNegative([1 2 3]) =", firstNegative(cs));
    cs.ᐸꟷ(slice<nint>([1, -2, 3]));
    fmt.Println("firstNegative([1 -2 3]) =", firstNegative(cs));
    selectInRangeBody(c);
    c.ᐸꟷ(2);
    fmt.Println("rangeBodyBreaksSelect(2) =", rangeBodyBreaksSelect(c));
    c.ᐸꟷ(5);
    fmt.Println("rangeBodyBreaksSelect(5) =", rangeBodyBreaksSelect(c));
}

} // end main_package
