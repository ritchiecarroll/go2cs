namespace go.UnnamedConstraintParameter;

using fmt = fmt_package;

partial class api_package {

partial interface Marker<U> 
    /* where U : fmt.Stringer (not a C# clause: a pointer does not implement fmt.Stringer) */{
    @string Name();
}
partial interface Free<U> {
    @string Name();
}
partial interface Num<U> 
    where U : /* ~int | ~string */ IAdditionOperators<U, U, U>, IEqualityOperators<U, U, bool>, IComparisonOperators<U, U, bool>, new(){
    @string Name();
}
partial interface Hid<U> {
    @string name();
}
partial struct Has {
}

internal static @string name⁔(/*this*/ Has _) { return "has"; }

} // end api_package
