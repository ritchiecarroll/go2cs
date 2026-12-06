namespace go.ForeignUnexportedPtrEmbed;

partial class lib_package {

partial struct @base {
    internal nint b;
}

internal static void IncB⁔(/*this*/ ref @base p) { p.b++; }

internal static nint B⁔(/*this*/ ref @base p) { return p.b; }

partial struct obj {
    internal nint o;
}

internal static void IncO⁔(/*this*/ ref obj p) { p.o++; }

internal static nint O⁔(/*this*/ obj p) { return p.o; }

partial struct Outer {
    /*embed*/ internal @base @base;
    /*embed*/ internal ж<obj> obj;
}

public static Outer New() { return new Outer(obj: Ꮡ(new obj())); }

partial struct Obj {
    internal nint n;
}

internal static void IncN⁔(/*this*/ ref Obj p) { p.n++; }

internal static nint N⁔(/*this*/ ref Obj p) { return p.n; }

partial struct Wrap {
    /*embed*/ public ж<Obj> Obj;
}

public static Wrap NewWrap() { return new Wrap(Ꮡ(new Obj())); }

} // end lib_package
