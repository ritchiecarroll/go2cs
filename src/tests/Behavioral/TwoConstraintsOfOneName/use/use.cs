namespace go.TwoConstraintsOfOneName;

using aapi = go.TwoConstraintsOfOneName.a.api_package;
using bapi = go.TwoConstraintsOfOneName.b.api_package;
using go.TwoConstraintsOfOneName.a;
using go.TwoConstraintsOfOneName.b;

partial class use_package {

partial struct Lister<T, TΔObject>
    where TΔObject : struct, TwoConstraintsOfOneName_a_apiꓸObjectΔshape<T>
{
    public slice<T> Items;
}
partial struct ListerB<T, TΔObject>
    where TΔObject : struct, TwoConstraintsOfOneName_b_apiꓸObjectΔshape<T>
{
    public slice<T> Items;
}

internal static partial @string First⁔<T, TΔObject>(/*this*/ Lister<T, TΔObject> l)
    where TΔObject : struct, TwoConstraintsOfOneName_a_apiꓸObjectΔshape<T>
{ return TΔObject.Namea(l.Items[0]); }
internal static partial @string First⁔<T, TΔObject>(/*this*/ ListerB<T, TΔObject> l)
    where TΔObject : struct, TwoConstraintsOfOneName_b_apiꓸObjectΔshape<T>
{ return TΔObject.Nameb(l.Items[0]); }

public static partial @string KindA<T, TΔObject>(aapi.ListFunc<T> list)
    where TΔObject : struct, TwoConstraintsOfOneName_a_apiꓸObjectΔshape<T>
{
    return TΔObject.Namea(list()[0]);
}
public static partial @string KindB<T, TΔObject>(bapi.ListFunc<T> list)
    where TΔObject : struct, TwoConstraintsOfOneName_b_apiꓸObjectΔshape<T>
{
    return TΔObject.Nameb(list()[0]);
}

partial struct item {
    internal @string s;
}

internal static @string Namea⁔(/*this*/ ref item i) { return "use a "u8 + i.s; }
internal static @string Nameb⁔(/*this*/ ref item i) { return "use b "u8 + i.s; }

public static @string Here() {
    var i = Ꮡ(new item("i"));
    var iʗ1 = i;

    var iʗ2 = i;
    return KindA<ж<item>, itemжTwoConstraintsOfOneName_a_apiꓸObjectΔshape>([GoFunc("Here.func1")] () => slice<ж<item>>([iʗ1])) + KindB<ж<item>, itemжTwoConstraintsOfOneName_b_apiꓸObjectΔshape>([GoFunc("Here.func2")] () => slice<ж<item>>([iʗ2])) + new ListerB<ж<item>, itemжTwoConstraintsOfOneName_b_apiꓸObjectΔshape>([i]).First();
}

} // end use_package
