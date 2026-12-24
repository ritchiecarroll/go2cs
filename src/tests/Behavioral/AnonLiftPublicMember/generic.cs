namespace go;

using fmt = fmt_package;

partial class main_package {

public partial struct queue_Items<T> /*dyn*/ {
    public T V;
    public mile M;
}

public partial struct queue_at<T> /*dyn*/ {
    public T K;
}

partial struct queue<T> {
    public slice<queue_Items<T>> Items;
    internal queue_at<T> at;
}

internal static void push<T>(this ref queue<T> q, T v) {
    q.Items = append(q.Items, new queue_Items<T>(v.ΔCopy(), 1));
}

public partial struct take_p<T> /*dyn*/ {
    public T Q;
}

internal static T take<T>(ref take_p<T> p) { return p.Q.ΔCopy(); }

public static nint First2<T>(T v)
    where T : /* ~int */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var x = new take_p<T>(v);
    return (nint)builtin.ConvertToUInt64<T>(take<T>(ref x));
}

public static ж<take_p<T>> Hold2<T>(T v) { return Ꮡ(new take_p<T>(v.ΔCopy())); }

public static queue_Items<E> Last<E>(params variadic<E> vʗp) {
    var v = vʗp.sslice();

    queue<E> q = builtin.GoZero<queue<E>, E>();
    foreach (var (_, x) in range(v)) {
        q.push(x);
    }
    return q.Items[len(q.Items) - 1].ΔClone();
}

internal static (B, A) swap<A, B>(ref Couple_In<A, B> p) {
    return (p.Y.ΔCopy(), p.X.ΔCopy());
}

partial struct Couple_In<A, B> /*dyn*/ {
    public A X;
    public B Y;
}

partial struct Couple<A, B> {
    public Couple_In<A, B> In;
}

public static (B, A) Swapped<A, B>(this Couple<A, B> p) {
    p = p.ΔClone();

    return swap<A, B>(ref p.In);
}

public static Couple_In<A, B> Get<A, B>(this Couple<A, B> p) {
    return p.In.ΔClone();
}

public static Couple_In<A, B> Rev<B, A>(A a, B b) {
    return new Couple_In<A, B>(a.ΔCopy(), b.ΔCopy());
}

public partial struct Vals_R0<T> /*dyn*/ {
    public slice<T> A;
    public mile B;
}

public static Vals_R0<T> Vals<T>(params variadic<T> vʗp) {
    var v = vʗp.slice();

    return new Vals_R0<T>(v, 1);
}


partial struct Table_in<T> /*dyn*/ {
    public T H;
}

partial struct Table<T> {
    public slice<queue_at<T>> Rows;
    internal Table_in<T> @in;
}

public static Table_in<T> In<T>(this Table<T> g) { return g.@in.ΔClone(); }

internal static void add<T>(this ref Table<T> g, T k) { g.Rows = append(g.Rows, new queue_at<T>(k.ΔCopy())); }

internal static void generics() {
    var evalᴛ1 = First2<nint>(1);
    var evalᴛ2 = Hold2((@string)"s");
    var evalᴛ3 = Hold2<nint>(2);
    var evalᴛ4 = Last<nint>(1, 2);
    var evalᴛ5 = Last((@string)"a");
    var evalᴛ6 = Vals<nint>(1, 2);
    fmt.Println(evalᴛ1, (~evalᴛ2).Q, evalᴛ3.Value, evalᴛ4.V, evalᴛ5.M, evalᴛ6);
    Couple<nint, @string> p = default;
    (p.In.X, p.In.Y) = (1, "y");
    var (ᴛ1, ᴛ2) = p.Swapped();
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(p.Get(), Rev<bool, @string>((@string)"a", true).Y);
    p.In = p.Get();
    fmt.Printf("%T %v\n"u8, Rev<bool, @string>((@string)"a", true), p);
    Table<@string> g = default;
    g.add((@string)"k");
    var evalᴛ7 = g.In();
    fmt.Println(g, evalᴛ7);
}

} // end main_package
