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
    closer,
    nm_T
{
    new @string Name();
}
partial struct S {
    public nint N;
}

internal static error Close⁔(/*this*/ S _) { return default; }
internal static void seal⁔(/*this*/ S _) { }
internal static @string Name⁔(/*this*/ S s) { return "s"; }

internal static partial error cl<T>(T t)
    where T : closer
{ return t.Close(); }

public static (@string, error) All<T>(T t)
    where T : Sealed
{
    t = t.ΔCopy();

    return (nm(t), cl(t));
}

public partial interface nm_T /*dyn*/ {
    @string Name();
}

internal static partial @string nm<T>(T t)
    where T : nm_T
{ return t.Name(); }

public partial interface named {
    @string Name();
}

internal static partial @string un<T>(T t)
    where T : named
{ return t.Name(); }

partial interface Pub :
    named,
    nm_T,
    in_T,
    in2_T
{
    new @string Name();
    new error Close();
}

public static @string Un<T>(T t)
    where T : Pub
{
    t = t.ΔCopy();

    return un(t) + nm(t) + @in(t) + in2(t);
}

public partial interface in_T /*dyn*/ :
    nm_T
{
    new @string Name();
}

internal static partial @string @in<T>(T t)
    where T : in_T
{ return nm(t); }
public partial interface in2_T /*dyn*/ {
    @string Name();
    error Close();
}

internal static partial @string in2<T>(T t)
    where T : in2_T
{
    return t.Name();
}

} // end sealed_package
