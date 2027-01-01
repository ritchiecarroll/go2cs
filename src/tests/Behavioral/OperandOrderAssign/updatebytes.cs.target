namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct tag {
    internal @string name;
    internal nint n;
}

internal static slice<byte> key = slice<byte>("k"u8);
internal static map<@string, nint> counts = new map<@string, nint>{};

internal static (nint, nint) two() { return (1, 2); }
internal static nint add(nint a, nint b) { return a + b; }

internal static nint write(byte c) {
    key[0] = c;
    return 8;
}

internal static (nint, nint) writeTwo(byte c) {
    key[0] = c;
    return (8, 1);
}

internal static nint replace(@string s) {
    key = slice<byte>(s);
    return 8;
}

internal static nint store(@string k, nint n) {
    counts[k] = n;
    return 2;
}

internal static nint renew() {
    counts = new map<@string, nint>{["new"] = 1};
    return 4;
}

internal static partial void updated(@string label, Action update) {
    key = slice<byte>("k"u8);
    counts = new map<@string, nint>{["k"] = 100, ["z"] = 200};
    update();
    fmt.Println(label, counts, (@string)key);
}

internal static partial void updatesByBytes() {
    updated("spread", [GoFunc("updatesByBytes.func1")] () => {
        var (ᴛ1, ᴛ2) = two();
        var evalᴛ1 = add(ᴛ1, ᴛ2);
        counts[((@string)key)] += evalᴛ1;
    });
    updated("write", [GoFunc("updatesByBytes.func2")] () => {
        var evalᴛ2 = write((byte)'z');
        counts[((@string)key)] += evalᴛ2;
    });
    updated("write, spread", [GoFunc("updatesByBytes.func3")] () => {
        var (ᴛ3, ᴛ4) = writeTwo((byte)'z');
        var evalᴛ3 = add(ᴛ3, ᴛ4);
        counts[((@string)key)] += evalᴛ3;
    });
    updated("divide", [GoFunc("updatesByBytes.func4")] () => {
        var evalᴛ4 = write((byte)'z');
        counts.QuoAssign(((@string)key), evalᴛ4);
    });
    updated("remainder", [GoFunc("updatesByBytes.func5")] () => {
        var (ᴛ5, ᴛ6) = writeTwo((byte)'z');
        var evalᴛ5 = add(ᴛ5, ᴛ6);
        counts.RemAssign(((@string)key), evalᴛ5);
    });
    updated("replaced key", [GoFunc("updatesByBytes.func6")] () => {
        var evalᴛ6 = replace("z");
        counts[((@string)key)] -= evalᴛ6;
    });
    updated("stored element", [GoFunc("updatesByBytes.func7")] () => {
        var evalᴛ7 = store("k", 5);
        var (ᴛ7, ᴛ8) = two();
        var evalᴛ8 = add(ᴛ7, ᴛ8);
        counts[((@string)key)] += evalᴛ7 + evalᴛ8;
    });
    updated("new map", [GoFunc("updatesByBytes.func8")] () => {
        var evalᴛ9 = renew();
        var evalᴛ10 = store("k", 7);
        var evalᴛ11 = add(evalᴛ9, evalᴛ10);
        counts[((@string)key)] += evalᴛ11;
    });
    updated("part", [GoFunc("updatesByBytes.func9")] () => {
        var evalᴛ12 = key[..1];
        var (ᴛ9, ᴛ10) = writeTwo((byte)'z');
        var evalᴛ13 = add(ᴛ9, ᴛ10);
        counts[((@string)(evalᴛ12))] *= evalᴛ13;
    });
    updated("parentheses", [GoFunc("updatesByBytes.func10")] () => {
        var (ᴛ11, ᴛ12) = writeTwo((byte)'z');
        var evalᴛ14 = add(ᴛ11, ᴛ12);
        var evalᴛ15 = write((byte)'q');
        counts[(((@string)key))] |= (nint)(evalᴛ14 + evalᴛ15);
    });
    updated("shift", [GoFunc("updatesByBytes.func11")] () => {
        var (ᴛ13, ᴛ14) = two();
        var evalᴛ16 = add(ᴛ13, ᴛ14);
        counts.LshAssign(((@string)key), (int64)(evalᴛ16));
    });
    updated("both sides", [GoFunc("updatesByBytes.func12")] () => {
        var evalᴛ17 = counts[builtin.tmpstring(key)];
        var (ᴛ15, ᴛ16) = writeTwo((byte)'z');
        var evalᴛ18 = add(ᴛ15, ᴛ16);
        counts[((@string)key)] += evalᴛ17 + evalᴛ18;
    });
    updated("increment", [GoFunc("updatesByBytes.func13")] () => {
        counts[((@string)key)]++;
    });

    var b = slice<byte>("k"u8);
    var (tags, pairs) = (new map<tag, nint>{}, GoReflect.WithMapKeyDims(new map<array<@string>, nint>{}, 2));
    var (words, scales) = (new map<@string, @string>{["k"] = "s"}, new map<@string, float64>{["k"] = 1.5D});
    var lists = new map<@string, slice<nint>>{["k"] = [1, 2]};
    var bʗ1 = b;
    [GoFunc("updatesByBytes.func14")] (@string, @string) letters(byte c) {
        bʗ1[0] = c;
        return ("p", "q");
    }
    [GoFunc("updatesByBytes.func15")] @string join(@string a, @string bΔ1) => a + bΔ1;

    var evalᴛ19 = new tag((@string)b, 1);
    var (ᴛ17, ᴛ18) = two();
    var evalᴛ20 = add(ᴛ17, ᴛ18);
    tags[evalᴛ19] += evalᴛ20;
    var evalᴛ21 = new tag(n: 2, name: ((@string)b));
    var (ᴛ19, ᴛ20) = two();
    var evalᴛ22 = add(ᴛ19, ᴛ20);
    tags[evalᴛ21] += evalᴛ22;
    var evalᴛ23 = array<@string>([(@string)b, "c"]);
    var (ᴛ21, ᴛ22) = two();
    var evalᴛ24 = add(ᴛ21, ᴛ22);
    pairs[evalᴛ23] += evalᴛ24;
    var (ᴛ23, ᴛ24) = two();
    var evalᴛ25 = add(ᴛ23, ᴛ24);
    scales[((@string)b)] *= (float64)evalᴛ25;
    var evalᴛ26 = lists[builtin.tmpstring(b)];
    var (ᴛ25, ᴛ26) = two();
    var evalᴛ27 = add(ᴛ25, ᴛ26);
    var (ᴛ27, ᴛ28) = two();
    var evalᴛ28 = add(ᴛ27, ᴛ28);
    evalᴛ26[evalᴛ27 - 2] += evalᴛ28;
    var (ᴛ29, ᴛ30) = letters((byte)'z');
    var evalᴛ29 = join(ᴛ29, ᴛ30);
    words[((@string)b)] += evalᴛ29;
    fmt.Println(tags, pairs.OrTypedNilKeyDims([2L]), scales, lists, words, (@string)b);
}

} // end main_package
