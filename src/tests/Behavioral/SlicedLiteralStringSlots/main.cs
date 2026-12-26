namespace go;

using fmt = fmt_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct entry {
    internal any val;
    internal @string name;
}

partial struct box<T> {
    internal T v;
}

internal static void set<T>(this ref box<T> b, T v) { global::go.golib.GoValueAssign.CopyInto(ref b.v, v); }

partial interface sink {
    @string put(any _Δp0, @string _Δp1);
}

partial struct printer {
}

internal static @string put(this printer _, any a, @string s) { return fmt.Sprint(a, "/", s); }

internal static T id<T>(T v) {
    v = v.ΔCopy();

    return v;
}

internal static nint count<T>(params variadic<T> vʗp) {
    var v = vʗp.sslice();

    return len(v);
}

internal static V get<K, V>(map<K, V> m, K k) { return m[k, builtin.GoZero<V>].ΔCopy(); }
internal static partial B apply<A, B>(A a, Func<A, B> f) { return f(a); }

internal static void show(params ꓸꓸꓸany aʗp) {
    var a = aʗp;

    fmt.Println(a.ꓸꓸꓸ);
}

internal static any tail(nint i) { return (@string)"abcdef"u8.slice(i); }
internal static (any, @string) split(nint i) { return ((@string)"abcdef"u8.slice(i), (@string)"abcdef"u8.slice(0, i)); }

internal static partial void main() {
    nint i = 1;

    fmt.Println((@string)"hello, world"u8[7..], (@string)"abc"u8.slice(i), (@string)"abc"u8[..], (@string)"abc"u8.slice(i, 2));
    fmt.Printf("%s %v %q %T\n"u8, (@string)"abc"u8.slice(i), (@string)"abc"u8.slice(0, i), (@string)"héllo"u8.slice(i), (@string)"abc"u8.slice(i));
    show((@string)"abc"u8.slice(i), (nint)1);
    sink @out = new printer();
    fmt.Println(@out.put((@string)"abc"u8.slice(i), "abc"u8.slice(0, i)), new printer().put((@string)"abc"u8.slice(i), "abc"u8.slice(0, i)));

    fmt.Println(id((@string)"abc"u8.slice(i)), count((@string)"abc"u8.slice(i), (@string)"abc"u8.slice(0, i)), get(new map<@string, nint>{["bc"] = 7}, (@string)"abc"u8.slice(i)));
    fmt.Println(id<@string>("abc"u8.slice(i)), id<any>((@string)"abc"u8.slice(i)));
    fmt.Println(apply(2, [GoFunc("main.func1")] @string (nint n) => "abc"u8.slice(n)), apply(2, [GoFunc("main.func2")] any (nint n) => (@string)"abc"u8.slice(n)));
    box<any> ba = default;
    box<@string> bs = default;
    ba.set((@string)"abc"u8.slice(i));
    bs.set("abc"u8.slice(i));
    fmt.Println(AreEqual(ba.v, ((any)bs.v)), new box<any>((@string)"abc"u8.slice(i)), new box<@string>("abc"u8.slice(i)));

    any a = (@string)"abc"u8.slice(i), b = (@string)"abc"u8.slice(0, i);
    fmt.Println(a, b, tail(3));
    a = (@string)"xyz"u8.slice(i);
    fmt.Println(AreEqual(a, (@string)"yz"u8[0..]), !AreEqual(a, (@string)"yz"u8.slice(0, i)));
    (a, b) = ((@string)"abc"u8.slice(0, i), (@string)"abc"u8.slice(i));
    fmt.Println(a, b);
    var (ᴛ1, ᴛ2) = split(2);
    fmt.Println(ᴛ1, ᴛ2);
    var (text, isString) = ((any)((@string)"abc"u8.slice(i)))._<@string>(ᐧ);
    fmt.Println(text, isString);

    ref var r = ref heap<entry>(new entry(val: (@string)"abc"u8.slice(i), name: "abc"u8.slice(0, i)), out var Ꮡr);
    r.val = (@string)"abc"u8[..2];
    var field = Ꮡr.Ꮡval;
    field.ValueSlot = id(field.ValueSlot);
    fmt.Println(r, new entry((@string)"abc"u8.slice(i), "abc"u8.slice(0, i)), slice<entry>([new((@string)"abc"u8.slice(i), "x")]), slice<ж<entry>>([Ꮡ(new entry(val: (@string)"abc"u8.slice(i)))])[0].Value);
    var list = slice<any>([(@string)"abc"u8.slice(i), (nint)1]);
    list[1] = (@string)"abc"u8.slice(0, i);
    fmt.Println(append(list, (any)((@string)"xyz"u8.slice(i))), new array<any>(3){[2] = (@string)"abc"u8.slice(i)}, slice<@string>(["abc"u8.slice(i)]));
    var keys = new map<any, any>{[(@string)"abc"u8.slice(i)] = (@string)"abc"u8.slice(0, i)};
    keys[(@string)"xyz"u8.slice(i)] = (nint)2;
    fmt.Println(keys[(@string)"bc"], keys[(@string)"wyz"u8.slice(i)], len(keys));
    delete(keys, (@string)"abc"u8.slice(i));
    fmt.Println(keys);

    var ch = new channel<any>(2);
    ch.ᐸꟷ((@string)"abc"u8.slice(i));
    var chᴛ1 = ch.ᐸꟷ((@string)"abc"u8.slice(0, i), ꓸꓸꓸ);
    switch (builtin.trySelect(chᴛ1)) {
    case 0: {
        break;
    }
    default: {
        break;
    }}
    fmt.Println(ᐸꟷ(ch), ᐸꟷ(ch));
    switch (a) {
    case var ᴛ when AreEqual(ᴛ, (@string)"abc"u8.slice(0, i)): {
        fmt.Println("case");
        break;
    }}

    func([GoFunc("main.func3")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func3.1")] () => {
            fmt.Println(recover());
        }, ref ᒐ);
        throw panic((@string)"abc"u8.slice(i));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    func([GoFunc("main.func4")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func4.1")] (@string s, any aΔ1) => {
            fmt.Println("deferred", s, aΔ1);
        }, (@string)"abc"u8.slice(i), (@string)"abc"u8.slice(0, i), ref ᒐ);
        defer(ᴛ1 => fmt.Println(ᴛ1, (nint)1), (@string)"abc"u8.slice(i), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var done = new channel<bool>(0);
    var doneʗ1 = done;
    goǃ([GoFunc("main.func5")] (@string s, any aΔ2) => {
        fmt.Println("goroutine", s, aΔ2);
        doneʗ1.ᐸꟷ(true);
    }, (@string)"abc"u8.slice(i), (@string)"abc"u8.slice(0, i));
    ᐸꟷ(done);

    foreach (var (j, c) in (@string)"héllo"u8.slice(i)) {
        fmt.Print(j, ":", (@string)c, " ");
    }
    foreach (var (j, _) in (@string)"añb"u8.slice(i)) {
        fmt.Print(j, " ");
    }
    foreach ((_, _) in (@string)"日本"u8[..]) {
        fmt.Print("rune ");
    }
    fmt.Println();

    @string p = (@string)"abc"u8.slice(i);
    @string q = (@string)"abc"u8.slice(0, i);
    (p, q) = (q + "!", (@string)"xyz"u8.slice(i));
    @string u = "abc"u8.slice(i), w = "abc"u8.slice(0, i);
    fmt.Println(p, q, u, w);

    fmt.Println(min((@string)"abc"u8.slice(i), (@string)"abc"u8.slice(0, i)), max((@string)"b"u8.slice(0, i), (@string)"abc"u8.slice(0, i), (@string)("c"u8)), min((@string)"xyz"u8.slice(i), p), len("abc"u8.slice(i)));
    fmt.Println(slice<rune>((@string)"héllo"u8.slice(i)), slice<byte>("abc"u8.slice(i)), (@string)("abc"u8.slice(i)));
    fmt.Println(builtin.LiteralByteAt("abc"u8.slice(i), i), builtin.LiteralByteAt("abc"u8.slice(i), 0), builtin.LiteralByteAt("abc"u8[1..], (uint8)i), builtin.LiteralByteAt(("ab"u8 + "cd"u8), i + 2), builtin.LiteralByteAt(("abc"u8), i));
    func([GoFunc("main.func6")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func6.1")] () => {
            fmt.Println(recover());
        }, ref ᒐ);
        fmt.Println(builtin.LiteralByteAt("abc"u8.slice(i), 2));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    fmt.Println((@string)"abcdef"u8[1..].slice(i, 3), (@string)("ab"u8 + "cd"u8).slice(i), id((@string)"abcdef"u8[1..].slice(i)), ((@string)"abcdef"u8[1..][..2]) == "bc", ((@string)"abcdef"u8[1..][..2]) + "!");
}

} // end main_package
