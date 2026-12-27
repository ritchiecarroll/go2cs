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
    fmt.Println(bridgedNames<Tally, TallyжSetGetterΔshape, TallyжSetterΔshape>());
    stampedForms();
    carrierNames();
}

internal static @string bridgedNames<T, PTΔSetGetter, PTΔSetter>()
    /* where PT : SetGetter[T] (erased: PT renders as ж<T>) */
    where PTΔSetGetter : struct, SetGetterΔshape<ж<T>, T>
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    Box<T, PTΔSetter> b = default;
    Tagged<T> t = builtin.GoZero<Tagged<T>, T>();
    return fmt.Sprintf("%T %T"u8, b, t);
}

[GoTypeArgs("T", "*T")] public delegate T FnOf<T>(T _)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
;
partial struct SliceOf<T> /*[]T*/
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */;
partial struct ArrayOf<T> /*[2]T*/
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */;
partial struct MapOf<T> /*map[@string, T]*/
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */;
partial struct ChanOf<T> /*chan T*/
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */;
partial struct OverTagged<T> /*Tagged<T>*/
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */;
partial struct OverBox<T, PTΔSetter> /*Box<T, PTΔSetter>*/
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>;
partial struct Rec<Δrecord>
    /* where PR : Setter[Δrecord] (erased: PR renders as ж<Δrecord>) */
{
    internal Δrecord v;
}
partial struct Uni<Δunion>
    /* where PU : Setter[Δunion] (erased: PU renders as ж<Δunion>) */
{
    internal Δunion v;
}
partial struct Two<A, B>
    /* where PA : Setter[A] (erased: PA renders as ж<A>) */
    /* where PB : Setter[B] (erased: PB renders as ж<B>) */
{
    internal A a;
    internal B b;
}
partial struct Beside<U, T>
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
{
    internal U u;
    internal T v;
}

partial struct Tag /*@string*/;

public static @string String(this Tag t) { return (@string)t; }

partial struct Mixed<T, U>
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
{
    internal T v;
    internal U u;
}

internal static void stampedForms() {
    FnOf<Num> fn = [GoFunc("stampedForms.func1")] (Num n) => n;
    fmt.Printf("%T\n"u8, (fn).OrTypedNilFunc());
    fmt.Printf("%T %T\n"u8, new SliceOf<Num>(new Num[]{}.slice()), new ArrayOf<Num>(new Num[2].array()));
    fmt.Printf("%T %T\n"u8, new MapOf<Num>(new map<@string, Num>{}), new ChanOf<Num>(0));
    fmt.Printf("%T %T\n"u8, new OverTagged<Label>(new Tagged<Label>()), new OverBox<Label, LabelжSetterΔshape>(new Box<Label, LabelжSetterΔshape>()));
    fmt.Printf("%T %T\n"u8, new Rec<Num>(), new Uni<Label>());
    fmt.Printf("%T\n"u8, new Two<Num, Label>());
    fmt.Printf("%T %T\n"u8, new Beside<@string, Num>(), new Mixed<Num, Tag>());
}

partial interface Agent {
    @string ID();
}

partial struct pod {
    internal @string id;
}

internal static @string ID(this ref pod p) { return p.id; }

partial struct Funcs<T, TΔAgent>
    where TΔAgent : struct, AgentΔshape<T>
{
    internal T v;
}

public static partial @string Name<T, TΔAgent>(this Funcs<T, TΔAgent> f)
    where TΔAgent : struct, AgentΔshape<T>
{ return TΔAgent.ID(f.v); }

internal static void carrierNames() {
    var f = new Funcs<ж<pod>, podжAgentΔshape>(v: Ꮡ(new pod("p1")));
    fmt.Printf("%T %s\n"u8, f, f.Name());
    fmt.Printf("%T\n"u8, slice<Funcs<ж<pod>, podжAgentΔshape>>([]));
}

} // end main_package
