namespace go;

using fmt = fmt_package;
using lib = FixedTypeAsGenericInterface.lib_package;
using FixedTypeAsGenericInterface;

partial class main_package {

partial struct R {
    internal nint n;
}

public static bool Same(this ж<R> Ꮡr, ж<R> o) { return Ꮡr == o; }

partial interface J<T> 
    where T : J<T>{
    bool Same(T _);
}

partial struct U {
    internal nint n;
}

public static bool Same(this ж<U> Ꮡu, ж<U> o) { return Ꮡu == o; }

partial struct Tree<T, TΔI>
    where TΔI : struct, IΔshape<T, T>
{
    internal T last;
}

public static partial bool Put<T, TΔI>(this ref Tree<T, TΔI> t, T v)
    where TΔI : struct, IΔshape<T, T>
{
    v = v.ΔCopy();

    builtin.assign(ref t.last, v);
    return TΔI.Same(v, v);
}

internal static partial void selfConstrained() {
    var r = Ꮡ(new R());
    J<RжJ> j = new RжJ(r);
    fmt.Println(j.Same((ж<R>)(nil)), j.Same(r), j.Same((ж<R>)nil), j.Same((ж<R>)(nil)));
    lib.I<lib.жI<lib.W>> w = new lib.жI<lib.W>(Ꮡ(new lib.W()));
    fmt.Println(w.Same((ж<lib.W>)(nil)));
    var u = Ꮡ(new U());
    Tree<ж<U>, UжIΔshape> t = default;
    fmt.Println(t.Put((ж<U>)(nil)), t.last == nil, t.Put(u), t.last == u);
    I<ж<U>> i = new UжI(u);
    
    var iʗ1 = i;
    var f = iʗ1.Same;
    fmt.Println(i.Same(nil), f(nil), f(u));
}

} // end main_package
