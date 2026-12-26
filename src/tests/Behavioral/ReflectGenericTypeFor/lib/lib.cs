namespace go.ReflectGenericTypeFor;

using json = encoding.json_package;
using reflect = reflect_package;
using encoding;

partial class lib_package {

internal static map<reflect.Type, @string> names = new map<reflect.Type, @string>{};

public static void Register<T, Tᴺ>(@string name) => Register<T, Tᴺ, ᴀnone>(name);
[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static void Register<T, Tᴺ, Tᴀ>(@string name)
    where Tᴀ : IGoArrayDims
{
    var evalᴛ1 = reflect.TypeFor<Tᴺ, Tᴀ>();
    names[evalᴛ1] = name;
}

public static @string Lookup<T>() => Lookup<T, ᴀnone>();
[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static partial @string Lookup<T, Tᴀ>()
    where Tᴀ : IGoArrayDims
{
    var evalᴛ1 = reflect.TypeOf(ж<T>.NilBoxOfArg<Tᴀ>());
    var evalᴛ2 = evalᴛ1.Elem();
    return names[evalᴛ2];
}

public static bool Is<T, Tᴺ>(T v) => Is<T, Tᴺ, ᴀnone>(v);
[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static bool Is<T, Tᴺ, Tᴀ>(T v)
    where Tᴀ : IGoArrayDims
{
    v = v.ΔCopy();

    return AreEqual(reflect.TypeOf((v).OrTypedNilOf<T, Tᴀ>()), reflect.TypeFor<Tᴺ, Tᴀ>());
}

public static T /*v*/ Decode<T>(@string doc) => Decode<T, ᴀnone>(doc);
[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static T /*v*/ Decode<T, Tᴀ>(@string doc)
    where Tᴀ : IGoArrayDims
{
    ref var v = ref heap(GoArrayZero.Of<T, Tᴀ>(), out var Ꮡv);

    var err = json.Unmarshal(slice<byte>(doc), Ꮡv.OrTypedNilOfArg<T, Tᴀ>()); if (err != nil) {
        throw panic(err);
    }
    return v.ΔCopy();
}

public static @string Of(any v) {
    var evalᴛ1 = reflect.TypeOf(v);
    return names[evalᴛ1];
}

public static (reflect.Type, reflect.Type) Pair<K, V, Kᴺ>() => Pair<K, V, Kᴺ, ᴀnone, ᴀnone>();
[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static (reflect.Type, reflect.Type) Pair<K, V, Kᴺ, Kᴀ, Vᴀ>()
    where Kᴀ : IGoArrayDims
    where Vᴀ : IGoArrayDims
{
    return (reflect.TypeFor<Kᴺ, Kᴀ>(), typeOf<V, V, Vᴀ>());
}

internal static reflect.Type typeOf<T, Tᴺ, Tᴀ>()
    where Tᴀ : IGoArrayDims
{ return reflect.TypeFor<Tᴺ, Tᴀ>(); }

} // end lib_package
