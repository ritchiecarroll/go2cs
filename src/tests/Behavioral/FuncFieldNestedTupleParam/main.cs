namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal delegate (nint, error) applyFunc(nint seed, Func<nint, (nint, error)> op);

partial struct machine {
    internal Func<nint, Func<nint, (nint, error)>, (nint, error)> apply;
    internal applyFunc named;
    internal Func<@string, (@string val, bool ok)> lookup;
}

internal static (nint, error) @double(nint x) {
    return (x * 2, default);
}

internal static partial void main() {
    var m = new machine(
        apply: [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] (nint seed, Func<nint, (nint, error)> op) => {
            var (v, err) = op(seed);
            return (v + 1, err);
        },
        named: [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] (nint seed, Func<nint, (nint, error)> op) => {
            var (v, err) = op(seed);
            return (v * 10, err);
        },
        lookup: [GoFunc("main.func3")] (@string name) => {
            return (name + "!", true);
        }
    );

    var (v1, err1) = m.apply(20, @double);
    fmt.Println(v1, err1);

    var (v2, err2) = m.named(3, @double);
    fmt.Println(v2, err2);

    var (s, ok) = m.lookup("go");
    fmt.Println(s, ok);
}

} // end main_package
