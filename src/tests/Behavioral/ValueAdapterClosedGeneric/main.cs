namespace go;

using fmt = fmt_package;
using clock = ValueAdapterClosedGeneric.clock_package;
using ifc = ValueAdapterClosedGeneric.ifc_package;
using ValueAdapterClosedGeneric;

partial class main_package {

partial interface Nower<T> {
    T Now();
}

partial interface Source<T> {
    T Now();
}

internal static void main() {
    Nower<nint> a = new clock_RealᴠNower<nint>(new clock.Real(N: 1));
    fmt.Println("local, int arg:", a.Now());

    ifc.Getter<nint> b = new clock_RealᴠGetter<nint>(new clock.Real(N: 2));
    fmt.Println("foreign, int arg:", b.Now());

    Nower<@string> c = new clock_LabelᴠNower<string>(new clock.Label(S: "local, string arg"));
    fmt.Println(c.Now());

    ifc.Getter<@string> d = new clock_LabelᴠGetter<string>(new clock.Label(S: "foreign, string arg"));
    fmt.Println(d.Now());

    Nower<clock.ID> e = new clock_StampᴠID>(new clock.Stamp(V: 5));
    fmt.Println("local, named arg:", e.Now());

    ifc.Getter<clock.ID> f = new clock_StampᴠID>(new clock.Stamp(V: 6));
    fmt.Println("foreign, named arg:", f.Now());

    Source<nint> g = new clock_RealᴠSource<nint>(new clock.Real(N: 7));
    ifc.Source h = new clock_RealᴠSource(new clock.Real(N: 8));
    fmt.Println("collision:", g.Now(), h.Name());
}

} // end main_package
