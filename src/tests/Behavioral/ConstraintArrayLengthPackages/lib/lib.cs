namespace go.ConstraintArrayLengthPackages;

partial class lib_package {

partial interface Key<ΔT> {
    //  Type constraints: ~[4]byte
    // Derived operators: none
}

partial struct Box<K>
    where K : /* Key */ IArray<byte>, new()
{
    public K Open = GoArrayZero.Of<K>(4);
    internal K hidden = GoArrayZero.Of<K>(4);
}

internal static (K, K) Bump⁔<K>(/*this*/ ref Box<K> b)
    where K : /* Key */ IArray<byte>, new()
{
    b.Open[0]++;
    b.hidden[1]++;
    return (b.Open.ΔCopy(), b.hidden.ΔCopy());
}

public static K /*k*/ Zero<K>()
    where K : /* Key */ IArray<byte>, new()
{
    K k = GoArrayZero.Of<K>(4);

    return k;
}

public static (K last, bool ok) Last<K>(slice<K> list)
    where K : /* Key */ IArray<byte>, new()
{
    K last = GoArrayZero.Of<K>(4);
    bool ok = default;

    foreach (var (_, vᴛ1) in range(list)) {
        var k = vᴛ1.ΔCopy();

        (var lastᴛ1, ok) = (k, true);
        global::go.golib.GoValueAssign.CopyInto(ref last, lastᴛ1);
    }
    return (last, ok);
}

} // end lib_package
