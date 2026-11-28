namespace go;

using fmt = fmt_package;
using time = time_package;

partial class main_package {

partial struct Symbol {
    public nint ID;
    public nint Flags;
}

partial struct key {
    internal nint a, b;
}

internal static slice<@string> names = ["alpha", "beta", "gamma", "delta", "epsilon", "zeta", "eta", "theta"];

internal static nint run(nint rounds) {
    var syms = new slice<ж<Symbol>>(2048);
    foreach (var iᴛ1 in range(len(syms))) {
        ref var i = ref heap(new nint(), out var Ꮡi);
        i = iᴛ1;

        syms[i] = Ꮡ(new Symbol(ID: i, Flags: i % 7));
    }
    var strs = new slice<@string>(256);
    foreach (var i in range(len(strs))) {
        strs[i] = fmt.Sprintf("%s%d"u8, names[i % len(names)], i);
    }

    nint total = 0;
    for (nint r = 0; r < rounds; r++) {
        var byPtr = new map<ж<Symbol>, nint>(len(syms));
        foreach (var (_, s) in range(syms)) {
            byPtr[s] = s.ID + r;
        }
        var byKey = new map<key, nint>();
        for (nint i = 0; i < 1024; i++) {
            byKey[new key(i % 64, i % 37)] += i;
        }
        var byName = new map<@string, ж<Symbol>>(len(strs));
        foreach (var (i, s) in range(strs)) {
            byName[s] = syms[i];
        }

        foreach (var (i, s) in range(syms)) {
            total += byPtr[s] + byPtr[syms[(i * 7) % len(syms)]];
        }
        for (nint i = 0; i < 1024; i++) {
            var (v, ok) = byKey[new key(i % 64, i % 41), ꟷ]; if (ok) {
                total ^= (nint)(v);
            }
        }
        foreach (var (_, s) in range(strs)) {
            total += byName[s].Flags;
        }
    }
    return total;
}

internal static void main() {
    var start = time.Now().UnixNano();

    nint total = run(300);

    var elapsed = time.Now().UnixNano() - start;
    fmt.Println("checksum:", total);
    fmt.Println("elapsed_ns:", elapsed);
}

} // end main_package
