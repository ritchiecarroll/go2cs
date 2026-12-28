global using Row = go.UnnamedTypesInTypes.lib_package.Box<go.UnnamedTypesInTypes.lib_package.Page_Two>;
global using Rows = go.map<go.UnnamedTypesInTypes.lib_package.Tableᴛ1, go.UnnamedTypesInTypes.lib_package.Box<go.UnnamedTypesInTypes.lib_package.Page_Two>>;

namespace go.UnnamedTypesInTypes;

partial class lib_package {

partial struct Box<T> {
    public T V;
}

internal static T Get⁔<T>(/*this*/ Box<T> b) { return b.V.ΔCopy(); }

public partial struct Page_Index /*dyn*/ {
    public @string B;
}

public partial struct Page_Two /*dyn*/ {
    public nint X;
}
public partial struct Page_Twoᴛ1_Y /*dyn*/ {
    public nint Z;
}

public partial struct Page_Twoᴛ1 /*dyn*/ {
    public slice<Page_Twoᴛ1_Y> Y;
}
public partial struct Page_Twoᴛ2 /*dyn*/ {
    public nint P;
}
public partial struct Page_Twoᴛ3 /*dyn*/ {
    public nint Q;
}

partial struct Page {
    public slice<Box<Load_type>> Rows;
    public map<Page_Indexᴛ1, Page_Index> Index;
    public Func<Page_Two, Page_Twoᴛ1, (Page_Twoᴛ2, Page_Twoᴛ3)> Two;
}

public partial struct hidden_M /*dyn*/ {
    public nint J;
}

partial struct hidden {
    public map<hidden_Mᴛ1, hidden_M> M;
}

public partial struct Tableᴛ1 /*dyn*/ {
    public @string K;
}

partial struct Table /*map[Tableᴛ1, Box<Tableᴛ2>]*/;

public partial struct Funcsᴛ1 /*dyn*/ {
    public nint Y;
}

partial struct Funcs /*map[@string, Func<nint, Funcsᴛ1>]*/;


public partial struct Globalᴛ1 /*dyn*/ {
    public nint W;
}
public static readonly ж<map<Globalᴛ2, Globalᴛ1>> ᏑGlobal = new StaticBox<map<Globalᴛ2, Globalᴛ1>>(new map<Globalᴛ2, Globalᴛ1>{[new(1)] = new(2)});
public static ref map<Globalᴛ2, Globalᴛ1> Global => ref ((StaticBox<map<Globalᴛ2, Globalᴛ1>>)ᏑGlobal).ValueSlot;

public static Row Make(nint x) { return new Row(new Page_Two(x)); }

public partial struct Load_R1 /*dyn*/ {
    public nint R;
}

public partial struct Load_type /*dyn*/ {
    public nint N;
}

public static (Page, map<Load_typeᴛ1, Load_R1>) Load(map<Page_Indexᴛ1, Page_Index> m) {
    var h = new hidden(M: new map<hidden_Mᴛ1, hidden_M>{[new(1)] = new(2)});
    var p = new Page(Index: m);
    p.Rows = append(p.Rows, new Box<Load_type>(new Load_type(len(h.M))));
    p.Two = [GoFunc("Load.func1")] (Page_Two a, Page_Twoᴛ1 b) => (new Page_Twoᴛ2(a.X), new Page_Twoᴛ3(b.Y[0].Z));
    return (p, new map<Load_typeᴛ1, Load_R1>{[new(3)] = new(4)});
}

public partial struct Page_Indexᴛ1 /*dyn*/ {
    public nint A;
}

public partial struct hidden_Mᴛ1 /*dyn*/ {
    public nint H;
}

public partial interface Tableᴛ2 /*dyn*/ {
    @string String();
}

public partial struct Globalᴛ2 /*dyn*/ {
    public nint G;
}

public partial struct Load_typeᴛ1 /*dyn*/ {
    public nint L;
}

} // end lib_package
