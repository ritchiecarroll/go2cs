namespace go;

using fmt = fmt_package;
using upmlib = UnwitnessedPointerMethodNearMiss.upmlib_package;
using UnwitnessedPointerMethodNearMiss;

partial class main_package {

partial interface Node {
    nint Pos();
}

partial struct Lit {
    internal nint v;
}

public static nint Pos(this ref Lit l) { return l.v; }

public static void Bump(this ref Lit l) { l.v++; }

internal static @string kind(Node n) {
    var (l, ok) = n._<ж<Lit>>(ᐧ); if (ok) {
        return fmt.Sprint("lit ", l.v);
    }
    return "other";
}

partial interface Bumper<S> :
    Node
{
    //  Type constraints: *S
    // Derived operators: none
    void Bump();
}

public static partial nint PosTwice<S, NΔBumper>(ж<S> n)
    /* where N : Bumper[S] (erased: N renders as ж<S>) */
    where NΔBumper : struct, BumperΔshape<ж<S>, S>
{
    nint a = NΔBumper.Pos(n);
    NΔBumper.Bump(n);
    return a + NΔBumper.Pos(n);
}

public static nint Forward<S, NΔBumper>(ж<S> n)
    /* where N : Bumper[S] (erased: N renders as ж<S>) */
    where NΔBumper : struct, BumperΔshape<ж<S>, S>
{
    return PosTwice<S, NΔBumper>(n);
}

public partial interface Describe_N<S> /*dyn*/ :
    Node
{
    //  Type constraints: *S
    // Derived operators: none
}

public static partial @string Describe<S, NΔDescribe_N>(ж<S> n)
    /* where N : Describe_N<S> (erased: N renders as ж<S>) */
    where NΔDescribe_N : struct, Describe_NΔshape<ж<S>, S>
{
    any a = n.OrTypedNil();
    var (_, isLit) = a._<ж<Lit>>(ᐧ);
    return fmt.Sprint(isLit, " ", NΔDescribe_N.Pos(n));
}

public partial interface Pointee_N<S> /*dyn*/ :
    Node
{
    //  Type constraints: *S
    // Derived operators: none
}

public static S Pointee<S, NΔPointee_N>(ж<S> n)
    /* where N : Pointee_N<S> (erased: N renders as ж<S>) */
    where NΔPointee_N : struct, Pointee_NΔshape<ж<S>, S>
{
    return deref<S>(ref (n).DerefOrNull());
}

internal static S deref<S>(ref S p) { return p.ΔCopy(); }

public static any Methodless<S>(ж<S> p)
    /* where P : *S (erased: P renders as ж<S>) */
{ return p.OrTypedNil(); }

internal static partial void main() {
    var l = Ꮡ(new Lit(v: 3));
    fmt.Println("posTwice", PosTwice<Lit, LitжBumperΔshape>(l), l.v);
    fmt.Println("forward", Forward<Lit, LitжBumperΔshape>(l), l.v);
    fmt.Println("describe", Describe<Lit, LitжDescribe_NΔshape>(l));

    fmt.Println("pointee", Pointee<Lit, LitжPointee_NΔshape>(l).v, deref(ref (l).DerefOrNull()).v);
    var (_, isLit) = Methodless<Lit>(l)._<ж<Lit>>(ᐧ);
    fmt.Println("methodless", isLit);

    Node n = new LitжNode(l);
    fmt.Println("nongeneric", kind(new LitжNode(l)), kind(n), n.Pos());

    var m = Ꮡ(new Lit(v: 10));
    fmt.Println("lib load", upmlib.Load<Lit>(m).v, upmlib.Load<upmlib.Item>(Ꮡ(new upmlib.Item(ID: 7))).ID);
    var (_, libIsLit) = upmlib.AsAny<Lit>(m)._<ж<Lit>>(ᐧ);
    var (item, libIsItem) = upmlib.AsAny<upmlib.Item>(Ꮡ(new upmlib.Item(ID: 8)))._<ж<upmlib.Item>>(ᐧ);
    fmt.Println("lib any", libIsLit, libIsItem, item.ID);

    fmt.Println("lib positioner", upmlib.AsPositioner<Lit>(m).Pos(), upmlib.AsPositioner<upmlib.Item>(Ꮡ(new upmlib.Item(ID: 9))).Pos());
    var (back, backIsLit) = upmlib.AsPositioner<Lit>(m)._<ж<Lit>>(ᐧ);
    fmt.Println("lib back", backIsLit, back == m);
    fmt.Println("lib nil box", upmlib.AsPositioner<Lit>((ж<Lit>)nil) == nil, upmlib.NilKind<Lit>(), upmlib.NilKind<upmlib.Item>());
    fmt.Println("lib total", upmlib.Total<Lit>(m, Ꮡ(new Lit(v: 5))), upmlib.Total<upmlib.Item>());
    var ps = upmlib.Pair<upmlib.Item>(Ꮡ(new upmlib.Item(ID: 1)), Ꮡ(new upmlib.Item(ID: 2)));
    fmt.Println("lib pair", len(ps), ps[0].Pos() + ps[1].Pos());
}

} // end main_package
