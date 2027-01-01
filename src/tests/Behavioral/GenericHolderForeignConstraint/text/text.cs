namespace go.GenericHolderForeignConstraint;

partial class text_package {

partial interface Text<ΔT> {
    //  Type constraints: ~[]byte | ~string
    // Derived operators: none
}

partial interface Row<R, E> 
    where R : /* ~[]E */ ISlice<E>, ISupportMake<R>, ISliceWrap<R, E>, new(){
    //  Type constraints: ~[]E
    // Derived operators: none
    nint Size();
}

} // end text_package
