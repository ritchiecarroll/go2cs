global using Two = go.map<go.array<nint>, go.map<go.array<byte>, go.@string>>;
global using ByGrid = go.map<go.array<byte>, go.main_package.Grid>;

namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct Grid /*[3]nint*/;

partial struct Cell {
    public array<nint> At = new(2);
}

internal static partial void inner() {
    ref var none = ref heap<map<array<nint>, map<array<byte>, @string>>>(out var Ꮡnone);
    var t = reflect.TypeOf(ж<map<array<nint>, map<array<byte>, @string>>>.NilBoxOfKeyDims([3L])).Elem();
    fmt.Println("two maps", AreEqual(reflect.TypeOf(none.OrTypedNilKeyDims([3L])), t), AreEqual(reflect.TypeOf(GoReflect.WithMapKeyDims(new map<array<nint>, map<array<byte>, @string>>{}, 3)), t),
        AreEqual(reflect.TypeOf(GoReflect.WithMapKeyDims(new map<array<nint>, map<array<byte>, @string>>{[array<nint>(3, [1])] = GoReflect.WithMapKeyDims(new map<array<byte>, @string>{}, 2)}, 3)), t), AreEqual(reflect.TypeOf(Ꮡnone.OrTypedNilKeyDims([3L])).Elem(), t));
    fmt.Println("two maps, alias", AreEqual(reflect.TypeOf(GoReflect.WithMapKeyDims(new Two{}, 3)), t), AreEqual(reflect.TypeOf(GoReflect.WithMapKeyDims(new Two(), 3)), t), AreEqual(reflect.TypeOf((((Two)default)).OrTypedNilKeyDims([3L])), t));
    fmt.Println(t.Key(), t.Key().Len(), reflect.Zero(t.Key()));

    var g = reflect.TypeOf(ж<ByGrid>.NilBoxOfKeyDims([4L], 3L)).Elem();
    fmt.Println("named array", AreEqual(reflect.TypeOf(GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new ByGrid{}, 3), 4)), g), AreEqual(reflect.TypeOf(GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new map<array<byte>, Grid>{}, 3), 4)), g), AreEqual(reflect.TypeOf((((ByGrid)default)).OrTypedNilKeyDims([4L])), g),
        AreEqual(reflect.TypeOf(GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new ByGrid{[array<byte>(4, [1])] = new nint[]{2}.array(3)}, 3), 4)), g), g);
    var m = reflect.MakeMap(g);
    m.SetMapIndex(reflect.Zero(g.Key()), reflect.Zero(g.Elem()));
    fmt.Println(m.Interface(), AreEqual(m.Type(), g));

    var c = reflect.TypeOf(ж<map<array<nint>, Cell>>.NilBoxOfKeyDims([2L])).Elem();
    fmt.Println("struct", AreEqual(reflect.TypeOf(GoReflect.WithMapKeyDims(new map<array<nint>, Cell>{}, 2)), c), AreEqual(reflect.TypeOf((((map<array<nint>, Cell>)default)).OrTypedNilKeyDims([2L])), c), c);

    var names = new map<reflect.Type, @string>{[t] = "two maps", [g] = "named array", [c] = "struct"};
    var evalᴛ1 = reflect.TypeOf(GoReflect.WithMapKeyDims(new Two{}, 3));
    var evalᴛ2 = reflect.TypeOf(GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new ByGrid{}, 3), 4));
    var evalᴛ3 = reflect.TypeOf(GoReflect.WithMapKeyDims(new map<array<nint>, Cell>{}, 2));
    fmt.Printf("%q %q %q\n"u8, names[evalᴛ1], names[evalᴛ2], names[evalᴛ3]);
}

} // end main_package
