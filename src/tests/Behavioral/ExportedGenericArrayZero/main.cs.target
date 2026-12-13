namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct pair {
    public array<nint> A = new(2);
    public @string S;
}

public static T Zero<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{
    T z = GoArrayZero.Of<T, Tᴀ>();
    return z;
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }
private sealed class ᴀ2_3 : IGoArrayDims { public static nint[] Dims { get; } = [2, 3]; }
private sealed class ᴀ4 : IGoArrayDims { public static nint[] Dims { get; } = [4]; }

internal static T zero<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{
    T z = GoArrayZero.Of<T, Tᴀ>();
    return z;
}

public static bool IsZero<T, Tᴀ>(T v)
    where Tᴀ : IGoArrayDims
{
    T z = GoArrayZero.Of<T, Tᴀ>();
    return AreEqual(v, z);
}

public static ж<T> New<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{ return GoArrayZero.New<T, Tᴀ>(); }

private sealed class ᴀ3 : IGoArrayDims { public static nint[] Dims { get; } = [3]; }

public static slice<T> Wrap<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{ return slice<T>([Zero<T, Tᴀ>(), zero<T, Tᴀ>()]); }

public static V Get<K, V, Vᴀ>(map<K, V> m, K k)
    where Vᴀ : IGoArrayDims
{ return m[k, () => GoArrayZero.Of<V, Vᴀ>()].ΔCopy(); }

internal static (V, bool) lookup<K, V, Vᴀ>(map<K, V> m, K k)
    where Vᴀ : IGoArrayDims
{
    var (v, ok) = m[k, () => GoArrayZero.Of<V, Vᴀ>(), ꟷ];
    return (v.ΔCopy(), ok);
}

public static void Put<K, V>(map<K, V> m, K k, V v) {
    k = k.ΔCopy();

    m[k] = v.ΔCopy();
}

internal static void main() {
    fmt.Println(Zero<array<bool>, ᴀ2>(), zero<array<bool>, ᴀ2>(), Zero<array<array<nint>>, ᴀ2_3>(), len(Zero<array<@string>, ᴀ4>()));
    fmt.Println(IsZero<array<nint>, ᴀ2>(array<nint>([0, 1])), IsZero<array<nint>, ᴀ2>(new nint[]{}.array(2)), IsZero<nint, ᴀnone>(0), IsZero<pair, ᴀnone>(new pair()));
    var evalᴛ1 = New<array<nint>, ᴀ3>();
    var evalᴛ2 = Wrap<array<nint>, ᴀ2>();
    var evalᴛ3 = Zero<pair, ᴀnone>();
    var evalᴛ4 = Zero<nint, ᴀnone>();
    fmt.Println(evalᴛ1.Value.Clone(), evalᴛ2.OrTypedNil(2L), evalᴛ3, evalᴛ4);

    var m = GoReflect.WithMapElemDims(new map<@string, array<nint>>{["a"] = array<nint>([1, 2])}, 2);
    fmt.Println(Get<@string, array<nint>, ᴀ2>(m, (@string)"a"), Get<@string, array<nint>, ᴀ2>(m, (@string)"z"), len(Get<@string, array<nint>, ᴀ2>(m, (@string)"z")));
    var (v, ok) = lookup<@string, array<nint>, ᴀ2>(m, (@string)"z");
    fmt.Println(v, ok, len(v));
    Put(m, (@string)"b", array<nint>([3, 4]));
    fmt.Println(m["b", () => new array<nint>(2)], len(m));
    var n = new map<nint, @string>{};
    fmt.Printf("%q %v\n"u8, Get<nint, @string, ᴀnone>(n, 1), Get<nint, nint, ᴀnone>(new map<nint, nint>{}, 1));
}

} // end main_package
