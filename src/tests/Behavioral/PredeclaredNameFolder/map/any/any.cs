namespace go.PredeclaredNameFolder.Δmap;

using conv = go.PredeclaredNameFolder.Δstring.conv_package;
using go.PredeclaredNameFolder.Δstring;

partial class any_package {

partial struct M /*map[@string, any]*/;

public static (M, error) Make(any v) { return (new M(new map<@string, any>{["k"] = v, ["s"] = ((conv.S)(@string)"z")}), default); }

} // end any_package
