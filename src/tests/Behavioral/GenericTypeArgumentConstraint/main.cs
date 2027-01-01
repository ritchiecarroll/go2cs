namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Value {
    nint Len();
}

partial struct Text {
}

public static nint Len(this Text _) { return 4; }

partial struct Node<V>
    where V : Value
{
    internal V v;
}

public static partial nint Length<V>(this Node<V> n)
    where V : Value
{ return n.v.Len() + 1; }

partial interface Lengther {
    nint Length();
}

internal partial interface unnamed_V /*dyn*/ {
    nint Length();
}

internal static partial nint unnamed<V>()
    where V : unnamed_V
{
    V v = builtin.GoZero<V>();
    return v.Length();
}

internal static partial nint named<V>(V v)
    where V : Lengther
{ return v.Length(); }

internal static (nint, nint) one<V>()
    where V : Value
{ return (unnamed<Node<V>>(), named(new Node<V>())); }

partial interface list<E> {
    //  Type constraints: ~[]E
    // Derived operators: none
    bool Equal(E x, E y);
}

partial struct sets<E, T> /*[]T*/
    where T : /* []E */ ISlice<E>, ISupportMake<T>, ISliceWrap<T, E>, new();

internal static bool Equal<E, T>(this sets<E, T> _, T a, T b)
    where T : /* []E */ ISlice<E>, ISupportMake<T>, ISliceWrap<T, E>, new()
{
    if (len(a) != len(b)) {
        return false;
    }
    foreach (var i in range(len(a))) {
        if (!AreEqual(a[i], b[i])) {
            return false;
        }
    }
    return true;
}

internal static partial L common<E, L>(L x, L y)
    where L : list<E>, ISlice<E>, ISupportMake<L>, ISliceWrap<L, E>, new()
{
    L z = builtin.GoZero<L>();
    foreach (var (_, vᴛ1) in range(x)) {
        var a = vᴛ1.ΔCopy();

        foreach (var (_, b) in range(y)) {
            if (x.Equal(a, b)) {
                z = append(z, a.ΔCopy());
            }
        }
    }
    return z;
}

internal static slice<slice<E>> commonSets<E>(slice<slice<E>> x, slice<slice<E>> y) {
    return common<slice<E>, sets<E, slice<E>>>((sets<E, slice<E>>)x, (sets<E, slice<E>>)y);
}

partial interface source<T> {
    T Next();
}

partial struct pages<T> {
    internal nint size;
}

internal static slice<T> Next<T>(this pages<T> p) { return new slice<T>(p.size); }

internal static partial T pull<T, S>(S s)
    where S : source<T>
{ return s.Next(); }

internal static slice<T> page<T>(nint n) { return pull<slice<T>, pages<T>>(new pages<T>(n)); }

partial struct holder<T, S>
    where S : source<T>
{
    internal S s;
}

internal static partial T take<T, S>(this holder<T, S> h)
    where S : source<T>
{ return h.s.Next(); }

internal static slice<T> held<T>(nint n) { return new holder<slice<T>, pages<T>>(new pages<T>(n)).take(); }

internal static slice<slice<T>> deep<T>(nint n) { return pull<slice<slice<T>>, pages<slice<T>>>(new pages<slice<T>>(n)); }

internal static void main() {
    var (ᴛ1, ᴛ2) = one<Text>();
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(commonSets(slice<slice<nint>>([[1], [2, 3]]), slice<slice<nint>>([[2, 3], [4]])), commonSets(slice<slice<@string>>([["a"]]), default));
    fmt.Println(page<nint>(2), page<@string>(1), held<bool>(3), deep<nint>(2));
}

} // end main_package
