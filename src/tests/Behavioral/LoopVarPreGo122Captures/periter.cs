namespace go;

partial class main_package {

internal static void perIteration() {
    slice<Func<nint>> fs = default;
    foreach (var (_, vᴛ1) in range(slice<T>([new(1), new(2)]))) {
        ref var t = ref heap(new T(), out var Ꮡt);
        t = vᴛ1;

        var tʗ1 = t;
        fs = append(fs, [GoFunc("perIteration.func1")] () => tʗ1.n);
    }
    foreach (var (_, p) in range(slice<ж<T>>([Ꮡ(new T(1)), Ꮡ(new T(2))]))) {
        var pʗ1 = p;
        fs = append(fs, [GoFunc("perIteration.func2")] () => pʗ1.n);
    }
    show("go1.22 file", fs);
}

} // end main_package
