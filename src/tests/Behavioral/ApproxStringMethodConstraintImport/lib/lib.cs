namespace go.ApproxStringMethodConstraintImport;

partial class lib_package {

partial struct Kind /*@string*/;

internal static @string String⁔(/*this*/ Kind k) { return "kind:"u8 + ((@string)k); }

partial interface Stringer<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
    @string String();
}

public static partial @string Show<T, TΔStringer>(T t)
    where T : /* interface{~string} */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔStringer : struct, StringerΔshape<T>
{ return TΔStringer.String(t) + "/"u8 + t.ToGoString(); }

public static readonly ж<@string> ᏑDefault = new StaticBox<@string>(Show<Kind, StringerΔshapeOf<Kind>>((Kind)(@string)"d"));
public static ref @string Default => ref ((StaticBox<@string>)ᏑDefault).ValueSlot;

} // end lib_package
