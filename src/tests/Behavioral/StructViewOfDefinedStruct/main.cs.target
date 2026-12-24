namespace go;

using fmt = fmt_package;
using types = global::go.go.types_package;
using @unsafe = unsafe_package;
using global::go.go;

partial class main_package {

partial interface namer {
    @string Name();
}

partial struct label /*@string*/;

internal static @string Name(this label l) { return (@string)l; }

partial struct term {
    internal bool tilde;
    internal namer typ;
    internal ж<term> next;
}

public partial struct other {
    internal bool tilde;
    internal namer typ;
    internal ж<term> next;
}

partial struct Other /*other*/;

partial struct Again /*Other*/;

partial struct held {
    internal Other o;
}

public static partial @string Name(this ref Other o) {
    var evalᴛ1 = o.typ.Name();
    return fmt.Sprint(o.tilde, " ", evalᴛ1, " ", o.next != nil);
}

internal static void flip(this ref Again a) { a.tilde = !a.tilde; }

partial struct libTerm {
    internal bool tilde;
    internal types.Type typ;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string backˢ = "back"u8;

internal static partial void main() {
    var t = Ꮡ(new term(true, (label)(@string)"x", Ꮡ(new term())));
    var o = t.Reinterpret<term, Other>();
    fmt.Println(o.Name(), o.next == t.next);

    t.typ = ((label)(@string)"y");
    fmt.Println(o.Name(), (o.Value).tilde);
    (o.typ, o.next) = (((label)(@string)"z"), default);
    fmt.Println(t.typ.Name(), t.next == nil);

    (t.Reinterpret<term, Again>()).flip();
    var evalᴛ1 = (t.Reinterpret<term, held>()).o.typ.Name();
    fmt.Println(t.tilde, o.tilde, evalᴛ1);

    var back = Ꮡ(new Other(new other(typ: ((label)(@string)backˢ)))).Reinterpret<Other, term>();
    fmt.Println(back.typ.Name(), back.tilde);

    var terms = slice<term>([new(typ: ((label)(@string)"a")), new(typ: ((label)(@string)"b"), tilde: true)]);
    fmt.Println((Ꮡ(terms, 1).Reinterpret<term, Other>()).Name());

    var lib = Ꮡ(new libTerm(true, new types.BasicжType(types.Typ[types.Int]))).Reinterpret<libTerm, types.Term>();
    fmt.Println(lib.OrTypedNil(), lib.Tilde(), AreEqual(lib.Type(), types.Typ[types.Int]));
}

} // end main_package
