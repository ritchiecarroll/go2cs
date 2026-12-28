namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct node {
    public @string ID;
}

internal static void set(this ref node n, @string s) { n.ID = s; }
internal static @string String(this node n) { return "<"u8 + n.ID + ">"u8; }

partial interface setter {
    void set(@string _);
}

internal partial struct addr_a /*dyn*/ {
    public paᴛ1_Removed Removed;
}

internal partial struct addr_b /*dyn*/ {
    public paᴛ1_Removed Added;
}

internal static ж<node> addr() {
    addr_a a = new();
    ref var b = ref heap(new addr_b(), out var Ꮡb);
    b.Added.Item.ID = "b";
    a.Removed.Item.ID = "a";
    return Ꮡb.of(addr_b.ᏑAdded).of(paᴛ1_Removed.ᏑItem).of(paᴛ1_Removed_Item.Ꮡnode);
}

internal partial struct first_a /*dyn*/ {
    public paᴛ1_Removed Removed;
}

internal partial struct first_b /*dyn*/ {
    public paᴛ1_Removed Added;
}

internal static ж<node> first() {
    first_a a = new();
    a.Removed.Item.ID = "a";
    ref var b = ref heap(new first_b(), out var Ꮡb);
    b.Added.Item.ID = "first";
    return Ꮡb.of(first_b.ᏑAdded).of(paᴛ1_Removed.ᏑItem).of(paᴛ1_Removed_Item.Ꮡnode);
}

internal partial struct second_a /*dyn*/ {
    public paᴛ1_Removed Removed; /*`json:"r"`*/
}

internal partial struct second_b /*dyn*/ {
    public paᴛ1_Removed Added; /*`json:"a"`*/
}

internal static ж<node> second(nint k) {
    if (k == 0) {
        ref var a = ref heap(new second_a(), out var Ꮡa);
        return Ꮡa.of(second_a.ᏑRemoved).of(paᴛ1_Removed.ᏑItem).of(paᴛ1_Removed_Item.Ꮡnode);
    }
    ref var b = ref heap(new second_b(), out var Ꮡb);
    b.Added.Item.ID = "second";
    return Ꮡb.of(second_b.ᏑAdded).of(paᴛ1_Removed.ᏑItem).of(paᴛ1_Removed_Item.Ꮡnode);
}

internal partial struct moreLevels_a_X_Y_Z /*dyn*/ {
    public @string S;
    public nint N;
}

internal partial struct moreLevels_a_X_Y /*dyn*/ {
    public moreLevels_a_X_Y_Z Z;
}

internal partial struct moreLevels_a_X /*dyn*/ {
    public moreLevels_a_X_Y Y;
}

internal partial struct moreLevels_a /*dyn*/ {
    public moreLevels_a_X X;
}

internal partial struct moreLevels_b /*dyn*/ {
    public moreLevels_a_X W;
}

internal partial struct moreLevels_c /*dyn*/ {
    public moreLevels_a_X_Y Q;
}

internal static (ж<@string>, ж<nint>) moreLevels() {
    moreLevels_a a = default;
    ref var b = ref heap(new moreLevels_b(), out var Ꮡb);
    ref var c = ref heap(new moreLevels_c(), out var Ꮡc);
    c.Q.Z.N = 5;
    b.W.Y.Z.S = "deep";
    a.X.Y.Z.S = "no";
    return (Ꮡb.of(moreLevels_b.ᏑW).of(moreLevels_a_X.ᏑY).of(moreLevels_a_X_Y.ᏑZ).of(moreLevels_a_X_Y_Z.ᏑS), Ꮡc.of(moreLevels_c.ᏑQ).of(moreLevels_a_X_Y.ᏑZ).of(moreLevels_a_X_Y_Z.ᏑN));
}

internal partial struct slices_a_L /*dyn*/ {
    public paᴛ1_Removed_Item In;
}

internal partial struct slices_a /*dyn*/ {
    public slice<slices_a_L> L;
}

internal partial struct slices_b /*dyn*/ {
    public slice<slices_a_L> M;
}

internal partial struct slices_c_A_In /*dyn*/ {
    public @string S;
}

internal partial struct slices_c_A /*dyn*/ {
    public slices_c_A_In In;
}

internal partial struct slices_c /*dyn*/ {
    public array<slices_c_A> A = new(2);
}

internal partial struct slices_d /*dyn*/ {
    public array<slices_c_A> B = new(2);
}

internal static (ж<node>, ж<@string>) slices() {
    slices_a a = default;
    slices_b b = default;
    b.M = append(b.M, new slices_a_L(new paᴛ1_Removed_Item(new node("slice"))));
    slices_c c = new();
    ref var d = ref heap(new slices_d(), out var Ꮡd);
    d.B[1].In.S = "array";
    _ = a;
    _ = c;
    return (Ꮡ(b.M, 0).of(slices_a_L.ᏑIn).of(paᴛ1_Removed_Item.Ꮡnode), Ꮡd.at(slices_d.ᏑB, 1).of(slices_c_A.ᏑIn).of(slices_c_A_In.ᏑS));
}

internal partial struct pointers_a_P /*dyn*/ {
    public paᴛ1_Removed_Item In;
}

internal partial struct pointers_a /*dyn*/ {
    public ж<pointers_a_P> P;
}

internal partial struct pointers_b /*dyn*/ {
    public ж<pointers_a_P> Q;
}

internal static ж<node> pointers() {
    pointers_a a = default;
    pointers_b b = default;
    b.Q = Ꮡ(new pointers_a_P());
    b.Q.Value.In.ID = "pointer";
    _ = a;
    return b.Q.of(pointers_a_P.ᏑIn).of(paᴛ1_Removed_Item.Ꮡnode);
}

internal partial struct calls_a_One /*dyn*/ {
    public paᴛ1_Removed_Item In;
}

internal partial struct calls_a /*dyn*/ {
    public calls_a_One One;
}

internal partial struct calls_b /*dyn*/ {
    public calls_a_One Two;
}

internal static partial @string calls() {
    calls_a a = new();
    ref var b = ref heap(new calls_b(), out var Ꮡb);
    Ꮡb.of(calls_b.ᏑTwo).of(calls_a_One.ᏑIn).of(paᴛ1_Removed_Item.Ꮡnode).set("called");
    setter s = new paᴛ1_Removed_Itemжsetter(Ꮡb.of(calls_b.ᏑTwo).of(calls_a_One.ᏑIn));
    var f = Ꮡb.of(calls_b.ᏑTwo).of(calls_a_One.ᏑIn).set;
    f(b.Two.In.ID + " twice"u8);
    s.set(b.Two.In.ID + "!"u8);
    var @in = b.Two.In;
    a.One.In = @in;
    var pin = Ꮡb.of(calls_b.ᏑTwo).of(calls_a_One.ᏑIn);
    pin.Value.ID += "?"u8;
    return fmt.Sprint(b.Two.In, a.One.In, @in, pin.Value);
}

internal partial struct generic_a_One_In<T> /*dyn*/ {
    public T V;
}

internal partial struct generic_a_One<T> /*dyn*/ {
    public generic_a_One_In<T> In;
}

internal partial struct generic_a<T> /*dyn*/ {
    public generic_a_One<T> One;
}

internal partial struct generic_b<T> /*dyn*/ {
    public generic_a_One<T> Two;
}

internal static ж<T> generic<T>(T v) {
    generic_a<T> a = builtin.GoZero<generic_a<T>, T>();
    ref var b = ref heap(builtin.GoZero<generic_b<T>, T>(), out var Ꮡb);
    assign(ref b.Two.In.V, v);
    _ = a;
    return Ꮡb.of(generic_b<T>.ᏑTwo).of(generic_a_One<T>.ᏑIn).of(generic_a_One_In<T>.ᏑV);
}

internal partial struct closure_a_One /*dyn*/ {
    public paᴛ1_Removed_Item In;
}

internal partial struct closure_a /*dyn*/ {
    public closure_a_One One;
}

internal partial struct closure_b /*dyn*/ {
    public closure_a_One Two;
}

internal static Func<ж<node>> closure() {
    ref var a = ref heap(new closure_a(), out var Ꮡa);
    var aʗ1 = a;
    return [GoFunc("closure.func1")] () => {
        ref var b = ref heap(new closure_b(), out var Ꮡb);
        b.Two.In.ID = "closure"u8 + aʗ1.One.In.ID;
        return Ꮡb.of(closure_b.ᏑTwo).of(closure_a_One.ᏑIn).of(paᴛ1_Removed_Item.Ꮡnode);
    };
}

internal partial struct values_a_One_In /*dyn*/ {
    public nint N;
}

internal partial struct values_a_One /*dyn*/ {
    public values_a_One_In In;
}

internal partial struct values_a /*dyn*/ {
    public values_a_One One;
}

internal partial struct values_b /*dyn*/ {
    public values_a_One Two;
}

internal static void values() {
    values_a a = default;
    values_b b = default;
    b.Two.In.N = 7;
    a.One = b.Two;
    a.One.In = b.Two.In;
    var x = b.Two.In;
    var m = new map<values_a_One_In, @string>{[new(7)] = "seven"};
    any v = b.Two.In;
    var (_, ok) = v._<values_a_One_In>(ᐧ);
    b.Two.In = new values_a_One_In(8);
    fmt.Println(a.One == b.Two, x, m[a.One.In], ok, b.Two.In);
    fmt.Printf("%T %T\n"u8, v, b);
    foreach (var (_, vᴛ1) in range(slice<values_a_One>([new(new values_a_One_In(1))]))) {
        ref var e = ref heap(new values_a_One(), out var Ꮡe);
        e = vᴛ1;

        var p = Ꮡe.of(values_a_One.ᏑIn);
        p.Value.N++;
        fmt.Println(p.Value);
    }
}


partial struct paᴛ1_Removed_Item /*dyn*/ {
    /*embed*/ internal node node;
}

partial struct paᴛ1_Removed /*dyn*/ {
    public paᴛ1_Removed_Item Item;
}

partial struct paᴛ1 /*dyn*/ {
    public paᴛ1_Removed Removed;
}
internal static paᴛ1 pa = new();
partial struct pbᴛ1 /*dyn*/ {
    public paᴛ1_Removed Added;
}
internal static readonly ж<pbᴛ1> Ꮡpb = new StaticBox<pbᴛ1>(new pbᴛ1());
internal static ref pbᴛ1 pb => ref ((StaticBox<pbᴛ1>)Ꮡpb).ValueSlot;

internal static ж<node> packageVars() { return Ꮡpb.of(pbᴛ1.ᏑAdded).of(paᴛ1_Removed.ᏑItem).of(paᴛ1_Removed_Item.Ꮡnode); }

internal static ж<node> other() {
    ref var b = ref heap(new pbᴛ1(), out var Ꮡb);
    b.Added.Item.ID = "other";
    return Ꮡb.of(pbᴛ1.ᏑAdded).of(paᴛ1_Removed.ᏑItem).of(paᴛ1_Removed_Item.Ꮡnode);
}


partial struct holder {
    public paᴛ1_Removed Un;
}

internal static ж<node> withNamed() {
    ref var h = ref heap(new holder(), out var Ꮡh);
    pbᴛ1 b = new();
    b.Added.Item.ID = "named";
    h.Un = b.Added;
    return Ꮡh.ᏑUn.of(paᴛ1_Removed.ᏑItem).of(paᴛ1_Removed_Item.Ꮡnode);
}

internal static partial void main() {
    fmt.Println(addr().OrTypedNil(), first().OrTypedNil(), second(0).OrTypedNil(), second(1).OrTypedNil());
    var (s, n) = moreLevels();
    fmt.Println(s.Value, n.Value);
    var (p, q) = slices();
    var evalᴛ1 = pointers();
    var evalᴛ2 = calls();
    var evalᴛ3 = generic((nint)3);
    var evalᴛ4 = generic((@string)"g");
    var evalᴛ5 = closure();
    var evalᴛ6 = evalᴛ5();
    fmt.Println(p.OrTypedNil(), q.Value, evalᴛ1.OrTypedNil(), evalᴛ2, evalᴛ3.Value, evalᴛ4.Value, evalᴛ6.OrTypedNil());
    values();
    pb.Added.Item.ID = "package";
    fmt.Println(packageVars().OrTypedNil(), other().OrTypedNil(), withNamed().OrTypedNil(), pa.Removed.Item);
}

} // end main_package
