namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using strings = strings_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct sliceHeader {
    internal @unsafe.Pointer data;
    internal nint len;
    internal nint cap;
}

partial struct stringHeader {
    internal @unsafe.Pointer data;
    internal nint len;
}

partial struct byteSlice {
    internal ж<byte> data;
    internal nint len;
    internal nint cap;
}

partial struct byteString {
    internal ж<byte> data;
    internal nuint len;
}

partial struct Header /*global::go.reflect_package.SliceHeader*/;

partial struct Tags /*[]@string*/;

partial struct Name /*@string*/;

internal static slice<int32> int32s = [1, 2, 258];
internal static readonly ж<slice<byte>> Ꮡshared = new StaticBox<slice<byte>>(slice<byte>("shared"u8));
internal static ref slice<byte> shared => ref ((StaticBox<slice<byte>>)Ꮡshared).ValueSlot;

internal static partial void show(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("show.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panic:", r);
        }
    }, ref ᒐ);
    fmt.Printf("%s: %v\n"u8, name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static slice<byte> reflectStringToBytes(@string sʗp) {
    ref var s = ref heap(sʗp, out var Ꮡs);

    var sh = Ꮡs.Reinterpret<@string, reflect.StringHeader>();
    ref var bh = ref heap<reflect.SliceHeader>(new reflect.SliceHeader(Data: sh.Data, Len: sh.Len, Cap: sh.Len), out var Ꮡbh);
    var b = ~Ꮡbh.Reinterpret<reflect.SliceHeader, slice<byte>>();
    runtime.KeepAlive(s);
    return b;
}

internal static @string reflectBytesToString(slice<byte> bʗp) {
    ref var b = ref heap(bʗp, out var Ꮡb);

    var bh = Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>();
    ref var sh = ref heap<reflect.StringHeader>(new reflect.StringHeader(Data: bh.Data, Len: bh.Len), out var Ꮡsh);
    @string s = ~Ꮡsh.Reinterpret<reflect.StringHeader, @string>();
    runtime.KeepAlive(b);
    return s;
}

internal static @string reflectCopiedHeader(slice<byte> bʗp) {
    ref var b = ref heap(bʗp, out var Ꮡb);

    var bh = ~Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>();
    @string s = ~Ꮡ(new reflect.StringHeader(Data: bh.Data, Len: bh.Len)).Reinterpret<reflect.StringHeader, @string>();
    runtime.KeepAlive(b);
    return s;
}

internal static @string reflectPointer(slice<byte> b) {
    var p = Ꮡ(b, 0);
    var sh = Ꮡ(new reflect.StringHeader(Data: (uintptr)p, Len: len(b)));
    @string s = ~sh.Reinterpret<reflect.StringHeader, @string>();
    runtime.KeepAlive(p.OrTypedNil());
    return s;
}

internal static @string reflectWindow(slice<byte> bʗp, nint from, nint to) {
    ref var b = ref heap(bʗp, out var Ꮡb);

    var bh = Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>();
    ref var sh = ref heap<reflect.StringHeader>(new reflect.StringHeader(Data: bh.Data + (uintptr)from, Len: to - from), out var Ꮡsh);
    @string s = ~Ꮡsh.Reinterpret<reflect.StringHeader, @string>();
    runtime.KeepAlive(b);
    return s;
}

internal partial struct embeddedStringToBytes_type /*dyn*/ {
    /*embed*/ internal @string @string;
    public nint Cap;
}

internal static slice<byte> embeddedStringToBytes(@string s) {
    return ~Ꮡ(new embeddedStringToBytes_type(s, len(s))).Reinterpret<embeddedStringToBytes_type, slice<byte>>();
}

internal static @string ginBytesToString(slice<byte> bʗp) {
    ref var b = ref heap(bʗp, out var Ꮡb);

    return ~Ꮡb.Reinterpret<slice<byte>, @string>();
}

internal static slice<byte> /*b*/ fasthttpStringToBytes(@string sʗp) {
    ref var b = ref heap<slice<byte>>(out var Ꮡb);
    ref var s = ref heap(sʗp, out var Ꮡs);

    var bh = Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>();
    var sh = Ꮡs.Reinterpret<@string, reflect.StringHeader>();
    bh.Data = sh.Data;
    bh.Cap = sh.Len;
    bh.Len = sh.Len;
    return b;
}

internal partial struct fieldStringToBytes_type /*dyn*/ {
    internal @string s;
    internal nint cap;
}

internal static slice<byte> fieldStringToBytes(@string s) {
    return ~Ꮡ(new fieldStringToBytes_type(s, len(s))).Reinterpret<fieldStringToBytes_type, slice<byte>>();
}

internal static slice<byte> int32sAsBytes(slice<int32> vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    ref var h = ref heap<reflect.SliceHeader>(~Ꮡv.Reinterpret<slice<int32>, reflect.SliceHeader>(), out var Ꮡh);
    h.Len *= 4;
    h.Cap *= 4;
    var b = ~Ꮡh.Reinterpret<reflect.SliceHeader, slice<byte>>();
    runtime.KeepAlive(v);
    return b;
}

internal static @unsafe.Pointer pack(@unsafe.Pointer data, nint len, nint cap) {
    return @unsafe.Pointer.FromPinnedBox(Ꮡ(new sliceHeader(data, len, cap)));
}

internal static any collected() {
    slice<@string> texts = default;
    slice<slice<byte>> slices = default;
    for (nint i = 0; i < 50; i++) {
        @string text = fmt.Sprintf("value %02d of a text too long for the stack buffer Go gives a short one"u8, i);
        texts = append(texts, reflectBytesToString(slice<byte>(text)), ginBytesToString(slice<byte>(text)));
        slices = append(slices, reflectStringToBytes(text + "!"u8), embeddedStringToBytes(text + "!"u8), fasthttpStringToBytes(text + "!"u8));
        if (i % 10 == 9) {
            runtime.GC();
        }
    }
    for (nint i = 0; i < 1000; i++) {
        garbage = new slice<byte>(1000);
    }
    runtime.GC();
    nint good = 0;
    for (nint i = 0; i < 50; i++) {
        @string text = fmt.Sprintf("value %02d of a text too long for the stack buffer Go gives a short one"u8, i);
        if (texts[2 * i] == text && texts[2 * i + 1] == text) {
            good++;
        }
        foreach (var (_, b) in range(slices.slice(3 * i, 3 * i + 3))) {
            if (((@string)b) == text + "!"u8) {
                good++;
            }
        }
    }
    return good;
}

internal static slice<byte> garbage;

internal static void main() {
    ref var b = ref heap<slice<byte>>(slice<byte>("hello world"u8), out var Ꮡb);
    @string s = fmt.Sprint("hello ", "gopher");
    var words = slice<@string>(["a", "b", "c"]);
    var numbers = slice<ж<nint>>([@new<nint>(), @new<nint>()]);

    show("reflect string to bytes", [GoFunc("main.func1")] () => {
        var v = reflectStringToBytes(s);
        return fmt.Sprint((@string)v, len(v), cap(v));
    });
    show("reflect bytes to string", [GoFunc("main.func2")] () => reflectBytesToString(Ꮡb.ValueSlot));
    show("reflect copied header", [GoFunc("main.func3")] () => reflectCopiedHeader(Ꮡb.ValueSlot));
    show("reflect pointer", [GoFunc("main.func4")] () => reflectPointer(Ꮡb.ValueSlot));
    show("reflect window", [GoFunc("main.func5")] () => reflectWindow(Ꮡb.ValueSlot, 6, 11));
    show("embedded string", [GoFunc("main.func6")] () => {
        var v = embeddedStringToBytes(s);
        return fmt.Sprint((@string)v, len(v), cap(v));
    });
    show("gin bytes to string", [GoFunc("main.func7")] () => ginBytesToString(Ꮡb.ValueSlot));
    show("fasthttp string to bytes", [GoFunc("main.func8")] () => {
        var v = fasthttpStringToBytes(s);
        return fmt.Sprint((@string)v, len(v), cap(v));
    });
    show("string field", [GoFunc("main.func9")] () => (@string)fieldStringToBytes(s));
    show("empty string", [GoFunc("main.func10")] () => fmt.Sprint(len(embeddedStringToBytes("")), len(fasthttpStringToBytes("")), len(reflectStringToBytes("")), len(ginBytesToString(default))));
    show("empty headers", [GoFunc("main.func11")] () => {
        ref var sh = ref heap(new reflect.StringHeader(), out var Ꮡsh);
        ref var bh = ref heap(new reflect.SliceHeader(), out var Ꮡbh);
        @string text = ~Ꮡsh.Reinterpret<reflect.StringHeader, @string>();
        var bytes = ~Ꮡbh.Reinterpret<reflect.SliceHeader, slice<byte>>();
        return fmt.Sprint(text == ""u8, len(bytes), cap(bytes), bytes == nil);
    });
    show("int32s as bytes", [GoFunc("main.func12")] () => int32sAsBytes(int32s));

    show("own string", [GoFunc("main.func13")] () => {
        ref var h = ref heap<stringHeader>(new stringHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(Ꮡb.ValueSlot, 1)), 4), out var Ꮡh);
        return ~Ꮡh.Reinterpret<stringHeader, @string>();
    });
    show("own named string", [GoFunc("main.func14")] () => {
        ref var h = ref heap<stringHeader>(new stringHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(Ꮡb.ValueSlot, 6)), 5), out var Ꮡh);
        Name n = ~Ꮡh.Reinterpret<stringHeader, Name>();
        return fmt.Sprintf("%T %s"u8, n, n);
    });
    show("own string inside", [GoFunc("main.func15")] () => {
        ref var h = ref heap<stringHeader>(new stringHeader(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(Ꮡb.ValueSlot, 0)), 6), 5), out var Ꮡh);
        return ~Ꮡh.Reinterpret<stringHeader, @string>();
    });
    show("own bytes", [GoFunc("main.func16")] () => {
        ref var h = ref heap<sliceHeader>(new sliceHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(Ꮡb.ValueSlot, 1)), 4, 6), out var Ꮡh);
        var v = ~Ꮡh.Reinterpret<sliceHeader, slice<byte>>();
        return fmt.Sprint((@string)v, len(v), cap(v));
    });
    show("typed pointer", [GoFunc("main.func17")] () => {
        ref var h = ref heap<byteSlice>(new byteSlice(Ꮡ(Ꮡb.ValueSlot, 1), 4, 6), out var Ꮡh);
        var v = ~Ꮡh.Reinterpret<byteSlice, slice<byte>>();
        ref var t = ref heap<byteString>(new byteString(Ꮡ(v, 1), 3), out var Ꮡt);
        return fmt.Sprint((@string)v, cap(v), " ", ~Ꮡt.Reinterpret<byteString, @string>());
    });
    show("defined header", [GoFunc("main.func18")] () => {
        ref var h = ref heap<Header>((Header)(~Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>()), out var Ꮡh);
        h.Len = 5;
        return (@string)(~Ꮡh.Reinterpret<Header, slice<byte>>());
    });
    show("own nil", [GoFunc("main.func19")] () => {
        ref var h = ref heap(new sliceHeader(), out var Ꮡh);
        return ~Ꮡh.Reinterpret<sliceHeader, slice<byte>>() == nil;
    });

    var wordsʗ1 = words;
    show("own strings", [GoFunc("main.func20")] () => {
        ref var h = ref heap<sliceHeader>(new sliceHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(wordsʗ1, 1)), 1, 2), out var Ꮡh);
        var v = ~Ꮡh.Reinterpret<sliceHeader, slice<@string>>();
        v[0] = "Z";
        v = append(v, (@string)"N");
        return fmt.Sprint(v, wordsʗ1);
    });
    var wordsʗ2 = words;
    show("append past the capacity", [GoFunc("main.func21")] () => {
        ref var h = ref heap<sliceHeader>(new sliceHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(wordsʗ2, 0)), 2, 2), out var Ꮡh);
        var v = ~Ꮡh.Reinterpret<sliceHeader, slice<@string>>();
        v[0] = "A";
        v = append(v, (@string)"past");
        v[1] = "copy";
        return fmt.Sprint(v, wordsʗ2);
    });
    show("write through reflect.SliceHeader", [GoFunc("main.func22")] () => {
        ref var h = ref heap<reflect.SliceHeader>(~Ꮡshared.Reinterpret<slice<byte>, reflect.SliceHeader>(), out var Ꮡh);
        (h.Len, h.Cap) = (3, 3);
        var v = ~Ꮡh.Reinterpret<reflect.SliceHeader, slice<byte>>();
        v[1] = (byte)'H';
        v = append(v, (byte)'-');
        v[2] = (byte)'*';
        return fmt.Sprint((@string)v, " ", (@string)shared);
    });
    var wordsʗ3 = words;
    show("own named strings", [GoFunc("main.func23")] () => {
        ref var h = ref heap<sliceHeader>(new sliceHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(wordsʗ3, 0)), 3, 3), out var Ꮡh);
        var v = ~Ꮡh.Reinterpret<sliceHeader, Tags>();
        return fmt.Sprintf("%T %v"u8, v, v);
    });
    var numbersʗ1 = numbers;
    show("own pointers", [GoFunc("main.func24")] () => {
        ref var h = ref heap<sliceHeader>(new sliceHeader(@unsafe.Pointer.FromBox(Ꮡ(numbersʗ1, 0)), 2, 2), out var Ꮡh);
        var v = ~Ꮡh.Reinterpret<sliceHeader, slice<ж<nint>>>();
        v[1].Value = 7;
        return fmt.Sprint(len(v), numbersʗ1[1].Value);
    });
    show("string shares bytes", [GoFunc("main.func25")] () => {
        @string t = reflectBytesToString(shared);
        shared[0] = (byte)'S';
        return t;
    });

    show("header changed", [GoFunc("main.func26")] () => {
        ref var h = ref heap<sliceHeader>(new sliceHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(Ꮡb.ValueSlot, 0)), 2, 11), out var Ꮡh);
        var p = Ꮡh.Reinterpret<sliceHeader, slice<byte>>();
        @string first = (@string)(p.ValueSlot);
        h.len = 5;
        return first + " " + ((@string)(p.ValueSlot));
    });

    show("carried bytes", [GoFunc("main.func27")] () => (@string)(~@unsafe.Pointer.To<slice<byte>>(pack(@unsafe.Pointer.FromPinnedBox(Ꮡ(Ꮡb.ValueSlot, 0)), 5, 11))));
    var wordsʗ4 = words;
    show("carried strings", [GoFunc("main.func28")] () => ~@unsafe.Pointer.To<slice<@string>>(pack(@unsafe.Pointer.FromPinnedBox(Ꮡ(wordsʗ4, 0)), 3, 3)));
    show("carried string", [GoFunc("main.func29")] () => {
        @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(Ꮡ(new stringHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(Ꮡb.ValueSlot, 0)), 5)));
        return ~@unsafe.Pointer.To<@string>(p);
    });
    show("collected", collected);

    show("first field, carried", [GoFunc("main.func30")] () => {
        ref var v = ref heap<inner>(new inner("a", 1), out var Ꮡv);
        setString(@unsafe.Pointer.FromPinnedBox(Ꮡv), "b");
        return fmt.Sprint(v, ~Ꮡv.Reinterpret<inner, @string>());
    });
    show("carried pointer follows", [GoFunc("main.func31")] () => {
        ref var h = ref heap<sliceHeader>(new sliceHeader(@unsafe.Pointer.FromPinnedBox(Ꮡ(Ꮡb.ValueSlot, 0)), 2, 11), out var Ꮡh);
        @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(Ꮡh);
        var v = @unsafe.Pointer.To<slice<byte>>(p);
        @string first = (@string)(v.ValueSlot);
        (h.data, h.len, h.cap) = (@unsafe.Pointer.FromPinnedBox(Ꮡ(Ꮡb.ValueSlot, 6)), 5, 5);
        return first + " " + ((@string)(v.ValueSlot));
    });

    show("computed", [GoFunc("main.func32")] () => {
        ref var h = ref heap<reflect.SliceHeader>(new reflect.SliceHeader(Data: (uintptr)Ꮡ(Ꮡb.ValueSlot, 0) + 6, Len: 3, Cap: 5), out var Ꮡh);
        var v = ~Ꮡh.Reinterpret<reflect.SliceHeader, slice<byte>>();
        runtime.GC();
        ref var sΔ1 = ref heap<reflect.StringHeader>(new reflect.StringHeader(Data: (uintptr)Ꮡ(Ꮡb.ValueSlot, 10) - 1, Len: 2), out var ᏑsΔ1);
        return ((sstring)v) + " " + ((@string)(v[..5])) + " " + ~ᏑsΔ1.Reinterpret<reflect.StringHeader, @string>();
    });
    show("computed, many", [GoFunc("main.func33")] () => {
        nint sum = 0;
        foreach (var i in range(60)) {
            var source = new slice<byte>(16);
            source[8] = (byte)i;
            ref var h = ref heap<reflect.SliceHeader>(new reflect.SliceHeader(Data: (uintptr)Ꮡ(source, 0) + 8, Len: 8, Cap: 8), out var Ꮡh);
            var v = ~Ꮡh.Reinterpret<reflect.SliceHeader, slice<byte>>();
            v[1] = 1;
            sum += (nint)v[0] + (nint)source[9];
        }
        return sum;
    });

    show("three words", [GoFunc("main.func34")] () => {
        var data = (uintptr)Ꮡ(Ꮡb.ValueSlot, 0);
        ref var w = ref heap<threeWords>(new threeWords(data, 5, 11), out var Ꮡw);
        ref var a = ref heap<array<uintptr>>(array<uintptr>([data, 4, 11]), out var Ꮡa);
        ref var sΔ2 = ref heap<array<uintptr>>(array<uintptr>([data, 3]), out var ᏑsΔ2);
        return ((sstring)(~Ꮡw.Reinterpret<threeWords, slice<byte>>())) + " " + ((@string)(~Ꮡa.Reinterpret<array<uintptr>, slice<byte>>())) + " " + ~ᏑsΔ2.Reinterpret<array<uintptr>, @string>();
    });
    show("first field, direct", [GoFunc("main.func35")] () => {
        ref var v = ref heap<inner>(new inner("a", 1), out var Ꮡv);
        (Ꮡv.Reinterpret<inner, @string>()).Value = "c";
        var p = Ꮡv.Reinterpret<inner, @string>();
        v.S += "d"u8;
        return fmt.Sprint(v, p.Value);
    });

    capacities();
    ref var local = ref heap<@string>(out var Ꮡlocal);
    local = pkgText;
    var owned = Ꮡ(new holder(1, pkgMade));
    foreach (var (_, p) in range(slice<ж<@string>>([Ꮡlocal, ᏑpkgText, ᏑpkgMade, ᏑpkgHolder.Ꮡname, ᏑpkgList.at<@string>(1), owned.Ꮡname]))) {
        var pʗ1 = p;
        show("one number", [GoFunc("main.func36")] () => {
            var h = pʗ1.Reinterpret<@string, reflect.StringHeader>();
            ref var w = ref heap<reflect.StringHeader>(new reflect.StringHeader(Data: h.Data + 2, Len: 2), out var Ꮡw);
            var evalᴛ1 = numberOf(pʗ1.Value);
            return fmt.Sprint(h.Data == evalᴛ1, " ", ~Ꮡw.Reinterpret<reflect.StringHeader, @string>());
        });
    }
    var ownedʗ1 = owned;
    show("kept", [GoFunc("main.func37")] () => {
        var n = (ᏑpkgMade.Reinterpret<@string, reflect.StringHeader>()).Data;
        var seen = new map<uintptr, @string>{[n] = "found"};
        foreach (var _ᴛ1 in range(3)) {
            runtime.GC();
        }
        var evalᴛ2 = numberOf(pkgMade);
        var evalᴛ3 = numberOf(ownedʗ1.name);
        return seen[evalᴛ2] + " " + seen[evalᴛ3] + " " + @unsafe.String(@unsafe.Pointer.To<byte>((@unsafe.Pointer)n), 4);
    });
    show("shares a buffer", [GoFunc("main.func38")] () => {
        var buf = slice<byte>("buffer"u8);
        pkgText = @unsafe.String(Ꮡ(buf, 0), 6);
        var h = ᏑpkgText.Reinterpret<@string, reflect.StringHeader>();
        var n = h.Data;
        buf[0] = (byte)'B';
        return fmt.Sprint(h.Data == n, n == (uintptr)Ꮡ(buf, 0), " ", pkgText);
    });
}

partial struct holder {
    internal nint n;
    internal @string name;
}

internal static readonly ж<@string> ᏑpkgText = new StaticBox<@string>("a text in a package variable");
internal static ref @string pkgText => ref ((StaticBox<@string>)ᏑpkgText).ValueSlot;
internal static readonly ж<@string> ᏑpkgMade = new StaticBox<@string>(strings.Repeat("made", 3));
internal static ref @string pkgMade => ref ((StaticBox<@string>)ᏑpkgMade).ValueSlot;
internal static readonly ж<holder> ᏑpkgHolder = new StaticBox<holder>(new holder(1, "in a field"));
internal static ref holder pkgHolder => ref ((StaticBox<holder>)ᏑpkgHolder).ValueSlot;
internal static readonly ж<array<@string>> ᏑpkgList = new StaticBox<array<@string>>(array<@string>(["zero", "in an array"]));
internal static ref array<@string> pkgList => ref ((StaticBox<array<@string>>)ᏑpkgList).ValueSlot;

internal static uintptr numberOf(@string s) { return (uintptr)@unsafe.StringData(s); }

partial struct threeWords {
    internal uintptr data, len, cap;
}

partial struct inner {
    public @string S;
    public nint K;
}

internal static void setString(@unsafe.Pointer p, @string s) { (@unsafe.Pointer.To<@string>(p)).Value = s; }

} // end main_package
