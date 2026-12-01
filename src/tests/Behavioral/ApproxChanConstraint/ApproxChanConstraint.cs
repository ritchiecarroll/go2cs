namespace go;

using fmt = fmt_package;
using sort = sort_package;

partial class main_package {

partial struct IntCh /*chan nint*/;

partial interface Chans<E> {
    //  Type constraints: ~chan E
    // Derived operators: none
}

public static void Send<C, E>(C c, E v)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{ c.Send(v); }

public static E Recv<C, E>(C c)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{ return c.Receive(); }

public static (E, bool) RecvOk<C, E>(C c)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{
    var (v, ok) = c.Receive(ꟷ);
    return (v, ok);
}

public static (nint, nint) LenCap<C, E>(C c)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{ return (len(c), cap(c)); }

public static void Close<C, E>(C c)
    where C : /* Chans[E] */ IChannel<E>, ISupportMake<C>, new()
{ c.Close(); }

public static slice<E> Drain<C, E>(C c)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{
    slice<E> s = default;
    foreach (E v in c) {
        s = append(s, v);
    }
    return s;
}

public static C Make<C, E>(nint n)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{ return make<C>(n); }

public static void Fan<C, E>(C @out, params variadic<C> insʗp)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{
    var ins = insʗp.sslice();

    foreach (var (_, @in) in range(ins)) {
        foreach (E v in @in) {
            @out.Send(v);
        }
    }
    @out.Close();
}

internal static partial void main() {
    var c = new IntCh(4);
    Send<IntCh, nint>(c, 1);
    Send<IntCh, nint>(c, 2);
    var (l, k) = LenCap<IntCh, nint>(c);
    fmt.Println(l, k, Recv<IntCh, nint>(c));
    Close<IntCh, nint>(c);
    fmt.Println(Drain<IntCh, nint>(c));
    var (v, ok) = RecvOk<IntCh, nint>(c);
    fmt.Println(v, ok);

    var s = Make<channel<@string>, @string>(2);
    Send(s, (@string)"a");
    fmt.Printf("%T %d %d\n"u8, s, len(s), cap(s));
    close(s);
    fmt.Println(Drain<channel<@string>, @string>(s));

    var (a, b) = (new IntCh(2), new IntCh(2));
    a.ᐸꟷ(1);
    a.ᐸꟷ(2);
    b.ᐸꟷ(3);
    close<nint>(a);
    close<nint>(b);
    var @out = new IntCh(3);
    Fan<IntCh, nint>(@out, a, b);
    var got = Drain<IntCh, nint>(@out);
    sort.Ints(got);
    fmt.Println(got);

    var p = new IntCh(3);
    goǃ(ᴛ1 => Produce<IntCh, nint>(ᴛ1, 7, 8, 9), p);
    fmt.Println(Drain<IntCh, nint>(p));
    var q = new channel<@string>(0);
    CloseLater<channel<@string>, @string>(q);
    var (w, ok2) = ᐸꟷ(q, ꟷ);
    fmt.Printf("%q %v\n"u8, w, ok2);

    IntCh nc = default;
    channel<@string> ns = default;
    fmt.Println(IsNil<IntCh, nint>(nc), IsNil<IntCh, nint>(p), NotNil<IntCh, nint>(nc), NotNil<channel<@string>, @string>(q), IsNil<channel<@string>, @string>(ns), NilFirst<channel<@string>, @string>(ns));
}

public static void Produce<C, E>(C c, params variadic<E> vsʗp)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new() {
    GoFrame ᒐ = default;
    try
    {
        var vs = vsʗp.sslice();

        defer(ᴛ1 => ᴛ1.Close(), c, ref ᒐ);
        foreach (var (_, v) in range(vs)) {
            c.Send(v);
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

public static partial void CloseLater<C, E>(C c)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{ goǃ(ᴛ1 => ᴛ1.Close(), c); }

public static bool IsNil<C, E>(C c)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{ return GoReflect.IsNilGoValue(c); }

public static bool NotNil<C, E>(C c)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{ return !GoReflect.IsNilGoValue(c); }

public static bool NilFirst<C, E>(C c)
    where C : /* ~chan E */ IChannel<E>, ISupportMake<C>, new()
{ return GoReflect.IsNilGoValue(c); }

} // end main_package
