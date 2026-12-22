namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct grid /*[2]nint*/;
partial struct board /*grid*/;
partial struct table /*board*/;

internal static nint find(table t, params variadic<array<nint>> optionsʗp) {
    var options = optionsʗp.sslice();
    t = t.Clone();

    foreach (var (i, vᴛ1) in range(options)) {
        var option = vᴛ1.Clone();

        if (t == ((table)(option))) {
            return i;
        }
    }
    return -1;
}

internal static void main() {
    ref var b = ref heap<board>(new board(new nint[]{1, 2}.array()), out var Ꮡb);
    var a = array<nint>([1, 2]);
    var z = array<nint>([0, 9]);
    array<nint> zero = new(2);
    fmt.Println(b == ((board)(a)), ((board)(a)) == b, b == ((board)(z)), b != ((board)(z)), ((board)(z)) != b, new board(new nint[2].array()) == ((board)(zero)), ((board)(zero)) != new board(new nint[2].array()));
    fmt.Println(((table)b) == ((table)(a)), ((table)(a)) != ((table)b), b == ((board)(array<nint>([1, 2]))), ((grid)b) == ((grid)(a)), ((board)a) == b, ((table)z) == ((table)(z)));
    switch (b) {
    case var ᴛ when ᴛ == (board)z: {
        fmt.Println("z");
        break;
    }
    case var ᴛ when ᴛ == (board)a: {
        fmt.Println("a");
        break;
    }}

    switch (a) {
    case var ᴛ when (board)ᴛ == b: {
        fmt.Println("b");
        break;
    }}

    fmt.Println(find(new table(new board(new nint[]{0, 9}.array())), a.Clone(), z.Clone()), find(new table(new board(new nint[]{5, 5}.array())), a.Clone(), z.Clone()));
    var p = Ꮡb;
    p.Value[0] = 0;
    p.Value[1] = 9;
    fmt.Println(p.Value == ((board)(z)), b == ((board)(a)), AreEqual(((any)b.Clone()), ((any)z.Clone())), AreEqual(((any)((array<nint>)b).Clone()), ((any)z.Clone())));
}

} // end main_package
