namespace go.ForeignSelfConstraintValue;

partial class lib_package {

partial interface Doubler<T> 
    /* where T : Doubler[T] (not a C# clause: a pointer does not implement Doubler[T]) */{
    T Double();
    nint Value();
}

partial interface Keyed<T> 
    where T : Keyed<T>{
    T Double();
    @string Key();
}

partial interface Loose<T> {
    T Double();
}

public static partial nint Twice<T>(T t)
    where T : Doubler<T>
{ return t.Double().Double().Value(); }

partial struct Box<T, TΔDoubler>
    where TΔDoubler : struct, DoublerΔshape<T, T>
{
    public T V;
}

internal static partial nint Get⁔<T, TΔDoubler>(/*this*/ Box<T, TΔDoubler> b)
    where TΔDoubler : struct, DoublerΔshape<T, T>
{ return TΔDoubler.Value(TΔDoubler.Double(b.V)); }

partial interface Getter {
    nint Get();
}

} // end lib_package
