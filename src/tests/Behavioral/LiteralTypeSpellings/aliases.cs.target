global using C = go.@string;
global using localAliases_C = int;
global using localAliases_Cᴛ1 = uint;
global using localAliases_D = int;
global using localAliases_E = int;
global using firstC_C = int;
global using secondC_C = int;
global using thirdC_C = sbyte;

namespace go;

using fmt = fmt_package;

partial class main_package {

internal partial struct localAliases_first /*dyn*/ {
    /*embed*/ public localAliases_C C;
}

internal partial struct localAliases_firstField /*dyn*/ {
    public localAliases_C F;
}

internal partial struct localAliases_type /*dyn*/ {
    /*embed*/ public localAliases_Cᴛ1 C;
}

internal partial struct localAliases_typeᴛ1 /*dyn*/ {
    public localAliases_Cᴛ1 F;
}

internal partial struct localAliases_typeᴛ2 /*dyn*/ {
    /*embed*/ public C C;
}

internal static void localAliases() {
    var m = new map<any, @string>{};
    any first = default, firstField = default;
    {
        first = new localAliases_first(1);
        firstField = new localAliases_firstField(1);
        var s = new localAliases_firstField(1);
        s.F = (localAliases_C)5;
        fmt.Println(s.F, s);
        m[first] = "int32";
        var (_, ok) = first._<localAliases_first>(ᐧ);
        fmt.Println(ok);
    }
    {
        any second = new localAliases_type(1);
        any secondField = new localAliases_typeᴛ1(1);
        var s = new localAliases_typeᴛ1(1);
        s.F = (localAliases_Cᴛ1)4000000000U;
        fmt.Println(s.F, s, AreEqual(first, second), AreEqual(firstField, secondField));
        m[second] = "uint32";
        var (_, ok) = first._<localAliases_type>(ᐧ);
        fmt.Println(ok);
    }
    any pkg = new localAliases_typeᴛ2("x");
    m[pkg] = "string";
    fmt.Println(len(m), AreEqual(pkg, first));
    {
        var (a, b) = ((any)new localAliases_firstField(3), (any)new localAliases_firstField(3));
        fmt.Println(AreEqual(a, b), AreEqual(a, ((any)new localAliases_firstField(3))));
    }
}

internal partial struct firstC_type /*dyn*/ {
    /*embed*/ public firstC_C C;
}

internal static any firstC() {
    return new firstC_type(1);
}

internal partial struct secondC_type /*dyn*/ {
    /*embed*/ public secondC_C C;
}

internal static any secondC() {
    return new secondC_type(1);
}

internal partial struct thirdC_type /*dyn*/ {
    /*embed*/ public thirdC_C C;
}

internal static any thirdC() {
    return new thirdC_type(1);
}

} // end main_package
