namespace go;

using fmt = fmt_package;
using lib = ConstraintStructEmbeddedInterface.lib_package;
using ConstraintStructEmbeddedInterface;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct embI {
    /*embed*/ public ConstraintStructEmbeddedInterface.lib_package.Namer Namer;
}

partial struct embS {
    /*embed*/ public ConstraintStructEmbeddedInterface.lib_package.Setter Setter;
    internal nint n;
}

partial struct deep {
    /*embed*/ internal embS embS;
}

partial struct deepPtr {
    /*embed*/ internal ж<embS> embS;
}

partial struct over {
    /*embed*/ public ConstraintStructEmbeddedInterface.lib_package.Setter Setter;
    internal nint hits;
}

// Go method set entry for the promoted 'Setter.Set()' - provided ONLY by the embedded
// interface field in *over's method set; see the pointer-only satisfaction record.
[global::go.GoPromoted(Depth = 1)] internal static nint Set(this over recvᴛ, @string s) => recvᴛ.Setter.Set(s);

internal static partial @string Name(this ref over o) {
    o.hits++;
    return "over "u8 + o.Setter.Name();
}

partial struct two {
    /*embed*/ internal embI embI;
    /*embed*/ public fmt_package.Stringer Stringer;
}

partial struct gen<T> {
    /*embed*/ public ConstraintStructEmbeddedInterface.lib_package.Setter Setter;
    internal T v;
}

partial struct str /*@string*/;

internal static @string String(this str s) { return (@string)s; }

internal static partial @string show<T>(T x)
    where T : lib.Namer
{ return "("u8 + x.Name() + ")"u8; }

internal static partial @string put<T>(T x, @string s)
    where T : lib.Setter
{
    x = x.ΔCopy();

    nint n = x.Set(s);
    return fmt.Sprint(x.Name(), n);
}

internal static partial @string text<T>(T x)
    where T : fmt.Stringer
{ return x.String(); }

internal static T first<T>(slice<T> xs) { return xs[0].ΔCopy(); }

internal static partial slice<T> grow<T, TΔNamer>(slice<T> xs, T x)
    where TΔNamer : struct, lib.NamerΔshape<T>
{
    x = x.ΔCopy();

    fmt.Println(TΔNamer.Name(x));
    return append(xs, x.ΔCopy());
}

internal static partial @string /*s*/ @try(Func<@string> f) { @string s = default; GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            s = fmt.Sprint("panic: ", r);
        }
    }, ref ᒐ);
    s = f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

internal static partial void main() {
    var i = Ꮡ(new lib.Item(N: "a"));
    fmt.Println(show<embIжNamerᴾ>(Ꮡ(new embI(new lib.ItemжNamer(i)))), show<embSжNamerᴾ>(Ꮡ(new embS(new lib.ItemжSetter(i), 1))), show<deepжNamerᴾ>(Ꮡ(new deep(new embS(new lib.ItemжSetter(i), 1)))), show<deepPtrжNamerᴾ>(Ꮡ(new deepPtr(Ꮡ(new embS(new lib.ItemжSetter(i), 1))))));
    fmt.Println(put<embSжSetterᴾ>(Ꮡ(new embS(new lib.ItemжSetter(i), 1)), "b"), put<deepжSetterᴾ>(Ꮡ(new deep(new embS(new lib.ItemжSetter(i), 1))), "c"), put<deepPtrжSetterᴾ>(Ꮡ(new deepPtr(Ꮡ(new embS(new lib.ItemжSetter(i), 1)))), "dd"), i.N);
    var o = Ꮡ(new over(Setter: new lib.ItemжSetter(i)));
    fmt.Println(show<overжNamerᴾ>(o), put<overжSetterᴾ>(o, "eee"), o.hits);
    fmt.Println(show<twoжNamerᴾ>(Ꮡ(new two(new embI(new lib.ItemжNamer(i)), (str)(@string)"s"))), text<twoжStringerᴾ>(Ꮡ(new two(new embI(new lib.ItemжNamer(i)), (str)(@string)"s"))));
    fmt.Println(show<genжNamerᴾ<nint>>(Ꮡ(new gen<nint>(new lib.ItemжSetter(i), 3))), put<genжSetterᴾ<@string>>(Ꮡ(new gen<@string>(new lib.ItemжSetter(i), "x")), "f"));
    fmt.Println(lib.Show<embIжNamerᴾ>(Ꮡ(new embI(new lib.ItemжNamer(i)))), lib.Put<embSжSetterᴾ>(Ꮡ(new embS(new lib.ItemжSetter(i), 1)), "g"), lib.Show<genжNamerᴾ<nint>>(Ꮡ(new gen<nint>(new lib.ItemжSetter(i), 3))), lib.Show<deepжNamerᴾ>(Ꮡ(new deep(new embS(new lib.ItemжSetter(i), 1)))));
    fmt.Println(show<NamedжNamerᴾ>(Ꮡ(new lib.Named(Namer: new lib.ItemжNamer(i)))), show<DeepжNamerᴾ>(Ꮡ(new lib.Deep(Named: new lib.Named(Namer: new lib.ItemжNamer(i))))), show<PtrжNamerᴾ>(Ꮡ(new lib.Ptr(Named: Ꮡ(new lib.Named(Namer: new lib.ItemжNamer(i)))))), put<BoxжSetterᴾ<nint>>(Ꮡ(new lib.Box<nint>(Setter: new lib.ItemжSetter(i))), "h"));
    fmt.Println(lib.Show<NamedжNamerᴾ>(Ꮡ(new lib.Named(Namer: new lib.ItemжNamer(i)))), lib.Show<BoxжNamerᴾ<nint>>(Ꮡ(new lib.Box<nint>(Setter: new lib.ItemжSetter(i)))));
    fmt.Println((~first(slice<ж<embI>>([Ꮡ(new embI(new lib.ItemжNamer(i)))]))).Namer.Name(), len(grow<ж<embS>, lib.NamerΔshapeDyn<ж<embS>>>(slice<ж<embS>>([]), Ꮡ(new embS(new lib.ItemжSetter(i), 2)))));
    fmt.Println((Ꮡ(new lib.Shelf<ж<embI>, lib.NamerΔshapeDyn<ж<embI>>>())).Add(Ꮡ(new embI(new lib.ItemжNamer(i)))).Names(), (Ꮡ(new lib.Shelf<ж<lib.Named>, lib.NamerΔshapeDyn<ж<lib.Named>>>())).Add(Ꮡ(new lib.Named(Namer: new lib.ItemжNamer(i)))).Names());
    var e = Ꮡ(new embI(new lib.ItemжNamer(i)));
    var f = global::go.golib.GoFuncValue.Of<Func<ж<embI>, @string>>("go2cs/ConstraintStructEmbeddedInterface.show[*go2cs/ConstraintStructEmbeddedInterface.embI]", [GoWrapper("show[...]")] (ж<embI> ᴛ0) => show<embIжNamerᴾ>(ᴛ0));
    fmt.Println(f(e));
    e.Namer = new lib.ItemжNamer(Ꮡ(new lib.Item(N: "changed")));
    fmt.Println(f(e));
    fmt.Println(@try([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => show<embIжNamerᴾ>(Ꮡ(new embI()))));
    fmt.Println(@try([GoFunc("main.func2")] () => show<embIжNamerᴾ>((ж<embI>)(nil))));
    witnesses();
    pairs();
}

} // end main_package
