namespace go;

using fmt = fmt_package;
using lib = ForeignUnnamedStructInterface.lib_package;
using ForeignUnnamedStructInterface;
using System.Runtime.CompilerServices;
using ꓸꓸꓸKinder = variadic<main_package.Kinder>;

partial class main_package {

partial interface Kinder {
    @string Kind();
}

partial interface Renamer :
    Kinder
{
    void Rename(@string _);
}

partial interface Nummer {
    nint Num();
}

internal static partial @string kind(Kinder k) { return k.Kind(); }

internal static partial slice<@string> /*all*/ kinds(params ꓸꓸꓸKinder ksʗp) {
    slice<@string> all = default;
    var ks = ksʗp.sslice();

    foreach (var (_, k) in range(ks)) {
        all = append(all, k.Kind());
    }
    return all;
}

internal static partial nint num(Nummer n) { return n.Num(); }

internal static Kinder result(ref lib.Doc d) { return new lib_Doc_PartжKinder(d.Part); }

internal static (Kinder, error) two(ref lib.Doc d) { return (new lib_Doc_PartжKinder(d.Part), new lib_Doc_Valᴠerror(d.Val)); }

partial struct holder {
    internal Kinder k;
}

internal partial struct main_own /*dyn*/ {
    /*embed*/ public ForeignUnnamedStructInterface.lib_package.Value Value;
    public nint T;
}

internal partial struct main_type /*dyn*/ {
    /*embed*/ public ForeignUnnamedStructInterface.lib_package.Common Common;
    public bool B;
}

internal partial struct main_typeᴛ1 /*dyn*/ {
    /*embed*/ public ForeignUnnamedStructInterface.lib_package.Common Common;
}

internal static partial void main() {
    var d = lib.New();

    fmt.Println("argument", kind(new lib_Doc_PartжKinder(d.Part)), kinds(new lib_Doc_PartжKinder(d.Part), new lib_Doc_ListжKinder(d.List[0]), new lib_Doc_List_DeepжKinder((~d.List[0]).Deep)));
    Kinder k = new lib_Doc_PartжKinder(d.Part);
    fmt.Println("variable", k.Kind());
    k = new lib_Doc_ListжKinder(d.List[0]);
    fmt.Println("assignment", k.Kind());
    fmt.Println("result", result(ref (d).DerefOrNull()).Kind());
    (k, var err) = two(ref (d).DerefOrNull());
    fmt.Println("results", k.Kind(), err);
    fmt.Println("elements", slice<Kinder>([new lib_Doc_PartжKinder(d.Part)])[0].Kind(), new map<@string, Kinder>{["a"] = new lib_Doc_PartжKinder(d.Part)}["a"].Kind(), new holder(new lib_Doc_PartжKinder(d.Part)).k.Kind(), new holder(k: new lib_Doc_PartжKinder(d.Part)).k.Kind());
    fmt.Println("converted", ((Kinder)new lib_Doc_PartжKinder(d.Part)).Kind(), ((Nummer)new lib_Doc_ValᴠNummer(d.Val)).Num());
    var ch = new channel<Kinder>(1);
    ch.ᐸꟷ(new lib_Doc_PartжKinder(d.Part));
    fmt.Println("sent", (ᐸꟷ(ch)).Kind());

    foreach (var (_, one) in range(d.One)) {
        foreach (var (_, twoΔ1) in range((~one).Two)) {
            foreach (var (_, three) in range((~twoΔ1).Three)) {
                fmt.Println("levels", kind(new lib_Doc_OneжKinder(one)), kind(new lib_Doc_One_TwoжKinder(twoΔ1)), kind(new lib_Doc_One_Two_ThreeжKinder(three)), kind(new lib_Doc_One_Two_Three_FourжKinder((~three).Four[0])));
            }
        }
    }

    fmt.Stringer s = new lib_Doc_PartжStringer(d.Part);
    err = new lib_Doc_Valᴠerror(d.Val);
    fmt.Println("third package", s, err, s.String(), err.Error());

    Renamer r = new lib_Doc_PartжRenamer(d.Part);
    r.Rename("new");
    var n = ((Nummer)new lib_Doc_ValᴠNummer(d.Val));
    d.Val.N = 8;
    var evalᴛ1 = k.Kind();
    var evalᴛ2 = n.Num();
    var evalᴛ3 = num(new lib_Doc_ValᴠNummer(d.Val));
    fmt.Println("shared and copied", (~d.Part).Type, evalᴛ1, evalᴛ2, evalᴛ3);

    fmt.Println("equal", AreEqual(((Kinder)new lib_Doc_PartжKinder(d.Part)), ((Kinder)new lib_Doc_PartжKinder(d.Part))), AreEqual(((Kinder)new lib_Doc_PartжKinder(d.Part)), ((Kinder)new lib_Doc_ListжKinder(d.List[0]))), AreEqual(((any)k), lib.Part(d)), AreEqual(((any)k), ((any)d.Part.OrTypedNil())), AreEqual(((Nummer)new lib_Doc_ValᴠNummer(d.Val)), ((Nummer)new lib_Doc_ValᴠNummer(d.Val))));
    var (p, ok) = k._<ж<ForeignUnnamedStructInterface.lib_package.Doc_Part>>(ᐧ);
    fmt.Println("asserted back", ok, p == d.Part);
    var (_, isNummer) = k._<Nummer>(ᐧ);
    var (_, isRenamer) = k._<Renamer>(ᐧ);
    fmt.Println("asserted on", isNummer, isRenamer);
    fmt.Printf("%T %T\n"u8, k, n);

    var own = new main_own(new lib.Value(N: 9), 1);
    fmt.Println("own", num(own), ((Nummer)own).Num(), kind(new main_typeжKinder(Ꮡ(new main_type(new lib.Common(Type: "literal"), true)))));

    fmt.Println("own in a field", new holder(new main_typeᴛ1жKinder(Ꮡ(new main_typeᴛ1(new lib.Common(Type: "field"))))).k.Kind());

    lib.Namer shown = lib.Shown, label = new lib_ΔtypeжNamer(lib.Ptr);
    fmt.Println("at home", shown.Name(), label.Name(), AreEqual(label, lib.Own), AreEqual(shown, ((lib.Namer)lib.Shown)));

    fmt.Println("spelled here", lib.OverPart([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] @string (ж<ForeignUnnamedStructInterface.lib_package.Doc_Part> pΔ1) => {
        Renamer rΔ1 = new lib_Doc_PartжRenamer(pΔ1);
        return rΔ1.Kind() + kind(new lib_Doc_PartжKinder(pΔ1));
    }, d), lib.OverVal([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] nint (ForeignUnnamedStructInterface.lib_package.Doc_Val x) => {
        Nummer nΔ1 = new lib_Doc_ValᴠNummer(x);
        return nΔ1.Num() + num(new lib_Doc_ValᴠNummer(x));
    }, d));
    ForeignUnnamedStructInterface.lib_package.Doc_Val local = d.Val;
    Nummer ln = new lib_Doc_ValᴠNummer(local);
    fmt.Println("variable of the type", ln.Num(), AreEqual(ln, ((Nummer)new lib_Doc_ValᴠNummer(d.Val))));

    d.Part = default;
    k = new lib_Doc_PartжKinder(d.Part);
    fmt.Println("nil pointer", k == nil, ((any)k) == nil);

    fields();
    hidden();
}

} // end main_package
