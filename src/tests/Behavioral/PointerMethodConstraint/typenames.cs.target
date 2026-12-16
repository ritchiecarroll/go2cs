namespace go;

using fmt = fmt_package;

partial class main_package {

internal static void typeNames() {
    ref var t = ref heap(new Tagged<Label>(), out var Ꮡt);
    Box<Label, LabelжSetterΔshape> b = default;
    Holder<Num, NumжSetterΔshape> h = default;
    fmt.Printf("%T %T %T\n"u8, t, b, h);
    fmt.Printf("%T %T\n"u8, Ꮡt, slice<Box<Num, NumжSetterΔshape>>([]));
    b.Put("x");
    fmt.Printf("%v %v\n"u8, t, b);
    fmt.Printf("%#v %#v\n"u8, t, b);
    any a = t;
    var (_, ok) = a._<Tagged<Label>>(ᐧ);
    fmt.Println(ok);
    fmt.Println(bridgedNames<Tally, TallyжSetGetterΔshape>());
}

internal static @string bridgedNames<T, PTΔSetGetter>()
    /* where PT : SetGetter[T] (erased: PT renders as ж<T>) */
    where PTΔSetGetter : struct, SetGetterΔshape<ж<T>, T>
{
    Box<T, SetterΔshapeViaSetGetter<ж<T>, T, PTΔSetGetter>> b = default;
    Tagged<T> t = builtin.GoZero<Tagged<T>, T>();
    return fmt.Sprintf("%T %T"u8, b, t);
}

} // end main_package
