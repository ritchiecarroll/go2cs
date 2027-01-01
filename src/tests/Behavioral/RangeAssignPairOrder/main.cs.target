namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct rec {
    internal nint n;
}

internal static void main() {
    var a = new slice<nint>(3);
    nint i = 9;
    foreach (var (iᴛ1, vᴛ1) in range(slice<nint>([10, 20, 30]))) {
        a[i % 3] = vᴛ1;
        i = iᴛ1;

        fmt.Println(i, a);
    }
    var x = slice<nint>([100, 200]);
    nint n = 0;
    foreach (var (iᴛ2, vᴛ2) in range(slice<nint>([7, 8]))) {
        x[n] = vᴛ2;
        n = iᴛ2;

        fmt.Println(n, x);
    }
    var m = new map<nint, @string>{};
    nint k = 5;
    foreach (var (iᴛ3, vᴛ3) in range(slice<@string>(["a", "b"]))) {
        m[k] = vᴛ3;
        k = iᴛ3;

    }
    fmt.Println(k, len(m), m[5], m[0], m[1]);
    var p = Ꮡ(new rec(1));
    var q = slice<ж<rec>>([p, Ꮡ(new rec(2)), Ꮡ(new rec(3))]);
    foreach (var (iᴛ4, vᴛ4) in range(slice<nint>([4, 5]))) {
        i = iᴛ4;
        p.n = vᴛ4;

        p = q[i + 1];
    }
    fmt.Println(q[0].n, q[1].n, q[2].n);
    array<nint> arr = new(3);
    nint j = 0;
    foreach (var (iᴛ5, vᴛ5) in range(array<nint>([1, 2, 3]))) {
        arr[j] = vᴛ5;
        j = iᴛ5;

    }
    fmt.Println(j, arr);
    foreach (var (kᴛ1, vᴛ6) in new map<nint, nint>{[1] = 9}) {
        arr[j] = vᴛ6;
        j = kᴛ1;

    }
    fmt.Println(j, arr);
    j = 2;
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var (iᴛ6, vᴛ7) in range([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] (Func<nint, nint, bool> yield) => {
        _ = yield(0, 50) && yield(1, 60);
    }, loopᴛ1)) {
        j = iᴛ6;
        arr[j] = vᴛ7;
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    fmt.Println(j, arr);
    var bs = new slice<rune>(3);
    j = 2;
    foreach (var (iᴛ7, rᴛ1) in (@string)"xy") {
        bs[j] = rᴛ1;
        j = iᴛ7;

    }
    fmt.Println(j, bs);
    targetsWithCalls();
}

partial struct node {
    internal nint n;
    internal ж<node> next;
}

partial struct box {
    internal nint i;
    internal slice<nint> xs;
}

internal static void init() {
    nint i = 2;
    var xs = new slice<nint>(3);
    [GoFunc("init.0.func1")] nint at() => i;
    foreach (var (keyᴛ1, valueᴛ1) in range(slice<nint>([7, 8, 9]))) {
        (i, xs[at()]) = (keyᴛ1, valueᴛ1);
    }
    fmt.Println(i, xs);
    var b = Ꮡ(new box(i: 1, xs: new slice<nint>(3)));
    foreach (var (iᴛ1, vᴛ1) in range(slice<nint>([4, 5, 6]))) {
        b.xs[b.i] = vᴛ1;
        b.i = iᴛ1;

    }
    fmt.Println(b.i, b.xs);
    var p = Ꮡ(new node(n: 1));
    var first = p;
    var q = Ꮡ(new node(n: 2));
    foreach (var (kᴛ1, vᴛ2) in new map<ж<node>, nint>{[q] = 9}) {
        p.n = vᴛ2;
        p = kᴛ1;

    }
    fmt.Println(first.n, q.n, p == q);
    array<nint> k = new(2);
    foreach (var (kᴛ2, vᴛ3) in GoReflect.WithMapKeyDims(new map<array<nint>, nint>{[array<nint>([1, 2])] = 5}, 2)) {
        k.Assign(kᴛ2);
        k[0] = vᴛ3;

    }
    fmt.Println(k);
    foreach (var (iᴛ2, vᴛ4) in range(slice<nint>([40]))) {
        i = iᴛ2;
        i = vᴛ4;

    }
    fmt.Println(i);
    var grid = slice<slice<nint>>([new slice<nint>(2), new slice<nint>(2)]);
    var idx = slice<nint>([1, 0]);
    i = 0;
    foreach (var (iᴛ3, vᴛ5) in range(slice<nint>([3, 4]))) {
        grid[idx[i]][i] = vᴛ5;
        i = iᴛ3;

    }
    fmt.Println(i, grid);
    slice<Func<nint>> fs = default;
    i = 1;
    var ys = new slice<nint>(2);
    foreach (var (iᴛ4, vᴛ6) in range(slice<nint>([1, 2]))) {
        ys[i] = vᴛ6;
        i = iᴛ4;

        fs = append(fs, [GoFunc("init.0.func2")] () => i);
        if (ys[0] == 1) {
            continue;
        }
    }
    fmt.Println(fs[0](), ys);
}

} // end main_package
