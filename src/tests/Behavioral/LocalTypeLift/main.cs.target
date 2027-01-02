namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using encoding;

partial class main_package {

partial struct service {
    public @string Name;
    public @string ID;
}

partial struct uptime {
    public @string Name;
    public @string ID;
}

internal partial struct UnmarshalJSON_tmp /*dyn*/ {
    public @string Name; /*`json:"service_name"`*/
}

internal partial struct UnmarshalJSON_s /*dyn*/ {
    /*embed*/ internal UnmarshalJSON_tmp tmp;
    public any ID; /*`json:"id"`*/
}

internal static error UnmarshalJSON(this ref service r, slice<byte> b) {
    ref var s = ref heap(new UnmarshalJSON_s(), out var Ꮡs);
    var err = json.Unmarshal(b, Ꮡs);
    var evalᴛ1 = fmt.Sprint(s.ID);
    (r.Name, r.ID) = (s.Name, evalᴛ1);
    return err;
}

internal partial struct UnmarshalJSON_tmpᴛ1 /*dyn*/ {
    public @string Name; /*`json:"host_name"`*/
}

internal partial struct UnmarshalJSON_sᴛ1 /*dyn*/ {
    /*embed*/ internal UnmarshalJSON_tmpᴛ1 tmp;
    public any ID; /*`json:"id"`*/
}

internal static error UnmarshalJSON(this ref uptime r, slice<byte> b) {
    ref var s = ref heap(new UnmarshalJSON_sᴛ1(), out var Ꮡs);
    var err = json.Unmarshal(b, Ꮡs);
    var evalᴛ1 = fmt.Sprint(s.ID);
    (r.Name, r.ID) = (s.Name, evalᴛ1);
    return err;
}

partial struct result {
    public nint Score; /*`json:"score"`*/
    public ж<@string> Note; /*`json:"note,omitempty"`*/
}

internal partial struct MarshalJSON_Alias /*result*/;

internal partial struct MarshalJSON_type /*dyn*/ {
    /*embed*/ public ж<MarshalJSON_Alias> Alias;
    public @string Kind; /*`json:"kind"`*/
}

internal static (slice<byte>, error) MarshalJSON(this result rʗp) {
    ref var r = ref heap(rʗp, out var Ꮡr);

    return json.Marshal(Ꮡ(new MarshalJSON_type(Alias: Ꮡr.Reinterpret<result, MarshalJSON_Alias>(), Kind: "result")));
}

internal partial struct UnmarshalJSON_Alias /*result*/;

internal partial struct UnmarshalJSON_aux /*dyn*/ {
    /*embed*/ public ж<UnmarshalJSON_Alias> Alias;
    public @string Kind; /*`json:"kind"`*/
}

internal static error UnmarshalJSON(this ж<result> Ꮡr, slice<byte> b) {
    var aux = Ꮡ(new UnmarshalJSON_aux(Alias: Ꮡr.Reinterpret<result, UnmarshalJSON_Alias>()));
    var err = json.Unmarshal(b, aux.OrTypedNil()); if (err != nil) {
        return err;
    }
    if ((~aux).Kind != "result"u8) {
        return fmt.Errorf("kind %q"u8, (~aux).Kind);
    }
    return default;
}

partial struct point {
    public nint X; /*`json:"x"`*/
}

internal partial struct MarshalJSON_Aliasᴛ1 /*point*/;

internal partial struct MarshalJSON_typeᴛ1 /*dyn*/ {
    /*embed*/ public ж<MarshalJSON_Aliasᴛ1> Alias;
    public @string Kind; /*`json:"kind"`*/
}

internal static (slice<byte>, error) MarshalJSON(this point pʗp) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    return json.Marshal(Ꮡ(new MarshalJSON_typeᴛ1(Alias: Ꮡp.Reinterpret<point, MarshalJSON_Aliasᴛ1>(), Kind: "point")));
}

internal partial struct UnmarshalJSON_Aliasᴛ1 /*point*/;

internal partial struct UnmarshalJSON_auxᴛ1 /*dyn*/ {
    /*embed*/ public ж<UnmarshalJSON_Aliasᴛ1> Alias;
    public @string Kind; /*`json:"kind"`*/
}

internal static error UnmarshalJSON(this ж<point> Ꮡp, slice<byte> b) {
    var aux = Ꮡ(new UnmarshalJSON_auxᴛ1(Alias: Ꮡp.Reinterpret<point, UnmarshalJSON_Aliasᴛ1>()));
    return json.Unmarshal(b, aux.OrTypedNil());
}

partial struct box<T> {
    public T V;
    public nint N;
}

internal partial struct show_plain<T> /*dyn*/ {
    public T V;
    public nint N;
}

internal partial struct show_a<T> /*dyn*/ {
    public show_plain<T> Plain;
    public @string Kind;
}

internal static @string show⁔<T>(/*this*/ box<T> b) {
    return fmt.Sprintf("%+v"u8, new show_a<T>(new show_plain<T>(b.V.ΔCopy(), b.N), "box"));
}

partial struct tag {
    public @string S;
}

internal partial struct show_plainᴛ1 /*tag*/;

internal partial struct show_aᴛ1 /*dyn*/ {
    public show_plainᴛ1 Plain;
    public @string Kind;
}

internal static @string show⁔(/*this*/ tag t) {
    return fmt.Sprintf("%+v"u8, new show_aᴛ1((show_plainᴛ1)t, "tag"));
}

internal partial struct show_plainᴛ2 /*dyn*/ {
    public nint A, B;
}

internal partial struct show_aᴛ2 /*dyn*/ {
    public show_plainᴛ2 Plain;
    public @string Kind;
}

internal static @string show() {
    return fmt.Sprintf("%+v"u8, new show_aᴛ2(new show_plainᴛ2(1, 2), "func"));
}

internal partial struct twice_item /*dyn*/ {
    public nint N;
}

internal partial struct twice_a /*dyn*/ {
    /*embed*/ internal twice_item item;
    public @string Tag;
}

internal static (@string, bool) twice() {
    twice_a a = new(nil);
    (a.N, a.Tag) = (1, "a");
    var b = new twice_a(new twice_item(2), "b");
    var list = slice<twice_a>([a, b]);
    a = b;
    any x = a;
    var (_, same) = x._<twice_a>(ᐧ);
    return (fmt.Sprint(a, b, list, a == b), same);
}

internal partial struct blocks_part /*dyn*/ {
    public nint A;
}

internal partial struct blocks_v /*dyn*/ {
    /*embed*/ internal blocks_part part;
    public nint K;
}

internal partial struct blocks_partᴛ1 /*dyn*/ {
    public @string B;
}

internal partial struct blocks_vᴛ1 /*dyn*/ {
    /*embed*/ internal blocks_partᴛ1 part;
    public nint K;
}

internal static @string /*out*/ blocks() {
    @string @out = default;

    {
        var v = new blocks_v(new blocks_part(1), 10);
        @out += fmt.Sprintf("%+v "u8, v);
    }
    {
        var v = new blocks_vᴛ1(new blocks_partᴛ1("two"), 20);
        @out += fmt.Sprintf("%+v"u8, v);
    }
    return @out;
}

partial struct left {
}

partial struct right {
}

internal partial struct ask_arg /*dyn*/ {
    public nint L;
}

internal partial interface ask_i /*dyn*/ {
    nint get(ask_arg _);
}

internal static partial @string ask(this left _) {
    ask_i i = new getterᴠask_i(new getter<ask_arg>([GoFunc("left.ask.func1")] (ask_arg a) => a.L));
    return fmt.Sprint(i.get(new ask_arg(3)));
}

internal partial struct ask_argᴛ1 /*dyn*/ {
    public @string R;
}

internal partial interface ask_iᴛ1 /*dyn*/ {
    nint get(ask_argᴛ1 _);
}

internal static partial @string ask(this right _) {
    ask_iᴛ1 i = new getterᴠask_iᴛ1(new getter<ask_argᴛ1>([GoFunc("right.ask.func1")] (ask_argᴛ1 a) => len(a.R)));
    return fmt.Sprint(i.get(new ask_argᴛ1("four")));
}

partial struct getter<T> {
    internal Func<T, nint> f;
}

internal static partial nint get<T>(this getter<T> g, T v) { return g.f(v); }

internal static void main() {
    ref var s = ref heap(new service(), out var Ꮡs);
    ref var u = ref heap(new uptime(), out var Ꮡu);
    fmt.Println(json.Unmarshal(slice<byte>(@"{""id"":1,""service_name"":""db"",""host_name"":""no""}"u8), Ꮡs), s.Name, s.ID);
    fmt.Println(json.Unmarshal(slice<byte>(@"{""id"":2,""host_name"":""h1"",""service_name"":""no""}"u8), Ꮡu), u.Name, u.ID);

    ref var note = ref heap<@string>("n", out var Ꮡnote);
    var (b, err) = json.Marshal(new result(Score: 7, Note: Ꮡnote));
    fmt.Println((@string)b, err);
    ref var r = ref heap(new result(), out var Ꮡr);
    fmt.Println(json.Unmarshal(b, Ꮡr), r.Score, r.Note.Value);
    fmt.Println(json.Unmarshal(slice<byte>(@"{""kind"":""other""}"u8), Ꮡr));

    (b, err) = json.Marshal(new point(X: 5));
    fmt.Println((@string)b, err);
    ref var p = ref heap(new point(), out var Ꮡp);
    fmt.Println(json.Unmarshal(b, Ꮡp), p.X);

    fmt.Println(new box<@string>("v", 1).show(), new box<nint>(8, 2).show(), new tag("t").show(), show());
    var (ᴛ1, ᴛ2) = twice();
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(blocks());
    fmt.Println(new left().ask(), new right().ask());
}

} // end main_package
