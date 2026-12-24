namespace go;

using fmt = fmt_package;
using lib = StructTermConstraintForeign.lib_package;
using StructTermConstraintForeign;

partial class main_package {

partial interface valued<E> {
    //  Type constraints: ~struct{ V E }
    // Derived operators: none
    E Get();
}

partial struct own<E> {
    public E V;
}

internal static E Get<E>(this own<E> o) { return o.V.ΔCopy(); }

internal static @string show<E, H>(H h)
    where H : /* valued[E] */ new()
{
    h = h.ΔCopy();

    return fmt.Sprintf("%T %v"u8, h.ΔCopy(), h);
}

internal static @string showLib<E, H>(H h)
    where H : /* lib.Valued[E] */ new()
{
    h = h.ΔCopy();

    return fmt.Sprintf("%T %v"u8, h.ΔCopy(), h);
}

internal static partial E get<E, H>(H h)
    where H : valued<E>, new()
{ return h.Get(); }
internal static E through<E, H>(H h)
    where H : valued<E>, new()
{ return get<E, H>(h); }
internal partial struct mkv_type<E> /*dyn*/ {
    public E V;
}

internal static H mkv<E, H>(E v)
    where H : /* valued[E] */ new()
{ return builtin.structcast<mkv_type<E>, H>(new mkv_type<E>(V: v.ΔCopy())); }

partial struct keep<E, H>
    where H : /* valued[E] */ new()
{
    internal H h;
}

internal static H val<E, H>(this keep<E, H> k)
    where H : /* valued[E] */ new()
{ return k.h.ΔCopy(); }

partial interface named<ΔT> {
    //  Type constraints: ~struct{ V int }
    // Derived operators: none
    nint Get();
    @string Name();
}

partial struct plain {
    public nint V;
}

internal static nint Get(this plain p) { return p.V; }
internal static @string Name(this plain p) { return "plain"; }

internal static @string viaNamed<H>(H h)
    where H : named<H>, new()
{ return show<nint, H>(h); }

internal static partial @string nameOf<H>(H h)
    where H : named<H>, new()
{
    h = h.ΔCopy();

    return h.Name() + show<nint, H>(h);
}

internal static void main() {
    fmt.Println(show<nint, lib.Holder<nint>>(new lib.Holder<nint>(V: 3)), showLib<nint, lib.Holder<nint>>(new lib.Holder<nint>(V: 4)), lib.Show<nint, lib.Holder<nint>>(new lib.Holder<nint>(V: 5)));
    fmt.Println(show<nint, own<nint>>(new own<nint>(3)), showLib<nint, own<nint>>(new own<nint>(4)), lib.Show<nint, own<nint>>(new own<nint>(5)));
    fmt.Println(get<nint, own<nint>>(new own<nint>(6)), through<nint, own<nint>>(new own<nint>(7)), mkv<nint, own<nint>>(8), mkv<@string, lib.Holder<@string>>((@string)"m"));
    fmt.Println(new keep<nint, lib.Holder<nint>>(new lib.Holder<nint>(V: 9)).val(), new keep<nint, own<nint>>(new own<nint>(10)).val());
    fmt.Println(viaNamed(new plain(11)), nameOf(new plain(12)));
}

} // end main_package
