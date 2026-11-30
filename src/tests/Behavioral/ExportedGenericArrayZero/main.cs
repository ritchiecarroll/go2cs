namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct pair {
    public array<nint> A = new(2);
    public @string S;
}

public static T Zero<T>() {
    T z = builtin.GoZero<T>();
    return z;
}

internal static T zero<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{
    T z = GoArrayZero.Of<T, Tᴀ>();
    return z;
}

private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

public static bool IsZero<T>(T v) {
    T z = builtin.GoZero<T>();
    return AreEqual(v, z);
}

public static ж<T> New<T>() { return @new<T>(); }

public static slice<T> Wrap<T>() { return slice<T>([Zero<T>(), zero<T, ᴀnone>()]); }

public static V Get<K, V>(map<K, V> m, K k) { return m[k]; }

internal static (V, bool) lookup<K, V>(map<K, V> m, K k) {
    var (v, ok) = m[k, ꟷ];
    return (v, ok);
}

public static void Put<K, V>(map<K, V> m, K k, V v) { m[k] = v; }

internal static void main() {
    fmt.Println(GoArrayZero.Refuse<array<bool>>("go2cs: exported generic Zero builds a zero value of its type parameter, and its array type argument [2]bool has no length in C# (the array-dims companion applies only to an unexported generic)"), zero<array<bool>, ᴀ2>(), GoArrayZero.Refuse<array<array<nint>>>("go2cs: exported generic Zero builds a zero value of its type parameter, and its array type argument [2][3]int has no length in C# (the array-dims companion applies only to an unexported generic)"), len(GoArrayZero.Refuse<array<@string>>("go2cs: exported generic Zero builds a zero value of its type parameter, and its array type argument [4]string has no length in C# (the array-dims companion applies only to an unexported generic)")));
    fmt.Println(GoArrayZero.Refuse<bool>("go2cs: exported generic IsZero builds a zero value of its type parameter, and its array type argument [2]int has no length in C# (the array-dims companion applies only to an unexported generic)"), GoArrayZero.Refuse<bool>("go2cs: exported generic IsZero builds a zero value of its type parameter, and its array type argument [2]int has no length in C# (the array-dims companion applies only to an unexported generic)"), IsZero<nint>(0), IsZero(new pair()));
    var evalᴛ1 = GoArrayZero.Refuse<ж<array<nint>>>("go2cs: exported generic New builds a zero value of its type parameter, and its array type argument [3]int has no length in C# (the array-dims companion applies only to an unexported generic)");
    var evalᴛ2 = Wrap<array<nint>>();
    var evalᴛ3 = Zero<pair>();
    var evalᴛ4 = Zero<nint>();
    fmt.Println(evalᴛ1.Value, evalᴛ2, evalᴛ3, evalᴛ4);

    var m = new map<@string, array<nint>>{["a"] = array<nint>([1, 2])};
    fmt.Println(Get(m, (@string)"a"), Get(m, (@string)"z"), len(Get(m, (@string)"z")));
    var (v, ok) = lookup(m, (@string)"z");
    fmt.Println(v, ok, len(v));
    Put(m, (@string)"b", array<nint>([3, 4]));
    fmt.Println(m["b", () => new array<nint>(2)], len(m));
    var n = new map<nint, @string>{};
    fmt.Printf("%q %v\n"u8, Get(n, 1), Get(new map<nint, nint>{}, 1));
}

} // end main_package
