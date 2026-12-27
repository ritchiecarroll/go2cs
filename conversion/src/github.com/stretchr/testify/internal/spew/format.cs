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
using reflect = reflect_package;
using strconv = strconv_package;
using strings = strings_package;
using io = io_package;

partial class spew_package {

internal static readonly @string supportedFlags = "0-+# "u8;

partial struct formatState {
    internal any value;
    internal fmt.State fs;
    internal nint depth;
    internal map<uintptr, nint> pointers;
    internal bool ignoreNextType;
    internal ж<ConfigState> cs;
}

internal static @string /*format*/ buildDefaultFormat⁔(/*this*/ ref formatState f) {
    @string format = default;

    var buf = bytes.NewBuffer(percentBytes);

    foreach (var (_, flag) in (@string)supportedFlags) {
        if (f.fs.Flag((nint)flag)) {
            buf.WriteRune(flag);
        }
    }

    buf.WriteRune('v');

    format = buf.String();
    return format;
}

internal static @string /*format*/ constructOrigFormat⁔(/*this*/ ref formatState f, rune verb) {
    @string format = default;

    var buf = bytes.NewBuffer(percentBytes);

    foreach (var (_, flag) in (@string)supportedFlags) {
        if (f.fs.Flag((nint)flag)) {
            buf.WriteRune(flag);
        }
    }

    {
        var (width, ok) = f.fs.Width(); if (ok) {
            buf.WriteString(strconv.Itoa(width));
        }
    }

    {
        var (precision, ok) = f.fs.Precision(); if (ok) {
            buf.Write(precisionBytes);
            buf.WriteString(strconv.Itoa(precision));
        }
    }

    buf.WriteRune(verb);

    format = buf.String();
    return format;
}

internal static reflect.Value unpackValue⁔(/*this*/ ref formatState f, reflect.Value v) {
    if (v.Kind() == reflect.Interface) {
        f.ignoreNextType = false;
        if (!v.IsNil()) {
            v = v.Elem();
        }
    }
    return v;
}

internal static void formatPtr⁔(/*this*/ ref formatState f, reflect.Value v) {
    var pointerChainᴷ = new stackAppend<uintptr>();

    var showTypes = f.fs.Flag('#');
    if (v.IsNil() && (!showTypes || f.ignoreNextType)) {
        f.fs.Write(nilAngleBytes);
        return;
    }

    foreach (var (k, depth) in f.pointers) {
        if (depth >= f.depth) {
            delete(f.pointers, k);
        }
    }

    var pointerChain = new slice<uintptr>(0);

    var nilFound = false;
    var cycleFound = false;
    nint indirects = 0;
    var ve = v;
    while (ve.Kind() == reflect.Ptr) {
        if (ve.IsNil()) {
            nilFound = true;
            break;
        }
        indirects++;
        var addr = ve.Pointer();
        pointerChain = append(pointerChainᴷ, pointerChain, addr);
        var (pd, ok) = f.pointers[addr, ꟷ]; if (ok && pd < f.depth) {
            cycleFound = true;
            indirects--;
            break;
        }
        f.pointers[addr] = f.depth;

        ve = ve.Elem();
        if (ve.Kind() == reflect.Interface) {
            if (ve.IsNil()) {
                nilFound = true;
                break;
            }
            ve = ve.Elem();
        }
    }

    if (showTypes && !f.ignoreNextType) {
        f.fs.Write(openParenBytes);
        var evalᴛ1 = bytes.Repeat(asteriskBytes, indirects);
        f.fs.Write(evalᴛ1);
        var evalᴛ2 = ve.Type();
        var evalᴛ3 = evalᴛ2.String();
        f.fs.Write(slice<byte>(evalᴛ3));
        f.fs.Write(closeParenBytes);
    } else {
        if (nilFound || cycleFound) {
            indirects += strings.Count(ve.Type().String(), "*");
        }
        f.fs.Write(openAngleBytes);
        var evalᴛ4 = strings.Repeat("*", indirects);
        f.fs.Write(slice<byte>(evalᴛ4));
        f.fs.Write(closeAngleBytes);
    }

    if (f.fs.Flag('+') && (len(pointerChain) > 0)) {
        f.fs.Write(openParenBytes);
        foreach (var (i, addr) in range(pointerChain)) {
            if (i > 0) {
                f.fs.Write(pointerChainBytes);
            }
            printHexPtr(fmt_StateᴠWriter.ᐧFrom(f.fs), addr);
        }
        f.fs.Write(closeParenBytes);
    }

    switch (ᐧ) {
    case {} when nilFound: {
        f.fs.Write(nilAngleBytes);
        break;
    }
    case {} when cycleFound: {
        f.fs.Write(circularShortBytes);
        break;
    }
    default: {
        f.ignoreNextType = true;
        f.format(ve);
        break;
    }}

}

internal static void format⁔(/*this*/ ref formatState f, reflect.Value v) {
    reflect.Kind kind = v.Kind();
    if (kind == reflect.Invalid) {
        f.fs.Write(invalidAngleBytes);
        return;
    }

    if (kind == reflect.Ptr) {
        f.formatPtr(v);
        return;
    }

    if (!f.ignoreNextType && f.fs.Flag('#')) {
        f.fs.Write(openParenBytes);
        var evalᴛ1 = v.Type();
        var evalᴛ2 = evalᴛ1.String();
        f.fs.Write(slice<byte>(evalᴛ2));
        f.fs.Write(closeParenBytes);
    }
    f.ignoreNextType = false;

    if (!f.cs.DisableMethods) {
        if ((kind != reflect.Invalid) && (kind != reflect.Interface)) {
            var handled = handleMethods(ref (f.cs).DerefOrNull(), fmt_StateᴠWriter.ᐧFrom(f.fs), v); if (handled) {
                return;
            }
        }
    }

    var matchᴛ1 = false;
    if (kind == reflect.Invalid) { matchᴛ1 = true;
    }
    else if (kind == reflect.Bool) { matchᴛ1 = true;
        var evalᴛ3 = v.Bool();
        printBool(fmt_StateᴠWriter.ᐧFrom(f.fs), evalᴛ3);
    }
    else if (kind == reflect.Int8 || kind == reflect.Int16 || kind == reflect.Int32 || kind == reflect.Int64 || kind == reflect.Int) { matchᴛ1 = true;
        var evalᴛ4 = v.Int();
        printInt(fmt_StateᴠWriter.ᐧFrom(f.fs), evalᴛ4, 10);
    }
    else if (kind == reflect.Uint8 || kind == reflect.Uint16 || kind == reflect.Uint32 || kind == reflect.Uint64 || kind == reflect.Uint) { matchᴛ1 = true;
        var evalᴛ5 = v.Uint();
        printUint(fmt_StateᴠWriter.ᐧFrom(f.fs), evalᴛ5, 10);
    }
    else if (kind == reflect.Float32) { matchᴛ1 = true;
        var evalᴛ6 = v.Float();
        printFloat(fmt_StateᴠWriter.ᐧFrom(f.fs), evalᴛ6, 32);
    }
    else if (kind == reflect.Float64) { matchᴛ1 = true;
        var evalᴛ7 = v.Float();
        printFloat(fmt_StateᴠWriter.ᐧFrom(f.fs), evalᴛ7, 64);
    }
    else if (kind == reflect.Complex64) { matchᴛ1 = true;
        var evalᴛ8 = v.Complex();
        printComplex(fmt_StateᴠWriter.ᐧFrom(f.fs), evalᴛ8, 32);
    }
    else if (kind == reflect.Complex128) { matchᴛ1 = true;
        var evalᴛ9 = v.Complex();
        printComplex(fmt_StateᴠWriter.ᐧFrom(f.fs), evalᴛ9, 64);
    }
    else if (kind == reflect.Slice) { matchᴛ1 = true;
        do {
            if (v.IsNil()) {
                f.fs.Write(nilAngleBytes);
                break;
            }
            fallthrough = true;
        } while (false);
    }
    if (fallthrough || !matchᴛ1 && kind == reflect.Array) { matchᴛ1 = true;
        f.fs.Write(openBracketBytes);
        f.depth++;
        if ((f.cs.MaxDepth != 0) && (f.depth > f.cs.MaxDepth)) {
            f.fs.Write(maxShortBytes);
        } else {
            nint numEntries = v.Len();
            for (nint i = 0; i < numEntries; i++) {
                if (i > 0) {
                    f.fs.Write(spaceBytes);
                }
                f.ignoreNextType = true;
                f.format(f.unpackValue(v.Index(i)));
            }
        }
        f.depth--;
        f.fs.Write(closeBracketBytes);
    }
    else if (kind == reflect.String) { matchᴛ1 = true;
        var evalᴛ10 = v.String();
        f.fs.Write(slice<byte>(evalᴛ10));
    }
    else if (kind == reflect.Interface) { matchᴛ1 = true;
        if (v.IsNil()) {
            f.fs.Write(nilAngleBytes);
        }
    }
    else if (kind == reflect.Ptr) { matchᴛ1 = true;
    }
    else if (kind == reflect.Map) { matchᴛ1 = true;
        do {
            if (v.IsNil()) {
                f.fs.Write(nilAngleBytes);
                break;
            }

            f.fs.Write(openMapBytes);
            f.depth++;
            if ((f.cs.MaxDepth != 0) && (f.depth > f.cs.MaxDepth)) {
                f.fs.Write(maxShortBytes);
            } else {
                var keys = v.MapKeys();
                if (f.cs.SortKeys) {
                    sortValues(keys, f.cs);
                }
                foreach (var (i, key) in range(keys)) {
                    if (i > 0) {
                        f.fs.Write(spaceBytes);
                    }
                    f.ignoreNextType = true;
                    f.format(f.unpackValue(key));
                    f.fs.Write(colonBytes);
                    f.ignoreNextType = true;
                    f.format(f.unpackValue(v.MapIndex(key)));
                }
            }
            f.depth--;
            f.fs.Write(closeMapBytes);
        } while (false);
    }
    else if (kind == reflect.Struct) { matchᴛ1 = true;
        nint numFields = v.NumField();
        f.fs.Write(openBraceBytes);
        f.depth++;
        if ((f.cs.MaxDepth != 0) && (f.depth > f.cs.MaxDepth)) {
            f.fs.Write(maxShortBytes);
        } else {
            var vt = v.Type();
            for (nint i = 0; i < numFields; i++) {
                if (i > 0) {
                    f.fs.Write(spaceBytes);
                }
                var vtf = vt.Field(i);
                if (f.fs.Flag('+') || f.fs.Flag('#')) {
                    f.fs.Write(slice<byte>(vtf.Name));
                    f.fs.Write(colonBytes);
                }
                f.format(f.unpackValue(v.Field(i)));
            }
        }
        f.depth--;
        f.fs.Write(closeBraceBytes);
    }
    else if (kind == reflect.Uintptr) { matchᴛ1 = true;
        var evalᴛ11 = v.Uint();
        printHexPtr(fmt_StateᴠWriter.ᐧFrom(f.fs), (uintptr)evalᴛ11);
    }
    else if (kind == reflect.UnsafePointer || kind == reflect.Chan || kind == reflect.Func) {
        var evalᴛ12 = v.Pointer();
        printHexPtr(fmt_StateᴠWriter.ᐧFrom(f.fs), evalᴛ12);
    }
    else if (!matchᴛ1) { /* default: */
        @string format = f.buildDefaultFormat();
        if (v.CanInterface()) {
            var evalᴛ13 = v.Interface();
            fmt.Fprintf(fmt_StateᴠWriter.ᐧFrom(f.fs), format, evalᴛ13);
        } else {
            var evalᴛ14 = v.String();
            fmt.Fprintf(fmt_StateᴠWriter.ᐧFrom(f.fs), format, evalᴛ14);
        }
    }

}

internal static partial void Format⁔(/*this*/ ref formatState f, fmt.State fs, rune verb) {
    f.fs = fs;

    if (verb != 'v') {
        @string format = f.constructOrigFormat(verb);
        fmt.Fprintf(fmt_StateᴠWriter.ᐧFrom(fs), format, f.value);
        return;
    }

    if (f.value == nil) {
        if (fs.Flag('#')) {
            fs.Write(interfaceBytes);
        }
        fs.Write(nilAngleBytes);
        return;
    }

    f.format(reflect.ValueOf(f.value));
}

internal static fmt.Formatter newFormatter(ж<ConfigState> cs, any v) {
    var fs = Ꮡ(new formatState(value: v, cs: cs));
    fs.pointers = new map<uintptr, nint>();
    return new formatStateжFormatter(fs);
}

public static fmt.Formatter NewFormatter(any v) {
    return newFormatter(ᏑConfig, v);
}

} // end spew_package
