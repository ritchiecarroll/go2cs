namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial interface Base {
    @string Name();
}

partial interface Middle :
    Base
{
    nint Size();
}

partial interface Constrained<T> :
    Middle
{
    T Clone();
    bool Each(@string label, Action<T> f);
    T Pick(Func<T> gen);
}

partial struct Impl {
    internal @string n;
    internal nint s;
}

public static @string Name(this ref Impl p) { return p.n; }
public static nint Size(this ref Impl p) { return p.s; }
public static ж<Impl> Clone(this ref Impl p) { return Ꮡ(new Impl(p.n, p.s + 1)); }

public static partial bool Each(this ref Impl p, @string label, Action<ж<Impl>> f) {
    f(Ꮡ(new Impl(p.n + "/"u8 + label, p.s)));
    return true;
}

public static partial ж<Impl> Pick(this ref Impl p, Func<ж<Impl>> gen) { return gen(); }

internal static partial void use<T>(T v)
    where T : Constrained<T>
{
    v = v.ΔCopy();

    var c = v.Clone();
    fmt.Println(c.Name(), c.Size(), v.Name(), v.Size());

    var ok = v.Each("leaf", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("use[...].func1")] (T child) => {
        child = child.ΔCopy();
        fmt.Println("each", child.Name(), child.Size());
    });

    var picked = v.Pick([MethodImpl(MethodImplOptions.NoInlining), GoFunc("use[...].func2")] T () => v.Clone());

    fmt.Println(ok, picked.Name(), picked.Size());
}

internal static partial @string second<T>(T v)
    where T : Constrained<T>
{
    v = v.ΔCopy();

    var c = v.Clone();
    return fmt.Sprint(c.Name(), "/", c.Size(), "/", v.Name(), "/", v.Size());
}

internal static partial void callback<T, TΔConstrained>(T v, Action<T, nint> f)
    where TΔConstrained : struct, ConstrainedΔshape<T, T>
{
    v = v.ΔCopy();

    f(v, 7);
    f(TΔConstrained.Clone(v), 8);
}

internal static void main() {
    use<ImplжConstrained>(Ꮡ(new Impl("alpha", 1)));
    use<ImplжConstrained>(Ꮡ(new Impl("beta", 10)));

    fmt.Println(second<ImplжConstrained>(Ꮡ(new Impl("gamma", 100))));

    callback<ж<Impl>, ImplжConstrainedΔshape>(Ꮡ(new Impl("delta", 1000)), [GoFunc("main.func1")] (ж<Impl> tΔ1, nint mode) => {
        fmt.Println(tΔ1.Name(), tΔ1.Size(), mode);
    });

    @string t = "outer";

    callback<ж<Impl>, ImplжConstrainedΔshape>(Ꮡ(new Impl("epsilon", 2000)), [GoFunc("main.func2")] (ж<Impl> tΔ2, nint mode) => {
        fmt.Println(tΔ2.Name(), tΔ2.Size(), mode);
    });

    fmt.Println(t);
}

} // end main_package
