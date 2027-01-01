namespace go;

using lib = TermMethodIndirectBinding.lib_package;
using fmt = fmt_package;
using strings = strings_package;
using System.Runtime.CompilerServices;
using TermMethodIndirectBinding;

partial class main_package {

public partial interface numStringer<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string String();
}

internal static partial @string sumAndJoin<T>(slice<T> xs)
    where T : numStringer<T>, new()
{
    var parts = slice<@string>([]);
    T sum = builtin.GoZero<T>();
    foreach (var (_, x) in range(xs)) {
        parts = append(parts, x.String());
        sum += x;
    }
    return strings.Join(parts, ",") + "="u8 + sum.String();
}

internal static partial @string one<T>(T x)
    where T : numStringer<T>, new()
{ return x.String(); }

internal static partial @string arr<T>(/*[2]*/ array<T> xs)
    where T : numStringer<T>, new()
{
    xs = xs.Clone();

    return xs[0].String() + xs[1].String();
}

internal static partial @string mp<T>(map<@string, T> m)
    where T : numStringer<T>, new()
{ return m["k"].String(); }
internal static partial @string ptr<T>(ref T p)
    where T : numStringer<T>, new()
{ return (p).String(); }
internal static partial @string ch<T>(channel<T> c)
    where T : numStringer<T>, new()
{ return (ᐸꟷ(c)).String(); }
internal static partial @string fn<T>(Func<T> f)
    where T : numStringer<T>, new()
{ return f().String(); }

internal static T ret<T>()
    where T : /* interface{~int} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    T z = builtin.GoZero<T>();
    return z + builtin.ConvertToType<T>(7);
}

internal static partial @string sink<T>(Func<T, @string> f)
    where T : /* interface{~int} */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return f(builtin.ConvertToType<T>(5)); }

internal partial interface inlineSum_T<ΔT> /*dyn; operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string String();
}

internal static partial @string inlineSum<T>(slice<T> xs)
    where T : inlineSum_T<T>, new()
{
    T sum = builtin.GoZero<T>();
    foreach (var (_, x) in range(xs)) {
        sum += x;
    }
    return sum.String();
}

internal static @string outer<T>(slice<T> xs)
    where T : numStringer<T>, new()
{ return "<"u8 + sumAndJoin(xs) + ">"u8; }

partial struct holder<T>
    where T : numStringer<T>, new()
{
    internal T v;
}

internal static partial @string fld<T>(holder<T> h)
    where T : numStringer<T>, new()
{ return h.v.String(); }

partial struct Box<T>
    where T : numStringer<T>, new()
{
    internal T v;
}

public static partial @string Show<T>(this Box<T> b)
    where T : numStringer<T>, new()
{ return b.v.String(); }

partial struct aInt /*num:nint*/;

internal static @string String(this aInt g) { return fmt.Sprintf("a%d"u8, (nint)g); }

partial struct bInt /*num:nint*/;

internal static @string String(this bInt g) { return fmt.Sprintf("b%d"u8, (nint)g); }

partial struct cInt /*num:nint*/;

internal static @string String(this cInt g) { return fmt.Sprintf("c%d"u8, (nint)g); }

partial struct dInt /*num:nint*/;

internal static @string String(this dInt g) { return fmt.Sprintf("d%d"u8, (nint)g); }

partial struct eInt /*num:nint*/;

internal static @string String(this eInt g) { return fmt.Sprintf("e%d"u8, (nint)g); }

partial struct fInt /*num:nint*/;

internal static @string String(this fInt g) { return fmt.Sprintf("f%d"u8, (nint)g); }

partial struct gInt /*num:nint*/;

internal static @string String(this gInt g) { return fmt.Sprintf("g%d"u8, (nint)g); }

partial struct hInt /*num:nint*/;

internal static @string String(this hInt g) { return fmt.Sprintf("h%d"u8, (nint)g); }

partial struct iInt /*num:nint*/;

internal static @string String(this iInt g) { return fmt.Sprintf("i%d"u8, (nint)g); }

partial struct jInt /*num:nint*/;

internal static @string String(this jInt g) { return fmt.Sprintf("j%d"u8, (nint)g); }

partial struct kInt /*num:nint*/;

internal static @string String(this kInt g) { return fmt.Sprintf("k%d"u8, (nint)g); }

partial struct lInt /*num:nint*/;

internal static @string String(this lInt g) { return fmt.Sprintf("l%d"u8, (nint)g); }

partial struct mInt /*num:nint*/;

internal static @string String(this mInt g) { return fmt.Sprintf("m%d"u8, (nint)g); }

partial struct nInt /*num:nint*/;

internal static @string String(this nInt g) { return fmt.Sprintf("n%d"u8, (nint)g); }

partial struct oInt /*num:nint*/;

internal static @string String(this oInt g) { return fmt.Sprintf("o%d"u8, (nint)g); }

partial struct pInt /*num:nint*/;

internal static @string String(this pInt g) { return fmt.Sprintf("p%d"u8, (nint)g); }

partial struct qInt /*num:nint*/;

internal static @string String(this qInt g) { return fmt.Sprintf("q%d"u8, (nint)g); }

partial struct rInt /*num:nint*/;

internal static @string String(this rInt g) { return fmt.Sprintf("r%d"u8, (nint)g); }

internal static partial void main() {
    fmt.Println("slice", sumAndJoin(slice<aInt>([1, 2])));
    fmt.Println("array", arr(array<bInt>([1, 2])));
    fmt.Println("map", mp(new map<@string, cInt>{["k"] = 3}));
    dInt d = (dInt)4;
    fmt.Println("ptr", ptr(ref d));
    var c = new channel<eInt>(1);
    c.ᐸꟷ(5);
    fmt.Println("chan", ch(c));
    fmt.Println("func", fn([GoFunc("main.func1")] fInt () => 6));
    fmt.Println("ret", ret<gInt>().String());
    fmt.Println("field", fld(new holder<hInt>(v: 8)));
    fmt.Println("explicit", sumAndJoin<iInt>(slice<iInt>([1, 2])));
    fmt.Println("type", new Box<jInt>(v: 9).Show());
    fmt.Println("direct", one((kInt)10));
    var calls = new Func<@string>[]{[MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => sumAndJoin(slice<lInt>([1, 3]))}.slice();
    fmt.Println("funclit", calls[0]());
    fmt.Println("both", one((mInt)1), sumAndJoin(slice<mInt>([2, 3])));
    fmt.Println("param", sink([GoFunc("main.func3")] (nInt x) => x.String() + "!"u8));
    fmt.Println("inline", inlineSum(slice<oInt>([2, 4])));
    fmt.Println("forward", outer(slice<pInt>([1, 1])));
    fmt.Println("forward2", outer(slice<qInt>([3])), one((qInt)4));
    fmt.Println("import", lib.Join<rInt, lib.ShowerΔshapeDyn<rInt>>(slice<rInt>([1, 2])));
    fmt.Println("lib type", lib.Join<lib.Mark, lib.ShowerΔshapeOf<lib.Mark>>(slice<lib.Mark>([3, 4])));
    fmt.Println("lib unexported", lib.Total<lib.Tally, lib.showerΔshapeOf<lib.Tally>>(slice<lib.Tally>([5, 6])));
}

} // end main_package
