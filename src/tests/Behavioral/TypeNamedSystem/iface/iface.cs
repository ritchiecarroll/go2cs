namespace go.TypeNamedSystem;

using fmt = fmt_package;

partial class iface_package {

partial interface System :
    fmt.Stringer
{
    @string Name();
}

partial struct Impl /*num:nint*/;

internal static @string Name⁔(/*this*/ Impl i) { return "impl"; }
internal static @string String⁔(/*this*/ Impl i) { return fmt.Sprint("impl ", (nint)i); }
internal static void Up⁔(/*this*/ ref Impl i) { i++; }

} // end iface_package
