namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using slices = slices_package;
using encoding;

partial class main_package {

partial struct arr /*[3]nint*/;
partial struct S {
    public array<nint> A = new(3);
    public @string N;
}
partial struct deep {
    internal S s;
    internal array<S> m = new(2, () => new());
}

internal static nint Sum(this arr a) {
    a = a.Clone();

    return a[0] + a[1] + a[2];
}

internal static reflect.StructField field(@string n, reflect.Type t) {
    return new reflect.StructField(Name: n, Type: t);
}
internal static (reflect.Value a, reflect.Value b) new2(reflect.Type st) {
    return (reflect.New(st).Elem(), reflect.New(st).Elem());
}

internal partial struct main_own /*dyn*/ {
    public array<byte> ID = new(4);
    public nint N;
    public slice<nint> S;
}

internal static partial void main() {
    var uuid = reflect.StructOf(slice<reflect.StructField>([field("ID", reflect.TypeOf(ж<array<byte>>.NilBoxOfDims(4L)).Elem()), field("N", reflect.TypeFor<nint>()), field("S", reflect.TypeFor<slice<nint>>())]));
    var (n, m) = new2(uuid);
    var (view, el) = (m.Field(0).Slice(0, 4).Bytes(), m.Field(0).Index(0).Addr().Interface()._<ж<byte>>());
    n.Field(0).Index(0).SetUint(1);
    n.Field(2).Set(reflect.ValueOf(slice<nint>([1])));
    m.Set(n);
    n.Field(0).Index(0).SetUint(2);
    n.Field(2).Index(0).SetInt(5);
    fmt.Println("set", n, m, view, el.Value);
    slice<any> rows = default;
    var row = reflect.New(uuid).Elem();
    foreach (var i in range(3)) {
        row.Field(0).Index(1).SetUint((uint64)i);
        rows = append(rows, row.Interface());
    }
    fmt.Println("rows", rows);
    var sl = reflect.MakeSlice(reflect.SliceOf(uuid), 1, 1);
    fmt.Println("zero slice", sl);
    foreach (var i in range(3)) {
        row.Field(0).Index(2).SetUint((uint64)i);
        sl = reflect.Append(sl, row);
    }
    sl.Index(0).Set(sl.Index(3));
    sl.Index(3).Field(0).Index(3).SetUint(9);
    fmt.Println("append", sl);
    reflect.Copy(sl, sl.Slice(2, 4));
    sl.Index(2).Field(0).Index(0).SetUint(7);
    reflect.Swapper(sl.Interface())(0, 3);
    fmt.Println("copy, swap", sl);
    var key = reflect.StructOf(slice<reflect.StructField>([field("K", reflect.TypeOf(ж<array<nint>>.NilBoxOfDims(2L)).Elem()), field("T", reflect.TypeFor<@string>())]));
    var (k1, k2) = new2(key);
    var mp = reflect.MakeMap(reflect.MapOf(key, uuid));
    mp.SetMapIndex(k1, row);
    k1.Field(0).Index(0).SetInt(1);
    mp.SetMapIndex(k1, n);
    row.Field(0).Index(0).SetUint(99);
    k2.Field(0).Index(0).SetInt(1);
    fmt.Println("map", mp.Len(), mp.MapIndex(k2), AreEqual(k1.Interface(), k2.Interface()), k1.Equal(k2), mp.MapIndex(reflect.Zero(key)));
    var am = new map<any, nint>{[k1.Interface()] = 1};
    am[k2.Interface()]++;
    k2.Field(0).Index(1).SetInt(1);
    am[k2.Interface()]++;
    var evalᴛ1 = len(am);
    var evalᴛ2 = k1.Interface();
    var evalᴛ3 = k1.Interface();
    var evalᴛ4 = k2.Interface();
    fmt.Println("any keys", evalᴛ1, am[evalᴛ2], AreEqual(evalᴛ3, evalᴛ4));
    var ch = reflect.MakeChan(reflect.ChanOf(reflect.BothDir, uuid), 1);
    ch.Send(n);
    n.Field(0).Index(0).SetUint(50);
    var (r, _) = ch.Recv();
    fmt.Println("chan", r, n);

    var all = reflect.StructOf(slice<reflect.StructField>([field("A", reflect.TypeFor<arr>()), field("S", reflect.TypeFor<S>()), field("D", reflect.TypeFor<deep>()),
        field("U", uuid), field("X", reflect.ArrayOf(2, uuid)), field("G", reflect.TypeOf(ж<array<array<@string>>>.NilBoxOfDims(2L, 2L)).Elem()), field("P", reflect.TypeOf(ж<ж<array<nint>>>.NilBoxOfDims(2L)).Elem()), field("M", reflect.TypeOf(ж<map<@string, array<nint>>>.NilBoxOfDims(2L)).Elem()), field("I", reflect.TypeFor<any>())]));
    var (a, b) = new2(all);
    fmt.Println("zero", a, a.IsZero());
    a.Field(0).Index(2).SetInt(3);
    a.Field(1).Field(0).Index(1).SetInt(4);
    a.Field(3).Field(0).Index(0).SetUint(5);
    a.Field(4).Index(1).Field(0).Index(2).SetUint(6);
    a.Field(5).Index(1).Index(0).SetString("g");
    a.Field(6).Set(reflect.ValueOf(Ꮡ(array<nint>([1, 2]))));
    a.Field(7).Set(reflect.ValueOf(GoReflect.WithMapElemDims(new map<@string, array<nint>>{["m"] = array<nint>(2, [3])}, 2)));
    a.Field(8).Set(reflect.ValueOf(array<nint>([8, 8])));
    b.Set(a);
    var c = reflect.ValueOf(a.Interface());
    a.Field(0).Index(2).SetInt(-3);
    a.Field(1).Field(0).Index(1).SetInt(-4);
    a.Field(3).Field(0).Index(0).SetUint(105);
    a.Field(4).Index(1).Field(0).Index(2).SetUint(106);
    a.Field(5).Index(1).Index(0).SetString("changed");
    a.Field(6).Elem().Index(0).SetInt(100);
    foreach (var (_, v) in range(slice<reflect.Value>([a, b, c]))) {
        fmt.Println(v.Field(0), v.Field(1), v.Field(2), v.Field(3), v.Field(4), v.Field(5), v.Field(6).Elem(), v.Field(7), v.Field(8));
    }
    fmt.Println(reflect.DeepEqual(b.Interface(), c.Interface()), reflect.DeepEqual(a.Interface(), b.Interface()), b.Field(0).Interface()._<arr>().Sum());
    var z = reflect.Zero(all);
    a.SetZero();
    fmt.Println(a.IsZero(), z.Field(4), a.Field(1));

    var emb = reflect.StructOf(slice<reflect.StructField>([new(Name: "S", Type: reflect.TypeFor<S>(), Anonymous: true), new(Name: "Arr", Type: reflect.TypeOf(ж<array<bool>>.NilBoxOfDims(2L)).Elem(), Tag: (@string)@"json:""flags""")]));
    var (x, y) = new2(emb);
    var err = json.Unmarshal(slice<byte>(@"{""A"":[1,2,3],""N"":""n"",""flags"":[true]}"u8), x.Addr().Interface()); if (err != nil) {
        fmt.Println(err);
    }
    y.Set(x);
    x.FieldByName("A").Index(0).SetInt(100);
    x.Field(1).Index(1).SetBool(true);
    var (o, _) = json.Marshal(y.Interface());
    fmt.Println((@string)o, x, emb);
    var conv = m.Convert(reflect.TypeFor<main_own>()).Interface()._<main_own>();
    var back = reflect.ValueOf(conv.ΔClone()).Convert(uuid);
    conv.ID[0] = 200;
    m.Field(0).Index(1).SetUint(201);
    fmt.Println(conv.ID.Clone(), back.Field(0), m.Field(0));
    var ps = reflect.New(uuid);
    ps.Elem().Set(m);
    var ps2 = reflect.New(uuid);
    ps2.Elem().Set(ps.Elem());
    ps.Elem().Field(0).Set(reflect.ValueOf(array<byte>([1, 1, 1, 1])));
    fmt.Println(ps.Elem(), ps2.Elem(), m);
    var fs = reflect.FuncOf([uuid], [uuid], false);
    var uuidʗ1 = uuid;
    var f = reflect.MakeFunc(fs, [GoFunc("main.func1")] (slice<reflect.Value> @in) => {
        var v = reflect.New(uuidʗ1).Elem();
        v.Set(@in[0]);
        v.Field(0).Index(3).SetUint(77);
        return slice<reflect.Value>([v]);
    });
    var res = f.Call([m])[0];
    fmt.Println(res, m, slices.Equal<slice<byte>, byte>(view, m.Field(0).Slice(0, 4).Bytes()));
}

} // end main_package
