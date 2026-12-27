namespace go;

using fmt = fmt_package;

partial class main_package {

internal static UntypedInt optRead => /* 1 << iota */ 1;
internal static UntypedInt optWrite => 2;
internal static UntypedInt optExec => 4;

partial struct mode {
    internal @string name;
}

[GoLazy] partial class lazyᴛmodes { internal static array<mode> modes = new golib.SparseArray<mode>{
    [0] = new("none"),
    [optRead] = new("r"),
    [(int)((nint)((nint)optRead | (nint)optWrite))] = new("rw"),
    [optExec + 1] = new("x+1"),
    [(int)((nint)((nint)(UntypedInt)(optExec | optRead) | (nint)optWrite))] = new("rwx"),
    [(optExec << 1)] = new("x<<1"),
    [(int)((nint)((nint)(optExec << 1) | (nint)optRead))] = new("x<<1|r"),
    [~-(optExec * 2 + 3)] = new("not"),
    [(int)((nint)((nint)((UntypedInt)(optExec | optRead)) ^ (nint)optRead))] = new("x"),
    [((UntypedInt)(optRead | optWrite)) + optExec * 3] = new("15"),
    [11 + ((UntypedInt)(optRead | optWrite))] = new("14"),
    [(int)((nint)((nint)optExec | 9))] = new("13")
}.array(16); }

internal static slice<@string> modeNames = new golib.SparseArray<@string>{[(int)((nint)((nint)optRead | (nint)optWrite))] = "rw", [optExec] = "x"}.slice();
internal static slice<any> modeAnys = new golib.SparseArray<any>{[(int)((nint)((nint)optRead | (nint)optWrite))] = (@string)"rw", [optExec] = (nint)((nint)optRead | (nint)optWrite)}.slice();
internal static array<array<nint>> modeGrid = new golib.SparseArray<array<nint>>{[(int)((nint)((nint)optRead | (nint)optWrite))] = new golib.SparseArray<nint>{[(int)((nint)((nint)optRead | (nint)optWrite))] = 5}.array(4)}.array(4, () => new(4));
internal static slice<ж<mode>> modePtrs = new golib.SparseArray<ж<mode>>{[(int)((nint)((nint)optRead | (nint)optWrite))] = Ꮡ(new mode("pointer"))}.slice();
internal static array<bool> modeBools = new golib.SparseArray<bool>{[(int)((nint)((nint)optRead | (nint)optExec))] = true}.array(6);
internal static map<nint, slice<nint>> modeMap = new map<nint, slice<nint>>{[(nint)((nint)optRead | (nint)optWrite)] = new golib.SparseArray<nint>{[(int)((nint)((nint)optRead | (nint)optWrite))] = 4}.slice()};

internal static void combinedKeysArm() {
    UntypedInt low = 1;
    UntypedInt next = /* 1 << 1 */ 2;
    const nint typed = 2;
    var local = new golib.SparseArray<@string>{[(int)((nint)((nint)next | (nint)low))] = "local", [(int)((nint)((nint)next | (nint)optExec))] = "mixed", [(int)((nint)((nint)(nint)(typed | (nint)optRead) | (nint)optExec))] = "typed"}.array(8);

    fmt.Println(modes, len(modes));
    fmt.Printf("%q %v %v %v %v %v\n"u8, modeNames, modeAnys, modeGrid.Clone(), modePtrs[3].Value, modeBools.Clone(), modeMap);
    fmt.Printf("%q\n"u8, local);
}

} // end main_package
