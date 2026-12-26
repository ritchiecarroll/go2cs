namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface triple<ΔT> {
    //  Type constraints: ~[3]int
    // Derived operators: none
}

partial struct trio /*[3]nint*/;

partial struct tray<P>
    where P : /* triple */ IArray<nint>, new()
{
    internal P v;
    internal nint n;
}

partial struct bunch<E> {
    internal array<E> a = new(3);
    internal nint n;
}

internal static P /*r*/ sameLoop<P, Pᴀ>(slice<P> s, P y)
    where P : /* triple */ IArray<nint>, new()
    where Pᴀ : IGoArrayDims
{
    P r = GoArrayZero.Of<P, Pᴀ>();
    y = y.ΔCopy();

    foreach (var (_, vᴛ1) in range(s)) {
        var q = vᴛ1.ΔCopy();

        var o = at(slice<P>([y.ΔCopy()]), 0);
        (var oᴛ1, var qᴛ1) = (q.ΔCopy(), o.ΔCopy());
        global::go.golib.GoValueAssign.CopyInto(ref o, oᴛ1);
        global::go.golib.GoValueAssign.CopyInto(ref q, qᴛ1);
        global::go.golib.GoValueAssign.CopyInto(ref r, q);
    }
    return r;
}

internal static P /*r*/ sameLine<P, Pᴀ>(P q, P y)
    where P : /* triple */ IArray<nint>, new()
    where Pᴀ : IGoArrayDims
{
    P r = GoArrayZero.Of<P, Pᴀ>();
    q = q.ΔCopy();

    var o = at(slice<P>([y.ΔCopy()]), 0);
    (var oᴛ1, var qᴛ1) = (q.ΔCopy(), o.ΔCopy());
    global::go.golib.GoValueAssign.CopyInto(ref o, oᴛ1);
    global::go.golib.GoValueAssign.CopyInto(ref q, qᴛ1);
    global::go.golib.GoValueAssign.CopyInto(ref r, q);
    return r;
}

internal static partial P sameRet<P>(P q, Func<P> mk)
    where P : /* triple */ IArray<nint>, new()
{
    q = q.ΔCopy();

    var o = mk();
    (var oᴛ1, var qᴛ1) = (q.ΔCopy(), o.ΔCopy());
    global::go.golib.GoValueAssign.CopyInto(ref o, oᴛ1);
    global::go.golib.GoValueAssign.CopyInto(ref q, qᴛ1);
    return q;
}

internal static partial P sameRetOther<P>(P q, Func<P> mk)
    where P : /* triple */ IArray<nint>, new()
{
    q = q.ΔCopy();

    var o = mk();
    (var qᴛ1, var oᴛ1) = (o.ΔCopy(), q.ΔCopy());
    global::go.golib.GoValueAssign.CopyInto(ref q, qᴛ1);
    global::go.golib.GoValueAssign.CopyInto(ref o, oᴛ1);
    return q;
}

internal static partial (P, P) sameThree<P>(P q, Func<P> mk)
    where P : /* triple */ IArray<nint>, new()
{
    q = q.ΔCopy();

    var o = mk();
    var t = mk();
    (var oᴛ1, var tᴛ1, var qᴛ1) = (q.ΔCopy(), o.ΔCopy(), t.ΔCopy());
    global::go.golib.GoValueAssign.CopyInto(ref o, oᴛ1);
    global::go.golib.GoValueAssign.CopyInto(ref t, tᴛ1);
    global::go.golib.GoValueAssign.CopyInto(ref q, qᴛ1);
    return (q, t);
}

internal static P sameFromVar<P>(P q, P y)
    where P : /* triple */ IArray<nint>, new()
{
    q = q.ΔCopy();
    y = y.ΔCopy();

    var o = y;
    (var oᴛ1, var qᴛ1) = (q.ΔCopy(), o.ΔCopy());
    global::go.golib.GoValueAssign.CopyInto(ref o, oᴛ1);
    global::go.golib.GoValueAssign.CopyInto(ref q, qᴛ1);
    return q;
}

internal static partial slice<P> sameElem<P>(slice<P> s, Func<P> mk)
    where P : /* triple */ IArray<nint>, new()
{
    var o = mk();
    ref var sᴛ1 = ref s[0];
    (var oᴛ1, var sᴛ2) = (s[0].ΔCopy(), o.ΔCopy());
    global::go.golib.GoValueAssign.CopyInto(ref o, oᴛ1);
    global::go.golib.GoValueAssign.CopyInto(ref sᴛ1, sᴛ2);
    return s;
}

internal static P sameRotate<P>(slice<P> s)
    where P : /* triple */ IArray<nint>, new()
{
    var prev = s[len(s) - 1].ΔCopy();
    foreach (var i in range(len(s))) {
        ref var sᴛ1 = ref s[i];
        (var prevᴛ1, var sᴛ2) = (s[i].ΔCopy(), prev.ΔCopy());
        global::go.golib.GoValueAssign.CopyInto(ref prev, prevᴛ1);
        global::go.golib.GoValueAssign.CopyInto(ref sᴛ1, sᴛ2);
    }
    return s[0].ΔCopy();
}

internal static partial bunch<E> sameStrukt<E>(bunch<E> q, Func<bunch<E>> mk) {
    q = q.ΔClone();

    var o = mk();
    (var oᴛ1, var qᴛ1) = (q.ΔClone(), o.ΔClone());
    o.AssignFrom(oᴛ1);
    q.AssignFrom(qᴛ1);
    return q.ΔClone();
}

internal static partial /*[3]*/ array<E> sameRaw<E>(/*[3]*/ array<E> q, /*func()([3])*/ Func<array<E>> mk) {
    q = q.Clone();

    var o = mk();
    (var oᴛ1, var qᴛ1) = (q.Clone(), o.Clone());
    o.Assign(oᴛ1);
    q.Assign(qᴛ1);
    return q.Clone();
}

internal static partial T samePlainT<T>(T q, Func<T> mk) {
    q = q.ΔCopy();

    var o = mk();
    (o, q) = (q, o);
    return q;
}

internal static partial (P, P) sameRedeclare<P>(P q, Func<P> mk)
    where P : /* triple */ IArray<nint>, new()
{
    q = q.ΔCopy();

    var a = q.ΔCopy();
    global::go.golib.GoValueAssign.CopyInto(ref q, mk());
    return (a, q);
}

internal static partial slice<P> /*r*/ sameRedeclareIn<P>(P q, Func<P> mk)
    where P : /* triple */ IArray<nint>, new()
{
    slice<P> r = default;
    q = q.ΔCopy();

    var w = mk();
    {
        r = append(r, w.ΔCopy());
    }
    var a = q;
    global::go.golib.GoValueAssign.CopyInto(ref w, mk());
    var b = w.ΔCopy();
    global::go.golib.GoValueAssign.CopyInto(ref w, a);
    r = append(r, a.ΔCopy(), b.ΔCopy(), w.ΔCopy());
    return r;
}

internal static partial (P, P) sameDefineBoth<P>(P q, Func<P> mk)
    where P : /* triple */ IArray<nint>, new()
{
    q = q.ΔCopy();

    var w = mk();
    var a = w.ΔCopy();
    global::go.golib.GoValueAssign.CopyInto(ref w, q);
    return (a, w);
}

internal static partial (any, P) sameBoxed<P, Pᴀ>(P q, Func<P> mk)
    where P : /* triple */ IArray<nint>, new()
    where Pᴀ : IGoArrayDims
{
    q = q.ΔCopy();

    any i = default;
    var o = mk();
    (var oᴛ1, i) = (q, (o.ΔCopy()).OrTypedNilOf<P, Pᴀ>());
    global::go.golib.GoValueAssign.CopyInto(ref o, oᴛ1);
    return (i, o);
}

internal static partial any sameBoxedLast<P, Pᴀ>(P q, Func<P> mk)
    where P : /* triple */ IArray<nint>, new()
    where Pᴀ : IGoArrayDims
{
    q = q.ΔCopy();

    any i = default;
    var o = mk();
    (var oᴛ1, i) = (q, (o.ΔCopy()).OrTypedNilOf<P, Pᴀ>());
    global::go.golib.GoValueAssign.CopyInto(ref o, oᴛ1);
    return i;
}

internal static partial P sameElemFirst<P>(P q, Func<P> mk)
    where P : /* triple */ IArray<nint>, new()
{
    q = q.ΔCopy();

    var o = mk();
    (o[0], var qᴛ1) = (9, o.ΔCopy());
    global::go.golib.GoValueAssign.CopyInto(ref q, qᴛ1);
    return q;
}

internal static partial tray<P> sameHolder<P>(tray<P> q, Func<P> mk)
    where P : /* triple */ IArray<nint>, new()
{
    q = q.ΔClone();

    var o = new tray<P>(v: mk(), n: 7);
    (var oᴛ1, var qᴛ1) = (q.ΔClone(), o.ΔClone());
    o.AssignFrom(oᴛ1);
    q.AssignFrom(qᴛ1);
    return q;
}

internal static partial P sameHolderField<P>(tray<P> q, Func<P> mk)
    where P : /* triple */ IArray<nint>, new()
{
    q = q.ΔClone();

    var o = mk();
    ref var qᴛ1 = ref q.v;
    (var oᴛ1, var qᴛ2) = (q.v.ΔCopy(), o.ΔCopy());
    global::go.golib.GoValueAssign.CopyInto(ref o, oᴛ1);
    global::go.golib.GoValueAssign.CopyInto(ref qᴛ1, qᴛ2);
    return q.v.ΔCopy();
}

internal static partial P sameParen<P>(P q, Func<P> mk)
    where P : /* triple */ IArray<nint>, new()
{
    q = q.ΔCopy();

    var o = mk();
    (var oᴛ1, var qᴛ1) = (q.ΔCopy(), o.ΔCopy());
    global::go.golib.GoValueAssign.CopyInto(ref o, oᴛ1);
    global::go.golib.GoValueAssign.CopyInto(ref q, qᴛ1);
    return q;
}

internal static P sameSelf<P>(P q)
    where P : /* triple */ IArray<nint>, new()
{
    q = q.ΔCopy();

    global::go.golib.GoValueAssign.CopyInto(ref q, q);
    return q;
}

internal static slice<P> /*r*/ sameLoopVar<P, Pᴀ>(slice<P> s)
    where P : /* triple */ IArray<nint>, new()
    where Pᴀ : IGoArrayDims
{
    slice<P> r = default;

    for ((nint i, var o) = (0, s[0].ΔCopy()); i < 2; i++) {
        P q = GoArrayZero.Of<P, Pᴀ>();
        (var oᴛ1, var qᴛ1) = (s[1].ΔCopy(), o.ΔCopy());
        global::go.golib.GoValueAssign.CopyInto(ref o, oᴛ1);
        global::go.golib.GoValueAssign.CopyInto(ref q, qᴛ1);
        r = append(r, q.ΔCopy());
    }
    return r;
}

internal static P sameInLiteral<P>(P q, Func<P> mk)
    where P : /* triple */ IArray<nint>, new()
{
    [GoFunc("sameInLiteral[...].func1")] P f(P qΔ1) {
        qΔ1 = qΔ1.ΔCopy();
        var o = mk();
        (var oᴛ1, var qᴛ1) = (qΔ1.ΔCopy(), o.ΔCopy());
        global::go.golib.GoValueAssign.CopyInto(ref o, oᴛ1);
        global::go.golib.GoValueAssign.CopyInto(ref qΔ1, qᴛ1);
        return qΔ1;
    }
    return f(q);
}

internal static P sameInSwitch<P, Pᴀ>(any v, P q)
    where P : /* triple */ IArray<nint>, new()
    where Pᴀ : IGoArrayDims
{
    q = q.ΔCopy();

    switch (v.type()) {
    case {} Δo when Δo._<P>(out var o, Pᴀ.Dims): {
        o = o.ΔCopy();
        (var oᴛ1, var qᴛ1) = (q.ΔCopy(), o.ΔCopy());
        global::go.golib.GoValueAssign.CopyInto(ref o, oᴛ1);
        global::go.golib.GoValueAssign.CopyInto(ref q, qᴛ1);
        return q;
    }}
    return q;
}

internal static void sameAll<P, Pᴀ>(P x, P y, P z)
    where P : /* triple */ IArray<nint>, new()
    where Pᴀ : IGoArrayDims
{
    x = x.ΔCopy();
    y = y.ΔCopy();
    z = z.ΔCopy();

    nint n = 1;
    var mk = [GoFunc("sameAll[...].func1")] () => {
        n++;
        var made = y.ΔCopy();
        made[1] = n;
        return made;
    };
    fmt.Println("in a loop:", sameLoop<P, Pᴀ>(slice<P>([x.ΔCopy(), z.ΔCopy()]), y));
    fmt.Println("in a line:", sameLine<P, Pᴀ>(x, y));
    fmt.Println("returned:", sameRet(x, mk), sameRetOther(x, mk));
    var (ᴛ1, ᴛ2) = sameThree(x, mk);
    fmt.Println((ᴛ1).OrTypedNilOf<P, Pᴀ>(), (ᴛ2).OrTypedNilOf<P, Pᴀ>());
    fmt.Println("from a variable:", sameFromVar(x, y));
    fmt.Println("an element:", (sameElem(slice<P>([x.ΔCopy(), z.ΔCopy()]), mk)).OrTypedNilOf<slice<P>, golib.ᴀelem<Pᴀ>>(), sameRotate(slice<P>([x.ΔCopy(), y.ΔCopy(), z.ΔCopy()])));
    fmt.Println("any type:", samePlainT(x, mk));
    var (ᴛ3, ᴛ4) = sameRedeclare(x, mk);
    fmt.Println((ᴛ3).OrTypedNilOf<P, Pᴀ>(), (ᴛ4).OrTypedNilOf<P, Pᴀ>());
    fmt.Println("one variable declared:", (sameRedeclareIn(x, mk)).OrTypedNilOf<slice<P>, golib.ᴀelem<Pᴀ>>());
    var (ᴛ5, ᴛ6) = sameDefineBoth(x, mk);
    fmt.Println((ᴛ5).OrTypedNilOf<P, Pᴀ>(), (ᴛ6).OrTypedNilOf<P, Pᴀ>());
    var (ᴛ7, ᴛ8) = sameBoxed<P, Pᴀ>(x, mk);
    fmt.Println(ᴛ7, (ᴛ8).OrTypedNilOf<P, Pᴀ>());
    fmt.Println("boxed:", sameBoxedLast<P, Pᴀ>(x, mk));
    fmt.Println("an element first:", sameElemFirst(x, mk));
    fmt.Println("in a struct:", sameHolder<P>(new tray<P>(v: x.ΔCopy(), n: 1), mk), sameHolderField(new tray<P>(v: x.ΔCopy(), n: 1), mk));
    fmt.Println("in parentheses:", sameParen(x, mk));
    fmt.Println("itself:", sameSelf(x));
    fmt.Println("a loop's variable:", (sameLoopVar<P, Pᴀ>(slice<P>([x.ΔCopy(), y.ΔCopy()]))).OrTypedNilOf<slice<P>, golib.ᴀelem<Pᴀ>>());
    fmt.Println("in a function literal:", sameInLiteral(x, mk));
    fmt.Println("in a type switch:", sameInSwitch<P, Pᴀ>(y.ΔCopy(), x));
    fmt.Println("the arguments:", x, y.ΔCopy(), z);
}

internal static void sameAssignment() {
    sameAll<array<nint>, ᴀ3>(array<nint>(3, [1]), array<nint>(3, [2]), array<nint>(3, [3]));
    sameAll<trio, ᴀnone>(new trio(new nint[]{1}.array(3)), new trio(new nint[]{2}.array(3)), new trio(new nint[]{3}.array(3)));
    fmt.Println("a generic struct:", sameStrukt<nint>(new bunch<nint>(n: 1), [GoFunc("sameAssignment.func1")] bunch<nint> () => new bunch<nint>(n: 2)));
    fmt.Println("an array of a type parameter:", sameRaw(array<nint>(3, [1]), [GoFunc("sameAssignment.func2")] [return: GoSigDims("func()([3])")] array<nint> () => array<nint>(3, [2])));
}

} // end main_package
