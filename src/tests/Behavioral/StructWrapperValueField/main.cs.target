namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct Eq {
    public any Column;
    public any Value;
}

public static @string Build(this Eq eq) { return fmt.Sprint(eq.Column, "=", eq.Value); }

partial struct Gt /*Eq*/;

public static @string Build(this Gt gt) { return fmt.Sprint(gt.Column, ">", gt.Value); }

public static void Bump(this ref Gt gt) { gt.Value = gt.Value._<nint>() + 1; }

partial struct Lt /*Eq*/;

partial interface Expression {
    @string Build();
}

partial struct Gte /*Gt*/;

partial struct Pair {
    public nint A, B;
}

partial struct Swapped /*Pair*/;

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object ageˢ = (@string)"age"u8;

internal static partial void main() {
    ref var g = ref heap<Gt>(new Gt(new Eq(Column: ageˢ, Value: (nint)18)), out var Ꮡg);
    fmt.Println(g.Build(), g.Value);

    g.Value = (nint)21;
    g.Bump();
    fmt.Println(g.Build());

    var p = Ꮡg;
    p.Value.Value = (nint)30;
    var evalᴛ1 = p.Build();
    fmt.Println(g.Value, evalᴛ1);

    var e = (Eq)g;
    e.Value = (@string)"x";
    fmt.Println(e.Build(), g.Build());

    var l = (Lt)e;
    fmt.Println(l.Column, l.Value);

    var exprs = slice<Expression>([new Eq((@string)"a", (nint)1), new Gt(new Eq((@string)"b", (nint)2))]);
    foreach (var (_, x) in range(exprs)) {
        fmt.Println(x.Build());
    }

    var ge = (Gte)g;
    ge.Value = (nint)99;
    fmt.Println(ge.Column, ge.Value, g.Value);

    var s = new Swapped(new Pair(A: 1, B: 2));
    fmt.Println(s.A, s.B, (Pair)s);

    fmt.Printf("%v %+v\n"u8, g, g);
    fmt.Println(reflect.TypeOf(g).NumField(), reflect.ValueOf(g).Field(1).Interface());
    var m = new map<Gt, bool>{[new(new Eq(Column: (@string)"k", Value: (nint)1))] = true};
    fmt.Println(m[new Gt(new Eq(Column: (@string)"k", Value: (nint)1))]);
}

} // end main_package
