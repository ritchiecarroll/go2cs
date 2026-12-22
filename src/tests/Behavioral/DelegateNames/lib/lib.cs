namespace go.DelegateNames;

partial class lib_package {

public delegate @string Handler(@string _);

internal static partial @string ΔInvoke⁔(/*this*/ Handler h, @string s) { return "lib["u8 + h(s) + "]"u8; }

internal static partial @string ΔTarget⁔(/*this*/ Handler h) { return "lib target "u8 + h("t"); }

partial interface Invoker {
    @string Invoke(@string _);
}

partial struct Action {
    public @string Name;
}

partial struct Middle {
    /*embed*/ public Handler Handler;
    public nint N;
}

partial struct Boxed {
    /*embed*/ public ж<Handler> Handler;
}

} // end lib_package
