namespace go.TypeParamArrayConstraint;

using fmt = fmt_package;

partial class keylib_package {

partial interface Key<ΔT> {
    //  Type constraints: [4]byte
    // Derived operators: none
}

partial interface Any16<ΔT> {
    //  Type constraints: [2]byte | Two
    // Derived operators: none
}

partial struct Two /*[2]byte*/;

partial struct Entry<K, V>
    where K : /* Key */ IArray<byte>, new()
{
    public V Val;
    public K Key = builtin.ArrayZero<K, byte>(4);
    internal K seen = builtin.ArrayZero<K, byte>(4);
    internal nint n;
}

internal static K Seen⁔<K, V>(/*this*/ ref Entry<K, V> e)
    where K : /* Key */ IArray<byte>, new()
{ return e.seen.ΔCopy(); }

internal static @string String⁔<K, V>(/*this*/ Entry<K, V> e)
    where K : /* Key */ IArray<byte>, new()
{
    e = e.ΔClone();

    return fmt.Sprint("entry ", (e.Val.ΔCopy()).OrTypedNilOf(), (e.Key.ΔCopy()).OrTypedNilOf(), (e.seen.ΔCopy()).OrTypedNilOf(), e.n);
}

partial struct Set_item<K> /*dyn*/ {
    internal K def;
    internal nint n;
}

partial struct Set<K>
    where K : /* Key */ IArray<byte>, new()
{
    internal map<K, nint> m;
    internal K last = builtin.ArrayZero<K, byte>(4);
    internal slice<Entry<K, nint>> hist;
    internal Set_item<K> item = new Set_item<K>(def: builtin.ArrayZero<K, byte>(4));
    internal K @base = builtin.ArrayZero<K, byte>(4);
}

public static ж<Set<K>> New<K>()
    where K : /* Key */ IArray<byte>, new()
{ return Ꮡ(new Set<K>(m: new map<K, nint>{})); }

internal static K /*old*/ Add⁔<K>(/*this*/ ref Set<K> s, K k)
    where K : /* Key */ IArray<byte>, new()
{
    K old = builtin.ArrayZero<K, byte>(4);
    k = k.ΔCopy();

    ref var sᴛ1 = ref s.last;
    (var oldᴛ1, var sᴛ2) = (s.last.ΔCopy(), k.ΔCopy());
    global::go.golib.GoValueAssign.CopyInto(ref old, oldᴛ1);
    global::go.golib.GoValueAssign.CopyInto(ref sᴛ1, sᴛ2);
    s.m[k]++;
    s.item.def[0]++;
    s.@base[1]++;
    s.hist = append(s.hist, new Entry<K, nint>(Val: s.m[k]));
    return old;
}

internal static (K, K, K, nint) Last⁔<K>(/*this*/ ref Set<K> s)
    where K : /* Key */ IArray<byte>, new()
{ return (s.last.ΔCopy(), s.item.def.ΔCopy(), s.@base.ΔCopy(), len(s.hist)); }

internal static (K, bool) Find⁔<K>(/*this*/ ref Set<K> s, Func<K, bool> f)
    where K : /* Key */ IArray<byte>, new()
{
    foreach (var (kᴛ1, _) in s.m) {
        var k = kᴛ1.ΔCopy();

        if (f(k)) {
            return (k, true);
        }
    }
    K none = builtin.ArrayZero<K, byte>(4);
    return (none, false);
}

public static K /*k*/ Zero<K>()
    where K : /* Key */ IArray<byte>, new()
{
    K k = builtin.ArrayZero<K, byte>(4);

    return k;
}

public static K /*k*/ ZeroOf<K>()
    where K : /* Any16 */ IArray<byte>, new()
{
    K k = builtin.ArrayZero<K, byte>(2);

    return k;
}

public static @string Mixed<K>(K k)
    where K : /* Any16 */ IArray<byte>, new()
{
    k = k.ΔCopy();

    K z = builtin.ArrayZero<K, byte>(2);
    z[1] = 5;
    return fmt.Sprint(z.ΔCopy(), k.ΔCopy(), AreEqual(z, k), len(z));
}

partial struct Embeds<K>
    where K : /* Key */ IArray<byte>, new()
{
    /*embed*/ public Entry<K, @string> Entry;
    public array<Entry<K, bool>> More = new(2, () => new());
}

} // end keylib_package
