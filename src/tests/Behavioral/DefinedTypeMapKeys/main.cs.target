namespace go;

using fmt = fmt_package;
using Δmath = math_package;
using user = os.user_package;
using os;

partial class main_package {

partial struct Name /*@string*/;
partial struct ID /*num:nint*/;
partial struct Temp /*num:float64*/;
partial struct Cplx /*num:complex128*/;
partial struct Flag /*bool*/;
public partial struct point {
    internal nint x, y;
}
partial struct Ptr /*ж<point>*/;
partial struct Ch /*chan nint*/;
partial struct Pair {
    internal Name n;
    internal ID i;
}
partial struct Copy /*Pair*/;
partial struct Quad /*[2]ID*/;
partial struct Names /*[2]Name*/;
partial struct Label /*@string*/;

internal static void answers<K>(@string name, K a, K same, K other) {
    a = a.ΔCopy();
    same = same.ΔCopy();
    other = other.ΔCopy();

    var m = new map<K, @string>{[a.ΔCopy()] = "a"};
    var (_, self) = m[a, ꟷ];
    var (_, eq) = m[same, ꟷ];
    var (_, ne) = m[other, ꟷ];
    m[same] = "s";
    m[other] = "o";
    nint n = len(m);
    delete(m, a);
    fmt.Println(name, AreEqual(a, same), AreEqual(a, other), self, eq, ne, n, len(m));
}

internal static nint index<K>(slice<K> list, K want) {
    foreach (var (i, k) in range(list)) {
        if (AreEqual(k, want)) {
            return i;
        }
    }
    return -1;
}

partial struct mixed {
    internal Names names;
    internal Flag flag;
    internal Ch ch;
    internal Ptr ptr;
    internal any any;
}

partial struct withFloat {
    internal Name n;
    internal Temp t;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string namespaceˢ = "namespace"u8;
private static readonly @string nameˢ = "name"u8;
private static readonly @string namˢ = "nam"u8;

internal static void semantics() {
    var nan = Δmath.NaN();
    var neg = Δmath.Copysign(0D, -1D);
    var (p, q) = (Ꮡ(new point(1, 2)), Ꮡ(new point(1, 2)));
    var (c, d) = (new channel<nint>(0), new channel<nint>(0));
    answers("Name", (Name)(@string)"x", (Name)slice<byte>([120]), (Name)(@string)"y");
    answers("Name empty", (Name)(@string)""u8, @new<Name>().Value, (Name)(@string)"y");
    answers("Label", (Label)(@string)"x", (Label)(@string)"x", (Label)(@string)"X");
    answers("ID", (ID)1, (ID)1, (ID)(-1));
    answers("Temp NaN", (Temp)nan, (Temp)nan, (Temp)1D);
    answers("Temp zero", (Temp)0D, (Temp)neg, (Temp)1D);
    answers("Cplx NaN", (Cplx)complex(nan, 0D), (Cplx)complex(nan, 0D), (Cplx)1D);
    answers("Cplx zero", (Cplx)0D, (Cplx)complex(neg, neg), (Cplx)1D);
    answers("Flag", (Flag)true, (Flag)true, (Flag)false);
    answers("Ptr", new Ptr(p), new Ptr(p), new Ptr(q));
    answers("Ptr nil", (Ptr)nil, @new<Ptr>().ValueSlot, new Ptr(q));
    answers("Ch", (Ch)c, (Ch)c, (Ch)d);
    answers("Ch nil", (Ch)default, @new<Ch>().ValueSlot, (Ch)d);
    answers("Pair", new Pair((@string)"a", 1), new Pair((@string)"a", 1), new Pair((@string)"a", 2));
    answers("Copy", new Copy(new Pair((@string)"a", 1)), new Copy(new Pair((@string)"a", 1)), new Copy(new Pair((@string)"b", 1)));
    answers("Quad", new Quad(new ID[]{1, 2}.array()), new Quad(new ID[]{1, 2}.array()), new Quad(new ID[]{2, 1}.array()));
    answers("Names", new Names(new Name[]{(@string)"a", (@string)"b"}.array()), new Names(new Name[]{(@string)"a", (@string)"b"}.array()), new Names(new Name[]{(@string)"b", (@string)"a"}.array()));
    answers("[2]Temp NaN", array<Temp>(2, [(Temp)nan]), array<Temp>(2, [(Temp)nan]), array<Temp>(2, [1D]));
    answers("[2]Temp zero", array<Temp>(2, [0D]), array<Temp>(2, [(Temp)neg]), array<Temp>(2, [1D]));
    answers("struct NaN", new withFloat((@string)"a", (Temp)nan), new withFloat((@string)"a", (Temp)nan), new withFloat((@string)"a", 1D));
    answers("struct zero", new withFloat((@string)"a", 0D), new withFloat((@string)"a", (Temp)neg), new withFloat((@string)"a", 1D));
    answers("any Name", (any)((Name)(@string)"x"), (any)((Name)(@string)"x"), (any)(@string)("x"u8));
    answers("any Label", (any)((Label)(@string)"x"), (any)((Label)(@string)"x"), (any)((Name)(@string)"x"));
    answers("any Temp", (any)((Temp)nan), (any)((Temp)nan), (any)nan);
    var z = new map<Temp, nint>{[0D] = 1};
    z[((Temp)neg)] = 2;
    foreach (var (k, v) in z) {
        fmt.Println("zero replaced", Δmath.Signbit((float64)k), v);
    }
    answers("mixed", new mixed(new Names(new Name[]{(@string)"a"}.array(2)), true, c, p, (Name)(@string)"x"), new mixed(new Names(new Name[]{(@string)"a"}.array(2)), true, c, p, (Name)(@string)"x"), new mixed(new Names(new Name[]{(@string)"a"}.array(2)), true, c, p, (Label)(@string)"x"));
    answers("mixed channel", new mixed(ch: c), new mixed(ch: c), new mixed(ch: d));
    answers("[2]Flag", array<Flag>(2, [true]), array<Flag>([true, false]), array<Flag>([false, true]));
    answers("[1]Ch", array<Ch>([c]), array<Ch>([c]), array<Ch>([d]));
    answers("chan int", c, c, d);
    fmt.Println(index(slice<Name>([(@string)"a", (@string)"b"]), (Name)((@string)"b")), index(slice<Flag>([false, true]), (Flag)(true)), index(slice<Ch>([c, d]), d), index(slice<Temp>([1D, (Temp)nan]), (Temp)nan));
    @string text = "namespace/name";
    var m = new map<Name, nint>{[((Name)(text[..9]))] = 1, [((Name)(text[10..]))] = 2};
    fmt.Println(m[namespaceˢ], m[nameˢ], m[((Name)slice<byte>("name"u8))], m[namˢ], m[""u8]);
}

partial interface failing {
    @string Error();
}

internal partial struct throughInterfaces_held /*dyn*/ {
    internal any v;
}

internal static void throughInterfaces() {
    failing narrow = new user_UnknownUserErrorᴠfailing(((user.UnknownUserError)(@string)"x"));
    error err = new user_UnknownUserErrorᴠerror(((user.UnknownUserError)(@string)"x"));
    var m = new map<any, nint>{[((user.UnknownUserError)(@string)"x")] = 1};
    m[narrow]++;
    m[err]++;
    var n = new map<failing, nint>{[narrow] = 1};
    n[errorᴠfailing.ᐧFrom(err)]++;
    fmt.Println(len(m), m[((any)narrow)], m[((user.UnknownUserError)(@string)"x")], m[(@string)"x"], len(n), n[new user_UnknownUserErrorᴠfailing(((user.UnknownUserError)(@string)"x"))]);
    var h = new map<throughInterfaces_held, nint>{[new(narrow)] = 1};
    fmt.Println(h[new throughInterfaces_held(err)], h[new throughInterfaces_held((user.UnknownUserError)(@string)"x")], h[new throughInterfaces_held((user.UnknownUserError)(@string)"y")]);
}

internal static void main() {
    semantics();
    throughInterfaces();
}

} // end main_package
