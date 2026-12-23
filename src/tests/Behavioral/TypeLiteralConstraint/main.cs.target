namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Bytes<ΔT> {
    //  Type constraints: []byte
    // Derived operators: none
}
partial interface Table<ΔT> {
    //  Type constraints: map[string]int
    // Derived operators: none
}
partial interface Callback<ΔT> {
    //  Type constraints: func(int) int
    // Derived operators: none
}
partial interface Queue<ΔT> {
    //  Type constraints: chan int
    // Derived operators: none
}
partial interface Quad<ΔT> {
    //  Type constraints: [4]int
    // Derived operators: none
}
partial interface Point<ΔT> {
    //  Type constraints: struct{ X, Y int }
    // Derived operators: none
}
partial interface Nested<ΔT> {
    //  Type constraints: Bytes
    // Derived operators: none
}
partial interface Of<E> {
    //  Type constraints: []E
    // Derived operators: none
}
partial interface TableOf<K, V> {
    //  Type constraints: map[K]V
    // Derived operators: none
}
partial interface Either<ΔT> {
    //  Type constraints: map[string]int | map[string]string
    // Derived operators: none
}

internal static nint length(slice<byte> b) { return len(b); }

internal static nint bytesOf<T>(T t)
    where T : /* Bytes */ ISlice<byte>, ISupportMake<T>, ISliceWrap<T, byte>, new()
{
    t[0] = (byte)'x';
    return length(new slice<byte>(t)) + len(t);
}

internal static bool zero<T>()
    where T : /* Bytes */ ISlice<byte>, ISupportMake<T>, ISliceWrap<T, byte>, new()
{
    T t = builtin.GoZero<T>();
    return t.IsNil && length(new slice<byte>(t)) == 0;
}

internal static @string nested<T>(T t)
    where T : /* Nested */ ISlice<byte>, ISupportMake<T>, ISliceWrap<T, byte>, new()
{ return (@string)new slice<byte>(t); }

internal static nint table<T>(T t)
    where T : /* Table */ IMap<@string, nint>, ISupportMake<T>, new()
{
    t["n"u8]++;
    nint total = 0;
    foreach (var (_, v) in t) {
        total += v;
    }
    return total + len(t);
}

internal static nint queue<T>(T q)
    where T : /* Queue */ IChannel<nint>, ISupportMake<T>, new()
{
    q.Send(7);
    return q.Receive();
}

internal static nint quad<T>(T a)
    where T : /* Quad */ IArray<nint>, new()
{ return a[1] + len(a); }

internal static @string point<T>(T p)
    where T : /* Point */ new()
{
    p = p.ΔCopy();

    return fmt.Sprint((p).OrTypedNilOf());
}

internal static slice<E> elements<S, E>(S s)
    where S : /* Of[E] */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return new slice<E>(appendꓸꓸꓸ<S, E>(s, s)); }

internal static (V, bool) keys<M, K, V>(M m, K k)
    where M : /* TableOf[K, V] */ IMap<K, V>, ISupportMake<M>, new()
{
    var (v, ok) = m[k, builtin.GoZero<V>, ꟷ].ΔCopy();
    return (v, ok);
}

internal static nint either<M>(M m)
    where M : /* Either */ IMap<@string, @string>, ISupportMake<M>, new()
{ return len(m); }

internal partial struct main_p /*dyn*/ {
    public nint X, Y;
}

internal static void main() {
    var b = slice<byte>("abc"u8);
    var evalᴛ1 = bytesOf(b);
    var evalᴛ2 = zero<slice<byte>>();
    var evalᴛ3 = slice<byte>("nested"u8);
    var evalᴛ4 = nested(evalᴛ3);
    fmt.Println(evalᴛ1, (@string)b, evalᴛ2, evalᴛ4);
    fmt.Println(table(new map<@string, nint>{["a"] = 1, ["b"] = 2}));
    fmt.Println(queue(new channel<nint>(1)), quad(array<nint>(4, [1, 2])));
    fmt.Println(point(new main_p(3, 4)));
    fmt.Println(elements<slice<@string>, @string>(slice<@string>(["e"])), either(new map<@string, @string>{["a"] = "b"}));
    var (ᴛ1, ᴛ2) = keys<map<@string, bool>, @string, bool>(new map<@string, bool>{["k"] = true}, (@string)"k");
    fmt.Println(ᴛ1, ᴛ2);
}

} // end main_package
