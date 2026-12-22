namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct box<T> {
    internal slice<T> v;
}

internal static nint Len<T>(this ref box<T> b) { return len(b.v); }

internal static T Move<T>(this ref box<T> b, T v) {
    b.v = append(b.v, v.ΔCopy());
    return b.v[0].ΔCopy();
}

internal static slice<T> All<T>(this ref box<T> b, slice<T> v) { return appendꓸꓸꓸ(b.v, v); }

partial interface aller<T> {
    T All(T _);
}

internal static partial T every<T, M>(M m, T v)
    where M : aller<T>
{ return m.All(v); }

internal static T same<T>(T v) {
    v = v.ΔCopy();

    return v;
}

internal static nint open<T>(T v) {
    var b = Ꮡ(new box<T>());
    fmt.Println((walk<T, boxжmoverᴾ<T>>(b, v)).OrTypedNilOf());
    return size<boxжlenerᴾ<T>>(b) + size<boxжlenerᴾ<T>>(same(b));
}

internal static void elements() {
    var (a, b) = (Ꮡ(new box<nint>([1])), Ꮡ(new box<@string>(["a", "b"])));
    fmt.Println(size<boxжlenerᴾ<nint>>(a), size<boxжlenerᴾ<@string>>(b));
    fmt.Println(walk<nint, boxжmoverᴾ<nint>>(a, 5), walk<@string, boxжmoverᴾ<@string>>(b, (@string)"c"));
    fmt.Println(size<boxжlenerᴾ<nint>>(a), size<boxжlenerᴾ<@string>>(b), same(a) == a);
    fmt.Println(open(new item(4)), open((@string)"x"));
    fmt.Println(every<slice<nint>, boxжallerᴾ<nint>>(a, slice<nint>([7])));
}

} // end main_package
