namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

/*key[2]*/ partial struct Sum /*map[array<nint>, @string]*/;

/*key[2]*/ partial struct Sums /*[]map<array<nint>, @string>*/;

/*key[2]*/ partial struct One /*[1]map<array<nint>, @string>*/;

/*key[3]*/ /*[2]*/ partial struct Deep /*[]ж<map<array<byte>, array<nint>>>*/;

/*key[2]*/ partial struct Queue /*chan map<array<nint>, bool>*/;

partial struct Inner {
    public Sum M;
}

partial struct Of /*[]Sum*/;

partial struct Row /*[2]nint*/;

partial struct ByRow /*map[Row, @string]*/;

/*[2]*/ partial struct ByName /*map[@string, array<nint>]*/;

internal static map<reflect.Type, @string> registry = new map<reflect.Type, @string>{
    [reflect.TypeOf((ж<Sum>)nil)] = "Sum",
    [reflect.TypeOf((ж<Sums>)nil)] = "Sums",
    [reflect.TypeOf(ж<One>.NilBoxOfDims(1L))] = "One",
    [reflect.TypeOf((ж<Deep>)nil)] = "Deep",
    [reflect.TypeOf((ж<Queue>)nil)] = "Queue",
    [reflect.TypeOf((ж<Inner>)nil)] = "Inner",
    [reflect.TypeOf((ж<Of>)nil)] = "Of",
    [reflect.TypeOf((ж<ByRow>)nil)] = "ByRow",
    [reflect.TypeOf((ж<ByName>)nil)] = "ByName"
};

internal static partial void look<T>(@string label, T vʗp) {
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    var t = reflect.TypeOf((v.ΔCopy()).OrTypedNilOf());
    var p = reflect.New(t);
    var pp = reflect.PointerTo(reflect.PointerTo(t));
    var evalᴛ1 = reflect.PointerTo(t);
    var evalᴛ2 = p.Type();
    var evalᴛ3 = reflect.TypeOf(Ꮡv);
    var evalᴛ4 = p.Interface();
    var evalᴛ5 = reflect.TypeOf(evalᴛ4);
    var evalᴛ6 = p.Type();
    var evalᴛ7 = evalᴛ6.Elem();
    var evalᴛ8 = AreEqual(evalᴛ7, t);
    var evalᴛ9 = reflect.TypeOf(Ꮡv);
    var evalᴛ10 = evalᴛ9.Elem();
    var evalᴛ11 = AreEqual(evalᴛ10, t);
    var evalᴛ12 = reflect.TypeOf((ж<ж<T>>)nil);
    var evalᴛ13 = AreEqual(pp, evalᴛ12);
    var evalᴛ14 = reflect.SliceOf(t);
    var evalᴛ15 = reflect.TypeOf(slice<T>(default));
    var evalᴛ16 = AreEqual(evalᴛ14, evalᴛ15);
    var evalᴛ17 = reflect.SliceOf(t);
    var evalᴛ18 = reflect.TypeOf(slice<T>([v.ΔCopy()]));
    var evalᴛ19 = AreEqual(evalᴛ17, evalᴛ18);
    var evalᴛ20 = reflect.PointerTo(t);
    fmt.Println(label, registry[evalᴛ1], registry[evalᴛ2], registry[evalᴛ3],
        registry[evalᴛ5], evalᴛ8, evalᴛ11,
        evalᴛ13, evalᴛ16,
        evalᴛ19, evalᴛ20);
}

partial struct holder {
    public ж<Sums> P;
    public slice<Sum> L;
}

internal static partial void main() {
    look("filled", new Sum(new map<array<nint>, @string>{[array<nint>([1, 2])] = "a"}));
    look("empty", new Sum(new map<array<nint>, @string>{}));
    look("nil", (Sum)default);
    look("filled", new Sums(new map<array<nint>, @string>[]{GoReflect.WithMapKeyDims(new map<array<nint>, @string>{[array<nint>([1, 2])] = "a"}, 2)}.slice()));
    look("empty", new Sums(new map<array<nint>, @string>[]{}.slice()));
    look("nil", (Sums)default);
    look("filled", new One(new map<array<nint>, @string>[]{GoReflect.WithMapKeyDims(new map<array<nint>, @string>{[array<nint>([1, 2])] = "a"}, 2)}.array()));
    look("zero", new One(new map<array<nint>, @string>[1].array()));
    look("filled", new Deep(GoReflect.WithElemDims(new ж<map<array<byte>, array<nint>>>[]{Ꮡ(GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new map<array<byte>, array<nint>>{[array<byte>(3, [1])] = array<nint>([2, 3])}, 2), 3))}.slice(), 2)));
    look("nil", (Deep)default);
    look("made", new Queue(1));
    look("nil", (Queue)default);
    look("zero", new Inner());
    look("filled", new Of(new Sum[]{new map<array<nint>, @string>{[array<nint>([1, 2])] = "a"}}.slice()));
    look("nil", (Of)default);
    look("filled", new ByRow(new map<Row, @string>{[new nint[]{1, 2}.array()] = "a"}));
    look("nil", (ByName)default);

    var h = reflect.TypeOf(new holder());
    fmt.Println(AreEqual(h.Field(0).Type, reflect.PointerTo(reflect.TypeOf(new Sums(new map<array<nint>, @string>[]{}.slice())))), AreEqual(h.Field(1).Type, reflect.SliceOf(reflect.TypeOf(new Sum(new map<array<nint>, @string>{})))));

    fmt.Println(reflect.PointerTo(reflect.TypeOf(new Sum(new map<array<nint>, @string>{}))).Elem().Key().Len(), reflect.TypeOf((ж<Sums>)nil).Elem().Elem().Key().Len(),
        reflect.New(reflect.TypeOf(new One(new map<array<nint>, @string>[1].array()))).Type().Elem().Elem().Key(), reflect.SliceOf(reflect.TypeOf(new Deep(GoReflect.WithElemDims(new ж<map<array<byte>, array<nint>>>[]{}.slice(), 2)))).Elem().Elem().Elem().Key());

    var made = reflect.New(reflect.TypeOf(new Sum(new map<array<nint>, @string>{})));
    made.Elem().Set(reflect.MakeMap(made.Type().Elem()));
    made.Elem().SetMapIndex(reflect.ValueOf(array<nint>([3, 4])), reflect.ValueOf("b"));
    var evalᴛ1 = made.Interface();
    var evalᴛ2 = made.Type();
    var evalᴛ3 = reflect.TypeOf((ж<Sum>)nil);
    var evalᴛ4 = evalᴛ2.AssignableTo(evalᴛ3);
    fmt.Println(evalᴛ1._<ж<Sum>>().ValueSlot, evalᴛ4);

    pointers();
}

} // end main_package
