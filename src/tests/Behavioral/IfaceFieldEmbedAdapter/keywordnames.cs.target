global using @ref = go.main_package.@this;

namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface @this {
    @string Pull();
}
partial interface @fixed {
    @string Push(@string s);
}
partial interface both {
    @string Pull();
    @string Push(@string s);
    @string Status();
}

partial struct port {
    internal nint n;
}

internal static @string Pull(this port p) { return fmt.Sprint("pull ", p.n); }
internal static @string Push(this port p, @string s) { return fmt.Sprint("push ", s, p.n); }

partial struct @params {
    /*embed*/ internal @this @this;
    /*embed*/ internal @fixed @fixed;
}

internal static @string Status(this @params p) { return "params"; }

partial struct @sealed {
    /*embed*/ internal @this @this;
    /*embed*/ internal @fixed @fixed;
    internal nint calls;
}

internal static @string Status(this ref @sealed s) {
    s.calls++;
    return fmt.Sprint("sealed ", s.calls);
}

partial struct only {
    /*embed*/ internal @this @this;
}

partial interface Δbool {
    @string Shut();
}
partial struct door {
    /*embed*/ internal Δbool @bool;
    internal nint n;
}
partial struct @void {
    /*embed*/ internal Δbool @bool;
}

internal static @string Shut(this port _) { return "shut"; }

partial struct @base {
    /*embed*/ internal @this @this;
    internal nint kind;
}
partial struct @event {
    /*embed*/ internal @base @base;
    /*embed*/ internal @fixed @fixed;
}

internal static @string Status(this ref @event e) { return fmt.Sprint("event ", e.kind); }

partial struct @lock {
    /*embed*/ internal ж<@base> @base;
    /*embed*/ internal @fixed @fixed;
}

internal static @string Status(this @lock l) { return fmt.Sprint("lock ", l.kind); }

partial struct @char {
    /*embed*/ internal @ref @ref;
    /*embed*/ internal @fixed @fixed;
}

internal static @string Status(this @char _) { return "char"; }

partial interface @is<T> {
    T Get();
}
partial struct @object<T> {
    /*embed*/ internal @is<T> @is;
    /*embed*/ internal @this @this;
}

// Go method set entry for the promoted '@is.Get()' - provided ONLY by the embedded
// interface field in *@object's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static T Get<T>(this @object<T> recvᴛ) => recvᴛ.@is.Get();
partial interface getter<T> {
    T Get();
    @string Pull();
}
partial struct seven {
}

internal static nint Get(this seven _) { return 7; }

internal static partial @string pulled<P>(P p)
    where P : @this
{ return p.Pull(); }

internal static partial void keywordEmbeds() { GoFrame ᒐ = default; try {
    ref var p = ref heap<port>(new port(3), out var Ꮡp);

    foreach (var (_, b) in range(slice<both>([new @params(p, p), new paramsжboth(Ꮡ(new @params(p, p))), new sealedжboth(Ꮡ(new @sealed(p, p, 1))), new eventжboth(Ꮡ(new @event(new @base(p, 9), p))), new @lock(Ꮡ(new @base(p, 8)), p), new lockжboth(Ꮡ(new @lock(Ꮡ(new @base(p, 7)), p))), new @char(p, p), new charжboth(Ꮡ(new @char(p, p)))
    ]))) {
        fmt.Println(b.Pull(), b.Push("a"), b.Status());
    }

    foreach (var (_, tΔ1) in range(slice<@this>([new only(p), new onlyжthis(Ꮡ(new only(p))), new @base(p, 1), new baseжthis(Ꮡ(new @base(p, 1))), new eventжthis(Ꮡ(new @event(new @base(p, 9), p)))]))) {
        fmt.Println(tΔ1.Pull());
    }

    foreach (var (_, g) in range(slice<getter<nint>>([new @object<nint>(new seven(), p), new objectжgetter<nint>(Ꮡ(new @object<nint>(new seven(), p)))]))) {
        fmt.Println(g.Get(), g.Pull());
    }

    foreach (var (_, b) in range(slice<Δbool>([new door(p, 1), new doorжΔbool(Ꮡ(new door(p, 2))), new @void(p), new voidжΔbool(Ꮡ(new @void(p)))]))) {
        fmt.Println(b.Shut());
    }

    fmt.Println(pulled(new only(p)), pulled<onlyжthisᴾ>(Ꮡ(new only(p))), pulled<eventжthisᴾ>(Ꮡ(new @event(new @base(p, 9), p))));

    defer([GoFunc("keywordEmbeds.func1")] () => {
        fmt.Println("nil field:", recover() != nil);
    }, ref ᒐ);

    @this t = new onlyжthis(Ꮡ(new only()));
    t.Pull();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
