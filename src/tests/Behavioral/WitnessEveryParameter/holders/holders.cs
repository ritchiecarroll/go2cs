namespace go.WitnessEveryParameter;

using fmt = fmt_package;

partial class holders_package {

partial interface key {
    nint ID();
}

partial struct smallKey {
    internal nint n;
}

internal static nint ID⁔(/*this*/ ref smallKey k) { return k.n; }

partial interface holder<E> 
    /* where E : key (not a C# clause: a pointer does not implement key) */{
    E Key();
}

partial struct pocket {
    internal ж<smallKey> k;
}

internal static ж<smallKey> Key⁔(/*this*/ pocket p) { return p.k; }

partial struct ptrPocket {
    internal ж<smallKey> k;
}

internal static ж<smallKey> Key⁔(/*this*/ ref ptrPocket p) { return p.k; }

internal static partial nint size<E, D, EΔkey, DΔholder>(D d)
    where EΔkey : struct, keyΔshape<E>
    where DΔholder : struct, holderΔshape<D, E>
{ return EΔkey.ID(DΔholder.Key(d)); }

internal static partial void fill<E, D, EΔkey, DΔholder>(map<@string, E> dst, D d)
    where EΔkey : struct, keyΔshape<E>
    where DΔholder : struct, holderΔshape<D, E>
{ dst["a"] = DΔholder.Key(d); }

public static void Run() {
    var k = Ꮡ(new smallKey(3));
    fmt.Println(size<ж<smallKey>, pocket, smallKeyжkeyΔshape, holderΔshapeOf<pocket, ж<smallKey>>>(new pocket(k)));
    var m = new map<@string, ж<smallKey>>{};
    fill<ж<smallKey>, pocket, smallKeyжkeyΔshape, holderΔshapeOf<pocket, ж<smallKey>>>(m, new pocket(k));
    fmt.Println(m["a"] == k);
    fmt.Println(size<ж<smallKey>, ж<ptrPocket>, smallKeyжkeyΔshape, ptrPocketжholderΔshape>(Ꮡ(new ptrPocket(k))));
}

} // end holders_package
