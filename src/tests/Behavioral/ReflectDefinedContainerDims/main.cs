namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using System.Runtime.CompilerServices;

partial class main_package {

public partial struct quad /*[4]int32*/;

/*[3]*/ partial struct S /*[]array<nint>*/;
/*[2][3]*/ partial struct SP /*[]ж<array<array<nint>>>*/;
/*[3]*/ partial struct MS /*map[@string, slice<ж<array<nint>>>]*/;
/*key[2]*/ partial struct MK /*map[array<nint>, nint]*/;
/*[3]*/ partial struct C /*chan array<nint>*/;
public delegate void F([GoArrayDims(3)] array<nint> _);
partial struct S2 /*[]S*/;
partial struct T {
    public S X;
}
partial struct SQ /*[]quad*/;
/*[2]*/ partial struct SQ2 /*[]array<quad>*/;
/*key[2]*/ partial struct SM /*[]map<array<nint>, bool>*/;
/*key[3]*/ /*[2]*/ partial struct SA /*[]array<map<array<nint>, bool>>*/;
/*key[3]*/ partial struct AM /*[2]map<array<nint>, bool>*/;
/*key[2]*/ partial struct CK /*chan slice<ж<map<array<nint>, bool>>>*/;
/*key[4]*/ /*[2][3]*/ partial struct AM2 /*[2]array<map<array<nint>, bool>>*/;
/*key[2]*/ partial struct CR /*<-chan map<array<nint>, bool>*/;

/*key[2]*/ partial struct FM /*[]map<array<nint>, bool>*/;
partial struct PFM {
    public FM F;
}

internal static partial @string /*s*/ l(reflect.Type t) { @string s = default; GoFrame ᒐ = default; try {
    defer([GoFunc("l.func1")] () => {
        if (recover() != nil) {
            s = "PANIC";
        }
    }, ref ᒐ);
    s = fmt.Sprint(t.Len());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

internal static partial void row(@string name, reflect.Type v, reflect.Type ty, Func<reflect.Type, reflect.Type> walk) {
    fmt.Println(name, "eq", AreEqual(v, ty), "len", l(walk(v)), l(walk(ty)), v.String());
}

internal static partial void main() {
    var elem = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] (reflect.Type t) => t.Elem();
    var elem3 = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] (reflect.Type t) => t.Elem().Elem().Elem();
    var key = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] (reflect.Type t) => t.Key();
    var in0 = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] (reflect.Type t) => t.In(0);
    var elemKey = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func5")] (reflect.Type t) => t.Elem().Key();

    row("S", reflect.TypeOf(new S(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2, 3])}.slice(), 3))), reflect.TypeFor<S>(), elem);
    row("S nil", reflect.TypeOf((S)default), reflect.TypeFor<S>(), elem);
    row("SP", reflect.TypeOf(new SP(GoReflect.WithElemDims(new ж<array<array<nint>>>[]{default}.slice(), 2, 3))), reflect.TypeFor<SP>(), elem3);
    row("MS", reflect.TypeOf(new MS(new map<@string, slice<ж<array<nint>>>>{["a"] = default})), reflect.TypeFor<MS>(), elem3);
    row("MK", reflect.TypeOf(new MK(new map<array<nint>, nint>{[array<nint>([1, 2])] = 3})), reflect.TypeFor<MK>(), key);
    row("MK nil", reflect.TypeOf((MK)default), reflect.TypeFor<MK>(), key);
    row("C", reflect.TypeOf(new C(0)), reflect.TypeFor<C>(), elem);
    row("F", reflect.TypeOf(new F([GoFunc("main.func6")] ([GoArrayDims(3)] array<nint> _) => {
    })), reflect.TypeFor<F>(), in0);
    row("F nil", reflect.TypeOf((default(F)!).OrTypedNilFunc()), reflect.TypeFor<F>(), in0);
    row("S2", reflect.TypeOf(new S2(new S[]{new array<nint>[]{array<nint>([1, 2, 3])}.slice()}.slice())), reflect.TypeFor<S2>(), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func7")] (reflect.Type t) => t.Elem().Elem());
    row("T.X", reflect.TypeOf(new T()).Field(0).Type, reflect.TypeFor<S>(), elem);
    row("[]S elem", reflect.TypeOf(slice<S>([default])).Elem(), reflect.TypeFor<S>(), elem);
    row("SliceOf(S)", reflect.SliceOf(reflect.TypeFor<S>()), reflect.TypeOf(slice<S>([new array<nint>[]{array<nint>([1, 2, 3])}.slice()])), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] (reflect.Type t) => t.Elem().Elem());
    row("SQ", reflect.TypeOf(new SQ(GoReflect.WithElemDims(new quad[]{new int32[]{}.array(4)}.slice(), 4))), reflect.TypeFor<SQ>(), elem);
    row("SQ2", reflect.TypeOf(new SQ2(GoReflect.WithElemDims(new array<quad>[]{new quad[]{}.array(2)}.slice(), 2, 4))), reflect.TypeFor<SQ2>(), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func9")] (reflect.Type t) => t.Elem().Elem());
    fmt.Println("SQ2 outer", l(reflect.TypeFor<SQ2>().Elem()));
    row("SM", reflect.TypeOf(new SM(new map<array<nint>, bool>[]{GoReflect.WithMapKeyDims(new map<array<nint>, bool>{[array<nint>([1, 2])] = true}, 2)}.slice())), reflect.TypeFor<SM>(), elemKey);
    row("SM nil", reflect.TypeOf((SM)default), reflect.TypeFor<SM>(), elemKey);
    row("SA", reflect.TypeOf(new SA(GoReflect.WithElemDims(new array<map<array<nint>, bool>>[]{new map<array<nint>, bool>[]{}.array(2)}.slice(), 2))), reflect.TypeFor<SA>(), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func10")] (reflect.Type t) => t.Elem().Elem().Key());
    row("AM", reflect.TypeOf(new AM(new map<array<nint>, bool>[2].array())), reflect.TypeFor<AM>(), elemKey);
    row("CK", reflect.TypeOf(new CK(0)), reflect.TypeFor<CK>(), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func11")] (reflect.Type t) => t.Elem().Elem().Elem().Key());
    row("AM2", reflect.TypeOf(new AM2(new array<array<map<array<nint>, bool>>>(2, () => new(3)))), reflect.TypeFor<AM2>(), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func12")] (reflect.Type t) => t.Elem().Elem().Key());
    row("CR", reflect.TypeOf((CR)default), reflect.TypeFor<CR>(), elemKey);
    row("PFM.F", reflect.TypeFor<PFM>().Field(0).Type, reflect.TypeFor<FM>(), elemKey);

    fmt.Println("New(S elem)", reflect.New(reflect.TypeFor<S>().Elem()).Elem().Len());
    var s = reflect.MakeSlice(reflect.TypeFor<S>(), 2, 2);
    s.Index(1).Index(2).SetInt(7);
    fmt.Println("MakeSlice(S)", s.Index(0).Len(), s.Interface());
    var m = reflect.MakeMap(reflect.TypeFor<MS>());
    m.SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf(GoReflect.WithElemDims(slice<ж<array<nint>>>([Ꮡ(array<nint>([4, 5, 6]))]), 3)));
    fmt.Println("MakeMap(MS)", m.Len(), m.Interface()._<MS>()["k"][0].Value.Clone());
    fmt.Println("Zero(T)", reflect.Zero(reflect.TypeFor<T>()).Interface());

    overDefined();
}

/*[2]*/ partial struct Rows /*[]array<int8>*/;

/*[2]*/ partial struct Rows2 /*Rows*/;

/*[2]*/ partial struct Rows3 /*Rows2*/;

/*[2]*/ partial struct ByKey /*map[@string, array<int8>]*/;

/*[2]*/ partial struct ByKey2 /*ByKey*/;

/*key[2]*/ partial struct Keyed /*map[array<int8>, nint]*/;

/*key[2]*/ partial struct Keyed2 /*Keyed*/;

/*[2]*/ partial struct Feed /*chan array<int8>*/;

/*[2]*/ partial struct Feed2 /*Feed*/;

/*[2]*/ partial struct Ref /*ж<array<int8>>*/;

/*[2]*/ partial struct Ref2 /*ж<array<int8>>*/;

/*[0]*/ partial struct None /*[]array<nint>*/;

/*[0]*/ partial struct None2 /*None*/;

internal static partial void same<T>(@string name, T value) {
    value = value.ΔCopy();

    T zero = builtin.GoZero<T>();
    var t = reflect.TypeOf((value).OrTypedNilOf());
    fmt.Println(name, AreEqual(t, reflect.TypeOf((zero.ΔCopy()).OrTypedNilOf())), t.Elem(), reflect.TypeOf((zero).OrTypedNilOf()).Elem(), AreEqual(reflect.TypeFor<slice<T>>().Elem(), t));
}

internal static partial void overDefined() {
    same("Rows2", new Rows2(GoReflect.WithElemDims(new array<int8>[]{array<int8>(2, [1])}.slice(), 2)));
    same("Rows3", new Rows3(GoReflect.WithElemDims(new array<int8>[]{}.slice(), 2)));
    same("ByKey2", new ByKey2(new map<@string, array<int8>>{["a"] = array<int8>(2, [1])}));
    same("Keyed2", new Keyed2(new map<array<int8>, nint>{[array<int8>(2, [1])] = 1}));
    same("Feed2", new Feed2(0));
    same("Ref2", new Ref2(Ꮡ(new int8[]{}.array(2))));
    same("None2", new None2(GoReflect.WithElemDims(new array<nint>[]{new nint[]{}.array()}.slice(), 0)));
    fmt.Println(reflect.TypeFor<Rows3>().Elem(), reflect.TypeFor<ByKey2>().Elem(), reflect.TypeFor<Keyed2>().Key(), reflect.TypeFor<Feed2>().Elem(), reflect.TypeFor<Ref2>().Elem(), reflect.TypeFor<None2>().Elem());
    fmt.Printf("%#v %#v\n"u8, slice<Rows2>([new array<int8>[]{array<int8>(2, [1])}.slice()]), slice<ByKey2>([new map<@string, array<int8>>{["a"] = array<int8>(2, [1])}, default]));
    fmt.Println(reflect.MakeSlice(reflect.TypeFor<Rows3>(), 1, 1), reflect.New(reflect.TypeFor<Keyed2>().Key()).Elem());
    var names = new map<reflect.Type, @string>{[reflect.TypeFor<ByKey2>()] = "ByKey2"};
    fmt.Println(names[reflect.TypeOf(new ByKey2(new map<@string, array<int8>>{["a"] = array<int8>(2, [1])}))]);
}

} // end main_package
