namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;

partial class main_package {

partial interface structPtr<T> {
    //  Type constraints: *T
    // Derived operators: none
}

partial struct ListOptions {
    public nint Page; /*`url:"page"`*/
}

internal static @string addOptions<T>(@string path, ж<T> opts)
    /* where P : *T (erased: P renders as ж<T>) */
{
    if (opts == nil) {
        return path;
    }

    var value = reflect.ValueOf(opts.OrTypedNil()).Elem();
    var parts = slice<@string>([]);

    foreach (var i in range(value.NumField())) {
        parts = append(parts, fmt.Sprintf("%s=%v"u8, value.Type().Field(i).Tag.Get("url"), value.Field(i)));
    }

    return path + "?"u8 + strings.Join(parts, "&");
}

partial struct Box<T> {
    public T Value;
}

internal static Box<T> box<T>(T value) { return new Box<T>(value.ΔCopy()); }

internal static @string count<T>(params variadic<ж<T>> allʗp)
    /* where P : *T (erased: P renders as ж<T>) */
{
    var all = allʗp.slice();

    return fmt.Sprintf("%d of %T"u8, len(all), all);
}

internal static @string both<T, U>(ж<T> Ꮡfirst, U second)
    /* where P : *T (erased: P renders as ж<T>) */
{
    second = second.ΔCopy();
    ref var first = ref Ꮡfirst.DerefOrNull();

    return fmt.Sprintf("%+v %+v"u8, (first.ΔCopy()).OrTypedNilOf(), (second).OrTypedNilOf());
}

internal static void set<T>(ж<T> Ꮡtarget, T value)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var target = ref Ꮡtarget.DerefOrNull();

    target = value.ΔCopy();
}

partial struct client {
    internal @string @base;
}

internal partial struct list_type /*dyn*/ {
    public @string Owner; /*`url:"owner"`*/
    public nint Limit; /*`url:"limit"`*/
}

internal static @string list(this client c, @string owner) {
    return addOptions<list_type>(c.@base + "/"u8 + owner, Ꮡ(new list_type(Owner: owner, Limit: 5)));
}

internal static any same() {
    return Ꮡ(new list_type("other", 6));
}

internal partial struct main_type /*dyn*/ {
    public nint A;
}

internal partial struct main_second /*dyn*/ {
    public @string B;
}

internal partial struct main_typeᴛ1_C /*dyn*/ {
    public nint D;
}

internal partial struct main_typeᴛ1 /*dyn*/ {
    public slice<main_typeᴛ1_C> C;
}

internal partial struct main_typeᴛ2_E /*dyn*/ {
    public bool F;
}

internal partial struct main_typeᴛ2 /*dyn*/ {
    public map<@string, main_typeᴛ2_E> E;
}

internal partial struct main_typeᴛ3 /*dyn*/ {
    public nint G;
}

internal partial struct main_typeᴛ4 /*dyn*/ {
    public @string When;
}

internal partial struct main_point /*dyn*/ {
    public nint X, Y;
}

internal static void main() {
    fmt.Println(addOptions<ListOptions>("repos", Ꮡ(new ListOptions(Page: 2))));
    fmt.Println(new client("repos").list("go"));

    ж<ListOptions> none = default;
    fmt.Println(addOptions<ListOptions>("none", none));

    var (held, ok) = same()._<ж<list_type>>(ᐧ);
    fmt.Println(addOptions<list_type>("same", held), ok);

    var b = box<ж<main_type>>(Ꮡ(new main_type(1)));
    b.Value.Value.A++;
    fmt.Printf("%T %d\n"u8, b, (~b.Value).A);

    fmt.Println(count<main_type>(Ꮡ(new main_type(1)), Ꮡ(new main_type(2)), b.Value));
    fmt.Println(both<main_type, main_second>(Ꮡ(new main_type(1)), new main_second("b")));
    fmt.Println(both<main_typeᴛ1, slice<main_second>>(Ꮡ(new main_typeᴛ1()), slice<main_second>([new("b")])));
    fmt.Println(both<main_typeᴛ2, ж<slice<main_typeᴛ3>>>((Ꮡ(new main_typeᴛ2())), Ꮡ(slice<main_typeᴛ3>([new(7)]))));

    [GoFunc("main.func1")] @string late() => addOptions<main_typeᴛ4>("late", Ꮡ(new main_typeᴛ4("now")));
    fmt.Println(late());

    ref var point = ref heap<main_point>(new main_point(1, 2), out var Ꮡpoint);
    set(Ꮡpoint, new main_point(3, 4));
    fmt.Println(point);
}

} // end main_package
