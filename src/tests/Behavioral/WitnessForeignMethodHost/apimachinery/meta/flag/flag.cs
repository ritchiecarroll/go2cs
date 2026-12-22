namespace go.WitnessForeignMethodHost.apimachinery.meta;

partial class flag_package {

internal static map<@string, @string> names = new map<@string, @string>{["n"] = "name", ["ns"] = "namespace"};

public static @string Long(@string @short) { return names[@short]; }

} // end flag_package
