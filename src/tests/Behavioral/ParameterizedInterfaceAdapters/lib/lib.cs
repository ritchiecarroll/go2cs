namespace go.ParameterizedInterfaceAdapters;

partial class lib_package {

partial interface Option<T> {
    @string Name();
}

partial interface Getter<K, V> {
    V Get();
}

partial struct Some<T> {
    public T V;
}

internal static @string Name⁔<T>(/*this*/ Some<T> _) { return "lib some"; }
internal static T Get⁔<T>(/*this*/ Some<T> s) { return s.V.ΔCopy(); }

partial struct Ptr<T> {
    public T V;
}

internal static @string Name⁔<T>(/*this*/ ref Ptr<T> p) { return "lib ptr"; }

internal static slice<T> Get⁔<T>(/*this*/ ref Ptr<T> p) {
    assign(ref p.V, @new<T>().ValueSlot);
    return [p.V.ΔCopy()];
}

partial struct One {
}

internal static nint Get⁔(/*this*/ One _) { return 100; }

partial interface J<T> 
    where T : J<T>{
    bool Same(T _);
}

partial interface Pick<T> {
    @string Take(T _);
    nint Many(params variadic<T> ʗp);
    @string Two(nint _Δp0, T _Δp1);
}

public static partial bool Ask<T>(T x, T y)
    where T : J<T>
{ return x.Same(y); }

partial struct Duo<A, B> {
    public A ΔA;
    public B ΔB;
}

internal static A First⁔<A, B>(/*this*/ Duo<A, B> d) { return d.ΔA.ΔCopy(); }
internal static B Text⁔<A, B>(/*this*/ Duo<A, B> d) { return d.ΔB.ΔCopy(); }
internal static void Set⁔<A, B>(/*this*/ ref Duo<A, B> d, B v) { assign(ref d.ΔB, v); }

public delegate B Conv<A, B>(A _);

internal static partial B Text⁔<A, B>(/*this*/ Conv<A, B> f) { return f(@new<A>().ValueSlot); }

partial interface Texter {
    @string Text();
}

partial interface Setter :
    Texter
{
    void Set(@string _);
}

partial interface Headed<K> {
    K First();
    @string Text();
}

} // end lib_package
