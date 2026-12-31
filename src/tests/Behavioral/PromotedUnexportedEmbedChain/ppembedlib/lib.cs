namespace go.go;

partial class ppembedlib_package {

partial struct BaseNode {
    internal slice<@string> children;
}

internal static void Add⁔(/*this*/ ref BaseNode n, @string s) { n.children = append(n.children, s); }
internal static nint Count⁔(/*this*/ ref BaseNode n) { return len(n.children); }
internal static @string Last⁔(/*this*/ ref BaseNode n) { return n.children[len(n.children) - 1]; }

partial struct BaseInline {
    /*embed*/ public BaseNode BaseNode;
}

partial struct baseLink {
    /*embed*/ public BaseInline BaseInline;
    public @string Dest;
}

partial struct Link {
    /*embed*/ internal baseLink baseLink;
}

partial struct inner {
    /*embed*/ public BaseNode BaseNode;
}

partial struct Inline {
    /*embed*/ internal inner inner;
}

partial struct Image {
    /*embed*/ public Inline Inline;
}

partial struct Para {
    /*embed*/ public BaseNode BaseNode;
}

partial struct emphBase {
    /*embed*/ public BaseNode BaseNode;
}

partial struct Emph {
    /*embed*/ internal emphBase emphBase;
}

partial struct tagBase {
    internal nint bumps;
}

internal static nint Bump⁔(/*this*/ ref tagBase t) {
    t.bumps++;
    return t.bumps;
}

partial struct Tag {
    /*embed*/ internal tagBase tagBase;
}

public static ж<Link> NewLink(@string dest) {
    var l = Ꮡ(new Link());
    l.Dest = dest;
    return l;
}

partial struct album {
    /*embed*/ public BaseNode BaseNode;
}

partial struct Album {
    /*embed*/ internal ж<album> album;
}

public static Album NewAlbum() { return new Album(Ꮡ(new album())); }

partial struct shelf<T> {
    /*embed*/ public BaseNode BaseNode;
    internal T last;
}

partial struct Shelf {
    /*embed*/ internal ж<shelf<nint>> shelf;
}

public static Shelf NewShelf() { return new Shelf(Ꮡ(new shelf<nint>())); }

partial struct gauge {
    internal nint reads;
}

internal static nint Read⁔(/*this*/ ref gauge g) {
    g.reads++;
    return g.reads;
}

partial struct Gauge {
    /*embed*/ internal ж<gauge> gauge;
}

public static Gauge NewGauge() { return new Gauge(Ꮡ(new gauge())); }

} // end ppembedlib_package
