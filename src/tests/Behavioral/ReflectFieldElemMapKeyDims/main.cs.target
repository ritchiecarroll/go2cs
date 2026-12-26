namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct PF {
    public map</*[3]*/ array<nint>, bool> M;
    public slice<map</*[2]*/ array<nint>, bool>> F;
    public array<map</*[4]*/ array<nint>, bool>> A = new(2);
    public slice<slice<map</*[5]*/ array<nint>, bool>>> N;
    public ж<slice<map</*[6]*/ array<nint>, bool>>> P;
    public channel<map</*[7]*/ array<nint>, bool>> C = channel<map<array<nint>, bool>>.Nil(ChanCargo.Of(null, null, new nint[] { 7 }));
    public /*[2][3]*/ slice<array<array<map</*[2][5]*/ array<array<nint>>, @string>>>> Q;
    public map<@string, slice<map<array<nint>, bool>>> V;
    public slice<map<pair, bool>> K;
}

public partial struct pair /*[9]nint*/;

internal static @string /*s*/ l(reflect.Type t) { @string s = default; GoFrame ᒐ = default; try {
    defer([GoFunc("l.func1")] () => {
        if (recover() != nil) {
            s = "PANIC";
        }
    }, ref ᒐ);
    s = fmt.Sprint(t.Len());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

internal static reflect.Type key(reflect.Type t) {
    while (t.Kind() != reflect.Map) {
        t = t.Elem();
    }
    return t.Key();
}

internal static void main() {
    var byType = reflect.TypeFor<PF>();
    var byValue = reflect.ValueOf(new PF(F: GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([GoReflect.WithMapKeyDims(new map<array<nint>, bool>{[array<nint>([1, 2])] = true}, 2)]), 2)));
    for (nint i = 0; i < byType.NumField(); i++) {
        var f = byType.Field(i);
        if (f.Name == "V"u8) {
            continue;
        }
        var k = key(f.Type);
        var vk = key(byValue.Field(i).Type());
        fmt.Println(f.Name, f.Type, "key", l(k), l(vk), k.String(), AreEqual(f.Type, byValue.Field(i).Type()));
    }
    var v = byType.Field(7).Type;
    fmt.Println("V key", v.Key());
    fmt.Println("Q key dims", l(key(byType.Field(6).Type)), l(key(byType.Field(6).Type).Elem()));
    identity();
}

internal static @string /*s*/ @try(Func<@string> f) { @string s = default; GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        if (recover() != nil) {
            s = "PANIC";
        }
    }, ref ᒐ);
    s = f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

internal static slice<map<array<nint>, bool>> grown() {
    var s = GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 2);
    return append(s, (map<array<nint>, bool>)(default), GoReflect.WithMapKeyDims(new map<array<nint>, bool>{}, 2));
}

internal partial struct identity_cases /*dyn*/ {
    internal @string name;
    internal nint i;
    internal any v;
}

internal static void identity() {
    var ft = reflect.TypeFor<PF>();
    var cases = slice<identity_cases>([
        new("M lit", 0, GoReflect.WithMapKeyDims(new map<array<nint>, bool>{[array<nint>([1, 2, 3])] = true}, 3)),
        new("F empty", 1, GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 2)),
        new("F lit", 1, GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([GoReflect.WithMapKeyDims(new map<array<nint>, bool>{[array<nint>([1, 2])] = true}, 2)]), 2)),
        new("F make", 1, GoReflect.WithElemKeyDims(new slice<map<array<nint>, bool>>(2), 2)),
        new("F grown", 1, (grown()).OrTypedNilKeyDims([2L])),
        new("A lit", 2, array<map<array<nint>, bool>>(2, [GoReflect.WithMapKeyDims(new map<array<nint>, bool>{[array<nint>([1, 2, 3, 4])] = true}, 4)])),
        new("A second", 2, array<map<array<nint>, bool>>([default, GoReflect.WithMapKeyDims(new map<array<nint>, bool>{[array<nint>([1, 2, 3, 4])] = true}, 4)])),
        new("N lit", 3, GoReflect.WithElemKeyDims(slice<slice<map<array<nint>, bool>>>([GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([GoReflect.WithMapKeyDims(new map<array<nint>, bool>{[array<nint>(5, [5])] = true}, 5)]), 5)]), 5)),
        new("P empty", 4, Ꮡ(GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 6)).OrTypedNilKeyDims([6L])),
        new("P lit", 4, Ꮡ(GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([GoReflect.WithMapKeyDims(new map<array<nint>, bool>{[array<nint>(6, [6])] = true}, 6)]), 6)).OrTypedNilKeyDims([6L])),
        new("C make", 5, new channel<map<array<nint>, bool>>(0, ChanCargo.Of(null, null, new nint[] { 7 }))),
        new("Q empty", 6, GoReflect.WithElemKeyDims(GoReflect.WithElemDims(new array<array<map<array<array<nint>>, @string>>>[]{}.slice(), 2, 3), 2, 5))
    ]);
    foreach (var (_, vᴛ1) in range(cases)) {
        ref var cΔ1 = ref heap(new identity_cases(), out var ᏑcΔ1);
        cΔ1 = vᴛ1;

        var t = reflect.TypeOf(cΔ1.v);
        var cʗ1 = cΔ1;
        fmt.Println(cΔ1.name, t, AreEqual(ft.Field(cΔ1.i).Type, t), @try([GoFunc("identity.func1")] () => {
            ref var pf = ref heap(new PF(), out var Ꮡpf);
            reflect.ValueOf(Ꮡpf).Elem().Field(cʗ1.i).Set(reflect.ValueOf(cʗ1.v));
            return "set";
        }));
    }
    var (m, f, c) = (ft.Field(0).Type, ft.Field(1).Type, ft.Field(5).Type);
    fmt.Println("Zero", AreEqual(reflect.Zero(m).Type(), m), AreEqual(reflect.Zero(f).Type(), f), AreEqual(reflect.Zero(c).Type(), c));
    fmt.Println("New", AreEqual(reflect.New(f).Elem().Type(), f), AreEqual(reflect.New(f).Type(), reflect.PointerTo(f)));
    fmt.Println("MakeSlice", AreEqual(reflect.MakeSlice(f, 0, 0).Type(), f), AreEqual(reflect.TypeOf(reflect.MakeSlice(f, 0, 4).Interface()), f));
    fmt.Println("MakeMap", AreEqual(reflect.MakeMap(m).Type(), m), AreEqual(reflect.TypeOf(reflect.MakeMap(m).Interface()), m));
    fmt.Println("MakeChan", AreEqual(reflect.MakeChan(c, 1).Type(), c), AreEqual(reflect.TypeOf(reflect.MakeChan(c, 1).Interface()), c));
}

} // end main_package
