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
    where C : /* ~chan E */ new()
{ c.ᐸꟷ(v); }

public static E Recv<C, E>(C c)
    where C : /* ~chan E */ new()
{ return <-c; }

public static (E, bool) RecvOk<C, E>(C c)
    where C : /* ~chan E */ new()
{
    var (v, ok) = <-c;
    return (v, ok);
}

public static (nint, nint) LenCap<C, E>(C c)
    where C : /* ~chan E */ new()
{ return (len(c), cap(c)); }

public static void Close<C, E>(C c)
    where C : /* Chans[E] */ new()
{ close(c); }

public static slice<E> Drain<C, E>(C c)
    where C : /* ~chan E */ new()
{
    slice<E> s = default;
    foreach (var v in c) {
        s = append(s, v);
    }
    return s;
}

public static C Make<C, E>(nint n)
    where C : /* ~chan E */ new()
{ return make<C>(n); }

public static void Fan<C, E>(C @out, params variadic<C> insʗp)
    where C : /* ~chan E */ new()
{
    var ins = insʗp.sslice();

    foreach (var (_, @in) in range(ins)) {
        foreach (var v in @in) {
            @out.ᐸꟷ(v);
        }
    }
    close(@out);
}

internal static void main() {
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
}

} // end main_package
