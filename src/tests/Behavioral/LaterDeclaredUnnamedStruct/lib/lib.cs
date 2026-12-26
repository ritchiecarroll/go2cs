namespace go.LaterDeclaredUnnamedStruct;

partial class lib_package {

partial interface Namer {
    @string Name();
}

partial interface Sizer {
    nint Size();
}

partial struct Item {
    public nint N;
}

internal static @string Name⁔(/*this*/ Item i) { return "lib item"; }
internal static nint Size⁔(/*this*/ Item i) { return i.N; }


public partial struct Pairᴛ1 /*dyn*/ {
    /*embed*/ public Namer Namer;
    /*embed*/ public Sizer Sizer;
}
public static readonly ж<Pairᴛ1> ᏑPair = new StaticBox<Pairᴛ1>(new Pairᴛ1(new Item(1), new Item(2)));
public static ref Pairᴛ1 Pair => ref ((StaticBox<Pairᴛ1>)ᏑPair).ValueSlot;

} // end lib_package
