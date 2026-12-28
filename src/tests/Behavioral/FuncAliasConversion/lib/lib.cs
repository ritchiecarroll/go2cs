global using Handler = System.Func<go.@string, go.@string>;
global using Pair = go.Funcꓸꓸꓸ<nint, go.@string, (nint, go.error)>;

namespace go.FuncAliasConversion;

partial class lib_package {

public delegate @string Named(@string _);

public static partial @string Use(Handler h) { return h("used"); }

} // end lib_package
