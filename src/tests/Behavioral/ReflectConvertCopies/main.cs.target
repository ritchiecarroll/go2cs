namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct Arr /*[3]nint*/;
partial struct Row {
    public array<nint> A = new(2);
}
/*[2][2]*/ partial struct Rows /*[2]array<nint>*/;
partial interface Shower {
    @string Show();
}

public static @string Show(this Row r) {
    r = r.ΔClone();

    return fmt.Sprint("row", r.A);
}

partial struct Out {
    public Row R;
    public array<Row> Rs = new(2, () => new());
    public map<@string, Row> M;
    public any I;
}
/*[2]*/ partial struct C /*chan array<nint>*/;
partial struct Deep {
    public Row R;
    public array<array<nint>> Aa = new(2, () => new(2));
    public slice<nint> S;
}
partial struct Deep2 {
    public Row R;
    public array<array<nint>> Aa = new(2, () => new(2));
    public slice<nint> S;
}
partial struct DeepN /*Deep*/;

internal static nint k;

internal static void both(@string name, reflect.Value src, reflect.Type to) {
    [GoFunc("both.func1")] void write(reflect.Value v) {
        k++;
        v.Field(0).Field(0).Index(1).SetInt((int64)k);
        v.Field(1).Index(1).Index(0).SetInt((int64)k);
        v.Field(2).Index(0).SetInt((int64)k);
    }
    var d = src.Convert(to);
    write(src);
    var n = reflect.New(to).Elem();
    n.Set(d);
    write(n);
    fmt.Println(name, d.Type(), d, src, n);
}

internal static void p(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("p.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panic:", r);
        }
    }, ref ᒐ);
    fmt.Println(name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial struct main_type /*dyn*/ {
    public array<nint> A = new(2);
}

internal static void main() {
    var made = reflect.StructOf(slice<reflect.StructField>([new(Name: "R", Type: reflect.TypeFor<Row>()), new(Name: "Aa", Type: reflect.TypeOf(ж<array<array<nint>>>.NilBoxOfDims(2L, 2L)).Elem()), new(Name: "S", Type: reflect.TypeFor<slice<nint>>())]));
    var m = reflect.New(made).Elem();
    m.Field(2).Set(reflect.ValueOf(slice<nint>([1, 2])));
    ref var dp = ref heap<Deep>(new Deep(S: [4]), out var Ꮡdp);
    var dv = reflect.ValueOf(Ꮡdp).Elem();
    both("made to declared", m, reflect.TypeFor<Deep>());
    both("declared to made", dv, made);
    both("declared to declared", dv, reflect.TypeFor<Deep2>());
    both("declared to defined", dv, reflect.TypeFor<DeepN>());
    both("to itself", dv, dv.Type());
    both("made to itself", m, made);

    ref var a = ref heap<array<nint>>(array<nint>([1, 2, 3]), out var Ꮡa);
    ref var av = ref heap<reflect.Value>(reflect.ValueOf(Ꮡa).Elem(), out var Ꮡav);
    var avʗ1 = av;
    p("array to named", [GoFunc("main.func1")] () => {
        var d = avʗ1.Convert(reflect.TypeFor<Arr>());
        Ꮡa.Value[0]++;
        return d;
    });
    var avʗ2 = av;
    p("array to self", [GoFunc("main.func2")] () => {
        var d = avʗ2.Convert(reflect.TypeOf(ж<array<nint>>.NilBoxOfDims(3L)).Elem());
        Ꮡa.Value[0]++;
        return d;
    });
    var avʗ3 = av;
    p("array to any", [GoFunc("main.func3")] () => {
        var d = avʗ3.Convert(reflect.TypeFor<any>());
        Ꮡa.Value[0]++;
        return fmt.Sprint(d, d.Elem().Type(), Ꮡa.Value.Clone());
    });
    ref var n = ref heap<Arr>(new Arr(new nint[]{4, 5, 6}.array()), out var Ꮡn);
    p("named to array", [GoFunc("main.func4")] () => {
        var d = reflect.ValueOf(Ꮡn).Elem().Convert(reflect.TypeOf(ж<array<nint>>.NilBoxOfDims(3L)).Elem());
        Ꮡn.Value[0]++;
        return fmt.Sprint(d, Ꮡn.Value.Clone());
    });
    ref var r = ref heap<Row>(new Row(array<nint>([1, 2])), out var Ꮡr);
    p("struct to interface", [GoFunc("main.func5")] () => {
        var d = reflect.ValueOf(Ꮡr).Elem().Convert(reflect.TypeFor<Shower>());
        Ꮡr.Value.A[0]++;
        return d.Interface()._<Shower>().Show() + Ꮡr.Value.Show();
    });
    var rows = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
    var rowsʗ1 = rows;
    p("slice to array", [GoFunc("main.func6")] () => {
        var d = reflect.ValueOf(rowsʗ1.OrTypedNil(2L)).Convert(reflect.TypeFor<Rows>());
        rowsʗ1[1][1]++;
        return fmt.Sprint(d, rowsʗ1.OrTypedNil(2L));
    });
    var rs = slice<Row>([new(array<nint>([1, 2])), new(array<nint>([3, 4]))]);
    var rsʗ1 = rs;
    p("slice of structs to array", [GoFunc("main.func7")] () => {
        var d = reflect.ValueOf(rsʗ1).Convert(reflect.TypeOf(ж<array<Row>>.NilBoxOfDims(2L)).Elem());
        rsʗ1[1].A[1]++;
        return fmt.Sprint(d, rsʗ1);
    });
    var rsʗ2 = rs;
    p("slice to pointer to array", [GoFunc("main.func8")] () => {
        var d = reflect.ValueOf(rsʗ2).Convert(reflect.TypeOf(ж<ж<array<Row>>>.NilBoxOfDims(2L)).Elem()).Interface()._<ж<array<Row>>>(2);
        rsʗ2[1].A[1]++;
        return fmt.Sprint(d.Value, rsʗ2);
    });
    ref var o = ref heap<Out>(new Out(R: r.ΔClone(), Rs: array<Row>([r.ΔClone(), r.ΔClone()]), M: new map<@string, Row>{["k"] = r.ΔClone()}, I: r.ΔClone()), out var Ꮡo);
    ref var ov = ref heap<reflect.Value>(reflect.ValueOf(Ꮡo).Elem(), out var Ꮡov);
    var un = reflect.TypeFor<main_type>();
    var ovʗ1 = ov;
    var unʗ1 = un;
    p("field", [GoFunc("main.func9")] () => {
        var d = ovʗ1.Field(0).Convert(unʗ1);
        Ꮡo.Value.R.A[0]++;
        return fmt.Sprint(d, Ꮡo.Value.R.ΔClone());
    });
    var ovʗ2 = ov;
    var unʗ2 = un;
    p("element", [GoFunc("main.func10")] () => {
        var d = ovʗ2.Field(1).Index(1).Convert(unʗ2);
        Ꮡo.Value.Rs[1].A[0]++;
        return fmt.Sprint(d, Ꮡo.Value.Rs.Clone());
    });
    var ovʗ3 = ov;
    var unʗ3 = un;
    p("map value", [GoFunc("main.func11")] () => {
        var d = ovʗ3.Field(2).MapIndex(reflect.ValueOf("k")).Convert(unʗ3);
        return fmt.Sprint(d, Ꮡo.Value.M);
    });
    var ovʗ4 = ov;
    var unʗ4 = un;
    p("held", [GoFunc("main.func12")] () => {
        var d = ovʗ4.Field(3).Elem().Convert(unʗ4);
        return fmt.Sprint(d, Ꮡo.Value.I);
    });
    var ovʗ5 = ov;
    var unʗ5 = un;
    p("result of convert", [GoFunc("main.func13")] () => {
        var d = ovʗ5.Field(0).Convert(unʗ5);
        var e = d.Convert(reflect.TypeFor<Row>());
        var x = reflect.New(unʗ5).Elem();
        x.Set(d);
        x.Field(0).Index(0).SetInt(77);
        return fmt.Sprint(d, e, x);
    });
    var ovʗ6 = ov;
    var unʗ6 = un;
    p("not settable", [GoFunc("main.func14")] () => {
        var d = ovʗ6.Field(0).Convert(unʗ6);
        return d.CanSet() || d.CanAddr();
    });
    ref var ch = ref heap<channel<array<nint>>>(new channel<array<nint>>(1, ChanCargo.Of(null, new nint[] { 2 })), out var Ꮡch);
    p("chan", [GoFunc("main.func15")] () => {
        var d = reflect.ValueOf(Ꮡch).Elem().Convert(reflect.TypeFor<C>()).Interface()._<C>();
        d.ᐸꟷ(array<nint>([1, 2]));
        return ᐸꟷ(Ꮡch.ValueSlot);
    });
    ref var s = ref heap<slice<nint>>(slice<nint>([1, 2]), out var Ꮡs);
    p("slice keeps", [GoFunc("main.func16")] () => {
        var d = reflect.ValueOf(Ꮡs).Elem().Convert(reflect.TypeFor<slice<nint>>());
        Ꮡs.ValueSlot[0] = 9;
        return d;
    });
    ref var np = ref heap<ж<Row>>(out var Ꮡnp);
    p("nil pointer", [GoFunc("main.func17")] () => reflect.ValueOf(Ꮡnp).Elem().Convert(reflect.TypeFor<ж<Row>>()).IsNil());
    p("nil to any", [GoFunc("main.func18")] () => {
        var d = reflect.ValueOf(Ꮡnp).Elem().Convert(reflect.TypeFor<any>());
        return fmt.Sprint(d.IsNil(), d.Elem().IsNil());
    });
    var unʗ7 = un;
    p("zero", [GoFunc("main.func19")] () => reflect.New(reflect.TypeFor<Row>()).Elem().Convert(unʗ7));
}

} // end main_package
