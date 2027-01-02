namespace go;

using fmt = fmt_package;

partial class main_package {


public partial struct vanᴛ1 /*dyn*/ {
    public array<nint> A = new(2);
    public nint N;
}
internal static vanᴛ1 van = new();

internal static vanᴛ1 getvan() {
    return van.ΔClone();
}



partial struct Van {
    public vanᴛ1 In;
    public array<vanᴛ1> As = new(2, () => new());
}

public static vanᴛ1 Get(this Van w) {
    w = w.ΔClone();

    return w.In.ΔClone();
}

internal static void arrays() {
    Van w = new();
    w.In.AssignFrom(getvan());
    w.As[1].AssignFrom(w.In);
    fmt.Println(w.ΔClone(), w.Get());
}

partial struct Pt {
    public nint X, Y;
}

internal static void show(@string label, Pt x) { fmt.Println(label, x); }

public partial struct lit_x /*dyn*/ {
    public nint X, Y;
}

internal static void lit() { show("a", new lit_x(1, 2)); }

internal static Pt pkgv = new lit_x(5, 6);

partial interface User {
    lit_x use(lit_x _);
}


partial struct H {
    internal lit_x f;
}

internal static lit_x use(this H _, lit_x x) { return x; }

internal static partial void methods() {
    lit();
    User u = new H();
    fmt.Println(u.use(new lit_x(new Pt(3, 4).X, new Pt(3, 4).Y)), pkgv);
}

public partial struct mile /*num:nint*/;


public partial struct ganᴛ1 /*dyn*/ {
    public mile M;
    internal nint n;
}
internal static ganᴛ1 gan;


public partial interface ifaceᴛ1 /*dyn*/ {
    mile Len();
    @string name();
}
internal static ifaceᴛ1 iface;


public partial struct optᴛ1 /*dyn*/ {
    public bool On;
}
internal static map<@string, optᴛ1> opt = new map<@string, optᴛ1>{["a"] = new(true)};

public partial struct box_vR0 /*dyn*/ {
public @string Err;
}
public partial interface box_v /*dyn*/ {
    box_vR0 Close();
}

partial struct box {
    internal box_v v;
}

public static mile Len(this mile m) { return m; }
internal static @string name(this mile m) { return "mile"; }


public partial struct spelledᴛ1 /*dyn*/ {
    public uint8 B;
    public any A;
}
internal static spelledᴛ1 spelled = new spelledᴛ1(7, (@string)"s");

partial struct closer {
}

internal static box_vR0 Close(this closer _) { return new box_vR0("none"); }

public partial struct call_x /*dyn*/ {
    public nint A, B;
}

internal static nint call(call_x x) { return x.A + x.B; }

internal static nint inner() { return call(new call_x(1, 2)); }

internal partial struct main_type /*dyn*/ {
    public nint K;
}

internal static void main() {
    arrays();
    methods();
    generics();
    gan.M = 4;
    ref var w = ref heap<Wan>(new Wan(In: gan), out var Ꮡw);
    w.As = append(w.As, w.In);
    var evalᴛ1 = w.Get();
    var evalᴛ2 = Ꮡw.Ptr();
    var evalᴛ3 = inner();
    fmt.Println(w, evalᴛ1, (~evalᴛ2).M, evalᴛ3);
    iface = ((mile)3);
    fmt.Println(Measure(iface), Opts(opt), Pair.A);
    var b = new box(new closer());
    fmt.Println(Shut(b.v), Do([GoFunc("main.func1")] (call_x x) => x.B));
    var (ᴛ1, ᴛ2) = Spell(spelled);
    fmt.Println(ᴛ1, ᴛ2);
    Gen<nint> g = default;
    g.Rows = append(g.Rows, new main_type(5));
    fmt.Println(g, new hidden(@in: new main_type(6)), new Alias(Z: 1));
    fmt.Printf("%T %T\n"u8, gan, w.As);
    fmt.Println(AreEqual(((any)gan), ((any)w.In)), AreEqual(((any)w.Get()), ((any)gan)));
    @private();
}

partial struct rawA_Security /*dyn*/ {
    public slice<@string> List;
    public bool Pad;
}

public partial interface rawA_I /*dyn*/ {
    nint Total();
}

partial struct rawA_K /*dyn*/ {
    public nint Kin;
}
partial struct rawA_Kᴛ1 /*dyn*/ {
    public nint Kout;
}

partial struct rawA_L_Low /*dyn*/ {
    public nint Deep;
}

partial struct rawA_L /*dyn*/ {
    public rawA_L_Low Low;
}

partial struct rawA {
    public slice<map<@string, rawA_Security>> Security;
    public rawA_I I;
    public Func<rawA_K, rawA_Kᴛ1> K;
    public rawA_L L;
}

partial struct total /*num:nint*/;

internal static nint Total(this total t) { return (nint)t; }

internal static partial void @private() {
    var a = new rawA(I: ((total)4), K: [GoFunc("private.func1")] (rawA_K x) => new rawA_Kᴛ1(x.Kin * 2));
    a.Security = encode("k", "v");
    a.L.Low.Deep = 7;
    var b = new rawB(a.Security, a.I, a.K, a.L);
    b.L.Low.Deep++;
    var evalᴛ1 = b.I.Total();
    var evalᴛ2 = b.K(new rawA_K(3));
    fmt.Println(a.Security, a.L, b.Security[0]["k"].List, evalᴛ1, evalᴛ2, b.L);

    var n = new Shown(@base: new @base(Info: early.Info, Row: early.Row));
    n.Info.Size = 5;
    fmt.Println(n.Info, n.Row.Total(), n.Stat(), n.Info == early.Info);
}


public partial struct earlyᴛ1_Info /*dyn*/ {
    public nint Size;
}


public partial struct earlyᴛ1_F /*dyn*/ {
    public nint Stat;
}

partial struct earlyᴛ1 /*dyn*/ {
    public earlyᴛ1_Info Info;
    public rawA_I Row;
    public Func<earlyᴛ1_F> F;
}
[GoLazy] partial class lazyᴛearly { internal static earlyᴛ1 early = new earlyᴛ1(Row: ((total)6)); }

} // end main_package
