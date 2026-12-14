namespace go.GenericNamedFuncArg;

partial class iterlib_package {

public delegate bool ItemIteratorG<T>(T item);

partial struct ItemIterator /*ItemIteratorG<nint>*/;

public static nint Each(slice<nint> vs, ItemIterator it) {
    nint n = 0;

    foreach (var (_, v) in range(vs)) {
        n++;

        if (!it(v)) {
            break;
        }
    }

    return n;
}

} // end iterlib_package
