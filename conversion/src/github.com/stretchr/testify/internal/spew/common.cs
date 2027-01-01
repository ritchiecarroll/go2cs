/*
 * Copyright (c) 2013-2016 Dave Collins <dave@davec.name>
 *
 * Permission to use, copy, modify, and distribute this software for any
 * purpose with or without fee is hereby granted, provided that the above
 * copyright notice and this permission notice appear in all copies.
 *
 * THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
 * WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
 * MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
 * ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
 * WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
 * ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF
 * OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
 */

namespace go.github.com.stretchr.testify.@internal;

using bytes = bytes_package;
using fmt = fmt_package;
using io = io_package;
using reflect = reflect_package;
using sort = sort_package;
using strconv = strconv_package;

partial class spew_package {

internal static slice<byte> panicBytes = slice<byte>("(PANIC="u8);
internal static slice<byte> plusBytes = slice<byte>("+"u8);
internal static slice<byte> iBytes = slice<byte>("i"u8);
internal static slice<byte> trueBytes = slice<byte>("true"u8);
internal static slice<byte> falseBytes = slice<byte>("false"u8);
internal static slice<byte> interfaceBytes = slice<byte>("(interface {})"u8);
internal static slice<byte> commaNewlineBytes = slice<byte>(",\n"u8);
internal static slice<byte> newlineBytes = slice<byte>("\n"u8);
internal static slice<byte> openBraceBytes = slice<byte>("{"u8);
internal static slice<byte> openBraceNewlineBytes = slice<byte>("{\n"u8);
internal static slice<byte> closeBraceBytes = slice<byte>("}"u8);
internal static slice<byte> asteriskBytes = slice<byte>("*"u8);
internal static slice<byte> colonBytes = slice<byte>(":"u8);
internal static slice<byte> colonSpaceBytes = slice<byte>(": "u8);
internal static slice<byte> openParenBytes = slice<byte>("("u8);
internal static slice<byte> closeParenBytes = slice<byte>(")"u8);
internal static slice<byte> spaceBytes = slice<byte>(" "u8);
internal static slice<byte> pointerChainBytes = slice<byte>("->"u8);
internal static slice<byte> nilAngleBytes = slice<byte>("<nil>"u8);
internal static slice<byte> maxNewlineBytes = slice<byte>("<max depth reached>\n"u8);
internal static slice<byte> maxShortBytes = slice<byte>("<max>"u8);
internal static slice<byte> circularBytes = slice<byte>("<already shown>"u8);
internal static slice<byte> circularShortBytes = slice<byte>("<shown>"u8);
internal static slice<byte> invalidAngleBytes = slice<byte>("<invalid>"u8);
internal static slice<byte> openBracketBytes = slice<byte>("["u8);
internal static slice<byte> closeBracketBytes = slice<byte>("]"u8);
internal static slice<byte> percentBytes = slice<byte>("%"u8);
internal static slice<byte> precisionBytes = slice<byte>("."u8);
internal static slice<byte> openAngleBytes = slice<byte>("<"u8);
internal static slice<byte> closeAngleBytes = slice<byte>(">"u8);
internal static slice<byte> openMapBytes = slice<byte>("map["u8);
internal static slice<byte> closeMapBytes = slice<byte>("]"u8);
internal static slice<byte> lenEqualsBytes = slice<byte>("len="u8);
internal static slice<byte> capEqualsBytes = slice<byte>("cap="u8);

internal static @string hexDigits = "0123456789abcdef";

internal static partial void catchPanic(io.Writer w, reflect.Value v) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    var err = recover(calledByDefer); if (err != nil) {
        w.Write(panicBytes);
        fmt.Fprintf(w, "%v"u8, err);
        w.Write(closeParenBytes);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static bool /*handled*/ handleMethods(ref ConfigState cs, io.Writer w, reflect.Value v) { bool handled = default; GoFrame ᒐ = default; try {
    if (!v.CanInterface()) {
        if (UnsafeDisabled) {
            handled = false; goto ᒐdone;
        }

        v = unsafeReflectValue(v);
    }

    if (!cs.DisablePointerMethods && !UnsafeDisabled && !v.CanAddr()) {
        v = unsafeReflectValue(v);
    }
    if (v.CanAddr()) {
        v = v.Addr();
    }

    switch (v.Interface().type()) {
    case {} Δiface when Δiface._<error>(out var iface): {
        defer(catchPanic, w, v, ref ᒐ, recovers: true);
        if (cs.ContinueOnMethod) {
            w.Write(openParenBytes);
            w.Write(slice<byte>(iface.Error()));
            w.Write(closeParenBytes);
            w.Write(spaceBytes);
            handled = false; goto ᒐdone;
        }

        w.Write(slice<byte>(iface.Error()));
        handled = true; goto ᒐdone;
    }
    case {} Δiface when Δiface._<fmt.Stringer>(out var iface): {
        defer(catchPanic, w, v, ref ᒐ, recovers: true);
        if (cs.ContinueOnMethod) {
            w.Write(openParenBytes);
            w.Write(slice<byte>(iface.String()));
            w.Write(closeParenBytes);
            w.Write(spaceBytes);
            handled = false; goto ᒐdone;
        }
        w.Write(slice<byte>(iface.String()));
        handled = true; goto ᒐdone;
    }}
    handled = false;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return handled; }

internal static partial void printBool(io.Writer w, bool val) {
    if (val) {
        w.Write(trueBytes);
    } else {
        w.Write(falseBytes);
    }
}

internal static partial void printInt(io.Writer w, int64 val, nint @base) {
    w.Write(slice<byte>(strconv.FormatInt(val, @base)));
}

internal static partial void printUint(io.Writer w, uint64 val, nint @base) {
    w.Write(slice<byte>(strconv.FormatUint(val, @base)));
}

internal static partial void printFloat(io.Writer w, float64 val, nint precision) {
    w.Write(slice<byte>(strconv.FormatFloat(val, (byte)'g', -1, precision)));
}

internal static partial void printComplex(io.Writer w, complex128 c, nint floatPrecision) {
    var r = real(c);
    w.Write(openParenBytes);
    w.Write(slice<byte>(strconv.FormatFloat(r, (byte)'g', -1, floatPrecision)));
    var i = imag(c);
    if (i >= 0D) {
        w.Write(plusBytes);
    }
    w.Write(slice<byte>(strconv.FormatFloat(i, (byte)'g', -1, floatPrecision)));
    w.Write(iBytes);
    w.Write(closeParenBytes);
}

internal static void printHexPtr(io.Writer w, uintptr p) {
    var num = (uint64)p;
    if (num == 0) {
        w.Write(nilAngleBytes);
        return;
    }

    var buf = new slice<byte>(18);

    var @base = (uint64)16;
    nint i = len(buf) - 1;
    while (num >= @base) {
        buf[i] = hexDigits[num % @base];
        num /= @base;
        i--;
    }
    buf[i] = hexDigits[num];

    i--;
    buf[i] = (byte)'x';
    i--;
    buf[i] = (byte)'0';

    buf = buf.slice(i);
    w.Write(buf);
}

partial struct valuesSorter {
    internal slice<reflect.Value> values;
    internal slice<@string> strings;
    internal ж<ConfigState> cs;
}

internal static sort.Interface newValuesSorter(slice<reflect.Value> values, ж<ConfigState> Ꮡcs) {
    ref var cs = ref Ꮡcs.DerefOrNull();

    var vs = Ꮡ(new valuesSorter(values: values, cs: Ꮡcs));
    if (canSortSimply(vs.values[0].Kind())) {
        return new valuesSorterжInterface(vs);
    }
    if (!cs.DisableMethods) {
        vs.strings = new slice<@string>(len(values));
        foreach (var i in range(len(vs.values))) {
            ref var b = ref heap<bytes.Buffer>(new bytes.Buffer(), out var Ꮡb);
            if (!handleMethods(ref (Ꮡcs).DerefOrNull(), new bytes_BufferжWriter(Ꮡb), vs.values[i])) {
                vs.strings = default;
                break;
            }
            var evalᴛ1 = Ꮡb.String();
            vs.strings[i] = evalᴛ1;
        }
    }
    if (vs.strings == nil && cs.SpewKeys) {
        vs.strings = new slice<@string>(len(values));
        foreach (var i in range(len(vs.values))) {
            var evalᴛ2 = vs.values[i].Interface();
            var evalᴛ3 = Sprintf("%#v", evalᴛ2);
            vs.strings[i] = evalᴛ3;
        }
    }
    return new valuesSorterжInterface(vs);
}

internal static bool canSortSimply(reflect.Kind kind) {
    switch (kind) {
    case var ᴛ when ᴛ == reflect.Bool: {
        return true;
    }
    case var ᴛ when ᴛ == reflect.Int8 || ᴛ == reflect.Int16 || ᴛ == reflect.Int32 || ᴛ == reflect.Int64 || ᴛ == reflect.Int: {
        return true;
    }
    case var ᴛ when ᴛ == reflect.Uint8 || ᴛ == reflect.Uint16 || ᴛ == reflect.Uint32 || ᴛ == reflect.Uint64 || ᴛ == reflect.Uint: {
        return true;
    }
    case var ᴛ when ᴛ == reflect.Float32 || ᴛ == reflect.Float64: {
        return true;
    }
    case var ᴛ when ᴛ == reflect.String: {
        return true;
    }
    case var ᴛ when ᴛ == reflect.Uintptr: {
        return true;
    }
    case var ᴛ when ᴛ == reflect.Array: {
        return true;
    }}

    return false;
}

internal static nint Len⁔(/*this*/ ref valuesSorter s) {
    return len(s.values);
}

internal static void Swap⁔(/*this*/ ref valuesSorter s, nint i, nint j) {
    (s.values[i], s.values[j]) = (s.values[j], s.values[i]);
    if (s.strings != nil) {
        (s.strings[i], s.strings[j]) = (s.strings[j], s.strings[i]);
    }
}

internal static bool valueSortLess(reflect.Value a, reflect.Value b) {
    switch (a.Kind()) {
    case var ᴛ when ᴛ == reflect.Bool: {
        return !a.Bool() && b.Bool();
    }
    case var ᴛ when ᴛ == reflect.Int8 || ᴛ == reflect.Int16 || ᴛ == reflect.Int32 || ᴛ == reflect.Int64 || ᴛ == reflect.Int: {
        return a.Int() < b.Int();
    }
    case var ᴛ when ᴛ == reflect.Uint8 || ᴛ == reflect.Uint16 || ᴛ == reflect.Uint32 || ᴛ == reflect.Uint64 || ᴛ == reflect.Uint: {
        return a.Uint() < b.Uint();
    }
    case var ᴛ when ᴛ == reflect.Float32 || ᴛ == reflect.Float64: {
        return a.Float() < b.Float();
    }
    case var ᴛ when ᴛ == reflect.String: {
        return a.String() < b.String();
    }
    case var ᴛ when ᴛ == reflect.Uintptr: {
        return a.Uint() < b.Uint();
    }
    case var ᴛ when ᴛ == reflect.Array: {
        nint l = a.Len();
        for (nint i = 0; i < l; i++) {
            var av = a.Index(i);
            var bv = b.Index(i);
            if (AreEqual(av.Interface(), bv.Interface())) {
                continue;
            }
            return valueSortLess(av, bv);
        }
        break;
    }}

    return a.String() < b.String();
}

internal static bool Less⁔(/*this*/ ref valuesSorter s, nint i, nint j) {
    if (s.strings == nil) {
        return valueSortLess(s.values[i], s.values[j]);
    }
    return s.strings[i] < s.strings[j];
}

internal static void sortValues(slice<reflect.Value> values, ж<ConfigState> cs) {
    if (len(values) == 0) {
        return;
    }
    sort.Sort(newValuesSorter(values, cs));
}

} // end spew_package
