namespace go.ForeignUnnamedStructInterface;

partial class lib_package {

partial struct Common {
    public @string Type;
}

internal static @string Kind⁔(/*this*/ ref Common c) { return c.Type; }
internal static void Rename⁔(/*this*/ ref Common c, @string s) { c.Type = s; }
internal static @string String⁔(/*this*/ ref Common c) { return "<"u8 + c.Type + ">"u8; }

partial struct Value {
    public nint N;
}

internal static nint Num⁔(/*this*/ Value v) { return v.N; }
internal static @string Error⁔(/*this*/ Value v) { return "value error"; }

partial struct Doc_Part /*dyn*/ {
    /*embed*/ public Common Common;
    public @string Year;
}

partial struct Doc_Val /*dyn*/ {
    /*embed*/ public Value Value;
    public @string S;
}

partial struct Doc_List_Deep /*dyn*/ {
    /*embed*/ public Common Common;
    public nint Size;
}

partial struct Doc_List /*dyn*/ {
    /*embed*/ public ж<Common> Common;
    public ж<Doc_List_Deep> Deep;
}

partial struct Doc {
    public ж<Doc_Part> Part;
    public Doc_Val Val;
    public slice<ж<Doc_List>> List;
}

public static ж<Doc> New() {
    var d = Ꮡ(new Doc(Part: Ꮡ(new Doc_Part(new Common("part"), "y"))
    ));
    d.Val.N = 7;
    d.List = append(d.List, Ꮡ(new Doc_List(Common: Ꮡ(new Common("listed")), Deep: Ꮡ(new Doc_List_Deep(new Common("deep"), 3))
    )));
    return d;
}

public static any Part(ж<Doc> Ꮡd) {
    ref var d = ref Ꮡd.DerefOrNull();

    return d.Part.OrTypedNil();
}

} // end lib_package
