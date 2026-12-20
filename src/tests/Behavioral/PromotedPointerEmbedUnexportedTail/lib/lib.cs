namespace go.PromotedPointerEmbedUnexportedTail;

using fmt = fmt_package;
using far = go.PromotedPointerEmbedUnexportedTail.far_package;
using go.PromotedPointerEmbedUnexportedTail;

partial class lib_package {

partial struct lister<T> {
    internal slice<T> items;
}

internal static void Add⁔<T>(/*this*/ ref lister<T> l, T v) { l.items = append(l.items, v.ΔCopy()); }
internal static slice<T> List⁔<T>(/*this*/ ref lister<T> l) { return l.items; }
internal static nint Count⁔<T>(/*this*/ ref lister<T> l) { return len(l.items); }

partial struct Client<T> {
    /*embed*/ internal lister<T> lister;
    public @string Name;
}

public static ж<Client<T>> NewClient<T>(@string name) { return Ꮡ(new Client<T>(Name: name)); }

partial struct counter {
    internal nint n;
}

internal static nint Bump⁔(/*this*/ ref counter c) {
    c.n++;
    return c.n;
}

internal static nint Read⁔(/*this*/ counter c) { return c.n; }

internal static void Show⁔(/*this*/ counter c) { fmt.Println("show", c.n); }

partial struct Plain {
    /*embed*/ internal counter counter;
}

partial struct mid {
    /*embed*/ internal counter counter;
}

partial struct Deep {
    /*embed*/ internal mid mid;
}

partial struct Tally {
    internal nint total;
}

internal static nint Plus⁔(/*this*/ ref Tally t, nint n) {
    t.total += n;
    return t.total;
}

internal static nint Total⁔(/*this*/ Tally t) { return t.total; }

internal static void Report⁔(/*this*/ Tally t) { fmt.Println("report", t.total); }
internal static void Send⁔(/*this*/ Tally t, channel/*<-*/<nint> c) { c.ᐸꟷ(t.total); }

partial struct Open {
    /*embed*/ public Tally Tally;
}

partial struct Inner {
    /*embed*/ internal counter counter;
}

partial struct Outer {
    /*embed*/ public Inner Inner;
}

partial struct wrap {
    /*embed*/ public Tally Tally;
}

partial struct Rev {
    /*embed*/ internal wrap wrap;
}

partial struct Third {
    /*embed*/ public go.PromotedPointerEmbedUnexportedTail.far_package.Shell Shell;
}

partial struct PtrIn {
    /*embed*/ internal ж<counter> counter;
}

public static ж<PtrIn> NewPtrIn() { return Ꮡ(new PtrIn(Ꮡ(new counter()))); }

partial struct link {
    /*embed*/ public ж<Tally> Tally;
}

partial struct Chain {
    /*embed*/ internal link link;
}

public static ж<Chain> NewChain() { return Ꮡ(new Chain(new link(Ꮡ(new Tally())))); }

partial struct grid {
    internal array<nint> cells = new(2);
}

internal static void Set⁔(/*this*/ ref grid g, nint i, nint v) { g.cells[i] = v; }

internal static nint Sum⁔(/*this*/ grid g) {
    g = g.ΔClone();

    return g.cells[0] + g.cells[1];
}

partial struct GridIn {
    /*embed*/ internal ж<grid> grid;
}

public static ж<GridIn> NewGridIn() { return Ꮡ(new GridIn(Ꮡ(new grid()))); }

partial struct link2 {
    /*embed*/ public Tally Tally;
}

partial struct Chain2 {
    /*embed*/ internal ж<link2> link2;
}

public static ж<Chain2> NewChain2() { return Ꮡ(new Chain2(Ꮡ(new link2()))); }

partial struct Cells {
    internal array<nint> cells = new(2);
}

internal static void Put⁔(/*this*/ ref Cells c, nint i, nint v) { c.cells[i] = v; }

internal static nint Both⁔(/*this*/ Cells c) {
    c = c.ΔClone();

    return c.cells[0] + c.cells[1];
}

partial struct gate {
    /*embed*/ public ж<Cells> Cells;
}

partial struct Board {
    /*embed*/ internal gate gate;
}

public static ж<Board> NewBoard() { return Ꮡ(new Board(new gate(Ꮡ(new Cells())))); }

} // end lib_package
