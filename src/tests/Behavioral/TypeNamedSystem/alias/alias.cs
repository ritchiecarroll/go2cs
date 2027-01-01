global using ΔSystem = go.TypeNamedSystem.iface_package.System;

namespace go.TypeNamedSystem;

using fmt = fmt_package;
using iface = go.TypeNamedSystem.iface_package;
using System.Runtime.CompilerServices;
using go.TypeNamedSystem;

partial class alias_package {

partial struct holder {
    /*embed*/ public ΔSystem System;
    internal nint n;
}

partial struct pair<T>
    where T : ΔSystem
{
    internal T a, b;
}

internal static partial @string names⁔<T>(/*this*/ pair<T> p)
    where T : ΔSystem
{
    p = p.ΔClone();

    return p.a.Name() + p.b.Name();
}

internal static partial @string use(ΔSystem s, Func<ΔSystem, @string> f) { return f(s); }

public static partial void Aliases() {
    ΔSystem s = ((iface.Impl)1);
    var h = new holder(s, 2);
    fmt.Println(h.System.Name(), h, use(h, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Aliases.func1")] (ΔSystem sΔ1) => sΔ1.String()), new pair<ΔSystem>(s, h).names());
    var (_, ok) = ((any)h)._<ΔSystem>(ᐧ);
    fmt.Println(ok);
}

} // end alias_package
