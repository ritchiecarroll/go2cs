namespace go.ApproxStringMethodConstraintImport;

partial class lib_package {

partial struct Kind /*@string*/;

internal static @string String⁔(/*this*/ Kind k) { return "kind:"u8 + ((@string)k); }

partial interface Stringer<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
    @string String();
}

public static partial @string Show<T>(T t)
    where T : Stringer<T>, IByteSeq<T, byte>, new()
{ return t.String() + "/"u8 + t.ToGoString(); }

public static readonly ж<@string> ᏑDefault = new StaticBox<@string>(Show((Kind)(@string)"d"));
public static ref @string Default => ref ((StaticBox<@string>)ᏑDefault).ValueSlot;

} // end lib_package
