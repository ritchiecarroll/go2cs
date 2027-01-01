namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct node {
    internal ж<node> next;
    internal nint v;
}

partial struct pair {
    internal nint a, b;
}

internal static nint side(@string name, nint v) {
    fmt.Println("side", name);
    return v;
}

internal static partial void captured() {
    slice<Func<@string>> fs = default;
    for ((@string x, nint i) = ("a", 0); i < 3; i++) {
        fs = append(fs, [GoFunc("captured.func1")] () => fmt.Sprint(x, i));
        x += "b"u8;
    }
    foreach (var (_, f) in range(fs)) {
        fmt.Println(f());
    }
}

internal static partial void onlyOne() {
    Func<@string> last = default;
    for ((nint i, @string s) = (0, "s"); i < 2; i++) {
        last = [GoFunc("onlyOne.func1")] @string () => s;
        s += "t"u8;
    }
    for ((nint i, @string s) = (5, "u"); i < 6; i++) {
        var prev = last;
        var prevʗ1 = prev;
        last = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("onlyOne.func2")] @string () => prevʗ1() + s;
    }
    fmt.Println(last());
}

internal static void pointers(ж<node> list) {
    slice<ж<float64>> ps = default;
    {
        ref var s = ref heap<float64>(out var Ꮡs);
        for ((var n, s) = (list, 0.5D); n != nil; (n, s) = (n.next, s * 2D)) {
            ps = append(ps, Ꮡs);
            ps[0].Value += 1D;
        }
    }
    fmt.Println(ps[0].Value, ps[0] == ps[1]);
}

internal static void three() {
    for ((nint a, @string b, var c) = (1, "z", 2.5D); a < 3; a++) {
        func([GoFunc("three.func1")] () => {
            b += "y"u8;
            c++;
        })();
        fmt.Println(a, b, c);
    }
}

internal static void values() {
    var arr = array<nint>([1, 2]);
    {
        ref var a = ref heap<array<nint>>(out var Ꮡa);
        ref var p = ref heap<pair>(out var Ꮡp);
        for ((a, p, nint i) = (arr.Clone(), (new pair(3, 4)), 0); i < 2; i++) {
            func([GoFunc("values.func1")] () => {
                Ꮡa.Value[i]++;
                Ꮡp.Value.a += Ꮡa.Value[i];
            })();
            fmt.Println(a, p, i);
        }
    }
    fmt.Println(arr);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object textˢ = (@string)"text"u8;

internal static partial void interfaces() {
    {
        ref var e = ref heap<error>(out var Ꮡe);
        for ((e, nint i) = (((error)default), 0); i < 2; i++) {
            [GoFunc("interfaces.func1")] void set() {
                Ꮡe.ValueSlot = fmt.Errorf("e%d"u8, i);
            }
            fmt.Println(e);
            set();
        }
    }
    {
        ref var v = ref heap<any>(out var Ꮡv);
        for ((v, nint i) = ((any)((nint)1), 0); i < 2; i++) {
            func([GoFunc("interfaces.func2")] () => {
                Ꮡv.ValueSlot = textˢ;
            })();
            fmt.Println(v);
        }
    }
}

internal static void shadowed(@string x) {
    for ((@string xΔ1, nint i) = (x + "!", 0); i < 2; i++) {
        func([GoFunc("shadowed.func1")] () => {
            xΔ1 += "?"u8;
        })();
        fmt.Println(xΔ1);
    }
    fmt.Println(x);
}

internal static void order() {
    for ((nint x, _, nint i) = (side("x", 1), side("blank", 2), side("i", 0)); i < 1; i++) {
        func([GoFunc("order.func1")] () => {
            x++;
        })();
        fmt.Println(x);
    }
    for ((nint i, _) = (0, "unused"); i < 1; i++) {
        fmt.Println("plain", i);
    }
}

internal static partial void functions() {
    {
        ref var f = ref heap<Func<nint, nint>>(out var Ꮡf);
        for ((f, nint i) = ([GoFunc("functions.func1")] (nint n) => n + 1, 0); i < 2; i++) {
            [MethodImpl(MethodImplOptions.NoInlining), GoFunc("functions.func2")] nint g() => Ꮡf.ValueSlot(i);
            fmt.Println(g());
            f = [GoFunc("functions.func3")] (nint n) => n * 10;
        }
    }
}

internal static void nested() {
    for ((nint i, @string s) = (0, "o"); i < 2; i++) {
        for ((nint j, @string t) = (0, s); j < 2; j++) {
            func([GoFunc("nested.func1")] () => {
                s += t;
                t += "i"u8;
            })();
        }
        fmt.Println(s);
    }
}

internal static void main() {
    captured();
    onlyOne();
    pointers(Ꮡ(new node(v: 1, next: Ꮡ(new node(v: 2)))));
    three();
    values();
    interfaces();
    shadowed("x");
    order();
    functions();
    nested();
}

} // end main_package
