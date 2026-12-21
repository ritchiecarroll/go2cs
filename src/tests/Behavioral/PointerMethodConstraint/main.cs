namespace go;

using fmt = fmt_package;
using strings = strings_package;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct Ref {
    public nint N;
}

public static void Set(this ref Ref r, @string s) { r.N = len(s); }

partial struct Label {
    public @string L;
}

public static void Set(this ref Label l, @string s) { l.L = strings.ToUpper(s); }

public partial interface FromStrings_PT<T> /*dyn*/ {
    //  Type constraints: *T
    // Derived operators: none
    void Set(@string _);
}

public static slice<T> FromStrings<T, PTΔFromStrings_PT>(slice<@string> @in)
    /* where PT : FromStrings_PT<T> (erased: PT renders as ж<T>) */
    where PTΔFromStrings_PT : struct, FromStrings_PTΔshape<ж<T>, T>
{
    var @out = new slice<T>(len(@in));
    foreach (var (i, s) in range(@in)) {
        var p = Ꮡ(@out, i);
        PTΔFromStrings_PT.Set(p, s);
    }
    return @out;
}

partial interface Setter<T> {
    //  Type constraints: *T
    // Derived operators: none
    void Set(@string _);
}

public static partial T New<T, PTΔSetter>(@string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    PTΔSetter.Set(Ꮡv, s);
    return v.ΔCopy();
}

partial struct Count {
    public nint C;
}

public static void Add(this ref Count c, nint n) { c.C += n; }

public static nint Get(this Count c) { return c.C; }

partial interface Adder<T> {
    //  Type constraints: *T
    // Derived operators: none
    void Add(nint _);
    nint Get();
}

public static nint Sum<T, PTΔAdder>(params ꓸꓸꓸnint nsʗp)
    /* where PT : Adder[T] (erased: PT renders as ж<T>) */
    where PTΔAdder : struct, AdderΔshape<ж<T>, T>
{
    var ns = nsʗp.sslice();

    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    var p = Ꮡv;
    foreach (var (_, n) in range(ns)) {
        PTΔAdder.Add(p, n);
    }
    return PTΔAdder.Get(p);
}

partial interface Resetter {
    void Reset();
}

partial interface ResetPtr<T> :
    Resetter
{
    //  Type constraints: *T
    // Derived operators: none
}

public static void Reset(this ref Count c) { c.C = 0; }

public static partial T Cleared<T, PTΔResetPtr>(T vʗp)
    /* where PT : ResetPtr[T] (erased: PT renders as ж<T>) */
    where PTΔResetPtr : struct, ResetPtrΔshape<ж<T>, T>
{
    ref var v = ref heap(vʗp.ΔCopy(), out var Ꮡv);

    PTΔResetPtr.Reset(Ꮡv);
    return v.ΔCopy();
}

partial struct Box<T, PTΔSetter>
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    internal slice<T> items;
}

public static partial void Put<T, PTΔSetter>(this ref Box<T, PTΔSetter> b, @string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    PTΔSetter.Set(Ꮡv, s);
    b.items = append(b.items, v.ΔCopy());
}

internal static partial Ref apply(Func<@string, Ref> f, @string s) { return f(s); }

public static partial bool SetOrSkip<T, PTΔSetter>(ж<T> p, @string s)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    if (p == nil) {
        return false;
    }
    PTΔSetter.Set(p, s);
    return true;
}

internal static void main() {
    fmt.Println(FromStrings<Ref, RefжFromStrings_PTΔshape>(slice<@string>(["a", "bb"])), FromStrings<Label, LabelжFromStrings_PTΔshape>(slice<@string>(["a"])));
    fmt.Println(New<Ref, RefжSetterΔshape>("1234567"), New<Label, LabelжSetterΔshape>("b"));
    fmt.Println(Sum<Count, CountжAdderΔshape>(1, 2, 3));
    fmt.Println(Cleared<Count, CountжResetPtrΔshape>(new Count(C: 9)));
    Box<Label, LabelжSetterΔshape> b = default;
    b.Put("x");
    b.Put("yz");
    fmt.Println(b.items);
    fmt.Println(apply(New<Ref, RefжSetterΔshape>, "abc"));
    ж<Ref> none = default;
    ref var r = ref heap<Ref>(new Ref(), out var Ꮡr);
    fmt.Println(SetOrSkip<Ref, RefжSetterΔshape>(none, "q"), SetOrSkip<Ref, RefжSetterΔshape>(Ꮡr, "qq"), r);
    shapes();
    helpers();
    ifaces();
    forwards();
    typeNames();
}

} // end main_package
