namespace go.UnnamedTypeHomes;

using lib = go.UnnamedTypeHomes.lib_package;
using go.UnnamedTypeHomes;

partial class next_package {

public static any Pointer() { return Ꮡ(new UnnamedTypeHomes.lib_package.Values_x(10)); }

public static bool Is(any v) {
    var (_, ok) = v._<ж<UnnamedTypeHomes.lib_package.Values_x>>(ᐧ);
    return ok;
}

public partial struct Own_type /*dyn*/ {
    public nint Own;
}

public static any Own() { return Ꮡ(new Own_type(new lib.P(N: 11).N)); }

} // end next_package
