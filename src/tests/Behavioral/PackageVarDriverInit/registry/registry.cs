namespace go.PackageVarDriverInit;

partial class registry_package {

internal static map<@string, @string> drivers = new map<@string, @string>{};

public static void Register(@string name, @string status) { drivers[name] = status; }

public static @string Open(@string name) {
    var (s, ok) = drivers[name, ꟷ]; if (ok) {
        return name + ":"u8 + s;
    }
    return name + ":unknown driver"u8;
}

} // end registry_package
