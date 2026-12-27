global using Messager = go.main_package.Messagerᴛ1;
global using MessagerAgain = go.main_package.Messagerᴛ1;
global using Setter = go.main_package.Setterᴛ1;

namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Messagerᴛ1 /*dyn*/ {
    @string Message();
}

partial interface Setterᴛ1 /*dyn*/ :
    Messager
{
    void Set(@string _);
}

partial struct note {
    internal @string text;
}

internal static @string Message(this ref note n) { return "note "u8 + n.text; }
internal static void Set(this ref note n, @string s) { n.text = s; }

partial struct word /*@string*/;

internal static @string Message(this word w) { return "word "u8 + ((@string)w); }

internal static partial @string one<T>(T item)
    where T : Messager
{ return item.Message(); }

internal static T same<T>(T item) {
    item = item.ΔCopy();

    return item;
}

internal static @string /*out*/ each<T>(params variadic<T> itemsʗp)
    where T : Messager
{
    @string @out = default;
    var items = itemsʗp.sslice();

    foreach (var (_, item) in range(items)) {
        @out += item.Message() + ";"u8;
    }
    return @out;
}

internal static @string /*out*/ list<T>(slice<T> items)
    where T : MessagerAgain
{
    @string @out = default;

    foreach (var (_, item) in range(items)) {
        @out += item.Message() + ";"u8;
    }
    return @out;
}

internal static partial @string change<T>(T item, @string s)
    where T : Setter
{
    item = item.ΔCopy();

    item.Set(s);
    return item.Message();
}

internal static partial @string with<T>(T item, Func<T, @string> f) { return f(item); }

partial struct stack<T>
    where T : Messager
{
    internal slice<T> items;
}

internal static void push<T>(this ref stack<T> s, T item)
    where T : Messager
{ s.items = append(s.items, item.ΔCopy()); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string oneˢ = "one"u8;

internal static void aliasPointer() {
    var (a, b) = (Ꮡ(new note("a")), Ꮡ(new note("b")));
    fmt.Println(one<noteжMessagerᴛ1ᴾ>(a), one((word)(@string)"w"), same(b) == b, each<noteжMessagerᴛ1ᴾ>(a, b), each((word)(@string)"x", (word)(@string)"y"));
    fmt.Println(list(builtin.widen<ж<note>, Messagerᴛ1>(slice<ж<note>>([a, b]), elemᴛ0 => new noteжMessagerᴛ1(elemᴛ0))), list(slice<word>([(@string)"p", (@string)"q"])));
    var evalᴛ1 = change<noteжSetterᴛ1ᴾ>(a, "changed");
    var evalᴛ2 = with(b, [GoFunc("aliasPointer.func1")] (ж<note> n) => n.text + "!"u8);
    fmt.Println(evalᴛ1, a.text, evalᴛ2);
    var s = Ꮡ(new stack<word>());
    s.push((word)(oneˢ));
    fmt.Println(len(s.items), s.items[0]);
    Funcꓸꓸꓸ<ж<note>, @string> pair = global::go.golib.GoFuncValue.Of<Funcꓸꓸꓸ<ж<note>, @string>>("ConstraintAliases.each[*ConstraintAliases.note]", [GoWrapper("each[...]")] (variadic<ж<note>> ᴛ0) => each<noteжMessagerᴛ1ᴾ>(builtin.widen<ж<note>, noteжMessagerᴛ1ᴾ>(ᴛ0.slice(), elemᴛ0 => new noteжMessagerᴛ1ᴾ(elemᴛ0)).ꓸꓸꓸ));
    fmt.Println(pair(a, b), one<Messager>(new noteжMessagerᴛ1(a)), each<Messager>(new noteжMessagerᴛ1(a), (word)(@string)"m"));
}

} // end main_package
