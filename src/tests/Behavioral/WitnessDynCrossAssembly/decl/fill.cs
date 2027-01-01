namespace go.WitnessDynCrossAssembly;

using ꓸꓸꓸstring = variadic<@string>;

partial class decl_package {

partial interface Setter<T> {
    //  Type constraints: *T
    // Derived operators: none
    void Set(@string _);
}

public static partial slice<T> Fill<T, PTΔSetter>(params ꓸꓸꓸstring valsʗp)
    /* where PT : Setter[T] (erased: PT renders as ж<T>) */
    where PTΔSetter : struct, SetterΔshape<ж<T>, T>
{
    var vals = valsʗp.sslice();

    var @out = new slice<T>(len(vals));
    foreach (var (i, v) in range(vals)) {
        PTΔSetter.Set(Ꮡ(@out, i), v);
    }
    return @out;
}

internal static void Set⁔(/*this*/ ref L l, @string s) { l.N = "L:"u8 + s; }

public static readonly ж<slice<L>> ᏑOwn = new StaticBox<slice<L>>(Fill<L, LжSetterΔshape>("x"));
public static ref slice<L> Own => ref ((StaticBox<slice<L>>)ᏑOwn).ValueSlot;

} // end decl_package
