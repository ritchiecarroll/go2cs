namespace go.ConstraintHandedOn;

partial class sealed_package {

partial interface Wide {
    @string Name();
    nint Size();
}
public partial interface closer {
    error Close();
    void seal();
}
partial interface Sealed :
    closer
{
    @string Name();
}
partial struct S {
    public nint N;
}

internal static error Close⁔(/*this*/ S _) { return default; }
internal static void seal⁔(/*this*/ S _) { }
internal static @string Name⁔(/*this*/ S s) { return "s"; }

internal static partial error cl<T, TΔcloser>(T t)
    where TΔcloser : struct, closerΔshape<T>
{ return TΔcloser.Close(t); }

public static (@string, error) All<T, TΔSealed>(T t)
    where TΔSealed : struct, SealedΔshape<T>
{
    t = t.ΔCopy();

    return (nm<T, nm_TΔshapeViaSealed<T, TΔSealed>>(t), cl<T, TΔSealed>(t));
}

internal partial interface nm_T /*dyn*/ {
    @string Name();
}

internal static partial @string nm<T, TΔnm_T>(T t)
    where TΔnm_T : struct, nm_TΔshape<T>
{ return TΔnm_T.Name(t); }

partial interface named {
    @string Name();
}

internal static partial @string un<T, TΔnamed>(T t)
    where TΔnamed : struct, namedΔshape<T>
{ return TΔnamed.Name(t); }

partial interface Pub {
    @string Name();
    error Close();
}

public static @string Un<T, TΔPub>(T t)
    where TΔPub : struct, PubΔshape<T>
{
    t = t.ΔCopy();

    return un<T, namedΔshapeViaPub<T, TΔPub>>(t) + nm<T, nm_TΔshapeViaPub<T, TΔPub>>(t) + @in<T, nm_TΔshapeViaPub<T, TΔPub>>(t) + in2<T, in2_TΔshapeViaPub<T, TΔPub>>(t);
}

internal static partial @string @in<T, TΔnm_T>(T t)
    where TΔnm_T : struct, nm_TΔshape<T>
{ return nm<T, TΔnm_T>(t); }
internal partial interface in2_T /*dyn*/ {
    @string Name();
    error Close();
}

internal static partial @string in2<T, TΔin2_T>(T t)
    where TΔin2_T : struct, in2_TΔshape<T>
{
    return TΔin2_T.Name(t);
}

} // end sealed_package
