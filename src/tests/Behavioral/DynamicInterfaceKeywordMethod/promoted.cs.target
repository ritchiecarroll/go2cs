namespace go;

using fmt = fmt_package;
using ꓸꓸꓸnameSealed = variadic<main_package.nameSealed>;

partial class main_package {

partial interface closer {
    @string Name();
    @string @sealed(nint n);
    ж<door> @lock();
}
partial interface nameSealed {
    @string Name();
    @string @sealed(nint n);
}
partial interface onlySealed {
    @string @sealed(nint n);
}

partial struct door {
    internal @string name;
}

internal static @string Name(this door d) { return d.name; }
internal static @string @sealed(this door d, nint n) { return fmt.Sprint(d.name, " sealed ", n); }
internal static ж<door> @lock(this door d) { return Ꮡ(new door(d.name + "+"u8)); }

partial struct turnstile {
    internal nint count;
}

internal static @string Name(this ref turnstile g) {
    g.count++;
    return fmt.Sprint("gate ", g.count);
}

internal static @string @sealed(this ref turnstile g, nint n) {
    g.count += n;
    return fmt.Sprint("gate sealed ", g.count);
}

internal static ж<door> @lock(this ref turnstile g) {
    g.count++;
    return Ꮡ(new door(fmt.Sprint(g.count)));
}

partial struct named {
}

internal static @string Name(this named _) { return "named"; }

partial struct holdsCloser {
    /*embed*/ internal closer closer;
}
partial struct belowCloser {
    /*embed*/ internal holdsCloser holdsCloser;
}
partial struct belowPointer {
    /*embed*/ internal ж<holdsCloser> holdsCloser;
}
partial struct genericCloser<T> {
    /*embed*/ internal closer closer;
    internal T value;
}
partial struct belowGeneric {
    /*embed*/ internal genericCloser<nint> genericCloser;
}

partial struct twoEmbeds {
    /*embed*/ internal onlySealed onlySealed;
    /*embed*/ internal named named;
}
partial struct genericTwo<T> {
    /*embed*/ internal onlySealed onlySealed;
    /*embed*/ internal named named;
    internal T value;
}
partial struct holdsOnly {
    /*embed*/ internal onlySealed onlySealed;
}
partial struct twoBelow {
    /*embed*/ internal holdsOnly holdsOnly;
    /*embed*/ internal ж<named> named;
}

partial struct ownSealed {
    /*embed*/ internal closer closer;
}

internal static @string @sealed(this ownSealed _, nint n) { return "own"; }

internal static partial void describe(@string what, params ꓸꓸꓸnameSealed valuesʗp) {
    var values = valuesʗp.sslice();

    fmt.Print(what);

    foreach (var (_, value) in range(values)) {
        fmt.Print(" | ", value.Name(), ", ", value.@sealed(1));

        if (value._<closer>(out var c)) {
            fmt.Print(", ", c.@lock().name);
        }

        {
            var (only, ok) = value._<onlySealed>(ᐧ); if (ok) {
                
                var onlyʗ1 = only;
                var @sealed = onlyʗ1.@sealed;
                fmt.Print(", ", @sealed(2));
            }
        }
    }

    fmt.Println();
}

internal static void promotedKeywords() {
    ref var holds = ref heap<holdsCloser>(new holdsCloser(new door("front")), out var Ꮡholds);
    ref var counts = ref heap<holdsCloser>(new holdsCloser(new turnstileжcloser(Ꮡ(new turnstile()))), out var Ꮡcounts);
    ref var generic = ref heap<genericCloser<nint>>(new genericCloser<nint>(new door("side"), 1), out var Ꮡgeneric);

    describe("holdsCloser", holds, new holdsCloserжnameSealed(Ꮡholds), counts, new holdsCloserжnameSealed(Ꮡcounts));
    describe("belowCloser", new belowCloser(holds), new belowCloserжnameSealed(Ꮡ(new belowCloser(counts))));
    describe("belowPointer", new belowPointer(Ꮡholds), new belowPointerжnameSealed(Ꮡ(new belowPointer(Ꮡcounts))));
    describe("genericCloser", generic, new genericCloserжnameSealed<nint>(Ꮡgeneric), new genericCloserжnameSealed<@string>(Ꮡ(new genericCloser<@string>(new turnstileжcloser(Ꮡ(new turnstile(10))), "s"))));
    describe("belowGeneric", new belowGeneric(generic), new belowGenericжnameSealed(Ꮡ(new belowGeneric(generic))));
    describe("twoEmbeds", new twoEmbeds(new door("back"), new named()), new twoEmbedsжnameSealed(Ꮡ(new twoEmbeds(new turnstileжonlySealed(Ꮡ(new turnstile(20))), new named()))));
    describe("genericTwo", new genericTwo<nint>(new door("top"), new named(), 1), new genericTwoжnameSealed<@string>(Ꮡ(new genericTwo<@string>(new turnstileжonlySealed(Ꮡ(new turnstile(30))), new named(), "s"))));
    describe("twoBelow", new twoBelow(new holdsOnly(new door("low")), Ꮡ(new named())), new twoBelowжnameSealed(Ꮡ(new twoBelow(new holdsOnly(new turnstileжonlySealed(Ꮡ(new turnstile(40)))), Ꮡ(new named())))));
    describe("ownSealed", new ownSealed(new door("own door")), new ownSealedжnameSealed(Ꮡ(new ownSealed(new turnstileжcloser(Ꮡ(new turnstile(50)))))));
}

} // end main_package
