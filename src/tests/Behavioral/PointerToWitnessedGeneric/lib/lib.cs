namespace go.PointerToWitnessedGeneric;

partial class lib_package {

partial interface Item<T> {
    nint Hash();
    bool ΔEquals(T other);
}

partial interface Comparator<T> {
    nint Hash1(T o);
    bool Equals2(T a, T b);
}

partial struct Equal<T, TΔItem>
    where TΔItem : struct, ItemΔshape<T, T>
{
    public nint Calls;
}

internal static partial nint Hash1⁔<T, TΔItem>(/*this*/ ref Equal<T, TΔItem> e, T o)
    where TΔItem : struct, ItemΔshape<T, T>
{
    o = o.ΔCopy();

    e.Calls++;
    return TΔItem.Hash(o);
}

internal static partial bool Equals2⁔<T, TΔItem>(/*this*/ ref Equal<T, TΔItem> e, T a, T b)
    where TΔItem : struct, ItemΔshape<T, T>
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    e.Calls++;
    return TΔItem.ΔEquals(a, b);
}

partial struct Store<T, C, CΔComparator>
    where CΔComparator : struct, ComparatorΔshape<C, T>
{
    internal map<nint, slice<T>> by;
    internal C cmp;
}

public static ж<Store<T, C, CΔComparator>> NewStore<T, C, CΔComparator>(C cmp)
    where CΔComparator : struct, ComparatorΔshape<C, T>
{
    return Ꮡ(new Store<T, C, CΔComparator>(by: new map<nint, slice<T>>{}, cmp: cmp.ΔCopy()));
}

internal static partial (T, bool) Put⁔<T, C, CΔComparator>(/*this*/ ref Store<T, C, CΔComparator> s, T v)
    where CΔComparator : struct, ComparatorΔshape<C, T>
{
    v = v.ΔCopy();

    nint h = CΔComparator.Hash1(s.cmp, v);
    foreach (var (_, vᴛ1) in range(s.by[h])) {
        var have = vᴛ1.ΔCopy();

        if (CΔComparator.Equals2(s.cmp, have, v)) {
            return (have, true);
        }
    }
    s.by[h] = append(s.by[h], v.ΔCopy());
    return (v, false);
}

internal static C Comparator⁔<T, C, CΔComparator>(/*this*/ ref Store<T, C, CΔComparator> s)
    where CΔComparator : struct, ComparatorΔshape<C, T>
{ return s.cmp.ΔCopy(); }

partial struct Word {
    public @string S;
}

internal static nint Hash⁔(/*this*/ ref Word w) { return len(w.S); }

internal static bool ΔEquals⁔(/*this*/ ref Word w, ж<Word> Ꮡother) {
    ref var other = ref Ꮡother.DerefOrNull();

    return w.S == other.S;
}

partial struct Words {
    public ж<Store<ж<Word>, ж<Equal<ж<Word>, WordжItemΔshape>>, ComparatorΔshapeDyn<ж<Equal<ж<Word>, WordжItemΔshape>>, ж<Word>>>> Store;
}

public static ж<Words> NewWords() {
    return Ꮡ(new Words(NewStore<ж<Word>, ж<Equal<ж<Word>, WordжItemΔshape>>, ComparatorΔshapeDyn<ж<Equal<ж<Word>, WordжItemΔshape>>, ж<Word>>>(Ꮡ(new Equal<ж<Word>, WordжItemΔshape>()))));
}

} // end lib_package
