namespace go;

using fmt = fmt_package;

partial class main_package {

internal static nint _ᴛ1ʗ;
internal static void initᴛ_ᴛ1ʗ() { _ᴛ1ʗ = register("first"); }
internal static @string name = "none";
internal static @string copied = name;
internal static readonly ж<nint> Ꮡcount = new StaticBox<nint>(10);
internal static ref nint count => ref ((StaticBox<nint>)Ꮡcount).ValueSlot;
internal static nint total;
internal static void initᴛtotal() { total = count; }
internal static nint doubled;
internal static void initᴛdoubled() { doubled = 2 * count; }
internal static nint later;
internal static void initᴛlater() { later = total + 1; }

internal static nint _ᴛ2ʗ;
internal static void initᴛ_ᴛ2ʗ() { _ᴛ2ʗ = func([GoFunc("init.func1")] nint () => {
    ready = false;
    return 0;
})(); }
internal static bool ready = true;
internal static bool seen;
internal static void initᴛseen() { seen = ready; }

internal static nint _ᴛ3ʗ;
internal static void initᴛ_ᴛ3ʗ() { _ᴛ3ʗ = bump(ref level); }
internal static readonly ж<nint> Ꮡlevel = new StaticBox<nint>(1);
internal static ref nint level => ref ((StaticBox<nint>)Ꮡlevel).ValueSlot;
internal static nint level2;
internal static void initᴛlevel2() { level2 = level; }
internal static bool _ᴛ4ʗ;
internal static void initᴛ_ᴛ4ʗ() { _ᴛ4ʗ = clock.tick(); }
internal static readonly ж<ticker> Ꮡclock = new StaticBox<ticker>(new ticker(at: 5));
internal static ref ticker clock => ref ((StaticBox<ticker>)Ꮡclock).ValueSlot;
internal static ticker at;
internal static void initᴛat() { at = clock; }
internal static bool _ᴛ5ʗ;
internal static void initᴛ_ᴛ5ʗ() { _ᴛ5ʗ = func([GoFunc("init.func2")] bool () => {
    limits.low = 3;
    sizes[1] = 9;
    return true;
})(); }
internal static bounds limits = new bounds(low: 1, high: 2);
internal static array<nint> sizes = array<nint>([1, 2, 3]);
internal static bounds wide;
internal static void initᴛwide() { wide = limits; }
internal static pair held = new pair();
internal static void initᴛheld() { held = new pair(limits, sizes.Clone()); }

internal static float64 asFloat;
internal static void initᴛasFloat() { asFloat = (float64)count / 4D; }
internal static slice<nint> list;
internal static void initᴛlist() { list = [count, level, 7]; }
internal static ж<nint> pointer = Ꮡcount;

internal static nint @fixed = 3;
internal static nint fromFixed;
internal static void initᴛfromFixed() { fromFixed = @fixed + 1; }

partial struct ticker {
    internal nint at;
}
partial struct bounds {
    internal nint low, high;
}
partial struct pair {
    internal bounds b;
    internal array<nint> s = new(3);
}

internal static bool tick(this ref ticker t) {
    t.at++;
    return true;
}

internal static nint bump(ref nint p) {
    p += 100;
    return p;
}

internal static nint register(@string s) {
    name = s;
    count++;
    return count;
}

internal static void main() {
    fmt.Println(name, copied, count, total, doubled, later);
    fmt.Println(ready, seen);
    fmt.Println(level, level2, clock, at);
    fmt.Println(limits, sizes, wide, held);
    fmt.Println(asFloat, list, pointer.Value, fromFixed);
    fmt.Println(otherCount, otherName);
    count = 50;
    fmt.Println(total, pointer.Value);
}

} // end main_package
