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

} // end main_package
