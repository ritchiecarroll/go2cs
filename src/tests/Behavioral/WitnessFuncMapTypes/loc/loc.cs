namespace go.WitnessFuncMapTypes;

using store = go.WitnessFuncMapTypes.store_package;
using go.WitnessFuncMapTypes;
using io = io_package;

partial class loc_package {

partial interface Factory {
    (store.Backend, error) Create();
    @string Describe();
}

partial struct factory<T, TΔBackend>
    where TΔBackend : struct, storeꓸBackendΔshape<T>
{
    internal Func<(T, error)> create;
}

internal static partial (store.Backend, error) Create⁔<T, TΔBackend>(/*this*/ ref factory<T, TΔBackend> f)
    where TΔBackend : struct, storeꓸBackendΔshape<T>
{
    var (ᴛ1, ᴛ2) = f.create();
    return (((any)(ᴛ1).OrTypedNilOf())?._<store.Backend>(), ᴛ2);
}

internal static @string Describe⁔<T, TΔBackend>(/*this*/ ref factory<T, TΔBackend> f)
    where TΔBackend : struct, storeꓸBackendΔshape<T>
{
    var (t, err) = f.create();

    if (err != nil) {
        return err.Error();
    }

    nint n = 0;

    {
        var errΔ1 = TΔBackend.List(t, [GoFunc("(*factory[...]).Describe.func1")] (store.Info info) => {
            n += info.N;
            return default;
        }); if (errΔ1 != nil) {
            return errΔ1.Error();
        }
    }

    return TΔBackend.Name(t) + ((@string)"."u8.slice(0, quo(n, n)));
}

public static Factory New<T, TΔBackend>(Func<(T, error)> create)
    where TΔBackend : struct, storeꓸBackendΔshape<T>
{ return new factoryжFactory<T, TΔBackend>(Ꮡ(new factory<T, TΔBackend>(create: create))); }

partial struct Reader<E, C, CΔCodec>
    where CΔCodec : struct, storeꓸCodecΔshape<C, E>
{
    public C Codec;
}

internal static partial nint Names⁔<E, C, CΔCodec>(/*this*/ ref Reader<E, C, CΔCodec> r)
    where CΔCodec : struct, storeꓸCodecΔshape<C, E>
{ return len(CΔCodec.All(r.Codec)); }

internal static store.Codec<E> Held⁔<E, C, CΔCodec>(/*this*/ ref Reader<E, C, CΔCodec> r)
    where CΔCodec : struct, storeꓸCodecΔshape<C, E>
{ return ((any)(r.Codec.ΔCopy()).OrTypedNilOf())?._<store.Codec<E>>(); }

} // end loc_package
