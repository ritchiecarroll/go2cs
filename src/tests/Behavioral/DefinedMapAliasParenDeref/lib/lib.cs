global using Key = int;
global using Fields = go.map<int, go.io.fs_package.FileMode>;

namespace go.DefinedMapAliasParenDeref;

using fs = io.fs_package;
using io;

partial class lib_package {

partial struct fields /*map<DefinedMapAliasParenDeref.lib.Key, io.fs.FileMode>*/;

internal static (fs.FileMode, bool) get⁔(/*this*/ fields f, Key n) {
    var (m, ok) = f[n, ꟷ];
    return (m, ok);
}

internal static void set⁔(/*this*/ ref fields f, Key n, fs.FileMode m) {
    if (f == nil) {
        f = new fields(0);
    }
    (f)[n] = m;
}

partial struct Export {
}

internal static bool Has⁔(/*this*/ Export _Δp0, Fields w, Key n) {
    var (_, ok) = w[n, ꟷ];
    return ok;
}

internal static void Set⁔(/*this*/ Export _, ж<Fields> Ꮡw, Key n, fs.FileMode m) {
    ref var w = ref Ꮡw.DerefOrNull();

    if (w == nil) {
        w = new fields(0);
    }
    (w)[n] = m;
}

internal static fs.FileMode Get⁔(/*this*/ Export _Δp0, Fields w, Key n) {
    var (m, _) = ((fields)w).get(n);
    return m;
}

internal static nint Count⁔(/*this*/ Export _, Key n, fs.FileMode m) {
    fields f = default;
    f.set(n, m);
    f.set(n + 1, m);
    return len(f);
}

partial struct Named {
    public @string Name;
}

public static slice<@string> Names(ж<slice<ж<Named>>> Ꮡarray) {
    ref var Δarray = ref Ꮡarray.DerefOrNull();

    var @out = new slice<@string>(0);
    foreach (var (_, pair) in range((Δarray).ValueSlot)) {
        @out = append(@out, pair.Name);
    }
    return @out;
}

public static nint Total(ж<slice<ж<Named>>> Ꮡarray) {
    ref var Δarray = ref Ꮡarray.DerefOrNull();

    nint n = len((Δarray).ValueSlot);
    foreach (var i in range(len(Δarray))) {
        n += i;
    }
    return n;
}

} // end lib_package
