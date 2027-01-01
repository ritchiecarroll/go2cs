global using Shower = go.AliasInConstraint.lib_package.Showerᴛ1;
global using Same = go.AliasInConstraint.lib_package.Showerᴛ1;
global using Again = go.AliasInConstraint.lib_package.Showerᴛ1;

namespace go;

using fmt = fmt_package;
using lib = AliasInConstraint.lib_package;
using AliasInConstraint;

partial class main_package {

partial interface Shown :
    Shower
{
}
partial interface Both :
    Shower,
    fmt.Stringer
{
}
partial interface Deep :
    Both
{
}
partial interface Other :
    Same
{
}
partial interface Third :
    Again
{
}
partial interface Foreign :
    libꓸShower
{
}
partial interface Extra :
    Shower
{
    nint Extra();
}

partial interface Own<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ :
    Shower
{
    //  Type constraints: ~int
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    new @string Show();
}

public static partial @string /*r*/ Shows<S>(slice<S> xs)
    where S : Shower
{
    @string r = default;

    foreach (var (_, x) in range(xs)) {
        r += x.Show();
    }
    return r;
}

public static partial @string Showns<S>(slice<S> xs)
    where S : Shown
{ return Shows(xs); }
public static partial @string Boths<S>(slice<S> xs)
    where S : Both
{ return Shows(xs) + xs[0].String(); }
public static @string Deeps<S>(slice<S> xs)
    where S : Deep
{ return Shows(xs) + Boths(xs); }
public static partial @string Others<S>(slice<S> xs)
    where S : Other
{ return Shows(xs); }
public static partial @string Thirds<S>(slice<S> xs)
    where S : Third
{ return Shows(xs); }
public static partial @string Foreigns<S>(slice<S> xs)
    where S : Foreign
{ return Shows(xs); }
public static partial @string Extras<S>(slice<S> xs)
    where S : Extra
{ return Shows(xs) + fmt.Sprint(xs[0].Extra()); }
public static @string Owns<S>(slice<S> xs)
    where S : Own<S>, new()
{ return Shows(xs) + fmt.Sprint((nint)builtin.ConvertToUInt64<S>(xs[0]) + 1); }
public partial interface Inlines_S /*dyn*/ :
    Shower
{
    @string String();
}

public static partial @string Inlines<S>(slice<S> xs)
    where S : Inlines_S
{
    return Shows(xs) + xs[1].String();
}

partial struct card /*num:nint*/;

internal static @string Show⁔(/*this*/ card c) { return fmt.Sprintf("<%d>"u8, (nint)c); }
internal static @string String⁔(/*this*/ card c) { return "card"; }
internal static nint Extra⁔(/*this*/ card c) { return 7; }

internal static void main() {
    var c = slice<card>([1, 2]);
    fmt.Println(Showns(c), Boths(c), Deeps(c), Others(c), Thirds(c));
    fmt.Println(Foreigns(c), Extras(c), Owns(c), Inlines(c), lib.Own());
}

} // end main_package
