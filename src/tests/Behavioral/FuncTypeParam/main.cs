namespace go;

using fmt = fmt_package;
using atomic = sync.atomic_package;
using sync;

partial class main_package {

internal static partial nint apply(ж<atomic.Int32> v, Func<ж<atomic.Int32>, nint> f) {
    return f(v);
}

internal static partial void consume(ж<atomic.Int32> v, Action<ж<atomic.Int32>> sink) {
    sink(v);
}

partial struct runner {
    internal Func<ж<atomic.Int32>, nint> gen;
}

internal static partial nint invoke(this runner r, ж<atomic.Int32> v) {
    return r.gen(v);
}

internal delegate int32 loadFunc(ж<int32> _);

internal delegate nint readFunc(ж<atomic.Int32> _);

internal static partial int32 loadTwice(loadFunc f, ж<int32> p) {
    return f(p) + f(p);
}

internal static nint readPlusOne(ж<atomic.Int32> v) {
    return (nint)v.Load() + 1;
}

internal static partial void main() {
    ref var v = ref heap(new atomic.Int32(), out var Ꮡv);
    Ꮡv.Store(10);

    nint n = apply(Ꮡv, [GoFunc("main.func1")] (ж<atomic.Int32> x) => (nint)x.Load() + 5);
    fmt.Println(n);

    consume(Ꮡv, [GoFunc("main.func2")] (ж<atomic.Int32> x) => {
        x.Store(99);
    });
    fmt.Println(Ꮡv.Load());

    var @double = new runner(gen: [GoFunc("main.func3")] (ж<atomic.Int32> x) => (nint)x.Load() * 2
    );
    fmt.Println(@double.invoke(Ꮡv));

    var seven = new runner(gen: [GoFunc("main.func4")] (ж<atomic.Int32> x) => 7
    );
    fmt.Println(seven.invoke(Ꮡv));

    ref var raw = ref heap(new int32(), out var Ꮡraw);
    raw = 21;
    var ld = atomic.LoadInt32;
    fmt.Println(ld(Ꮡraw), loadTwice((ld is {} fnᴛ1 ? new loadFunc(fnᴛ1) : null), Ꮡraw));

    var rd = readPlusOne;
    fmt.Println(rd(Ꮡv), apply(Ꮡv, rd));
}

} // end main_package
