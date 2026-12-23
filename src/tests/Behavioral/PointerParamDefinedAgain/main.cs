namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct node {
    internal nint v;
    internal ж<node> next;
}

internal static nint plain(ж<nint> Ꮡp, ж<nint> q) {
    ref var p = ref Ꮡp.DerefOrNull();

    Ꮡp = q; p = ref Ꮡp.DerefOrNull();
    var ok = true;
    _ = ok;
    p++;
    return p;
}

internal static nint /*sum*/ walk(ж<node> Ꮡn) {
    ref var n = ref Ꮡn.DerefOrNull();

    (Ꮡn, nint extra) = (n.next, n.v); n = ref Ꮡn.DerefOrNull();
    return n.v * 10 + extra;
}

internal static nint before(ж<node> Ꮡn) {
    ref var n = ref Ꮡn.DerefOrNull();

    nint extra = n.v;
    Ꮡn = n.next; n = ref Ꮡn.DerefOrNull();
    return n.v * 10 + extra;
}

internal static (nint, nint) swap(ж<nint> Ꮡp, ж<nint> Ꮡq) {
    ref var p = ref Ꮡp.DerefOrNull();
    ref var q = ref Ꮡq.DerefOrNull();

    (Ꮡp, Ꮡq, nint n) = (Ꮡq, Ꮡp, p); p = ref Ꮡp.DerefOrNull(); q = ref Ꮡq.DerefOrNull();
    return (p + n, q);
}

internal static bool toNil(ж<nint> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    (Ꮡp, nint n) = (default, p); p = ref Ꮡp.DerefOrNull();
    return Ꮡp == nil && n == 1;
}

internal static nint address(ж<nint> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    ref var local = ref heap<nint>(7, out var Ꮡlocal);
    (Ꮡp, nint n) = (Ꮡlocal, p); p = ref Ꮡp.DerefOrNull();
    local++;
    return p + n;
}

internal static any iface(ж<any> Ꮡp, ж<any> q) {
    ref var p = ref Ꮡp.DerefOrNull();

    Ꮡp = q; p = ref Ꮡp.DerefOrNull();
    var ok = true;
    _ = ok;
    return p;
}

internal static Func<nint> captured(ж<nint> Ꮡp, ж<nint> q) {
    ref var p = ref Ꮡp.DerefOrNull();

    var f = [GoFunc("captured.func1")] () => Ꮡp.Value;
    Ꮡp = q; p = ref Ꮡp.DerefOrNull();
    var ok = true;
    _ = ok;
    return f;
}

internal static nint inLiteral(ж<nint> a, ж<nint> b) {
    return func([GoFunc("inLiteral.func1")] nint (ж<nint> p, ж<nint> q) => {
        (p, nint n) = (q, p.Value);
        return p.Value * 10 + n;
    })(a, b);
}

internal static T generic<T>(ж<T> Ꮡp, ж<T> q) {
    ref var p = ref Ꮡp.DerefOrNull();

    Ꮡp = q; p = ref Ꮡp.DerefOrNull();
    var ok = true;
    _ = ok;
    return p.ΔCopy();
}

internal static nint doublePointer(ж<ж<nint>> Ꮡp, ж<ж<nint>> q) {
    ref var p = ref Ꮡp.DerefOrNull();

    Ꮡp = q; p = ref Ꮡp.DerefOrNull();
    var ok = true;
    _ = ok;
    return p.Value;
}

internal static (nint, nint) Δarray(/*[2]*/ ж<array<nint>> Ꮡp, /*[2]*/ ж<array<nint>> q) {
    ref var p = ref Ꮡp.DerefOrNull();

    (Ꮡp, nint n) = (q, p[0]); p = ref Ꮡp.DerefOrNull();
    p[1] = 9;
    return (p[0], n);
}

internal static ж<node> last(this ж<node> Ꮡn) {
    ref var n = ref Ꮡn.DerefOrNull();

    while (n.next != nil) {
        Ꮡn = n.next; n = ref Ꮡn.DerefOrNull();
    }
    return Ꮡn;
}

internal static nint second(this ж<node> Ꮡn) {
    ref var n = ref Ꮡn.DerefOrNull();

    (Ꮡn, nint k) = (n.next, n.v); n = ref Ꮡn.DerefOrNull();
    return n.v - k;
}

internal static nint /*sum*/ loop(ж<node> Ꮡn) {
    nint sum = default;
    ref var n = ref Ꮡn.DerefOrNull();

    Ꮡn = n.next; n = ref Ꮡn.DerefOrNull();
    nint limit = 10;
    while (Ꮡn != nil && sum < limit) {
        sum += n.v;
        Ꮡn = n.next; n = ref Ꮡn.DerefOrNull();
    }
    return sum;
}

internal static partial void main() {
    ref var a = ref heap<nint>(out var Ꮡa);
    a = 1;
    ref var b = ref heap<nint>(out var Ꮡb);
    b = 2;
    fmt.Println("plain", plain(Ꮡa, Ꮡb), a, b);
    var list = Ꮡ(new node(1, Ꮡ(new node(2, Ꮡ(new node(3, nil))))));
    fmt.Println("walk", walk(list), before(list), loop(list), list.second(), list.last().v, list.v);
    var (x, y) = swap(Ꮡa, Ꮡb);
    fmt.Println("swap", x, y, a, b);
    fmt.Println("nil", toNil(Ꮡa), a);
    fmt.Println("address", address(Ꮡa), a);
    ref var i = ref heap<any>(out var Ꮡi);
    i = (nint)1;
    ref var j = ref heap<any>(out var Ꮡj);
    j = (@string)"j";
    fmt.Println("iface", iface(Ꮡi, Ꮡj), i, j);
    var f = captured(Ꮡa, Ꮡb);
    b = 30;
    fmt.Println("captured", f(), a);
    fmt.Println("literal", inLiteral(Ꮡa, Ꮡb), generic(Ꮡa, Ꮡb), a);
    ref var pa = ref heap<ж<nint>>(out var Ꮡpa);
    pa = Ꮡa;
    ref var pb = ref heap<ж<nint>>(out var Ꮡpb);
    pb = Ꮡb;
    fmt.Println("double", doublePointer(Ꮡpa, Ꮡpb), pa.Value);
    ref var r = ref heap<array<nint>>(out var Ꮡr);
    r = array<nint>([1, 2]);
    ref var s = ref heap<array<nint>>(out var Ꮡs);
    s = array<nint>([3, 4]);
    var (u, w) = Δarray(Ꮡr, Ꮡs);
    fmt.Println("array", u, w, r, s);
}

} // end main_package
