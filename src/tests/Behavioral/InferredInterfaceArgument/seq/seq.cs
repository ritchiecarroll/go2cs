namespace go.InferredInterfaceArgument;

partial class seq_package {

partial interface Source<E> {
    (E, bool) Next();
}

public static partial slice<E> Collect<E>(Source<E> s) {
    slice<E> all = default;
    for (var (v, ok) = s.Next(); ok; (v, ok) = s.Next()) {
        all = append(all, v.ΔCopy());
    }
    return all;
}

public static slice<E> Chain<E>(params variadic<Source<E>> sourcesʗp) {
    var sources = sourcesʗp.sslice();

    slice<E> all = default;
    foreach (var (_, s) in range(sources)) {
        all = appendꓸꓸꓸ(all, Collect(s));
    }
    return all;
}

partial struct Counter {
    public nint At, End;
}

internal static (nint, bool) Next⁔(/*this*/ ref Counter c) {
    if (c.At >= c.End) {
        return (0, false);
    }
    c.At++;
    return (c.At, true);
}

} // end seq_package
