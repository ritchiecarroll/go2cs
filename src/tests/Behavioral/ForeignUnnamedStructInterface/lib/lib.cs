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

public partial struct Doc_Part /*dyn*/ {
    /*embed*/ public Common Common;
    public @string Year;
}

public partial struct Doc_Val /*dyn*/ {
    /*embed*/ public Value Value;
    public @string S;
}

public partial struct Doc_List_Deep /*dyn*/ {
    /*embed*/ public Common Common;
    public nint Size;
}

public partial struct Doc_List /*dyn*/ {
    /*embed*/ public ж<Common> Common;
    public ж<Doc_List_Deep> Deep;
}

public partial struct Doc_One_Two_Three_Four /*dyn*/ {
    /*embed*/ public Common Common;
    public nint Leaf;
}

public partial struct Doc_One_Two_Three /*dyn*/ {
    /*embed*/ public Common Common;
    public slice<ж<Doc_One_Two_Three_Four>> Four;
}

public partial struct Doc_One_Two /*dyn*/ {
    /*embed*/ public Common Common;
    public slice<ж<Doc_One_Two_Three>> Three;
}

public partial struct Doc_One /*dyn*/ {
    /*embed*/ public Common Common;
    public slice<ж<Doc_One_Two>> Two;
}

partial struct Doc {
    public ж<Doc_Part> Part;
    public Doc_Val Val;
    public slice<ж<Doc_List>> List;
    public slice<ж<Doc_One>> One;
}

public static ж<Doc> New() {
    var d = Ꮡ(new Doc(Part: Ꮡ(new Doc_Part(new Common("part"), "y"))
    ));
    d.Val.N = 7;
    d.List = append(d.List, Ꮡ(new Doc_List(Common: Ꮡ(new Common("listed")), Deep: Ꮡ(new Doc_List_Deep(new Common("deep"), 3))
    )));
    d.One = new slice<ж<Doc_One>>(1);
    fill(ref (Ꮡ(d.One, 0)).DerefOrNull()).Value.Type = "one";
    var one = d.One[0];
    one.Value.Two = append((~one).Two, (ж<Doc_One_Two>)(nil));
    fill(ref (Ꮡ((~one).Two, 0)).DerefOrNull()).Value.Type = "two";
    var two = (~one).Two[0];
    two.Value.Three = append((~two).Three, (ж<Doc_One_Two_Three>)(nil));
    fill(ref (Ꮡ((~two).Three, 0)).DerefOrNull()).Value.Type = "three";
    var three = (~two).Three[0];
    three.Value.Four = append((~three).Four, (ж<Doc_One_Two_Three_Four>)(nil));
    fill(ref (Ꮡ((~three).Four, 0)).DerefOrNull()).Value.Type = "four";
    return d;
}

internal static ж<T> fill<T>(ref ж<T> p) {
    p = @new<T>();
    return p;
}

public static any Part(ж<Doc> Ꮡd) {
    ref var d = ref Ꮡd.DerefOrNull();

    return d.Part.OrTypedNil();
}

partial interface Namer {
    @string Name();
}

partial struct Item {
}

internal static @string Name⁔(/*this*/ Item _) { return "item"; }

partial struct Label {
    public @string Text;
}

internal static @string Name⁔(/*this*/ ref Label l) { return l.Text; }


public partial struct Shownᴛ1 /*dyn*/ {
    /*embed*/ public Namer Namer;
}
public static readonly ж<Shownᴛ1> ᏑShown = new StaticBox<Shownᴛ1>(new Shownᴛ1(new Item()));
public static ref Shownᴛ1 Shown => ref ((StaticBox<Shownᴛ1>)ᏑShown).ValueSlot;


public partial struct Δtype /*dyn*/ {
    /*embed*/ public Label Label;
    public nint N;
}
public static ж<Δtype> Ptr = Ꮡ(new Δtype(new Label("label"), 1));

public static Namer Own = new ΔtypeжNamer(Ptr);

public static partial @string OverPart<F>(F f, ж<Doc> Ꮡd)
    where F : /* ~func(*struct{ForeignUnnamedStructInterface/lib.Common; Year string}) string */ global::System.Delegate
{
    ref var d = ref Ꮡd.DerefOrNull();

    return global::go.golib.GoFuncConversion.As<Func<ж<Doc_Part>, @string>>(f)(d.Part);
}

public static partial nint OverVal<F>(F f, ж<Doc> Ꮡd)
    where F : /* ~func(struct{ForeignUnnamedStructInterface/lib.Value; S string}) int */ global::System.Delegate
{
    ref var d = ref Ꮡd.DerefOrNull();

    return global::go.golib.GoFuncConversion.As<Func<Doc_Val, nint>>(f)(d.Val);
}

} // end lib_package
