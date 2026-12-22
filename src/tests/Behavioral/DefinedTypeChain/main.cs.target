namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct point {
    public nint X, Y;
}
partial struct spot /*point*/;
partial struct mark /*spot*/;
partial struct label /*mark*/;
partial struct badge /*label*/;

partial struct grid /*[2]nint*/;
partial struct board /*grid*/;
partial struct table /*board*/;
partial struct sheet /*table*/;

partial struct rows /*[2]grid*/;
partial struct rows2 /*rows*/;
partial struct rows3 /*rows2*/;

partial struct names /*[]@string*/;
partial struct list /*names*/;
partial struct roster /*list*/;

partial struct counts /*map[@string, nint]*/;
partial struct tally /*counts*/;
partial struct total /*tally*/;

partial struct node {
    internal ж<link3> next;
}
partial struct link2 /*node*/;
partial struct link3 /*link2*/;

partial struct pair<T> {
    internal T a, b;
}
partial struct duo<T> /*pair<T>*/;
partial struct both<T> /*duo<T>*/;
partial struct twins /*both<@string>*/;

internal static nint sum(this label l) { return l.X + l.Y; }

internal static void structs() {
    var (a, b, c, d) = (new spot(new point(1, 2)), new mark(new point(X: 3)), new label(new mark(new point(4, 5))), new badge(new label(new mark(new point(Y: 6)))));
    fmt.Println(a, b, c, d, c.sum(), ((label)d).sum(), (point)d, ((badge)a) == new badge(new label(new mark(new point(1, 2)))));
    fmt.Printf("%T %T %T %T\n"u8, a, b, c, d);

    var p = Ꮡ(new label(new mark(new point(7, 8))));
    p.Value.X++;
    var empty = new badge(new label(new mark(new point())));
    fmt.Println(p.Value, empty, new label(new mark(new point())) == ((label)empty), (~@new<label>()).X);

    fmt.Println(slice<label>([new(new mark(new point(1, 2))), new(new mark(new point(Y: 3)))]), slice<ж<badge>>([Ꮡ(new badge(new label(new mark(new point(X: 9)))))])[0].Value, array<label>([new(new mark(new point(5, 5)))]));
    fmt.Println(new map<label, badge>{[new(new mark(new point(1, 2)))] = new(new label(new mark(new point(3, 4))))});
}

internal static void arrays() {
    var (a, b, c, d) = (new grid(new nint[]{1}.array(2)), new board(new nint[]{1, 2}.array()), new table(new board(new array<nint>(2){[1] = 3})), new sheet(new table(new board(new nint[]{4, 5}.array()))));
    fmt.Println(a, b, c, d, new table(new board(new nint[2].array())), new sheet(new table(new board(new nint[2].array()))) == ((sheet)c), len(new table(new board(new nint[2].array()))));

    c[0] = 9;
    fmt.Println(c, GoReflect.WithElemDims(new table[]{new table(new board(new nint[]{1, 2}.array())), new table(new board(new nint[2].array()))}.slice(), 2), Ꮡ(new sheet(new table(new board(new nint[]{6}.array(2))))), new rows3(new rows2(new grid[]{new nint[]{1}.array(2), new nint[]{2, 3}.array()}.array())), new rows3(new rows2(new grid[2].array())));
}

internal static void others() {
    fmt.Println(new roster(new @string[]{"x", "y"}.slice()), new total(new map<@string, nint>{["k"] = 1}), new roster(new @string[]{}.slice()), new total(new map<@string, nint>{}));

    ref var n = ref heap<link3>(new link3(new node(Ꮡ(new link3(new node(Ꮡ(new link3(new node()))))))), out var Ꮡn);
    fmt.Println((~(~n.next).next).next == nil, (~new node(Ꮡn).next).next != nil);

    fmt.Println(new both<nint>(new pair<nint>(1, 2)), new twins(new both<@string>(new pair<@string>("a", "b"))), new twins(new both<@string>(new pair<@string>(b: "c"))), slice<both<nint>>([new(new pair<nint>(3, 4))]));
}

internal static void main() {
    structs();
    arrays();
    others();
}

} // end main_package
