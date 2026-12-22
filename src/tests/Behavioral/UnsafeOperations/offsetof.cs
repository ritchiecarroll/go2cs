namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct offBase {
    internal byte b;
    internal int32 n;
    internal @string s;
}

partial struct offMid {
    internal int16 x;
    /*embed*/ internal offBase offBase;
}

partial struct offBox<K> {
    internal K k;
    /*embed*/ internal offMid offMid;
    internal byte z;
}

partial struct offPair<A, B> {
    internal A a;
    internal B b;
    internal byte c;
}

internal static void showBox<K>(ref offBox<K> d) {
    fmt.Println(@unsafe.Offsetof(typeof(offBox<K>), "k"), @unsafe.Offsetof(typeof(offBox<K>), "offMid"), (@unsafe.Offsetof(typeof(offBox<K>), "offMid") + @unsafe.Offsetof(typeof(offMid), "offBase")), (@unsafe.Offsetof(typeof(offBox<K>), "offMid") + @unsafe.Offsetof(typeof(offMid), "offBase") + @unsafe.Offsetof(typeof(offBase), "n")), (@unsafe.Offsetof(typeof(offBox<K>), "offMid") + @unsafe.Offsetof(typeof(offMid), "offBase") + @unsafe.Offsetof(typeof(offBase), "s")), @unsafe.Offsetof(typeof(offBox<K>), "z"));
    fmt.Println(/* unsafe.Offsetof(d.offMid.n) */ (uintptr)12, /* unsafe.Offsetof((d.offMid.offBase.s)) */ (uintptr)8, 2 * (@unsafe.Offsetof(typeof(offBox<K>), "offMid") + @unsafe.Offsetof(typeof(offMid), "offBase") + @unsafe.Offsetof(typeof(offBase), "n")));
}

internal static void showPair<A, B>(offPair<A, B> p) {
    p = p.ΔClone();

    fmt.Println(@unsafe.Offsetof(typeof(offPair<A, B>), "a"), @unsafe.Offsetof(typeof(offPair<A, B>), "b"), @unsafe.Offsetof(typeof(offPair<A, B>), "c"));
}

internal static void offsets() {
    var ᴛ1 = new offBox<nint>();
    showBox(ref ᴛ1);
    var ᴛ2 = new offBox<byte>();
    showBox(ref ᴛ2);
    var ᴛ3 = new offBox<@string>();
    showBox(ref ᴛ3);
    showPair(new offPair<byte, @string>());
    showPair(new offPair<int32, slice<nint>>());
    showPair(new offPair<bool, int64>());
}

} // end main_package
