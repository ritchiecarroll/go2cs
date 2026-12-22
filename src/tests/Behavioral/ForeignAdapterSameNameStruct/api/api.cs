namespace go.ForeignAdapterSameNameStruct;

partial class api_package {

partial interface Sink {
    nint Create(nint n);
    nint Update(nint n);
    any Self();
}

public static partial (nint, nint, bool) Use(Sink s) { return (s.Create(2), s.Update(3), s.Self() != nil); }

} // end api_package
