namespace go;

using fmt = fmt_package;
using strconv = strconv_package;
using Δsync = sync_package;

partial class main_package {

public static partial ж<T> Make<T, PTΔSetter>(@string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    var p = @new<T>();
    PTΔSetter.Set(p, s);
    return p;
}

public static partial (bool, T) ZeroThenSet<T, PTΔSetter>(@string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    ж<T> p = builtin.GoZero<ж<T>>();
    var wasNil = p == nil;
    p = @new<T>();
    PTΔSetter.Set(p, s);
    return (wasNil, p.ValueSlot.ΔCopy());
}

public static partial (T, T) Swap<T, PTΔSetter>(T vʗp, @string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    var p = Ꮡv;
    var before = p.ValueSlot.ΔCopy();
    ref var w = ref heap(builtin.GoZero<T>(), out var Ꮡw);
    PTΔSetter.Set(Ꮡw, s);
    global::go.golib.GoValueAssign.CopyInto(ref p.ValueSlot, w);
    var q = p;
    return (before, q.ValueSlot.ΔCopy());
}

public static T Later<T, PTΔSetter>(@string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    var p = Ꮡv;
    var pʗ1 = p;
    [GoFunc("Later[...].func1")] void g() {
        PTΔSetter.Set(pʗ1, s + s);
    }
    g();
    return v.ΔCopy();
}

public static partial T Boxed<T, PTΔSetter>(@string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    PTΔSetter.Set(Ꮡv, s);
    any a = Ꮡv;
    return a._<ж<T>>().ValueSlot.ΔCopy();
}

internal static partial void setOne<T, PTΔSetter>(ж<T> p, @string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{ PTΔSetter.Set(p, s); }

public static slice<T> Many<T, PTΔSetter>(slice<@string> ss)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    var @out = new slice<T>(len(ss));
    var ps = new slice<ж<T>>(len(ss));
    var m = new map<nint, ж<T>>{};
    foreach (var i in range(len(ss))) {
        ps[i] = Ꮡ(@out, i);
        m[i] = ps[i];
    }
    foreach (var (i, s) in range(ss)) {
        setOne<T, PTΔSetter>(m[i], s);
    }
    return @out;
}

partial struct Holder<T, PTΔSetter>
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    internal ж<T> p;
}

public static partial ж<T> Load<T, PTΔSetter>(this ref Holder<T, PTΔSetter> h, @string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    if (h.p == nil) {
        h.p = @new<T>();
    }
    PTΔSetter.Set(h.p, s);
    return h.p;
}

public static ж<A> Peek<A, BΔSetter>(this ref Holder<A, BΔSetter> h)
    /* where B : Setter[A] (erased: B renders as ж<A>) */
    where BΔSetter : struct, SetterΔshape<ж<A>, A>
{ return h.p; }

public static T /*v*/ Deferred<T, PTΔSetter>(@string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T> { heap(builtin.GoZero<T>(), out var Ꮡv); GoFrame ᒐ = default; try
{
    ref var v = ref Ꮡv.ValueSlot;

    defer((ᴛ0, ᴛ1) => PTΔSetter.Set(ᴛ0, ᴛ1), Ꮡv, s, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return Ꮡv.ValueSlot.ΔCopy(); }

public static partial T InGoroutine<T, PTΔSetter>(@string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(1);
    goǃ([GoFunc("InGoroutine[...].func1")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡwg.Done, ref ᒐ);
        PTΔSetter.Set(Ꮡv, s);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    Ꮡwg.Wait();
    return v.ΔCopy();
}

partial struct Named {
    internal @string name;
}

public static void Set(this ref Named n, @string s) { n.name = s; }
public static @string String(this ref Named n) { return "named:"u8 + n.name; }

public partial interface Describe_PT<T> /*dyn*/ :
    fmt.Stringer
{
    //  Type constraints: *T
    // Derived operators: none
    void Set(@string _);
}

public static partial @string Describe<T, PTΔDescribe_PT>(@string s)
    /* where PT : Describe_PT<T> (erased: PT renders as ж<T>) */
    where PTΔDescribe_PT : struct, Describe_PTΔshape<ж<T>, T>
{
    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    var p = Ꮡv;
    PTΔDescribe_PT.Set(p, s);
    return PTΔDescribe_PT.String(p);
}

partial struct Num /*num:nint*/;

public static void Set(this ref Num n, @string s) {
    var (x, _) = strconv.Atoi(s);
    n = (Num)x;
}

public partial interface Tagged_PT<T> /*dyn*/ {
    //  Type constraints: *T
    // Derived operators: none
    void Set(@string _);
}

partial struct Tagged<T>
    /* where PT : Tagged_PT<T> (erased: PT renders as ж<T>) */
{
    internal T v;
}

internal static nint Size⁔<T>(/*this*/ Tagged<T> t)
    /* where PT : Tagged_PT<T> (erased: PT renders as ж<T>) */
{ return 1; }

internal static ж<T> Ptr⁔<T>(/*this*/ ж<Tagged<T>> Ꮡt)
    /* where PT : Tagged_PT<T> (erased: PT renders as ж<T>) */
{ return Ꮡt.Ꮡv; }

internal static void shapes() {
    var evalᴛ1 = Make<Ref, RefжSetterΔshape>("abcd");
    var evalᴛ2 = Make<Label, LabelжSetterΔshape>("m");
    fmt.Println(evalᴛ1.Value, evalᴛ2.Value);
    var (ᴛ1, ᴛ2) = ZeroThenSet<Ref, RefжSetterΔshape>("xy");
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = Swap<Label, LabelжSetterΔshape>(new Label(L: "OLD"), "new");
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(Later<Ref, RefжSetterΔshape>("ab"), Boxed<Label, LabelжSetterΔshape>("e"));
    fmt.Println(Many<Ref, RefжSetterΔshape>(slice<@string>(["1", "22", "333"])));
    Holder<Label, LabelжSetterΔshape> h = default;
    h.Load("a");
    fmt.Println(h.Load("g").Value);
    fmt.Println(h.Peek().Value);
    fmt.Println(Deferred<Label, LabelжSetterΔshape>("d"), InGoroutine<Ref, RefжSetterΔshape>("goes"));
    fmt.Println(Describe<Named, NamedжDescribe_PTΔshape>("i"));
    fmt.Println(New<Num, NumжSetterΔshape>("42"), New<Ref, RefжSetterΔshape>("both"));
    ref var tg = ref heap<Tagged<Label>>(new Tagged<Label>(v: new Label(L: "k")), out var Ꮡtg);
    Ꮡtg.Ptr().Set("tagged");
    fmt.Println(tg.Size(), tg.v);
}

} // end main_package
