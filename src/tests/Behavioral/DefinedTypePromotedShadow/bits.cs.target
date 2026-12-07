namespace go;

partial class main_package {

partial struct bits /*[2]uint64*/;

internal static void set(this ref bits b, nuint i) { b.Value[i / 64] |= (uint64)(((uint64)1 << (int)(i % 64))); }

internal static nint count(this ref bits b) {
    nint n = 0;
    foreach (var (_, vᴛ1) in range(b.Value)) {
        var w = vᴛ1;

        for (; w != 0; w &= (uint64)(w - 1)) {
            n++;
        }
    }
    return n;
}

internal static uint64 first(this bits b) {
    b = b.Clone();

    return b[0];
}

partial struct tally {
    internal nint hits;
}

internal static void bump(this ref tally t) { t.hits++; }

public partial struct data {
    /*embed*/ internal bits bits;
    /*embed*/ internal ж<tally> tally;
    internal bits marks;
}

internal static void set(this ref data d, nuint i) {
    d.bits.set(i);
    d.marks.set(i);
}

} // end main_package
