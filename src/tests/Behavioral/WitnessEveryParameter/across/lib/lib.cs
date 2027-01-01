namespace go.WitnessEveryParameter.across;

using low = go.WitnessEveryParameter.across.low_package;
using go.WitnessEveryParameter.across;

partial class lib_package {

public partial interface Count_PT<T, PT> /*dyn*/ {
    //  Type constraints: *T
    // Derived operators: none
    ж<T> Next();
}

public static partial nint /*n*/ Count<T, PTΔCount_PT>(ж<T> Ꮡp)
    /* where PT : Count_PT<T, PT> (erased: PT renders as ж<T>) */
    where PTΔCount_PT : struct, Count_PTΔshape<ж<T>, T, ж<T>>
{
    nint n = default;
    ref var p = ref Ꮡp.DerefOrNull();

    for (; Ꮡp != nil; Ꮡp = PTΔCount_PT.Next(Ꮡp), p = ref Ꮡp.DerefOrNull()) {
        n++;
    }
    return n;
}

public static partial ж<T> Chain<T, PTΔLinked>(nint n)
    /* where PT : low.Linked[T, *T] (erased: PT renders as ж<T>) */
    where PTΔLinked : struct, lowꓸLinkedΔshape<ж<T>, T, ж<T>>
{
    ж<T> head = builtin.GoZero<ж<T>>();
    foreach (var _ᴛ1 in range(n)) {
        head = PTΔLinked.Link(@new<T>(), head);
    }
    return head;
}

partial struct Stack<T, PTΔLinked, PTΔCount_PT>
    /* where PT : low.Linked[T, *T] (erased: PT renders as ж<T>) */
    where PTΔLinked : struct, lowꓸLinkedΔshape<ж<T>, T, ж<T>>
    where PTΔCount_PT : struct, Count_PTΔshape<ж<T>, T, ж<T>>
{
    internal ж<T> top;
}

internal static partial void Push⁔<T, PTΔLinked, PTΔCount_PT>(/*this*/ ref Stack<T, PTΔLinked, PTΔCount_PT> s, ж<T> p)
    /* where PT : low.Linked[T, *T] (erased: PT renders as ж<T>) */
    where PTΔLinked : struct, lowꓸLinkedΔshape<ж<T>, T, ж<T>>
    where PTΔCount_PT : struct, Count_PTΔshape<ж<T>, T, ж<T>>
{ s.top = PTΔLinked.Link(p, s.top); }

internal static partial ж<T> /*p*/ Pop⁔<T, PTΔLinked, PTΔCount_PT>(/*this*/ ref Stack<T, PTΔLinked, PTΔCount_PT> s)
    /* where PT : low.Linked[T, *T] (erased: PT renders as ж<T>) */
    where PTΔLinked : struct, lowꓸLinkedΔshape<ж<T>, T, ж<T>>
    where PTΔCount_PT : struct, Count_PTΔshape<ж<T>, T, ж<T>>
{
    ж<T> p = builtin.GoZero<ж<T>>();

    p = s.top;
    s.top = PTΔLinked.Next(s.top);
    return p;
}

internal static nint Len⁔<T, PTΔLinked, PTΔCount_PT>(/*this*/ Stack<T, PTΔLinked, PTΔCount_PT> s)
    /* where PT : low.Linked[T, *T] (erased: PT renders as ж<T>) */
    where PTΔLinked : struct, lowꓸLinkedΔshape<ж<T>, T, ж<T>>
    where PTΔCount_PT : struct, Count_PTΔshape<ж<T>, T, ж<T>>
{ return Count<T, PTΔCount_PT>(s.top); }
internal static partial void Walk⁔<T, PTΔLinked, PTΔCount_PT>(/*this*/ Stack<T, PTΔLinked, PTΔCount_PT> s, Action<ж<T>> f)
    /* where PT : low.Linked[T, *T] (erased: PT renders as ж<T>) */
    where PTΔLinked : struct, lowꓸLinkedΔshape<ж<T>, T, ж<T>>
    where PTΔCount_PT : struct, Count_PTΔshape<ж<T>, T, ж<T>>
{
    for (var p = s.top; p != nil; p = PTΔLinked.Next(p)) {
        f(p);
    }
}

public partial interface Last_type<T, PT> /*dyn*/ {
    //  Type constraints: *T
    // Derived operators: none
    ж<T> Next();
}

public static partial ж<T> Last<T, PTΔCount_PT>(ж<T> p)
    /* where PT : Count_PT<T, PT> (erased: PT renders as ж<T>) */
    where PTΔCount_PT : struct, Count_PTΔshape<ж<T>, T, ж<T>>
{
    var pʗ1 = p;
    var next = [GoWrapper("Last[...].func1")] () => PTΔCount_PT.Next(pʗ1);
    var q = next(); if (q != nil) {
        return Last<T, PTΔCount_PT>(q);
    }
    return p;
}

} // end lib_package
