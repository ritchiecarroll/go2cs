namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial interface Encoder {
    (@string, error) Encode();
}

partial struct Blob {
    public @string Data;
}

public static (@string, error) Encode(this ж<Blob> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    if (Ꮡb == nil) {
        return ("<nil blob>", default);
    }
    return (b.Data, default);
}

partial struct Tag {
    public nint N;
}

public static (@string, error) Encode(this ж<Tag> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    if (Ꮡt == nil) {
        return ("<nil tag>", default);
    }
    return (fmt.Sprintf("tag:%d"u8, t.N), default);
}

partial struct holder {
    public ж<Blob> B;
    public ж<Tag> T;
}

partial struct Stamp {
    public @string S;
}

public static @string Error(this ж<Stamp> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    if (Ꮡs == nil) {
        return "nil stamp";
    }
    return s.S;
}

internal static @string sink(params ꓸꓸꓸany argsʗp) {
    var args = argsʗp.sslice();

    if (len(args) == 0) {
        return "none";
    }
    return fmt.Sprintf("argIsNil=%v valid=%v type=%v printed=%v"u8,
        args[0] == nil, reflect.ValueOf(args[0]).IsValid(), reflect.TypeOf(args[0]), fmt.Sprint(args[0]));
}

internal static partial void report(@string label, reflect.Value v) {
    var iface = v.Interface();
    fmt.Printf("%s: kind=%v isNil=%v ifaceIsNil=%v type=%v\n"u8, label, v.Kind(), v.IsNil(), iface == nil, reflect.TypeOf(iface));
    var (e, ok) = iface._<Encoder>(ᐧ);
    fmt.Printf("  assert Encoder ok=%v\n"u8, ok);
    if (ok) {
        var (@out, err) = e.Encode();
        fmt.Printf("  encode=%q err=%v\n"u8, @out, err);
    }
}

public partial struct handle /*global::go.unsafe_package.Pointer*/;

partial struct words {
    public @unsafe.Pointer P;
    public handle H;
}

internal static @unsafe.Pointer noWord() { return default; }

internal static void reportWord(@string label, any x) {
    var (_, isPointer) = x._<@unsafe.Pointer>(ᐧ);
    var (_, isHandle) = x._<handle>(ᐧ);
    fmt.Printf("%s: isNil=%v type=%T pointer=%v handle=%v equal=%v valid=%v\n"u8,
        label, x == nil, x, isPointer, isHandle, AreEqual(x, ((any)@unsafe.Pointer.OrTypedNil((@unsafe.Pointer)default))), reflect.ValueOf(x).IsValid());
}

internal partial struct main_si /*dyn*/ {
    public any I;
}

internal partial struct main_sp /*dyn*/ {
    public ж<Blob> P;
}

internal partial struct main_sh /*dyn*/ {
    public ж<Stamp> S;
}

internal static partial void main() {
    var s = new slice<ж<Blob>>(2);
    s[1] = Ꮡ(new Blob(Data: "second"));
    var rs = reflect.ValueOf(s);
    for (nint i = 0; i < rs.Len(); i++) {
        report(fmt.Sprintf("slice[%d]"u8, i), rs.Index(i));
    }

    array<ж<Tag>> a = new(2);
    a[1] = Ꮡ(new Tag(N: 7));
    var ra = reflect.ValueOf(a.Clone());
    for (nint i = 0; i < ra.Len(); i++) {
        report(fmt.Sprintf("array[%d]"u8, i), ra.Index(i));
    }

    var h = new holder(T: Ꮡ(new Tag(N: 42)));
    var rh = reflect.ValueOf(h);
    for (nint i = 0; i < rh.NumField(); i++) {
        report("field "u8 + rh.Type().Field(i).Name, rh.Field(i));
    }

    var m = new map<@string, ж<Blob>>{["nil"] = default};
    var it = reflect.ValueOf(m).MapRange();
    while (it.Next()) {
        report("map["u8 + it.Key().String() + "]"u8, it.Value());
    }

    var rn = reflect.New(reflect.TypeOf((ж<Blob>)nil)).Elem();
    report("new(*Blob).Elem()", rn);

    var iface = rs.Index(0).Interface();
    fmt.Printf("roundtrip: ==(*Blob)(nil) %v, ==nil %v\n"u8, AreEqual(iface, ((ж<Blob>)nil)), iface == nil);

    fmt.Printf("elem-of-typed-nil valid=%v\n"u8, rs.Index(0).Elem().IsValid());

    ж<Blob> np = default;
    var si = new main_si(I: np.OrTypedNil());
    var f = reflect.ValueOf(si).Field(0);
    fmt.Printf("ifaceField: kind=%v isNil=%v isZero=%v elemKind=%v elemIsNil=%v\n"u8,
        f.Kind(), f.IsNil(), f.IsZero(), f.Elem().Kind(), f.Elem().IsNil());

    var sn = new main_si();
    var fn = reflect.ValueOf(sn).Field(0);
    fmt.Printf("nilIfaceField: isNil=%v isZero=%v elemValid=%v\n"u8, fn.IsNil(), fn.IsZero(), fn.Elem().IsValid());

    ж<Blob> np2 = default;
    var sp = new main_sp(P: np2);
    var pf = reflect.ValueOf(sp).Field(0);
    fmt.Printf("call-into-any: %s\n"u8, reflect.ValueOf(((Funcꓸꓸꓸ<any, @string>)(sink))).Call([pf])[0].String());

    var concrete = reflect.ValueOf([GoFunc("main.func1")] @string (ж<Blob> b) => fmt.Sprintf("concrete nil=%v"u8, b == nil));
    fmt.Printf("call-into-concrete: %s\n"u8, concrete.Call([pf])[0].String());

    ж<Stamp> stamp = default;
    var sh = new main_sh(S: stamp);
    var si2 = reflect.ValueOf(sh).Field(0).Interface();
    fmt.Printf("shell-tier: printed=%v type=%v\n"u8, fmt.Sprint(si2), reflect.TypeOf(si2));
    var (e, ok) = si2._<error>(ᐧ); if (ok) {
        fmt.Printf("  assert error ok=true Error()=%q\n"u8, e.Error());
    } else {
        fmt.Println("  assert error ok=false");
    }

    ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
    ref var ws = ref heap(new words(), out var Ꮡws);
    var ups = reflect.ValueOf(slice<@unsafe.Pointer>([default])).Index(0);
    reportWord("word direct", @unsafe.Pointer.OrTypedNil(up));
    reportWord("word slice", ups.Interface());
    reportWord("word array", reflect.ValueOf(new @unsafe.Pointer[]{}.array(1)).Index(0).Interface());
    reportWord("word map", reflect.ValueOf(new map<nint, @unsafe.Pointer>{[1] = default}).MapIndex(reflect.ValueOf((nint)1)).Interface());
    reportWord("word field", reflect.ValueOf(ws).Field(0).Interface());
    reportWord("word field through a pointer", reflect.ValueOf(Ꮡws).Elem().Field(0).Interface());
    reportWord("handle field", reflect.ValueOf(ws).Field(1).Interface());
    reportWord("word variable", reflect.ValueOf(Ꮡup).Elem().Interface());
    reportWord("word zero", reflect.Zero(reflect.TypeOf(@unsafe.Pointer.OrTypedNil(up))).Interface());
    reportWord("word new", reflect.New(reflect.TypeOf(@unsafe.Pointer.OrTypedNil(up))).Elem().Interface());
    reportWord("word result", reflect.ValueOf(noWord).Call(default)[0].Interface());
    ref var dst = ref heap<any>(out var Ꮡdst);
    dst = (nint)1;
    reflect.ValueOf(Ꮡdst).Elem().Set(ups);
    reportWord("word set", dst);
    var stored = new map<@string, any>{};
    reflect.ValueOf(stored).SetMapIndex(reflect.ValueOf("k"), ups);
    reportWord("word map store", stored["k"]);
    reportWord("word append", reflect.Append(reflect.ValueOf(slice<any>([])), ups).Interface()._<slice<any>>()[0]);
    ref var n = ref heap<nint>(5, out var Ꮡn);
    up = @unsafe.Pointer.FromPinnedBox(Ꮡn);
    reflect.ValueOf(Ꮡup).Elem().Set(reflect.Zero(reflect.TypeOf(@unsafe.Pointer.OrTypedNil(up))));
    var evalᴛ1 = up == nil;
    var evalᴛ2 = ups.IsNil();
    var evalᴛ3 = ups.IsZero();
    var evalᴛ4 = new words();
    var evalᴛ5 = reflect.DeepEqual(ws, evalᴛ4);
    fmt.Println("word cleared:", evalᴛ1, @unsafe.Pointer.OrTypedNil(up), evalᴛ2, evalᴛ3, evalᴛ5);
}

} // end main_package
