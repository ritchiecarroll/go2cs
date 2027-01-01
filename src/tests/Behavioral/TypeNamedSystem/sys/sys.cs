namespace go.TypeNamedSystem;

using errors = errors_package;
using fs = io.fs_package;
using io;

partial class sys_package {

partial interface System {
    error Close();
    @string Name();
}

partial struct unix {
    internal @string name;
}

internal static error Close⁔(/*this*/ ref unix u) { return default; }
internal static @string Name⁔(/*this*/ ref unix u) { return u.name; }

partial struct wrap {
    /*embed*/ public System System;
}

internal static (fs.File, error) Open⁔(/*this*/ wrap w, @string name) { return (default, errors.New("no "u8 + name)); }

partial struct Named /*@string*/;

internal static error Close⁔(/*this*/ Named n) { return errors.New((@string)n); }
internal static @string Name⁔(/*this*/ Named n) { return "named "u8 + ((@string)n); }

public static System New(@string name) { return new unixжSystem(Ꮡ(new unix(name))); }
public static fs.FS FS(System s) { return new wrap(s); }
public static System Wrap(System s) { return new wrap(s); }
public static System WrapPointer(System s) { return new wrapжSystem(Ꮡ(new wrap(s))); }

partial struct Pool<T, TΔSystem>
    where TΔSystem : struct, SystemΔshape<T>
{
    internal slice<T> items;
}

internal static void Add⁔<T, TΔSystem>(/*this*/ ref Pool<T, TΔSystem> p, T item)
    where TΔSystem : struct, SystemΔshape<T>
{ p.items = append(p.items, item.ΔCopy()); }
internal static partial slice<@string> /*names*/ Names⁔<T, TΔSystem>(/*this*/ ref Pool<T, TΔSystem> p)
    where TΔSystem : struct, SystemΔshape<T>
{
    slice<@string> names = default;

    foreach (var (_, item) in range(p.items)) {
        names = append(names, TΔSystem.Name(item));
    }
    return names;
}

} // end sys_package
