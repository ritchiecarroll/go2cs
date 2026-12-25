global using ID = go.array<byte>;
global using Set = go.map<go.array<byte>, bool>;
global using SetOfID = go.map<go.array<byte>, bool>;
global using Points = go.map<go.@string, go.array<nint>>;
global using Table = go.map<go.array<byte>, go.array<nint>>;
global using Again = go.map<go.array<byte>, bool>;
global using local_Seen = go.map<go.array<nint>, go.@string>;

namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using lib = ReflectEmptyAliasMap.lib_package;
using ReflectEmptyAliasMap;

partial class main_package {
// type Keyed[K comparable] = map[K]string

partial struct Box {
    [GoMapKeyDims(16)]
    public Set Seen;
    public /*[2]*/ Points At;
}

internal static void same(@string name, any v, reflect.Type t) {
    var u = reflect.TypeOf(v);
    fmt.Println(name, AreEqual(u, t), u);
}

internal static void literals() {
    same("set", GoReflect.WithMapKeyDims(new Set{}, 16), reflect.TypeOf(ж<Set>.NilBoxOfKeyDims([16L])).Elem());
    same("set, written out", GoReflect.WithMapKeyDims(new Set{}, 16), reflect.TypeOf(ж<map<array<byte>, bool>>.NilBoxOfKeyDims([16L])).Elem());
    same("set with an entry", GoReflect.WithMapKeyDims(new Set{[array<byte>(16, [1])] = true}, 16), reflect.TypeOf(ж<Set>.NilBoxOfKeyDims([16L])).Elem());
    same("set of an alias", GoReflect.WithMapKeyDims(new SetOfID{}, 16), reflect.TypeOf(ж<Set>.NilBoxOfKeyDims([16L])).Elem());
    same("points", GoReflect.WithMapElemDims(new Points{}, 2), reflect.TypeOf(ж<Points>.NilBoxOfDims(2L)).Elem());
    same("points with an entry", GoReflect.WithMapElemDims(new Points{["a"] = array<nint>([1, 2])}, 2), reflect.TypeOf(ж<Points>.NilBoxOfDims(2L)).Elem());
    same("table", GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new Table{}, 3), 4), reflect.TypeOf(ж<Table>.NilBoxOfKeyDims([4L], 3L)).Elem());
    same("alias of an alias", GoReflect.WithMapKeyDims(new Again{}, 16), reflect.TypeOf(ж<Set>.NilBoxOfKeyDims([16L])).Elem());
    same("generic alias", GoReflect.WithMapKeyDims(new map<array<nint>, @string>{}, 2), reflect.TypeOf(ж<map<array<nint>, @string>>.NilBoxOfKeyDims([2L])).Elem());
    same("another package", GoReflect.WithMapKeyDims(new libꓸSet{}, 16), reflect.TypeOf(ж<libꓸSet>.NilBoxOfKeyDims([16L])).Elem());
    same("another package's points", GoReflect.WithMapElemDims(new libꓸPoints{}, 2), reflect.TypeOf(ж<libꓸPoints>.NilBoxOfDims(2L)).Elem());
    same("another package's generic alias", GoReflect.WithMapKeyDims(new map<array<int8>, @string>{}, 5), reflect.TypeOf(ж<map<array<int8>, @string>>.NilBoxOfKeyDims([5L])).Elem());
    same("made in another package", (lib.New()).OrTypedNilKeyDims([16L]), reflect.TypeOf(ж<Set>.NilBoxOfKeyDims([16L])).Elem());
}

internal static void made() {
    same("made set", GoReflect.WithMapKeyDims(new Set(), 16), reflect.TypeOf(ж<Set>.NilBoxOfKeyDims([16L])).Elem());
    same("made set with room", GoReflect.WithMapKeyDims(new Set(4), 16), reflect.TypeOf(ж<Set>.NilBoxOfKeyDims([16L])).Elem());
    same("made points", GoReflect.WithMapElemDims(new Points(), 2), reflect.TypeOf(ж<Points>.NilBoxOfDims(2L)).Elem());
    same("made table", GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new Table(), 3), 4), reflect.TypeOf(ж<Table>.NilBoxOfKeyDims([4L], 3L)).Elem());
    same("made generic alias", GoReflect.WithMapKeyDims(new map<array<nint>, @string>(), 2), reflect.TypeOf(ж<map<array<nint>, @string>>.NilBoxOfKeyDims([2L])).Elem());
    same("made from another package", GoReflect.WithMapKeyDims(new libꓸSet(), 16), reflect.TypeOf(ж<libꓸSet>.NilBoxOfKeyDims([16L])).Elem());
    same("made from another package's generic alias", GoReflect.WithMapKeyDims(new map<array<int8>, @string>(), 5), reflect.TypeOf(ж<map<array<int8>, @string>>.NilBoxOfKeyDims([5L])).Elem());
}

internal static void local() {
    same("local", GoReflect.WithMapKeyDims(new local_Seen{}, 3), reflect.TypeOf(ж<local_Seen>.NilBoxOfKeyDims([3L])).Elem());
    same("made local", GoReflect.WithMapKeyDims(new local_Seen(), 3), reflect.TypeOf(ж<local_Seen>.NilBoxOfKeyDims([3L])).Elem());
}

internal static partial void uses() {
    var names = new map<reflect.Type, @string>{[reflect.TypeOf(ж<Set>.NilBoxOfKeyDims([16L])).Elem()] = "set", [reflect.TypeOf(ж<Points>.NilBoxOfDims(2L)).Elem()] = "points"};
    var evalᴛ1 = reflect.TypeOf(GoReflect.WithMapKeyDims(new Set{}, 16));
    var evalᴛ2 = GoReflect.WithMapKeyDims(new Set(), 16);
    var evalᴛ3 = reflect.TypeOf(evalᴛ2);
    var evalᴛ4 = reflect.TypeOf(GoReflect.WithMapElemDims(new Points{}, 2));
    fmt.Printf("%q %q %q\n"u8, names[evalᴛ1], names[evalᴛ3], names[evalᴛ4]);

    var s = GoReflect.WithMapKeyDims(new Set{}, 16);
    same("variable", s.OrTypedNilKeyDims([16L]), reflect.TypeOf(ж<Set>.NilBoxOfKeyDims([16L])).Elem());
    s[array<byte>(16, [1])] = true;
    same("filled", s.OrTypedNilKeyDims([16L]), reflect.TypeOf(ж<Set>.NilBoxOfKeyDims([16L])).Elem());
    delete(s, array<byte>(16, [1]));
    same("emptied", s.OrTypedNilKeyDims([16L]), reflect.TypeOf(ж<Set>.NilBoxOfKeyDims([16L])).Elem());

    var b = new Box(Seen: GoReflect.WithMapKeyDims(new Set{}, 16), At: GoReflect.WithMapElemDims(new Points(), 2));
    var t = reflect.TypeFor<Box>();
    same("field", b.Seen.OrTypedNilKeyDims([16L]), t.Field(0).Type);
    same("second field", b.At.OrTypedNil(2L), t.Field(1).Type);

    var p = Ꮡ(GoReflect.WithMapKeyDims(new Set{}, 16));
    same("pointer", p.OrTypedNilKeyDims([16L]), reflect.TypeOf(ж<ж<Set>>.NilBoxOfKeyDims([16L])).Elem());
    fmt.Println(len(GoReflect.WithMapKeyDims(new Set{}, 16)), len(p.ValueSlot), reflect.TypeOf(GoReflect.WithMapKeyDims(new Set{}, 16)).Key().Len(), reflect.TypeOf(GoReflect.WithMapElemDims(new Points{}, 2)).Elem().Len());
    fmt.Println(reflect.DeepEqual((any)GoReflect.WithMapKeyDims(new Set{}, 16), (any)GoReflect.WithMapKeyDims(new map<array<byte>, bool>{}, 16)), reflect.DeepEqual(b, new Box(GoReflect.WithMapKeyDims(new Set(), 16), GoReflect.WithMapElemDims(new Points{}, 2))));

    var list = GoReflect.WithElemKeyDims(slice<Set>([GoReflect.WithMapKeyDims(new map<array<byte>, bool>{}, 16), default, GoReflect.WithMapKeyDims(new map<array<byte>, bool>{[array<byte>(16, [2])] = true}, 16)]), 16);
    fmt.Println(len(list), list[0] == nil, list[1] == nil, AreEqual(reflect.TypeOf((list[0]).OrTypedNilKeyDims([16L])), reflect.TypeOf((list[2]).OrTypedNilKeyDims([16L]))));
    var byName = GoReflect.WithMapElemDims(new map<@string, Points>{["empty"] = GoReflect.WithMapElemDims(new map<@string, array<nint>>{}, 2)}, 2);
    fmt.Println(AreEqual(reflect.TypeOf((byName["empty"]).OrTypedNil(2L)), reflect.TypeOf(ж<Points>.NilBoxOfDims(2L)).Elem()));
}

internal static void main() {
    literals();
    made();
    local();
    uses();
    inner();
}

} // end main_package
