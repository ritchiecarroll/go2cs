namespace go;

using fmt = fmt_package;
using aapi = TwoConstraintsOfOneName.a.api_package;
using bapi = TwoConstraintsOfOneName.b.api_package;
using use = TwoConstraintsOfOneName.use_package;
using TwoConstraintsOfOneName;
using TwoConstraintsOfOneName.a;
using TwoConstraintsOfOneName.b;

partial class main_package {

partial struct item {
    internal @string s;
}

internal static @string Namea(this ref item i) { return "a "u8 + i.s; }
internal static @string Nameb(this ref item i) { return "b "u8 + i.s; }

partial struct val /*@string*/;

internal static @string Namea(this val v) { return "va "u8 + ((@string)v); }
internal static @string Nameb(this val v) { return "vb "u8 + ((@string)v); }

internal static partial @string kindOf<T, TΔObject>(aapi.ListFunc<T> list)
    where TΔObject : struct, TwoConstraintsOfOneName_a_apiꓸObjectΔshape<T>
{ return TΔObject.Namea(list()[0]); }
internal static partial @string kindOf2<T, TΔObject>(bapi.ListFunc<T> list)
    where TΔObject : struct, TwoConstraintsOfOneName_b_apiꓸObjectΔshape<T>
{ return TΔObject.Nameb(list()[0]); }

partial struct holdA<T, TΔObject>
    where TΔObject : struct, TwoConstraintsOfOneName_a_apiꓸObjectΔshape<T>
{
    internal T x;
}
partial struct holdB<T, TΔObject>
    where TΔObject : struct, TwoConstraintsOfOneName_b_apiꓸObjectΔshape<T>
{
    internal T x;
}

internal static partial @string name<T, TΔObject>(this holdA<T, TΔObject> h)
    where TΔObject : struct, TwoConstraintsOfOneName_a_apiꓸObjectΔshape<T>
{ return TΔObject.Namea(h.x); }
internal static partial @string name<T, TΔObject>(this holdB<T, TΔObject> h)
    where TΔObject : struct, TwoConstraintsOfOneName_b_apiꓸObjectΔshape<T>
{ return TΔObject.Nameb(h.x); }

internal static Func<slice<T>> list<T>(params variadic<T> xsʗp) {
    var xs = xsʗp.slice();

    var xsʗ1 = xs;
    return [GoFunc("list[...].func1")] () => xsʗ1;
}

internal static void main() {
    var i = Ꮡ(new item("x"));
    fmt.Println(kindOf<ж<item>, itemжTwoConstraintsOfOneName_a_apiꓸObjectΔshape>(((list(i)) is {} fnᴛ1 ? new aapi.ListFunc<ж<item>>(fnᴛ1) : null)), kindOf2<ж<item>, itemжTwoConstraintsOfOneName_b_apiꓸObjectΔshape>(((list(i)) is {} fnᴛ2 ? new bapi.ListFunc<ж<item>>(fnᴛ2) : null)), kindOf<val, TwoConstraintsOfOneName_a_apiꓸObjectΔshapeOf<val>>(((list((val)(@string)"v")) is {} fnᴛ3 ? new aapi.ListFunc<val>(fnᴛ3) : null)), kindOf2<val, TwoConstraintsOfOneName_b_apiꓸObjectΔshapeOf<val>>(((list((val)(@string)"v")) is {} fnᴛ4 ? new bapi.ListFunc<val>(fnᴛ4) : null)));
    fmt.Println(new holdA<ж<item>, itemжTwoConstraintsOfOneName_a_apiꓸObjectΔshape>(i).name(), new holdB<ж<item>, itemжTwoConstraintsOfOneName_b_apiꓸObjectΔshape>(i).name(), new holdA<val, TwoConstraintsOfOneName_a_apiꓸObjectΔshapeOf<val>>((@string)"h").name(), new holdB<val, TwoConstraintsOfOneName_b_apiꓸObjectΔshapeOf<val>>((@string)"h").name());
    fmt.Println(use.KindA<ж<item>, use.TwoConstraintsOfOneName_a_apiꓸObjectΔshapeDyn<ж<item>>>(((list(i)) is {} fnᴛ5 ? new aapi.ListFunc<ж<item>>(fnᴛ5) : null)), use.KindB<ж<item>, use.TwoConstraintsOfOneName_b_apiꓸObjectΔshapeDyn<ж<item>>>(((list(i)) is {} fnᴛ6 ? new bapi.ListFunc<ж<item>>(fnᴛ6) : null)));
    fmt.Println(new use.Lister<ж<item>, use.TwoConstraintsOfOneName_a_apiꓸObjectΔshapeDyn<ж<item>>>(Items: [i]).First(), new use.ListerB<val, use.TwoConstraintsOfOneName_b_apiꓸObjectΔshapeDyn<val>>(Items: [(@string)"l"]).First(), use.Here());
    var (an, bn) = (Ꮡ(new aapi.Node()), Ꮡ(new bapi.Node()));
    fmt.Println(kindOf<ж<aapi.Node>, TwoConstraintsOfOneName_a_apiꓸNodeжTwoConstraintsOfOneName_a_apiꓸObjectΔshape>(((list(an)) is {} fnᴛ7 ? new aapi.ListFunc<ж<aapi.Node>>(fnᴛ7) : null)), kindOf2<ж<aapi.Node>, TwoConstraintsOfOneName_a_apiꓸNodeжTwoConstraintsOfOneName_b_apiꓸObjectΔshape>(((list(an)) is {} fnᴛ8 ? new bapi.ListFunc<ж<aapi.Node>>(fnᴛ8) : null)), kindOf<ж<bapi.Node>, TwoConstraintsOfOneName_b_apiꓸNodeжTwoConstraintsOfOneName_a_apiꓸObjectΔshape>(((list(bn)) is {} fnᴛ9 ? new aapi.ListFunc<ж<bapi.Node>>(fnᴛ9) : null)), kindOf2<ж<bapi.Node>, TwoConstraintsOfOneName_b_apiꓸNodeжTwoConstraintsOfOneName_b_apiꓸObjectΔshape>(((list(bn)) is {} fnᴛ10 ? new bapi.ListFunc<ж<bapi.Node>>(fnᴛ10) : null)));
    fmt.Println(kindOf<aapi.Val, TwoConstraintsOfOneName_a_apiꓸValᴠTwoConstraintsOfOneName_a_apiꓸObjectΔshape>(((list(new aapi.Val())) is {} fnᴛ11 ? new aapi.ListFunc<aapi.Val>(fnᴛ11) : null)), kindOf2<aapi.Val, TwoConstraintsOfOneName_a_apiꓸValᴠTwoConstraintsOfOneName_b_apiꓸObjectΔshape>(((list(new aapi.Val())) is {} fnᴛ12 ? new bapi.ListFunc<aapi.Val>(fnᴛ12) : null)), kindOf<bapi.Val, TwoConstraintsOfOneName_b_apiꓸValᴠTwoConstraintsOfOneName_a_apiꓸObjectΔshape>(((list(new bapi.Val())) is {} fnᴛ13 ? new aapi.ListFunc<bapi.Val>(fnᴛ13) : null)), kindOf2<bapi.Val, TwoConstraintsOfOneName_b_apiꓸValᴠTwoConstraintsOfOneName_b_apiꓸObjectΔshape>(((list(new bapi.Val())) is {} fnᴛ14 ? new bapi.ListFunc<bapi.Val>(fnᴛ14) : null)));
    fmt.Println(use.KindA<ж<aapi.Node>, use.TwoConstraintsOfOneName_a_apiꓸObjectΔshapeDyn<ж<aapi.Node>>>(((list(an)) is {} fnᴛ15 ? new aapi.ListFunc<ж<aapi.Node>>(fnᴛ15) : null)), use.KindB<ж<bapi.Node>, use.TwoConstraintsOfOneName_b_apiꓸObjectΔshapeDyn<ж<bapi.Node>>>(((list(bn)) is {} fnᴛ16 ? new bapi.ListFunc<ж<bapi.Node>>(fnᴛ16) : null)));
}

} // end main_package
