namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct grid /*[2]nint*/;
partial struct pair<T> /*[2]T*/;
partial struct queue /*chan nint*/;
partial struct @ref /*ж<nint>*/;
partial struct point {
    internal nint x, y;
}
partial struct spot /*ж<point>*/;

internal static void arrays() {
    var g = new grid(new nint[]{0, 9}.array());
    ref var a = ref heap<array<nint>>(array<nint>([0, 9]), out var Ꮡa);
    var p = Ꮡa;
    fmt.Println(g == ((grid)(a)), ((grid)(a)) != g, g == ((grid)(array<nint>([0, 9]))), ((grid)(new nint[]{}.array(2))) == g, ((grid)(p.Value)) == g, g == ((grid)(make1())));
    if (g != ((grid)(a)) || ((grid)((a))) != g) {
        fmt.Println("differ");
    }
    a[1] = 8;
    fmt.Println(g == ((grid)(a)), ((grid)(a)) != g, new pair<@string>(new @string[]{"a", "b"}.array()) == ((pair<@string>)(array<@string>(["a", "b"]))));
    switch (g) {
    case var ᴛ when ᴛ == (grid)a: {
        fmt.Println("a");
        break;
    }
    case var ᴛ when ᴛ == (grid)array<nint>([0, 9]): {
        fmt.Println("literal");
        break;
    }}

    switch (ᐧ) {
    case {} when ((grid)(a)) == g: {
        fmt.Println("a == g");
        break;
    }
    default: {
        fmt.Println("default");
        break;
    }}

    var rows = GoReflect.WithElemDims(new grid[]{new nint[]{1, 2}.array(), new nint[]{8, 8}.array()}.slice(), 2);
    foreach (var i in range(len(rows))) {
        fmt.Print(rows[i] == ((grid)(array<nint>([8, 8]))), " ");
    }
    fmt.Println(g == new grid(new nint[]{0, 9}.array()), a == array<nint>([0, 8]));
}

internal static /*[2]*/ array<nint> make1() { return array<nint>([0, 9]); }

internal static void channels() {
    var q = new queue(1);
    channel<nint> c = q;
    /*<-*/channel<nint> r = ((channel<nint>)(q)).AsRecvOnly();
    var other = new channel<nint>(0);
    fmt.Println(q == ((queue)(c)), ((queue)(c)) != q, q == ((queue)(other)), ((queue)default) == ((queue)(c)), ((queue)(r)) == q, q != ((queue)(r)), q != nil);
    switch (c) {
    case var ᴛ when (queue)ᴛ == q: {
        fmt.Println("q");
        break;
    }}

    c = default;
    q = default;
    fmt.Println(((queue)(c)) == q, q == nil);
}

internal static void pointers() {
    ref var x = ref heap<nint>(out var Ꮡx);
    x = 1;
    ref var y = ref heap<nint>(out var Ꮡy);
    y = 1;
    @ref p = Ꮡx;
    var q = Ꮡx;
    fmt.Println(p == ((@ref)(q)), ((@ref)(q)) != p, p == ((@ref)(Ꮡx)), ((@ref)(Ꮡy)) == p, p != nil);
    var s = new spot(Ꮡ(new point(1, 2)));
    var t = (ж<point>)(s);
    fmt.Println(s == ((spot)(t)), ((spot)(t)) != s, s == ((spot)(Ꮡ(new point(1, 2)))));
    switch (q) {
    case var ᴛ when (@ref)ᴛ == p: {
        fmt.Println("p");
        break;
    }}

    (p, q) = (default, default);
    fmt.Println(p == ((@ref)(q)), p == nil);
}

internal static void main() {
    arrays();
    channels();
    pointers();
}

} // end main_package
