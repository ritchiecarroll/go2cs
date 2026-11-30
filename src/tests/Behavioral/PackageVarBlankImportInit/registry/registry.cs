namespace go.PackageVarBlankImportInit;

partial class registry_package {

internal static slice<@string> names;

public static bool Register(@string name) {
    names = append(names, name);
    return true;
}

public static slice<@string> Names() { return names; }

} // end registry_package
