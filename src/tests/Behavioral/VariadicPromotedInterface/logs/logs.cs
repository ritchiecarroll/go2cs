namespace go.VariadicPromotedInterface;

using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸstring = variadic<@string>;

partial class logs_package {

partial interface Logger {
    void Logf(@string format, params ꓸꓸꓸany argsʗp);
    nint Count(params ꓸꓸꓸstring namesʗp);
}

partial struct Base {
    /*embed*/ public Logger Logger;
    public nint ID;
}

} // end logs_package
