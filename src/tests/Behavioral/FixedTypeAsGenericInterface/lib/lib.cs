namespace go.FixedTypeAsGenericInterface;

partial class lib_package {

partial interface I<T> 
    where T : I<T>{
    bool Same(T _);
}
partial struct W {
    internal nint n;
}

internal static bool Same⁔(/*this*/ ж<W> Ꮡw, ж<W> o) { return Ꮡw == o; }

partial interface Option<T> {
    @string Name();
}
partial struct Some<T> {
    public T V;
}

internal static @string Name⁔<T>(/*this*/ Some<T> s) { return "lib some"; }

partial struct Couple<A, B> {
    public A ΔA;
    public B ΔB;
}

internal static @string Name⁔<A, B>(/*this*/ Couple<A, B> c) { return "lib couple"; }

partial struct PCouple<A, B> {
    public @string S;
}

internal static @string Name⁔<A, B>(/*this*/ ref PCouple<A, B> p) { return p.S; }

} // end lib_package
