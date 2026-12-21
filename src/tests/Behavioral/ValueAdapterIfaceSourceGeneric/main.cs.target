namespace go;

using fmt = fmt_package;
using clock = ValueAdapterIfaceSourceGeneric.clock_package;
using ifc = ValueAdapterIfaceSourceGeneric.ifc_package;
using ValueAdapterIfaceSourceGeneric;

partial class main_package {

partial interface Nower<T> {
    T Get();
}

partial interface LGetter<T> {
    T Get();
    @string Name();
}

partial interface Namer {
    @string Name();
}

partial interface IntGetter {
    nint Get();
}

internal static Nower<T> conv<T>(ifc.Getter<T> b) { return ifc_GetterᴠNower<T>.ᐧFrom(b); }

internal static partial void main() {
    ifc.Getter<nint> b = new clock_RealᴠGetter(new clock.Real(V: 1));
    ifc.Getter<@string> s = new clock_TextᴠGetter(new clock.Text(S: "two"));
    ifc.Getter<clock.ID> d = new clock_StampᴠGetter(new clock.Stamp(V: 3));

    Nower<nint> i = ifc_GetterᴠNower<nint>.ᐧFrom(b);
    Nower<@string> j = ifc_GetterᴠNower<@string>.ᐧFrom(s);
    Nower<clock.ID> k = ifc_GetterᴠNower<clock.ID>.ᐧFrom(d);
    fmt.Println("foreign source:", i.Get(), j.Get(), k.Get());

    LGetter<nint> lb = new clock_RealᴠLGetter(new clock.Real(V: 4));
    LGetter<@string> ls = new clock_TextᴠLGetter(new clock.Text(S: "five"));
    Nower<nint> li = LGetterᴠNower<nint>.ᐧFrom(lb);
    Nower<@string> lj = LGetterᴠNower<@string>.ᐧFrom(ls);
    fmt.Println("local source:", li.Get(), lj.Get());

    Namer n1 = ifc_GetterᴠNamer<nint>.ᐧFrom(b);
    Namer n2 = ifc_GetterᴠNamer<@string>.ᐧFrom(s);
    fmt.Println("plain target:", n1.Name(), n2.Name());

    IntGetter g = ifc_GetterᴠIntGetter.ᐧFrom(b);
    fmt.Println("closed pair:", g.Get());

    fmt.Println("generic function:", conv<nint>(b).Get(), conv<@string>(s).Get());

    ifc.Plain p = new clock_TextᴠPlain(new clock.Text(S: "six"));
    Nower<@string> q = ifc_PlainᴠNower.ᐧFrom(p);
    fmt.Println("plain source:", q.Get());

    var (back, ok) = i._<ifc.Getter<nint>>(ᐧ); if (ok) {
        fmt.Println("assert back:", back.Name());
    }

    ifc.Getter<label> gl = new tagged();
    Stringed<label> sl = ifc_GetterᴠStringed<label>.ᐧFrom(gl);
    fmt.Println("constrained target:", sl.Get().String(), convS<label>(gl).Get().String());
}

partial interface Str {
    @string String();
}

partial interface Stringed<T> 
    where T : Str{
    T Get();
}

partial struct label /*@string*/;

internal static @string String(this label l) { return "label "u8 + ((@string)l); }

partial struct tagged {
}

internal static label Get(this tagged _) { return (@string)"x"; }
internal static @string Name(this tagged _) { return "tagged"; }

internal static Stringed<T> convS<T>(ifc.Getter<T> g)
    where T : Str
{ return ifc_GetterᴠStringed<T>.ᐧFrom(g); }

} // end main_package
