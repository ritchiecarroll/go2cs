namespace go;

using fmt = fmt_package;
using Δunicode = unicode_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct Line {
    internal slice<byte> Δslice;
    internal bool inBytes;
}

internal static Line lineOf(slice<rune> runesʗp) {
    ref var runes = ref heap(runesʗp, out var Ꮡrunes);

    return new Line(Δslice: ~Ꮡrunes.Reinterpret<slice<rune>, slice<byte>>());
}

internal static slice<rune> optionalRunes(this ж<Line> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    if (l.inBytes) {
        return default;
    }
    return ~Ꮡl.ᏑΔslice.Reinterpret<slice<byte>, slice<rune>>();
}

public static rune Get(this ж<Line> Ꮡl, nint i) {
    ref var l = ref Ꮡl.DerefOrNull();

    var runes = Ꮡl.optionalRunes(); if (runes != nil) {
        return runes[i];
    }
    return (rune)l.Δslice[i];
}

public static nint Length(this ref Line l) { return len(l.Δslice); }

public static @string String(this ж<Line> Ꮡl) {
    ref var l = ref Ꮡl.DerefOrNull();

    var runes = Ꮡl.optionalRunes(); if (runes != nil) {
        return (@string)runes;
    }
    return (@string)l.Δslice;
}

public static void TrimTrailingWhitespaces(this ж<Line> Ꮡl, nint least) {
    ref var l = ref Ꮡl.DerefOrNull();

    nint end = len(l.Δslice);
    while (end > 0 && Δunicode.IsSpace(Ꮡl.Get(end - 1))) {
        end--;
    }
    l.Δslice = l.Δslice.slice(0, max(end, least));
}

public static void TrimSuffix(this ж<Line> Ꮡl, slice<rune> suffix) {
    ref var l = ref Ꮡl.DerefOrNull();

    nint from = len(l.Δslice) - len(suffix);
    if (from < 0) {
        return;
    }
    foreach (var (i, r) in range(suffix)) {
        if (Ꮡl.Get(from + i) != r) {
            return;
        }
    }
    l.Δslice = l.Δslice.slice(0, from);
}

public static void SliceRight(this ref Line l, nint last) { l.Δslice = l.Δslice.slice(0, last); }

public static void Prepend(this ж<Line> Ꮡl, @string prefix) {
    ref var l = ref Ꮡl.DerefOrNull();

    var runes = Ꮡl.optionalRunes(); if (runes != nil) {
        ref var joined = ref heap<slice<rune>>(appendꓸꓸꓸ(slice<rune>(prefix), runes), out var Ꮡjoined);
        l.Δslice = ~Ꮡjoined.Reinterpret<slice<rune>, slice<byte>>();
    } else {
        l.Δslice = appendꓸꓸꓸ(slice<byte>(prefix), l.Δslice);
    }
}

partial struct Runes /*[]rune*/;
partial struct Bytes /*[]byte*/;
partial struct pixel {
    public uint8 R, G, B, A;
}

internal static partial void attempt(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("attempt.func1")] () => {
        if (recover() != nil) {
            fmt.Println(name, "panics");
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    ref var line = ref heap<Line>(lineOf(slice<rune>((@string)"한글 äöü €uro.txt  \t")), out var Ꮡline);
    fmt.Println(line.Length(), Ꮡline.String());
    Ꮡline.TrimTrailingWhitespaces(0);
    fmt.Println(line.Length(), Ꮡline.String());
    Ꮡline.TrimSuffix(slice<rune>((@string)".txt"));
    Ꮡline.TrimSuffix(slice<rune>((@string)"nothing"));
    fmt.Println(line.Length(), Ꮡline.String());
    line.SliceRight(5);
    fmt.Println(line.Length(), Ꮡline.String(), Ꮡline.Get(0), (@string)Ꮡline.Get(4));
    Ꮡline.Prepend("→ ");
    fmt.Println(line.Length(), Ꮡline.String());

    ref var ascii = ref heap<Line>(new Line(Δslice: slice<byte>("plain  "u8), inBytes: true), out var Ꮡascii);
    Ꮡascii.TrimTrailingWhitespaces(0);
    Ꮡascii.Prepend("> ");
    fmt.Println(ascii.Length(), Ꮡascii.String());

    ref var runes = ref heap<slice<rune>>(append(new slice<rune>(0, 8), (rune)'ä', (rune)'b', (rune)'€'), out var Ꮡrunes);
    var bytes = ~Ꮡrunes.Reinterpret<slice<rune>, slice<byte>>();
    fmt.Println(len(bytes), cap(bytes), bytes, bytes[2..], bytes == nil);
    bytes[1] = 1;
    fmt.Println(runes[0], (Ꮡrunes.Reinterpret<slice<rune>, slice<byte>>()).Value[1]);
    bytes = append(bytes, (byte)7);
    fmt.Println(len(bytes), cap(bytes), runes[1], @unsafe.Pointer.FromPinnedBox(Ꮡ(bytes, 0)) == @unsafe.Pointer.FromPinnedBox(Ꮡ(runes, 0)));
    ref var cut = ref heap<slice<byte>>(bytes[..2], out var Ꮡcut);
    var back = ~Ꮡcut.Reinterpret<slice<byte>, slice<rune>>();
    fmt.Println(len(back), cap(back), back);
    attempt("past the end", [GoFunc("main.func1")] () => {
        fmt.Println(Ꮡcut.ValueSlot[2]);
    });

    var copied = new slice<byte>(5);
    fmt.Println(copy(copied, bytes), copied, appendꓸꓸꓸ(slice<byte>(default), bytes), ((sstring)cut) == ((@string)(new byte[]{0xe4, 0x01})));
    nint sum = 0;
    foreach (var (i, b) in range(bytes)) {
        sum += i * (nint)b;
    }
    fmt.Println(sum, fmt.Sprintf("%x"u8, bytes));
    copy(bytes, "ABC"u8);
    fmt.Println(bytes, runes[0]);
    clear(cut);
    fmt.Println(cut, runes[0]);

    ref var floats = ref heap<slice<float64>>(slice<float64>([1.5D, 2D]), out var Ꮡfloats);
    ref var words = ref heap<slice<uint32>>(~Ꮡfloats.Reinterpret<slice<float64>, slice<uint32>>(), out var Ꮡwords);
    fmt.Println(words, ~Ꮡwords.Reinterpret<slice<uint32>, slice<float64>>());
    ref var pixels = ref heap<slice<pixel>>(slice<pixel>([new(1, 2, 3, 4), new(5, 6, 7, 8)]), out var Ꮡpixels);
    fmt.Println(~Ꮡpixels.Reinterpret<slice<pixel>, slice<byte>>());
    ref var named = ref heap<Runes>((Runes)slice<rune>((@string)"xyz"u8), out var Ꮡnamed);
    ref var bare = ref heap<Bytes>(~Ꮡnamed.Reinterpret<Runes, Bytes>(), out var Ꮡbare);
    fmt.Println(bare, ((@string)(slice<rune>)~Ꮡbare.Reinterpret<Bytes, Runes>()));
    ref var none = ref heap<slice<rune>>(out var Ꮡnone);
    ref var empty = ref heap<slice<rune>>(slice<rune>([]), out var Ꮡempty);
    fmt.Println(~Ꮡnone.Reinterpret<slice<rune>, slice<byte>>() == nil, ~Ꮡempty.Reinterpret<slice<rune>, slice<byte>>() == nil);

    ref var tail = ref heap<slice<uint32>>(words[2..], out var Ꮡtail);
    fmt.Println(len(tail), ~Ꮡtail.Reinterpret<slice<uint32>, slice<byte>>() == nil);
    var abc = slice<rune>((@string)"abcdefgh");
    ref var middle = ref heap<slice<rune>>(abc.slice(1, 2, 3), out var Ꮡmiddle);
    var letter = ~Ꮡmiddle.Reinterpret<slice<rune>, slice<byte>>();
    letter[0]++;
    fmt.Println(len(letter), cap(letter), letter[..2], (@string)abc);
}

} // end main_package
