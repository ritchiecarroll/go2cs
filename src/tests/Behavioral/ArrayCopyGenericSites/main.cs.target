namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct A {
    public array<nint> Arr = new(2);
}

partial struct Box<T> {
    public T V;
}

internal static T id<T>(T x) { return x; }

internal static void mutate<T>(T xʗp, Action<ж<T>> f) {
    ref var x = ref heap(xʗp, out var Ꮡx);

    f(Ꮡx);
}

internal static Box<T> put<T>(T v) { return new Box<T>(v); }

internal static void main() {
    var s = new A(array<nint>([1, 2]));
    var t = id(s.ΔClone());
    t.Arr[0] = 9;
    fmt.Println("type-parameter argument:", s.ΔClone(), t.ΔClone());

    var a = array<nint>([1, 2]);
    mutate(a.Clone(), [GoFunc("main.func1")] ([GoArrayDims(2)] ж<array<nint>> p) => {
        p.Value[0] = 7;
    });
    fmt.Println("type-parameter argument, address taken:", a.Clone());

    var b = put<array<nint>>(array<nint>([1, 2]));
    var c = b.ΔClone();
    c.V[0] = 9;
    fmt.Println("generic struct copy:", b.ΔClone(), c.ΔClone());

    var bs = put<A>(new A(array<nint>([1, 2])));
    var cs = bs.ΔClone();
    cs.V.Arr[0] = 9;
    fmt.Println("generic struct copy, struct argument:", bs.ΔClone(), cs.ΔClone());

    nint n = 5;
    nint m = id(n);
    m++;
    fmt.Println("type-parameter argument, int:", n, m);

    var bi = put<nint>(1);
    var ci = bi;
    ci.V = 2;
    fmt.Println("generic struct copy, int:", bi, ci);
}

} // end main_package
