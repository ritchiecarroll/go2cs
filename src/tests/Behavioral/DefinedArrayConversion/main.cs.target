namespace go;

using fmt = fmt_package;
using sort = sort_package;

partial class main_package {

partial struct grid /*[2]nint*/;
partial struct board /*grid*/;
partial struct table /*board*/;
partial struct sheet /*table*/;

/*[2][2]*/ partial struct square /*[2]array<nint>*/;
partial struct tile /*square*/;

partial struct label /*@string*/;
partial struct names /*[2]label*/;
partial struct roster /*names*/;

internal static nint sum(this grid g) {
    g = g.Clone();

    return g[0] + g[1];
}

internal static void bump(this ref table t) { t.Value[0]++; }

internal static nint last(this table t) {
    t = t.Clone();

    return t[len(t) - 1];
}

internal static nint total(/*[2]*/ array<nint> a) {
    a = a.Clone();

    return a[0] + a[1];
}

internal static board give(board b) {
    b = b.Clone();

    b[0] = 100;
    return b.Clone();
}

internal static T first<T>(/*[2]*/ array<T> a) {
    a = a.Clone();

    return a[0].ΔCopy();
}

internal static nint size<A>(A a)
    where A : /* ~[2]int */ IArray<nint>, new()
{ return len(a) + a[1]; }

partial struct holder {
    internal board b;
    internal ж<table> t;
}

internal static void conversions() {
    var b = new board(new nint[]{1, 2}.array());
    var t = ((table)b).Clone();
    var s = (sheet)array<nint>([3, 4]);
    fmt.Println(((array<nint>)b).Clone(), ((array<nint>)s).Clone(), ((grid)(array<nint>)t).Clone(), ((grid)(array<nint>)s).sum(), ((board)(array<nint>)s).Clone(), ((sheet)(array<nint>)b).Clone(), ((table)array<nint>([5, 6])).last());
    fmt.Println(total(b), total((array<nint>)t), total(s), give(array<nint>([7, 8])), give((board)t), first<nint>(s), size(b), size(s));

    var a = ((array<nint>)b).Clone();
    a[0] = 50;
    b[1] = 60;
    fmt.Println(a, b, t);

    b.Assign(array<nint>([9, 9]));
    a.Assign(b);
    a[1] = 1;
    b[0] = 0;
    fmt.Println(a, b, b == ((board)array<nint>([0, 9])), b != ((board)a), ((board)t) == new board(new nint[]{1, 2}.array()));

    var arr = array<nint>([4, 4]);
    var c = ((board)arr).Clone();
    arr[0] = 5;
    c.set();
    fmt.Println(arr, c);
    fmt.Printf("%T %T %T %v\n"u8, b, t, s, AreEqual(((any)b.Clone()), ((any)new board(new nint[]{0, 9}.array()))));
}

internal static void set(this ref board b) { b.Value[1] = 77; }

internal static void elements() {
    fmt.Println(GoReflect.WithElemDims(new board[]{new nint[]{1, 2}.array(), new nint[]{}.array(2)}.slice(), 2), new table[]{new nint[]{3, 4}.array()}.array(2), GoReflect.WithElemDims(new slice<sheet>(2){[1] = new nint[]{5, 6}.array()}, 2));
    var m = GoReflect.WithMapElemDims(new map<@string, board>{["a"] = new nint[]{1}.array(2), ["b"] = new nint[]{2, 3}.array()}, 2);
    var keys = new slice<@string>(0, len(m));
    foreach (var (k, vᴛ1) in m) {
        var v = vᴛ1.Clone();

        keys = append(keys, fmt.Sprint(k, v[0] + v[1]));
    }
    sort.Strings(keys);
    fmt.Println(keys, GoReflect.WithMapKeyDims(new map<table, nint>{[new nint[]{1, 2}.array()] = 3}, 2)[new table(new board(new nint[]{1, 2}.array()))]);
    var p = slice<ж<table>>([Ꮡ(new table(new board(new nint[]{8, 8}.array()))), Ꮡ(new table(new board(new nint[2].array())))]);
    p[0].bump();
    fmt.Println(p[0].Value, p[0].Value[0], p[1].Value);
    var h = new holder(b: new board(new nint[]{1, 1}.array()), t: Ꮡ(new table(new board(new nint[]{2, 2}.array()))));
    h.t.bump();
    h.b[1]++;
    fmt.Println(h.b, h.t.Value, new holder(array<nint>([6, 7]), nil));
}

internal static void nested() {
    var q = new tile(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.array());
    var r = ((array<array<nint>>)q).Clone();
    r[1][1] = 40;
    var u = ((tile)r).Clone();
    r[0][0] = 10;
    fmt.Println(q, r, u, GoReflect.WithElemDims(new tile[]{new array<nint>[]{array<nint>([5, 6])}.array(2, () => new(2)), new array<nint>[]{}.array(2, () => new(2))}.slice(), 2, 2), (((square)u))[1][1]);
    var n = new roster(new label[]{(@string)"x", (@string)"y"}.array());
    fmt.Println(n, (array<label>)n, GoReflect.WithElemDims(new roster[]{new label[]{(@string)"z"}.array(2)}.slice(), 2), (roster)array<label>([(@string)"p", (@string)"q"]));
    sheet zero = default;
    array<nint> za = zero.Clone();
    fmt.Println(zero, za, zero == ((sheet)new nint[]{}.array(2)), len(zero), ((sheet)za) == zero);
    foreach (var (i, v) in range(((sheet)array<nint>([1, 2])))) {
        fmt.Print(i, v, " ");
    }
    var sl = zero[..];
    sl[0] = 3;
    var ch = new channel<board>(1, ChanCargo.Of(null, new nint[] { 2 }));
    ch.ᐸꟷ(array<nint>([1, 5]));
    var evalᴛ1 = ᐸꟷ(ch);
    fmt.Println(zero.Clone(), evalᴛ1);
}

internal static void main() {
    conversions();
    elements();
    nested();
}

} // end main_package
