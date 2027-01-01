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

internal static partial @string Describe⁔<T, TΔBackend>(/*this*/ ref factory<T, TΔBackend> f)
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

partial struct Held<S, SΔSurface>
    where SΔSurface : struct, storeꓸSurfaceΔshape<S>
{
    public S Surface;
}

internal static partial (nint sum, @string tag) Walk⁔<S, SΔSurface>(/*this*/ Held<S, SΔSurface> h)
    where SΔSurface : struct, storeꓸSurfaceΔshape<S>
{
    nint sum = default;
    h = h.ΔClone();

    var corners = SΔSurface.Corners(h.Surface)["all"];
    SΔSurface.Grow(h.Surface, Ꮡ(corners, 1));
    var next = SΔSurface.Turn(h.Surface, SΔSurface.Move(h.Surface, corners[1]));

    foreach (var (_, corner) in range(append(corners, SΔSurface.At(h.Surface)))) {
        sum += corner.X * corner.Y;
    }

    foreach (var (_, part) in range(SΔSurface.Path(h.Surface))) {
        sum += part.Step;
    }

    return (sum + next.X + 10 * next.Y + 100 * SΔSurface.Each(h.Surface, default) + 1000 * SΔSurface.Shape(h.Surface).Area(), SΔSurface.Mark(h.Surface, "a", "b").Tag);
}

} // end loc_package
