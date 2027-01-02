namespace go;

partial class main_package {

partial struct label /*@string*/;

internal static @string Name(this label l) { return (@string)l; }

partial struct maker {
}

internal static any rows⁔(/*this*/ maker _) { return slice<ask_type>([new(33)]); }

internal static any makeSlice() { return slice<ask_type>([new(1), new(2)]); }
public static any MakeSlice() { return slice<ask_type>([new(3)]); }
internal static slice<ask_type> makeTyped() { return [new(4)]; }
public static slice<ask_type> MakeTyped() { return [new(5)]; }

internal static slice<ask_type> rows = [new(21)];
public static slice<ask_type> Rows = [new(22)];

internal static any makeAppended() {
    slice<ask_type> s = default;
    foreach (var i in range(2)) {
        s = append(s, new ask_type(i + 40));
    }
    return s;
}

internal static any makeMap() { return new map<@string, ask_type>{["a"] = new(6)}; }
internal static any makeBoth() { return new map<ask_typeᴛ1, ask_type>{[new("a")] = new(7)}; }
internal static any makePointers() { return slice<ж<ask_type>>([Ꮡ(new ask_type(8))]); }
internal static any makePointer() { return Ꮡ(slice<ask_type>([new(9)])); }
internal static any makeArray() { return array<ask_type>([new(1), new(2)]); }

internal static any makeChan() {
    var c = new channel<ask_type>(2);
    c.ᐸꟷ(new ask_type(11));
    return c;
}

internal static any makeFunc() {
    return [GoFunc("makeFunc.func1")] ask_typeᴛ2 (ask_type a) => new ask_typeᴛ2((@string)(rune)('a' + a.N));
}

internal static any makeBox() { return new box<slice<ask_type>>([new(13)]); }

internal static any makeNested() {
    return new map<@string, slice<ask_typeᴛ3>>{["a"] = [new(L: [new(14)])]};
}

internal static any makeInterfaces() { return slice<ask_typeᴛ4>([((label)(@string)"i")]); }
public static slice<ask_typeᴛ4> MakeInterfaces() {
    return makeInterfaces()._<slice<ask_typeᴛ4>>();
}
internal static any makeInterfaceMap() { return new map<@string, ask_typeᴛ4>{["a"] = ((label)(@string)"j")}; }

internal static any makeTagged() {
    return slice<ask_typeᴛ5>([new(15)]);
}

internal static any makeInt64() { return slice<ask_typeᴛ6>([new(16)]); }

partial struct row {
    public nint N;
}

internal static any makeNamed() { return slice<row>([new(17)]); }

internal partial struct makeTable_type /*dyn*/ {
    public @string Name;
    public slice<main_typeᴛ1_Cases> Cases;
}

internal static any makeTable() {
    return new makeTable_type("t", [new(1, 2), new(3, 4)]);
}

internal partial struct makeNode_type /*dyn*/ {
    public nint N;
    public ж<main_typeᴛ2_Next> Next;
}

internal static any makeNode() {
    return new makeNode_type(1, Ꮡ(new main_typeᴛ2_Next(2)));
}

public partial struct MakeTable_R0 /*dyn*/ {
    public @string Name;
    public slice<main_typeᴛ1_Cases> Cases;
}

public static MakeTable_R0 MakeTable() {
    return makeTable()._<MakeTable_R0>();
}

public static MakeTable_R0 Table = MakeTable();

internal static any makeArgs() {
    return slice<packageArgs_type>([new("p", new args(9))]);
}

public partial struct hidden {
    internal nint n;
}




partial struct Gen_In /*dyn*/ {
    public slice<declared_typeᴛ2> Deeper;
}

partial struct Gen<E> {
    public E V;
    public slice<declared_type> Rows;
    public slice<declared_typeᴛ1> Faces;
    public Gen_In In;
}


partial struct gen<E> {
    public E V;
    public slice<declared_typeᴛ3> Rows;
}

partial struct List<E> /*[]declared_typeᴛ4*/;

public delegate slice<declared_typeᴛ6> FuncOf<E>(E _);

partial interface rower<E> {
    slice<declared_typeᴛ7> Rows(E _);
}

partial struct Holder_Plain /*dyn*/ {
    public hidden Plain;
}

partial struct Holder {
    public Gen<slice<declared_typeᴛ5>> Of;
    public map<@string, Holder_Plain> Plain;
}

[GoLazy] partial class lazyᴛOfFunc { public static Func<slice<declared_typeᴛ8>> OfFunc = [GoFunc("init.func1")] () => slice<declared_typeᴛ8>([new(10)]); }

internal static @string Label(this label l) { return "label "u8 + ((@string)l); }

internal static slice<declared_typeᴛ7> Rows⁔(/*this*/ maker _, nint n) { return [new(n)]; }

internal static partial slice<any> makeDeclared() {
    var g = new Gen<nint>(Rows: [new(1)], Faces: [((label)(@string)"k")]);
    g.In.Deeper = append(g.In.Deeper, new declared_typeᴛ2(3));
    var h = new Holder(Plain: new map<@string, Holder_Plain>{["a"] = new(new hidden(9))});
    h.Of.V = [new(6)];
    FuncOf<nint> f = [GoFunc("makeDeclared.func1")] (nint n) => slice<declared_typeᴛ6>([new(n)]);
    rower<nint> r = new maker();
    return slice<any>([
        g.Rows, g.Faces, g.In.Deeper, new gen<@string>(Rows: [new(4)]).Rows,
        (slice<declared_typeᴛ4>)new List<@string>(new declared_typeᴛ4[]{new(5)}.slice()), h.Of.V, f(7), r.Rows(8), h.Plain, OfFunc()
    ]);
}

} // end main_package
