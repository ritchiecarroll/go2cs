namespace go;

using fmt = fmt_package;
using iterators = GenericHolderForeignConstraint.iterators_package;
using text = GenericHolderForeignConstraint.text_package;
using GenericHolderForeignConstraint;
using ꓸꓸꓸcells = variadic<main_package.cells>;
using ꓸꓸꓸnames = variadic<main_package.names>;

partial class main_package {

partial struct cells /*[]nint*/;

internal static nint Size(this cells c) { return len(c); }

partial struct names /*[]@string*/;

internal static nint Size(this names n) { return len(n); }

partial struct first {
    internal nint skip;
}

internal static nint Read(this first f, cells c) { return c[f.skip]; }

internal static nint /*n*/ Sum(this first f, params ꓸꓸꓸcells rowsʗp) {
    nint n = default;
    var rows = rowsʗp.sslice();

    foreach (var (_, row) in range(rows)) {
        n += row.Size();
    }
    return n;
}

partial struct last {
    internal nint calls;
}

internal static @string Read(this ref last l, names n) {
    l.calls++;
    return n[len(n) - 1];
}

internal static nint Sum(this ref last l, params ꓸꓸꓸnames rowsʗp) {
    var rows = rowsʗp.sslice();

    return len(rows);
}

internal static nint Walk(this ref last l, @string s) {
    l.calls++;
    return len(s);
}

partial interface local<R, E> 
    where R : text.Row<R, E>, ISlice<E>, ISupportMake<R>, ISliceWrap<R, E>, new(){
    E Read(R _);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string fourˢ = "four"u8;

internal static partial void readers() {
    iterators.Reader<cells, nint> r = new first(1);
    fmt.Println(r.Read(new cells(new nint[]{3, 4}.slice())), r.Sum(new cells(new nint[]{1}.slice()), new cells(new nint[]{2, 3}.slice())));
    local<cells, nint> l = iterators_Readerᴠlocal<cells, nint>.ᐧFrom(r);
    fmt.Println(l.Read(new cells(new nint[]{5, 6}.slice())));
    var (ᴛ1, ᴛ2) = iterators.ReadBy<cells, nint, iterators.textꓸRowΔshapeDyn<cells, cells, nint>>(new first(0), new cells(new nint[]{7, 8}.slice()));
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = iterators.ReadBy<cells, nint, iterators.textꓸRowΔshapeDyn<cells, cells, nint>>(Ꮡ(new last()), new cells(new nint[]{7, 8}.slice()));
    fmt.Println(ᴛ3, ᴛ4);
    var at = Ꮡ(new last());
    var (ᴛ5, ᴛ6) = iterators.ReadBy<names, @string, iterators.textꓸRowΔshapeDyn<names, names, @string>>(at.OrTypedNil(), new names(new @string[]{"a", "b"}.slice()));
    fmt.Println(ᴛ5, ᴛ6);
    fmt.Println(iterators.WalkBy(at.OrTypedNil(), fourˢ), iterators.WalkBy(at.OrTypedNil(), slice<byte>("x"u8)), at.calls);
}

} // end main_package
