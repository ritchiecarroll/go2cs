namespace go;

using fmt = fmt_package;
using strconv = strconv_package;
using Δsync = sync_package;

partial class main_package {

public static ж<T> Make<T, PTΔSetter>(@string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    var p = ((ж<T>)@new<T>());
    PTΔSetter.Set(p, s);
    return p;
}

public static (bool, T) ZeroThenSet<T, PTΔSetter>(@string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    ж<T> p = builtin.GoZero<ж<T>>();
    var wasNil = p == nil;
    p = @new<T>();
    PTΔSetter.Set(p, s);
    return (wasNil, p.ValueSlot);
}

public static (T, T) Swap<T, PTΔSetter>(T vʗp, @string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    ref var v = ref heap(vʗp, out var Ꮡv);

    var p = ((ж<T>)Ꮡv);
    var before = p.ValueSlot;
    ref var w = ref heap<T>(out var Ꮡw);
    PTΔSetter.Set(((ж<T>)Ꮡw), s);
    p.ValueSlot = w;
    var q = (ж<T>)(p);
    return (before, q.ValueSlot);
}

public static T Later<T, PTΔSetter>(@string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    ref var v = ref heap<T>(out var Ꮡv);
    var p = ((ж<T>)Ꮡv);
    var pʗ1 = p;
    [GoFunc("Later[...].func1")] void g() {
        PTΔSetter.Set(pʗ1, s + s);
    }
    g();
    return v;
}

public static T Boxed<T, PTΔSetter>(@string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    ref var v = ref heap<T>(out var Ꮡv);
    PTΔSetter.Set(((ж<T>)Ꮡv), s);
    any a = (((ж<T>)Ꮡv)).OrTypedNilOf();
    return a._<ж<T>>().ValueSlot;
}

internal static void setOne<T, PTΔSetter>(ж<T> p, @string s)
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
        ps[i] = ((ж<T>)Ꮡ(@out, i));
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

public static ж<T> Load<T, PTΔSetter>(this ref Holder<T, PTΔSetter> h, @string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    if (h.p == nil) {
        h.p = @new<T>();
    }
    PTΔSetter.Set(h.p, s);
    return h.p;
}

public static T /*v*/ Deferred<T, PTΔSetter>(@string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T> {
    heap<T>(out var Ꮡv);
    GoFrame ᒐ = default;
    try
    {
        ref var v = ref Ꮡv.ValueSlot;

        defer(ᴛ1 => PTΔSetter.Set(((ж<T>)Ꮡv), ᴛ1), s, ref ᒐ);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return Ꮡv.ValueSlot;
}

public static partial T InGoroutine<T, PTΔSetter>(@string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    ref var v = ref heap<T>(out var Ꮡv);
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(1);
    goǃ([GoFunc("InGoroutine[...].func1")] () => {
        GoFrame ᒐ = default;
        try {
            defer(Ꮡwg.Done, ref ᒐ);
            PTΔSetter.Set(((ж<T>)Ꮡv), s);
        }
        catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
        finally { ᒐ.Run(); }
    });
    Ꮡwg.Wait();
    return v;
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

public static @string Describe<T, PTΔDescribe_PT>(@string s)
    /* where PT : Describe_PT<T> (erased: PT renders as ж<T>) */
    where PTΔDescribe_PT : struct, Describe_PTΔshape<ж<T>, T>
{
    ref var v = ref heap<T>(out var Ꮡv);
    var p = ((ж<T>)Ꮡv);
    PTΔDescribe_PT.Set(p, s);
    return PTΔDescribe_PT.String(p);
}

partial struct Num /*num:nint*/;

public static void Set(this ref Num n, @string s) {
    var (x, _) = strconv.Atoi(s);
    n = (Num)x;
}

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
    fmt.Println(Deferred<Label, LabelжSetterΔshape>("d"), InGoroutine<Ref, RefжSetterΔshape>("goes"));
    fmt.Println(Describe<Named, NamedжDescribe_PTΔshape>("i"));
    fmt.Println(New<Num, NumжSetterΔshape>("42"), New<Ref, RefжSetterΔshape>("both"));
}

} // end main_package
