namespace go.ForeignDefinedEmbedNames;

partial class lib_package {

partial struct Base {
    internal nint id;
    public @string Name;
}
partial struct Def /*Base*/;
partial struct Def2 /*Def*/;

public static Def NewDef(@string s) { return new Def(new Base(id: 2, Name: s)); }
public static nint ID(Def d) { return d.id; }

partial struct Inner {
    public nint Kind;
    internal @string note;
}
partial struct Wrap {
    /*embed*/ public Inner Inner;
}
partial struct MD /*Wrap*/;

internal static nint Kinds⁔(/*this*/ MD m) { return m.Inner.Kind; }
internal static @string Kind⁔(/*this*/ MD m) { return "MD"; }

public static MD NewMD(nint n) { return new MD(new Wrap(new Inner(n, "n"))); }

partial struct PWrap {
    /*embed*/ public ж<Inner> Inner;
}
partial struct PMD /*PWrap*/;

internal static @string Kind⁔(/*this*/ ref PMD m) { return "PMD"; }

public static PMD NewPMD(nint n) { return new PMD(new PWrap(Ꮡ(new Inner(n, "p")))); }

partial struct Own {
    /*embed*/ public Inner Inner;
}

internal static @string Kind⁔(/*this*/ Own o) { return "Own"; }

partial struct GInner<T> {
    public T Kind;
    internal @string note;
}
partial struct Box<T> {
    internal nint id;
    public T Val;
    /*embed*/ public GInner<T> GInner;
}
partial struct DB<T> /*Box<T>*/;

internal static @string Kind⁔<T>(/*this*/ DB<T> d) { return "DB"; }

public static DB<T> NewDB<T>(T v) { return new DB<T>(new Box<T>(id: 1, Val: v.ΔCopy(), GInner: new GInner<T>(Kind: v.ΔCopy()))); }
public static nint IDOf<T>(DB<T> d) { return d.id; }

partial struct DI /*DB<nint>*/;

public static DI NewDI(nint n) { return (DI)NewDB<nint>(n); }

} // end lib_package
