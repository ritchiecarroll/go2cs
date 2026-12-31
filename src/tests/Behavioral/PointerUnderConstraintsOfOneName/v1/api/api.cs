namespace go.PointerUnderConstraintsOfOneName.v1;

partial class api_package {

partial interface Object {
    nint Version();
}

public static partial nint Own<T>(T x)
    where T : Object
{ return x.Version(); }

} // end api_package
