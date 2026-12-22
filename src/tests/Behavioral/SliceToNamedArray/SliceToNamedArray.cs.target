global using plain = go.array<byte>;

namespace go;

using fmt = fmt_package;

partial class main_package {

internal static UntypedInt tokenLen => 4;

/* [tokenLen]byte */
partial struct token /*[4]byte*/;

internal static nint sum(this token t) {
    t = t.Clone();

    nint n = 0;
    foreach (var (_, b) in range(t.ΔRangeSnapshot())) {
        n += (nint)b;
    }
    return n;
}

internal static void set(this ref token t, nint i, byte b) { t.Value[i] = b; }

partial struct elem /*num:int32*/;

partial struct pair /*[2]elem*/;

partial struct @params {
    internal slice<byte> resetToken;
}

partial struct bytesT /*[]byte*/;

internal static (token t, any err) valueOf(slice<byte> s) { token t = default; any err = default; GoFrame ᒐ = default; try {
    defer([GoFunc("valueOf.func1")] () => {
        err = recover();
    }, ref ᒐ);
    t.Assign((token)new array<byte>(s, 4));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (t, err); }

internal static (ж<token> p, any err) pointerOf(slice<byte> s) { ж<token> p = ж<token>.NilBoxOfDims(4L); any err = default; GoFrame ᒐ = default; try {
    defer([GoFunc("pointerOf.func1")] () => {
        err = recover();
    }, ref ᒐ);
    p = Ꮡ((token)array<byte>.Alias(s, 4));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (p, err); }

internal static void main() {
    var s = slice<byte>([1, 2, 3, 4, 5]);
    var t = (token)new array<byte>(s, 4);
    s[0] = 9;
    t[1] = 8;
    fmt.Println("value:", t, s);

    var p = new @params(resetToken: slice<byte>("abcd"u8));
    var tok = (token)new array<byte>(p.resetToken, 4);
    fmt.Println("field:", tok, (@string)(tok[..]));

    var m = GoReflect.WithMapKeyDims(new map<token, nint>{[tok.Clone()] = 1}, 4);
    var evalᴛ1 = slice<byte>("abcd"u8);
    var evalᴛ2 = ((token)new array<byte>(evalᴛ1, 4));
    var evalᴛ3 = ((token)new array<byte>(s, 4)).sum();
    fmt.Println("key:", m[evalᴛ2], evalᴛ3);

    fmt.Println("named source:", (token)new array<byte>(new bytesT(new byte[]{5, 6, 7, 8}.slice()), 4));
    fmt.Println("named elem:", (pair)new array<elem>(slice<elem>([10, 20, 30]), 2));

    var w = slice<byte>([1, 2, 3, 4, 5]);
    var tp = Ꮡ((token)array<byte>.Alias(w, 4));
    tp.Value[1] = 7;
    w[2] = 6;
    tp.set(3, 5);
    fmt.Println("pointer:", tp.Value, w);
    fmt.Println("pointer named source:", ((token)new array<byte>(((bytesT)(w[1..])), 4)));

    fmt.Println("unnamed:", new array<byte>(s, 4), new array<byte>(s, 4));

    var (_, err) = valueOf([1, 2]);
    fmt.Println("value short:", err);
    (_, err) = valueOf(default);
    fmt.Println("value nil:", err);
    (_, err) = pointerOf([1, 2, 3]);
    fmt.Println("pointer short:", err);
    (_, err) = pointerOf(default);
    fmt.Println("pointer nil:", err);
}

} // end main_package
