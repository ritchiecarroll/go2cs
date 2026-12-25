namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct quad /*[4]nint*/;

partial interface I {
    nint M();
}

partial struct Arr4 /*[4]nint*/;

public static nint M(this Arr4 a) {
    a = a.Clone();

    return len(a);
}

partial struct G<T> /*[3]T*/;

public static nint M<T>(this G<T> g) {
    g = g.Clone();

    return len(g);
}

partial struct SA {
    internal array<int16> a = new(5);
}

public static nint M(this SA s) {
    s = s.ΔClone();

    return len(s.a);
}

partial struct SP {
    internal /*[6]*/ ж<array<byte>> p;
}

public static nint M(this SP s) { return 0; }

/*[4]*/ partial struct P /*ж<array<nint>>*/;

partial struct holder {
    internal ж<map</*[2]*/ array<int32>, bool>> pm;
}

internal static void line(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("line.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "PANIC");
        }
    }, ref ᒐ);
    fmt.Println(name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial @string keyOf(reflect.Type t) {
    return fmt.Sprint(t.String(), " key len ", t.Key().Len());
}

internal partial struct main_a /*dyn*/ {
    public hollow H;
}

internal static void main() {
    fmt.Println("map key, through a typed nil or a pointer:");
    line("TypeFor[map[[2]quad]int]", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => keyOf(reflect.TypeOf(ж<map<array<quad>, nint>>.NilBoxOfKeyDims([2L, 4L])).Elem()));
    line("TypeFor[map[[2]quad]int] key elem len", [GoFunc("main.func2")] () => reflect.TypeOf(ж<map<array<quad>, nint>>.NilBoxOfKeyDims([2L, 4L])).Elem().Key().Elem().Len());
    line("TypeFor[map[[3]byte]string]", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => keyOf(reflect.TypeOf(ж<map<array<byte>, @string>>.NilBoxOfKeyDims([3L])).Elem()));
    line("TypeFor[map[[2]int32][3]byte] elem len", [GoFunc("main.func4")] () => reflect.TypeOf(ж<map<array<int32>, array<byte>>>.NilBoxOfKeyDims([2L], 3L)).Elem().Elem().Len());
    line("TypeFor[map[[2]int32][3]byte]", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func5")] () => keyOf(reflect.TypeOf(ж<map<array<int32>, array<byte>>>.NilBoxOfKeyDims([2L], 3L)).Elem()));
    line("TypeFor[*map[[2]int32]bool].Elem()", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func6")] () => keyOf(reflect.TypeOf(ж<ж<map<array<int32>, bool>>>.NilBoxOfKeyDims([2L])).Elem().Elem()));
    line("TypeFor == TypeOf(make)", [GoFunc("main.func7")] () => AreEqual(reflect.TypeOf(ж<map<array<byte>, @string>>.NilBoxOfKeyDims([3L])).Elem(), reflect.TypeOf(GoReflect.WithMapKeyDims(new map<array<byte>, @string>(), 3))));
    line("MapOf(TypeFor key) == TypeFor", [GoFunc("main.func8")] () => AreEqual(reflect.MapOf(reflect.TypeOf(ж<array<byte>>.NilBoxOfDims(3L)).Elem(), reflect.TypeFor<@string>()), reflect.TypeOf(ж<map<array<byte>, @string>>.NilBoxOfKeyDims([3L])).Elem()));
    line("MakeMap(TypeFor) SetMapIndex", [GoFunc("main.func9")] () => {
        var v = reflect.MakeMap(reflect.TypeOf(ж<map<array<byte>, @string>>.NilBoxOfKeyDims([3L])).Elem());
        v.SetMapIndex(reflect.ValueOf(array<byte>([1, 2, 3])), reflect.ValueOf("x"));
        return v.Len();
    });
    line("(*map[[2]int32]bool)(nil)", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func10")] () => keyOf(reflect.TypeOf(ж<map<array<int32>, bool>>.NilBoxOfKeyDims([2L])).Elem()));
    ж<map<array<int32>, bool>> pm = ж<map<array<int32>, bool>>.NilBoxOfKeyDims([2L]);
    var pmʗ1 = pm;
    line("var pm *map[[2]int32]bool", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func11")] () => keyOf(reflect.TypeOf(pmʗ1.OrTypedNilKeyDims([2L])).Elem()));
    ref var h = ref heap(new holder(), out var Ꮡh);
    line("field pm into any", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func12")] () => keyOf(reflect.TypeOf(Ꮡh.Value.pm.OrTypedNilKeyDims([2L])).Elem()));
    ref var m = ref heap<map<array<int32>, bool>>(GoReflect.WithMapKeyDims(new map<array<int32>, bool>(), 2), out var Ꮡm);
    line("TypeOf(&m).Elem()", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func13")] () => keyOf(reflect.TypeOf(Ꮡm.OrTypedNilKeyDims([2L])).Elem()));
    ref var pp = ref heap<ж<map<array<int32>, bool>>>(Ꮡm, out var Ꮡpp);
    line("TypeOf(&pp).Elem().Elem()", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func14")] () => keyOf(reflect.TypeOf(Ꮡpp.OrTypedNilKeyDims([2L])).Elem().Elem()));
    h.pm = Ꮡm;
    line("live field pm into any", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func15")] () => keyOf(reflect.TypeOf(Ꮡh.Value.pm.OrTypedNilKeyDims([2L])).Elem()));

    fmt.Println("non-empty interface:");
    ref var i = ref heap<I>(out var Ꮡi);

    i = new Arr4(new nint[4].array());
    line("I = Arr4{} len", [GoFunc("main.func16")] () => reflect.TypeOf(Ꮡi.ValueSlot).Len());
    i = new G<nint>(new nint[3].array());
    line("I = G[int]{}", [GoFunc("main.func17")] () => fmt.Sprint(reflect.TypeOf(Ꮡi.ValueSlot).String(), " len ", reflect.TypeOf(Ꮡi.ValueSlot).Len()));
    i = new SA();
    line("I = SA{} field len", [GoFunc("main.func18")] () => reflect.TypeOf(Ꮡi.ValueSlot).Field(0).Type.Len());
    i = new SP();
    line("I = SP{} field elem len", [GoFunc("main.func19")] () => reflect.TypeOf(Ꮡi.ValueSlot).Field(0).Type.Elem().Len());
    line("I = SP{} ValueOf field elem len", [GoFunc("main.func20")] () => reflect.ValueOf(Ꮡi.ValueSlot).Field(0).Type().Elem().Len());
    I ip = new Arr4жI(ж<Arr4>.NilBoxOfDims(4L));
    var ipʗ1 = ip;
    line("I = (*Arr4)(nil) elem len", [GoFunc("main.func21")] () => reflect.TypeOf(ipʗ1).Elem().Len());

    fmt.Println("defined pointer type:");
    P p = default;
    var pʗ1 = p;
    line("var p P", [GoFunc("main.func22")] () => reflect.TypeOf(pʗ1).String());
    var pʗ2 = p;
    line("var p P elem len", [GoFunc("main.func23")] () => reflect.TypeOf(pʗ2).Elem().Len());
    line("TypeFor[P] elem len", [GoFunc("main.func24")] () => reflect.TypeFor<P>().Elem().Len());
    line("P(&[4]int{..}) elem len", [GoFunc("main.func25")] () => reflect.TypeOf(new P(Ꮡ(array<nint>([1, 2, 3, 4])))).Elem().Len());
    line("P(nil) elem len", [GoFunc("main.func26")] () => reflect.TypeOf((P)nil).Elem().Len());

    fmt.Println("pointer to an array from unsafe.Pointer:");
    ref var a1 = ref heap(new array<ж<nint>>(4), out var Ꮡa1);
    ref var x = ref heap<nint>(7, out var Ꮡx);
    a1[2] = Ꮡx;
    var q1 = Ꮡa1;
    var q1ʗ1 = q1;
    line("(*[4]*int) elem len", [GoFunc("main.func27")] () => reflect.TypeOf(q1ʗ1.OrTypedNil(4L)).Elem().Len());
    var q1ʗ2 = q1;
    line("(*[4]*int) len, read", [GoFunc("main.func28")] () => fmt.Sprint(/* len(*q1) */ (nint)4, " ", q1ʗ2.Value[2].Value));
    ref var a2 = ref heap<array<@string>>(array<@string>(["x", "y"]), out var Ꮡa2);
    var q2 = Ꮡa2;
    var q2ʗ1 = q2;
    line("(*[2]string) elem len", [GoFunc("main.func29")] () => reflect.TypeOf(q2ʗ1.OrTypedNil(2L)).Elem().Len());
    q2.Value[1] = "z";
    line("(*[2]string) write lands", [GoFunc("main.func30")] () => Ꮡa2.Value[1]);
    ref var a3 = ref heap(new array<array<int32>>(2, () => new(3)), out var Ꮡa3);
    var q3 = Ꮡa3;
    var q3ʗ1 = q3;
    line("(*[2][3]int32) elem", [GoFunc("main.func31")] () => {
        var t = reflect.TypeOf(q3ʗ1.OrTypedNil(2L, 3L)).Elem();
        return fmt.Sprint(t.String(), " size ", t.Size(), " len ", t.Len());
    });
    var q3ʗ2 = q3;
    line("(*[2][3]int32) elem elem len", [GoFunc("main.func32")] () => reflect.TypeOf(q3ʗ2.OrTypedNil(2L, 3L)).Elem().Elem().Len());
    q3.Value[1][2] = 9;
    line("(*[2][3]int32) write lands", [GoFunc("main.func33")] () => Ꮡa3.Value[1][2]);
    var q3ʗ3 = q3;
    line("(*[2][3]int32) ValueOf index len", [GoFunc("main.func34")] () => reflect.ValueOf(q3ʗ3.OrTypedNil(2L, 3L)).Elem().Index(1).Len());

    fmt.Println("an empty array of arrays:");
    ref var e = ref heap<array<array<nint>>>(new array<nint>[]{}.array(), out var Ꮡe);
    var eʗ1 = e;
    line("[0][2]int len", [GoFunc("main.func35")] () => reflect.TypeOf(eʗ1.Clone()).Len());
    var eʗ2 = e;
    line("[0][2]int zero, new", [GoFunc("main.func36")] () => fmt.Sprint(reflect.Zero(reflect.TypeOf(eʗ2.Clone())).Len(), reflect.New(reflect.TypeOf(eʗ2.Clone())).Elem().Len()));
    line("[2][0][3]int", [GoFunc("main.func37")] () => {
        var t = reflect.TypeOf(new array<array<nint>>[]{}.array(2, () => new(0, () => new(3))));
        return fmt.Sprint(t.Len(), t.Elem().Len());
    });
    line("[0]T", [GoFunc("main.func38")] () => fmt.Sprint(emptyLen<nint, ᴀnone>(), emptyLen<array<nint>, ᴀ2>(), emptyLen<quad, ᴀnone>()));
    line("array of a named one", [GoFunc("main.func39")] () => fmt.Sprintf("%T %d"u8, new hollow[]{}.array(2), reflect.TypeOf(new hollow[]{}.array(2)).Len()));
    line("a named one", [GoFunc("main.func40")] () => fmt.Sprintf("%T %v %#v"u8, new hollow(new array<rune>[]{}.array()), new hollow(new array<rune>[]{}.array()), new hollow(new array<rune>[]{}.array())));
    line("a named one len, elem", [GoFunc("main.func41")] () => {
        var t = reflect.TypeOf(new hollow(new array<rune>[]{}.array()));
        return fmt.Sprint(t.Len(), t.Elem(), reflect.ValueOf(new hollow(new array<rune>[]{}.array())).Len(), reflect.DeepEqual(new hollow(new array<rune>[]{}.array()), new hollow(new array<rune>[]{}.array())));
    });
    line("a named one, empty inside", [GoFunc("main.func42")] () => fmt.Sprintf("%T %v %v"u8, new inner(new array<array<array<@string>>>(2, () => new(0, () => new(3)))), new inner(new array<array<array<@string>>>(2, () => new(0, () => new(3)))), reflect.TypeOf(new inner(new array<array<array<@string>>>(2, () => new(0, () => new(3))))).Elem()));
    line("a field of a named one", [GoFunc("main.func43")] () => fmt.Sprintf("%+v"u8, new main_a()));
}

/*[0][2]*/ partial struct hollow /*[0]array<rune>*/;
/*[2][0][3]*/ partial struct inner /*[2]array<array<@string>>*/;

internal static partial nint emptyLen<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{
    array<T> v = new(0, () => GoArrayZero.Of<T, Tᴀ>());
    return reflect.TypeOf(v.Clone()).Len();
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

} // end main_package
