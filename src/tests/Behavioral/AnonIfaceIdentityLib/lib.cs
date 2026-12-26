namespace go;

using fmt = fmt_package;

partial class AnonIfaceIdentityLib_package {

partial interface Finder {
    (nint, error) FindByName(@string name);
    (@string, error) FindByNumber(nint n);
}

public partial interface Options_Resolver /*dyn*/ {
    (nint, error) FindByName(@string name);
    (@string, error) FindByNumber(nint n);
}

partial struct Options {
    public Options_Resolver Resolver;
    public nint Depth;
}

partial struct Table {
    public nint Base;
}

internal static (nint, error) FindByName⁔(/*this*/ Table t, @string name) { return (t.Base + len(name), default); }

internal static (@string, error) FindByNumber⁔(/*this*/ Table t, nint n) {
    if (n < 0) {
        return ("", fmt.Errorf("negative %d"u8, n));
    }
    return (fmt.Sprintf("n%d"u8, n + t.Base), default);
}

public static partial @string Use(Options o) {
    if (o.Resolver == nil) {
        return "nil resolver";
    }
    var (i, _) = o.Resolver.FindByName("abc");
    var (s, _) = o.Resolver.FindByNumber(o.Depth);
    return fmt.Sprintf("%d %s"u8, i, s);
}

public static Options_Resolver Get(Options o) {
    return o.Resolver;
}

} // end AnonIfaceIdentityLib_package
