namespace go.GenericHolderForeignConstraint;

using rows = go.GenericHolderForeignConstraint.text_package;
using text = go.GenericHolderForeignConstraint.text_package;

partial class iterators_package {

partial interface Reader<R, E> 
    /* where R : rows.Row[R, E] (not a C# clause: a pointer does not implement rows.Row[R, E]) */
    where R : /* interface{~[]E} */ ISlice<E>, ISupportMake<R>, ISliceWrap<R, E>, new(){
    E Read(R _);
    nint Sum(params variadic<R> rowsʗp);
}

partial interface Walker<T> 
    where T : /* rows.Text */ IByteSeq<T, byte>, new(){
    nint Walk(T _);
}

public static partial (E e, bool ok) ReadBy<R, E, RΔRow>(any by, R row)
    where R : /* interface{~[]E} */ ISlice<E>, ISupportMake<R>, ISliceWrap<R, E>, new()
    where RΔRow : struct, textꓸRowΔshape<R, R, E>
{
    E e = builtin.GoZero<E>();
    bool ok = default;

    (var reader, ok) = by._<Reader<R, E>>(ᐧ);

    if (ok) {
        e = reader.Read(row);
    }

    return (e, ok);
}

public static partial nint WalkBy<T>(any by, T text)
    where T : /* rows.Text */ IByteSeq<T, byte>, new()
{
    switch (by.type()) {
    case {} Δwalker when Δwalker._<Walker<T>>(out var walker): {
        return walker.Walk(text);
    }
    default: {
        var walker = by;
        return -1;
    }}
}

} // end iterators_package
