namespace go.ConstraintOfTwoParameters;

partial class lib_package {

partial interface Pairing<T, K> {
    T With(K _);
    K Get();
}

public static partial T Twice<T, K, TΔPairing>(T x, K k)
    where TΔPairing : struct, PairingΔshape<T, T, K>
{
    k = k.ΔCopy();

    return TΔPairing.With(TΔPairing.With(x, k), k);
}

partial struct Log<T, K, TΔPairing>
    where TΔPairing : struct, PairingΔshape<T, T, K>
{
    public T Last;
    public map<K, T> Seen;
}

internal static partial T Add⁔<T, K, TΔPairing>(/*this*/ ref Log<T, K, TΔPairing> l, T x, K k)
    where TΔPairing : struct, PairingΔshape<T, T, K>
{
    x = x.ΔCopy();
    k = k.ΔCopy();

    if (l.Seen == nil) {
        l.Seen = new map<K, T>{};
    }
    global::go.golib.GoValueAssign.CopyInto(ref l.Last, TΔPairing.With(x, k));
    var evalᴛ1 = TΔPairing.Get(l.Last);
    l.Seen[evalᴛ1] = l.Last.ΔCopy();
    return l.Last.ΔCopy();
}

} // end lib_package
