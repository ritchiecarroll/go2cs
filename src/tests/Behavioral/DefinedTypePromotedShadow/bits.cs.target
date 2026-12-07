namespace go;

partial class main_package {

partial struct words /*[2]uint64*/;

internal static nint ones(this ref words w) {
    nint n = 0;
    foreach (var (_, vᴛ1) in range(w.Value)) {
        var x = vᴛ1;

        for (; x != 0; x &= (uint64)(x - 1)) {
            n++;
        }
    }
    return n;
}

partial struct bits /*words*/;

internal static void set(this ref bits b, nuint i) { b.Value[i / 64] |= (uint64)(((uint64)1 << (int)(i % 64))); }

internal static nint count(this ж<bits> Ꮡb) { return (Ꮡb.Reinterpret<bits, words>()).ones(); }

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
