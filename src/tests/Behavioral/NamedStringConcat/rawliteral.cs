namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct descName /*@string*/;

internal static nint size(this descName n) { return len(n); }

internal static descName takeName(descName n) { return n; }

internal partial struct rawLiteralArm_holder /*dyn*/ {
    internal descName name;
}

internal static void rawLiteralArm() {
    descName n = (descName)(@string)"""
m
n
"""u8.Raw();

    fmt.Println(n == """
m
n
"""u8.Raw(), """
m
n
"""u8.Raw() == n, n != """
x
y
"""u8.Raw());
    descName joined = n + """

z
"""u8.Raw();
    descName prefixed = """
a

"""u8.Raw() + n;
    descName acc = n;
    acc += """

w
"""u8.Raw();
    fmt.Println(len(joined), len(prefixed), len(acc));

    switch (ᐧ) {
    case {} when n == (descName)("""
m
n
"""u8.Raw()): {
        fmt.Println("case multi-line");
        break;
    }}

    var h = new rawLiteralArm_holder(name: """
r
s
"""u8.Raw()
    );
    var names = new map<descName, nint>{["""
k
l
"""u8.Raw()] = 3
    };
    descName assigned = default;
    assigned = """
p
q
"""u8.Raw();
    var evalᴛ1 = h.name.size();
    var evalᴛ2 = takeName("""
u
v
"""u8.Raw());
    var evalᴛ3 = evalᴛ2.size();
    var evalᴛ4 = assigned.size();
    fmt.Println(evalᴛ1, names["""
k
l
"""u8.Raw()], evalᴛ3, evalᴛ4);

    descName b = (descName)(@string)((@string)(new byte[]{0xff}));
    fmt.Println(b == ((@string)(new byte[]{0xff})), ((@string)(new byte[]{0xfe})) != b, len(b + ((@string)(new byte[]{0xfd}))), len(((@string)(new byte[]{0xfc})) + b));
    b += ((@string)(new byte[]{0xfb}));
    fmt.Println(len(b));
}

} // end main_package
