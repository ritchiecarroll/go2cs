namespace go.InterfaceByMethodsConstraint;

partial class lib_package {

partial interface Collectable<T> {
    nint Hash();
    bool ΔEquals(Collectable<T> other);
}

partial interface Comparator<T> {
    nint Hash1(T o);
    bool Equals2(T _Δp0, T _Δp1);
}

partial struct Eq<T, TΔCollectable>
    where TΔCollectable : struct, CollectableΔshape<T, T>
{
}

internal static partial bool Equals2⁔<T, TΔCollectable>(/*this*/ ref Eq<T, TΔCollectable> c, T a, T b)
    where TΔCollectable : struct, CollectableΔshape<T, T>
{
    b = b.ΔCopy();

    return TΔCollectable.ΔEquals(a, ((any)(b).OrTypedNilOf())?._<Collectable<T>>());
}

internal static partial nint Hash1⁔<T, TΔCollectable>(/*this*/ ref Eq<T, TΔCollectable> c, T o)
    where TΔCollectable : struct, CollectableΔshape<T, T>
{ return TΔCollectable.Hash(o); }

partial struct Store<T, C> {
    internal Comparator<T> cmp;
    internal map<nint, slice<T>> items;
}

public static ж<Store<T, C>> NewStore<T, C, CΔComparator>(Comparator<T> cmp)
    where CΔComparator : struct, ComparatorΔshape<C, T>
{
    return Ꮡ(new Store<T, C>(cmp: cmp, items: new map<nint, slice<T>>{}));
}

internal static (T, bool) Put⁔<T, C>(/*this*/ ref Store<T, C> s, T v) {
    v = v.ΔCopy();

    nint h = s.cmp.Hash1(v);
    foreach (var (_, vᴛ1) in range(s.items[h])) {
        var x = vᴛ1.ΔCopy();

        if (s.cmp.Equals2(x, v)) {
            return (x, true);
        }
    }
    s.items[h] = append(s.items[h], v.ΔCopy());
    return (v, false);
}

public partial interface Size_T /*dyn*/ {
    nint Len();
}

public static partial nint Size<T>(T x)
    where T : Size_T
{ return x.Len(); }

partial interface Lener {
    nint Len();
}

public static T /*best*/ Largest<T, TΔLener>(slice<T> xs)
    where TΔLener : struct, LenerΔshape<T>
{
    T best = builtin.GoZero<T>();

    foreach (var (i, vᴛ1) in range(xs)) {
        var x = vᴛ1.ΔCopy();

        if (i == 0 || TΔLener.Len(x) > TΔLener.Len(best)) {
            best = x;
        }
    }
    return best;
}

} // end lib_package
