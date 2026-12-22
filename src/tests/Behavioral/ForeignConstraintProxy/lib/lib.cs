namespace go.ForeignConstraintProxy;

partial class lib_package {

partial interface Lesser<T> {
    bool Less(T _);
}

partial struct Ord2<T, TΔLesser>
    where TΔLesser : struct, LesserΔshape<T, T>
{
    public T V;
}

internal static partial bool Below⁔<T, TΔLesser>(/*this*/ Ord2<T, TΔLesser> o, T t)
    where TΔLesser : struct, LesserΔshape<T, T>
{ return TΔLesser.Less(o.V, t); }

public partial interface Ord_T<T> /*dyn*/ {
    bool Less(T _);
}

partial struct Ord<T, TΔOrd_T>
    where TΔOrd_T : struct, Ord_TΔshape<T, T>
{
    public T V;
}

internal static partial bool Below⁔<T, TΔOrd_T>(/*this*/ Ord<T, TΔOrd_T> o, T t)
    where TΔOrd_T : struct, Ord_TΔshape<T, T>
{ return TΔOrd_T.Less(o.V, t); }

partial struct Make2<T>
    where T : Lesser<T>
{
    public Func<T> New;
}

internal static partial bool Below⁔<T>(/*this*/ Make2<T> m, T t)
    where T : Lesser<T>
{
    t = t.ΔCopy();

    return m.New().Less(t);
}

public partial interface Make_T<T> /*dyn*/ {
    bool Less(T _);
}

partial struct Make<T>
    where T : Make_T<T>
{
    public Func<T> New;
}

internal static partial bool Below⁔<T>(/*this*/ Make<T> m, T t)
    where T : Make_T<T>
{
    t = t.ΔCopy();

    return m.New().Less(t);
}

} // end lib_package
