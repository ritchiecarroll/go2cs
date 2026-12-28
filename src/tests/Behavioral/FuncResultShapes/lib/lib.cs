namespace go.FuncResultShapes;

partial class lib_package {

partial interface Backend {
    @string Name();
}

public delegate (B, error) Maker<B>(@string n, nint k);

public static partial (Backend, error) Make<C, B, BΔBackend>(C c, Func<C, (B, error)> f)
    where BΔBackend : struct, BackendΔshape<B>
{
    var (ᴛ1, ᴛ2) = f(c);
    return (((any)(ᴛ1).OrTypedNilOf())?._<Backend>(), ᴛ2);
}

public static partial Backend Named<B, BΔBackend>(Maker<B> f)
    where BΔBackend : struct, BackendΔshape<B>
{
    var (b, _) = f("named", 4);
    return ((any)(b).OrTypedNilOf())?._<Backend>();
}

public static partial Backend Spread<B, BΔBackend>(Funcꓸꓸꓸ<@string, nint, B> f)
    where BΔBackend : struct, BackendΔshape<B>
{ return ((any)(f("spread", 1, 2, 3)).OrTypedNilOf())?._<Backend>(); }

} // end lib_package
