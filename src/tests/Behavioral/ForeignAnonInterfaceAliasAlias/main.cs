global using Messager = go.ForeignAnonInterfaceAliasAlias.inner_package.Messagerᴛ1;
global using Pair = go.ForeignAnonInterfaceAliasAlias.inner_package.Pairᴛ1;
global using None = object;
global using Named = go.ForeignAnonInterfaceAliasAlias.inner_package.Messagerᴛ1;

namespace go;

using errors = errors_package;
using fmt = fmt_package;
using inner = ForeignAnonInterfaceAliasAlias.inner_package;
using mid = ForeignAnonInterfaceAliasAlias.mid_package;
using ForeignAnonInterfaceAliasAlias;
using ꓸꓸꓸMessager = variadic<Messager>;

partial class main_package {

partial struct holder {
    /*embed*/ public Messager Messager;
    internal slice<Messager> list;
    internal map<@string, Pair> byKey;
    internal ж<holder> next;
}

partial struct note {
    internal @string text;
}

internal static @string Message(this ref note n) { return "note "u8 + n.text; }

internal static @string Set(this ref note n, @string s) {
    @string old = n.text;
    n.text = s;
    return old;
}

internal static @string Error(this ref note n) { return "error "u8 + n.text; }

internal static @string /*out*/ say(Messager m, params ꓸꓸꓸMessager moreʗp) {
    @string @out = default;
    var more = moreʗp.sslice();

    @out = mid.Describe(m);
    foreach (var (_, mΔ1) in range(more)) {
        @out += " "u8 + mid.Describe(mΔ1);
    }
    return @out;
}

internal static Messager pick(bool first, Messager a, Messager b) {
    if (first) {
        return a;
    }
    return b;
}

internal static partial @string kind(any v) {
    switch (v.type()) {
    case {} ΔvΔ1 when ΔvΔ1._<Pair>(out var vΔ1): {
        return "pair "u8 + vΔ1.Message();
    }
    case {} ΔvΔ1 when ΔvΔ1._<Messager>(out var vΔ1): {
        return "messager "u8 + vΔ1.Message();
    }
    case null: {
        return "nil";
    }}
    return "other";
}

internal static partial @string /*out*/ each<T>(params variadic<T> itemsʗp)
    where T : Messager
{
    @string @out = default;
    var items = itemsʗp.sslice();

    foreach (var (_, item) in range(items)) {
        @out += item.Message() + ";"u8;
    }
    return @out;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string twoˢ = "two"u8;
private static readonly @string fourˢ = "four"u8;
private static readonly @string fiveˢ = "five"u8;
private static readonly @string sevenˢ = "seven"u8;
private static readonly @string tenˢ = "ten"u8;
private static readonly @string elevenˢ = "eleven"u8;

internal static partial void main() {
    var n = Ꮡ(new note("one"));
    Messager m = new noteжMessagerᴛ1(n);
    Pair p = new noteжPairᴛ1(n);
    fmt.Println(say(default), say(m), say(p, new mid_TextᴠMessagerᴛ1(((mid.Text)(@string)twoˢ)), m));
    fmt.Println(p.Set("three"), m.Message(), AreEqual(m, ((Messager)p)), pick(false, m, new mid_TextᴠMessagerᴛ1(((mid.Text)(@string)fourˢ))).Message());

    var h = new holder(Messager: p, list: [m, new mid_TextᴠMessagerᴛ1(((mid.Text)(@string)fiveˢ))], byKey: new map<@string, Pair>{["k"] = p});
    h.next = Ꮡ(new holder(Messager: h.list[1]));
    fmt.Println(h.Messager.Message(), (~h.next).Messager.Message(), len(h.list), h.byKey["k"].Set("six"), h.list[0].Message());

    fmt.Println(kind(n.OrTypedNil()), "|", kind((mid.Text)(@string)sevenˢ), "|", kind(default), "|", kind((nint)8));

    var (v, ok) = ((any)n.OrTypedNil())._<Messager>(ᐧ);
    var (_, isPair) = ((any)((mid.Text)(@string)""u8))._<Pair>(ᐧ);
    fmt.Println(v.Message(), ok, isPair);

    error err = fmt.Errorf("wrapped: %w"u8, n.OrTypedNil());
    ref var found = ref heap<Messager>(out var Ꮡfound);
    fmt.Println(errors.As(err, Ꮡfound), found.Message());
    
    var mʗ1 = m;
    var f = mʗ1.Message;
    n.text = "nine";
    Named d = new mid_TextᴠMessagerᴛ1(((mid.Text)(@string)tenˢ));
    None none = d;
    fmt.Println(f(), ((Func<Messager, @string>)((p0) => builtin.wrapperRecv(p0).Message()))(new noteжMessagerᴛ1(n)), d.Message(), none._<Messager>().Message());
    fmt.Println(each<Messager>(new noteжMessagerᴛ1(n), new mid_TextᴠMessagerᴛ1(((mid.Text)(@string)elevenˢ))));
    fmt.Printf("%T %T\n"u8, h.list, h.byKey);

    var nʗ1 = n;
    [GoFunc("main.func1")] Messager made() => new noteжMessagerᴛ1(nʗ1);
    var ch = new channel<Messager>(1);
    ch.ᐸꟷ(made());
    fmt.Println((ᐸꟷ(ch)).Message());
}

} // end main_package
