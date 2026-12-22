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

    fmt.Println(n == ((descName)"""
m
n
"""u8.Raw()), ((descName)"""
m
n
"""u8.Raw()) == n, n != ((descName)"""
x
y
"""u8.Raw()));
    descName joined = n + ((descName)"""

z
"""u8.Raw());
    descName prefixed = ((descName)"""
a

"""u8.Raw()) + n;
    descName acc = n;
    acc += ((descName)"""

w
"""u8.Raw());
    fmt.Println(len(joined), len(prefixed), len(acc));

    var text = slice<byte>((@string)(((descName)"""

name: "
"""u8.Raw()) + n + ((descName)"""
"
type: "
"""u8.Raw()) + takeName(n) + ((descName)"""
"

"""u8.Raw())));
    fmt.Println(len(text), (@string)text);

    descName typed = "k"u8;
    fmt.Println(n < ((descName)"""
z
z
"""u8.Raw()), n == ((descName)("""
m
n
"""u8.Raw())), len(typed + ((descName)"""

t
"""u8.Raw())), len(typed + ((descName)((@string)(new byte[]{0xff})))), len(takeName(typed + ((descName)"""

u

"""u8.Raw()))));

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
    fmt.Println(b == ((descName)((@string)(new byte[]{0xff}))), ((descName)((@string)(new byte[]{0xfe}))) != b, len(b + ((descName)((@string)(new byte[]{0xfd})))), len(((descName)((@string)(new byte[]{0xfc}))) + b));
    b += ((descName)((@string)(new byte[]{0xfb})));
    fmt.Println(len(b));
}

} // end main_package
