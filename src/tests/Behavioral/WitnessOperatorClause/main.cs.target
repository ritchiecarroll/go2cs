namespace go;

using fmt = fmt_package;
using strings = strings_package;
using store = WitnessOperatorClause.store_package;
using WitnessOperatorClause;
using iter = iter_package;

partial class main_package {

partial struct user {
    internal @string name;
    internal nint age;
}

internal static @string Key(this user u) { return strings.ToLower(u.name); }

partial struct box {
    internal float64 w, h;
}

internal static float64 Size(this box b) { return b.w * b.h; }
internal static float64 Scale(this box b, float64 by) { return b.w * by; }

partial struct meters /*num:nint*/;

partial struct rod {
    internal meters @long;
}

internal static meters Size(this rod r) { return r.@long + 1; }
internal static meters Scale(this rod r, meters by) { return r.@long * by; }

partial interface pairer<K, V, B> 
    where B : /* ~[]byte | ~string */ IByteSeq<B, byte>, new(){
    (K, V) Pair();
    B Raw();
}

internal static partial (map<K, V> m, nint n) collect<K, V, B, P>(params variadic<P> psʗp)
    where B : /* ~[]byte | ~string */ IByteSeq<B, byte>, new()
    where P : pairer<K, V, B>
{
    map<K, V> m = default;
    nint n = default;
    var ps = psʗp.sslice();

    m = new map<K, V>{};
    foreach (var (_, vᴛ1) in range(ps)) {
        var p = vᴛ1.ΔCopy();

        var (k, v) = p.Pair();
        m[k] = v.ΔCopy();
        n += len(p.Raw());
    }
    return (m, n);
}

internal static (@string, nint) Pair(this user u) { return (u.name, u.age); }
internal static @string Raw(this user u) { return u.name; }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string bobˢ = "bob"u8;

internal static partial void main() {
    var users = store.New<@string, user, store.KeyerΔshapeDyn<user, @string>>();
    users.Put(new user("Bob", 30), new user("Ann", 25)).Put(new user(name: "Cy"));
    var (old, ok) = users.Delete(bobˢ);
    var evalᴛ1 = users.Keys();
    var evalᴛ2 = users.Max();
    fmt.Println(old, ok, users.Puts, evalᴛ1, evalᴛ2);
    // for k, u := range users.All()
    var seqᴛ1 = users.All();
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("main-range1")] (@string k, user u) => {
        rangeᴛ1.Enter();
        fmt.Print(k, u, " ");
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    fmt.Println(store.Map<@string, user, nint, store.KeyerΔshapeDyn<user, @string>>(users, [GoFunc("main.func1")] nint (user u) => u.age * 2));

    var t = (Ꮡ(new store.Total<float64, box, store.MeasuredΔshapeDyn<box, float64>>())).Add(new box(1D, 2D), new box(3D, 4D));
    fmt.Println(t.Sum, len(t.Items));
    var rods = @new<store.Total<meters, rod, store.MeasuredΔshapeDyn<rod, meters>>>().Add(new rod(5), new rod(@long: 6));
    fmt.Println(rods.Sum, rods.Items);

    var (ᴛ1, ᴛ2) = collect<@string, nint, @string, user>(new user("a", 1), new user("bc", 2));
    fmt.Println(ᴛ1, ᴛ2);
}

} // end main_package
