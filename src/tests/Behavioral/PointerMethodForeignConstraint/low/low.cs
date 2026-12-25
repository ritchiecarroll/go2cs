namespace go.PointerMethodForeignConstraint;

using errors = errors_package;

partial class low_package {

partial interface Buildable<T> {
    error Build(@string s);
    @string Name();
    //  Type constraints: *T
    // Derived operators: none
}

partial struct Reference<T> {
    public T Value;
    public @string Key;
}

public static error ErrEmpty = errors.New("empty");

public static partial (Reference<ж<N>>, error) Extract<N, TΔBuildable>(@string key)
    /* where T : Buildable[N] (erased: T renders as ж<N>) */
    where TΔBuildable : struct, BuildableΔshape<ж<N>, N>
{
    ж<N> n = @new<N>();
    var err = TΔBuildable.Build(n, key); if (err != nil) {
        return (new Reference<ж<N>>(), err);
    }
    return (new Reference<ж<N>>(Value: n, Key: key), default);
}

partial interface Named {
    @string Name();
}

} // end low_package
