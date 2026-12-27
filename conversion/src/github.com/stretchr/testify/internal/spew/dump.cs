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
using hex = encoding.hex_package;
using fmt = fmt_package;
using io = io_package;
using os = os_package;
using reflect = reflect_package;
using regexp = regexp_package;
using strconv = strconv_package;
using strings = strings_package;
using encoding;
using ꓸꓸꓸany = variadic<any>;

partial class spew_package {

internal static reflect.Type uint8Type = reflect.TypeOf((uint8)0);
internal static ж<regexp.Regexp> cCharRE = regexp.MustCompile(@"^.*\._Ctype_char$");
internal static ж<regexp.Regexp> cUnsignedCharRE = regexp.MustCompile(@"^.*\._Ctype_unsignedchar$");
internal static ж<regexp.Regexp> cUint8tCharRE = regexp.MustCompile(@"^.*\._Ctype_uint8_t$");

partial struct dumpState {
    internal io.Writer w;
    internal nint depth;
    internal map<uintptr, nint> pointers;
    internal bool ignoreNextType;
    internal bool ignoreNextIndent;
    internal ж<ConfigState> cs;
}

internal static partial void indent⁔(/*this*/ ref dumpState d) {
    if (d.ignoreNextIndent) {
        d.ignoreNextIndent = false;
        return;
    }
    var evalᴛ1 = slice<byte>(d.cs.Indent);
    var evalᴛ2 = bytes.Repeat(evalᴛ1, d.depth);
    d.w.Write(evalᴛ2);
}

internal static reflect.Value unpackValue⁔(/*this*/ ref dumpState d, reflect.Value v) {
    if (v.Kind() == reflect.Interface && !v.IsNil()) {
        v = v.Elem();
    }
    return v;
}

internal static void dumpPtr⁔(/*this*/ ref dumpState d, reflect.Value v) {
    var pointerChainᴷ = new stackAppend<uintptr>();

    foreach (var (k, depth) in d.pointers) {
        if (depth >= d.depth) {
            delete(d.pointers, k);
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
        var (pd, ok) = d.pointers[addr, ꟷ]; if (ok && pd < d.depth) {
            cycleFound = true;
            indirects--;
            break;
        }
        d.pointers[addr] = d.depth;

        ve = ve.Elem();
        if (ve.Kind() == reflect.Interface) {
            if (ve.IsNil()) {
                nilFound = true;
                break;
            }
            ve = ve.Elem();
        }
    }

    d.w.Write(openParenBytes);
    var evalᴛ1 = bytes.Repeat(asteriskBytes, indirects);
    d.w.Write(evalᴛ1);
    var evalᴛ2 = ve.Type();
    var evalᴛ3 = evalᴛ2.String();
    d.w.Write(slice<byte>(evalᴛ3));
    d.w.Write(closeParenBytes);

    if (!d.cs.DisablePointerAddresses && len(pointerChain) > 0) {
        d.w.Write(openParenBytes);
        foreach (var (i, addr) in range(pointerChain)) {
            if (i > 0) {
                d.w.Write(pointerChainBytes);
            }
            printHexPtr(d.w, addr);
        }
        d.w.Write(closeParenBytes);
    }

    d.w.Write(openParenBytes);
    switch (ᐧ) {
    case {} when nilFound: {
        d.w.Write(nilAngleBytes);
        break;
    }
    case {} when cycleFound: {
        d.w.Write(circularBytes);
        break;
    }
    default: {
        d.ignoreNextType = true;
        d.dump(ve);
        break;
    }}

    d.w.Write(closeParenBytes);
}

internal static void dumpSlice⁔(/*this*/ ref dumpState d, reflect.Value v) {
    slice<uint8> buf = default;
    var doConvert = false;
    var doHexDump = false;
    nint numEntries = v.Len();
    if (numEntries > 0) {
        var vt = v.Index(0).Type();
        @string vts = vt.String();
        var matchᴛ1 = false;
        if (cCharRE.MatchString(vts)) { matchᴛ1 = true;
            fallthrough = true;
        }
        if (fallthrough || !matchᴛ1 && (cUnsignedCharRE.MatchString(vts))) { matchᴛ1 = true;
            fallthrough = true;
        }
        if (fallthrough || !matchᴛ1 && (cUint8tCharRE.MatchString(vts))) {
            doConvert = true;
        }
        else if (vt.Kind() == reflect.Uint8) { matchᴛ1 = true;
            do {
                var vs = v;
                if (!vs.CanInterface() || !vs.CanAddr()) {
                    vs = unsafeReflectValue(vs);
                }
                if (!UnsafeDisabled) {
                    vs = vs.Slice(0, numEntries);

                    var iface = vs.Interface();
                    var (Δslice, ok) = iface._<slice<uint8>>(ᐧ); if (ok) {
                        buf = Δslice;
                        doHexDump = true;
                        break;
                    }
                }

                doConvert = true;
            } while (false);
        }

        if (doConvert && vt.ConvertibleTo(uint8Type)) {
            buf = new slice<uint8>(numEntries);
            for (nint i = 0; i < numEntries; i++) {
                var vv = v.Index(i);
                buf[i] = (uint8)vv.Convert(uint8Type).Uint();
            }
            doHexDump = true;
        }
    }

    if (doHexDump) {
        @string indent = strings.Repeat(d.cs.Indent, d.depth);
        @string str = indent + hex.Dump(buf);
        str = strings.Replace(str, "\n", "\n"u8 + indent, -1);
        str = strings.TrimRight(str, d.cs.Indent);
        d.w.Write(slice<byte>(str));
        return;
    }

    for (nint i = 0; i < numEntries; i++) {
        d.dump(d.unpackValue(v.Index(i)));
        if (i < (numEntries - 1)) {
            d.w.Write(commaNewlineBytes);
        } else {
            d.w.Write(newlineBytes);
        }
    }
}

internal static void dump⁔(/*this*/ ref dumpState d, reflect.Value v) {
    reflect.Kind kind = v.Kind();
    if (kind == reflect.Invalid) {
        d.w.Write(invalidAngleBytes);
        return;
    }

    if (kind == reflect.Ptr) {
        d.indent();
        d.dumpPtr(v);
        return;
    }

    if (!d.ignoreNextType) {
        d.indent();
        d.w.Write(openParenBytes);
        var evalᴛ1 = v.Type();
        var evalᴛ2 = evalᴛ1.String();
        d.w.Write(slice<byte>(evalᴛ2));
        d.w.Write(closeParenBytes);
        d.w.Write(spaceBytes);
    }
    d.ignoreNextType = false;

    nint valueLen = 0;
    nint valueCap = 0;
    switch (v.Kind()) {
    case var ᴛ when ᴛ == reflect.Array || ᴛ == reflect.Slice || ᴛ == reflect.Chan: {
        (valueLen, valueCap) = (v.Len(), v.Cap());
        break;
    }
    case var ᴛ when ᴛ == reflect.Map || ᴛ == reflect.String: {
        valueLen = v.Len();
        break;
    }}

    if (valueLen != 0 || !d.cs.DisableCapacities && valueCap != 0) {
        d.w.Write(openParenBytes);
        if (valueLen != 0) {
            d.w.Write(lenEqualsBytes);
            printInt(d.w, (int64)valueLen, 10);
        }
        if (!d.cs.DisableCapacities && valueCap != 0) {
            if (valueLen != 0) {
                d.w.Write(spaceBytes);
            }
            d.w.Write(capEqualsBytes);
            printInt(d.w, (int64)valueCap, 10);
        }
        d.w.Write(closeParenBytes);
        d.w.Write(spaceBytes);
    }

    if (!d.cs.DisableMethods) {
        if ((kind != reflect.Invalid) && (kind != reflect.Interface)) {
            var handled = handleMethods(ref (d.cs).DerefOrNull(), d.w, v); if (handled) {
                return;
            }
        }
    }

    var matchᴛ1 = false;
    if (kind == reflect.Invalid) { matchᴛ1 = true;
    }
    else if (kind == reflect.Bool) { matchᴛ1 = true;
        var evalᴛ3 = v.Bool();
        printBool(d.w, evalᴛ3);
    }
    else if (kind == reflect.Int8 || kind == reflect.Int16 || kind == reflect.Int32 || kind == reflect.Int64 || kind == reflect.Int) { matchᴛ1 = true;
        var evalᴛ4 = v.Int();
        printInt(d.w, evalᴛ4, 10);
    }
    else if (kind == reflect.Uint8 || kind == reflect.Uint16 || kind == reflect.Uint32 || kind == reflect.Uint64 || kind == reflect.Uint) { matchᴛ1 = true;
        var evalᴛ5 = v.Uint();
        printUint(d.w, evalᴛ5, 10);
    }
    else if (kind == reflect.Float32) { matchᴛ1 = true;
        var evalᴛ6 = v.Float();
        printFloat(d.w, evalᴛ6, 32);
    }
    else if (kind == reflect.Float64) { matchᴛ1 = true;
        var evalᴛ7 = v.Float();
        printFloat(d.w, evalᴛ7, 64);
    }
    else if (kind == reflect.Complex64) { matchᴛ1 = true;
        var evalᴛ8 = v.Complex();
        printComplex(d.w, evalᴛ8, 32);
    }
    else if (kind == reflect.Complex128) { matchᴛ1 = true;
        var evalᴛ9 = v.Complex();
        printComplex(d.w, evalᴛ9, 64);
    }
    else if (kind == reflect.Slice) { matchᴛ1 = true;
        do {
            if (v.IsNil()) {
                d.w.Write(nilAngleBytes);
                break;
            }
            fallthrough = true;
        } while (false);
    }
    if (fallthrough || !matchᴛ1 && kind == reflect.Array) { matchᴛ1 = true;
        d.w.Write(openBraceNewlineBytes);
        d.depth++;
        if ((d.cs.MaxDepth != 0) && (d.depth > d.cs.MaxDepth)) {
            d.indent();
            d.w.Write(maxNewlineBytes);
        } else {
            d.dumpSlice(v);
        }
        d.depth--;
        d.indent();
        d.w.Write(closeBraceBytes);
    }
    else if (kind == reflect.String) { matchᴛ1 = true;
        var evalᴛ10 = v.String();
        var evalᴛ11 = strconv.Quote(evalᴛ10);
        d.w.Write(slice<byte>(evalᴛ11));
    }
    else if (kind == reflect.Interface) { matchᴛ1 = true;
        if (v.IsNil()) {
            d.w.Write(nilAngleBytes);
        }
    }
    else if (kind == reflect.Ptr) { matchᴛ1 = true;
    }
    else if (kind == reflect.Map) { matchᴛ1 = true;
        do {
            if (v.IsNil()) {
                d.w.Write(nilAngleBytes);
                break;
            }

            d.w.Write(openBraceNewlineBytes);
            d.depth++;
            if ((d.cs.MaxDepth != 0) && (d.depth > d.cs.MaxDepth)) {
                d.indent();
                d.w.Write(maxNewlineBytes);
            } else {
                nint numEntries = v.Len();
                var keys = v.MapKeys();
                if (d.cs.SortKeys) {
                    sortValues(keys, d.cs);
                }
                foreach (var (i, key) in range(keys)) {
                    d.dump(d.unpackValue(key));
                    d.w.Write(colonSpaceBytes);
                    d.ignoreNextIndent = true;
                    d.dump(d.unpackValue(v.MapIndex(key)));
                    if (i < (numEntries - 1)) {
                        d.w.Write(commaNewlineBytes);
                    } else {
                        d.w.Write(newlineBytes);
                    }
                }
            }
            d.depth--;
            d.indent();
            d.w.Write(closeBraceBytes);
        } while (false);
    }
    else if (kind == reflect.Struct) { matchᴛ1 = true;
        d.w.Write(openBraceNewlineBytes);
        d.depth++;
        if ((d.cs.MaxDepth != 0) && (d.depth > d.cs.MaxDepth)) {
            d.indent();
            d.w.Write(maxNewlineBytes);
        } else {
            var vt = v.Type();
            nint numFields = v.NumField();
            for (nint i = 0; i < numFields; i++) {
                d.indent();
                var vtf = vt.Field(i);
                d.w.Write(slice<byte>(vtf.Name));
                d.w.Write(colonSpaceBytes);
                d.ignoreNextIndent = true;
                d.dump(d.unpackValue(v.Field(i)));
                if (i < (numFields - 1)) {
                    d.w.Write(commaNewlineBytes);
                } else {
                    d.w.Write(newlineBytes);
                }
            }
        }
        d.depth--;
        d.indent();
        d.w.Write(closeBraceBytes);
    }
    else if (kind == reflect.Uintptr) { matchᴛ1 = true;
        var evalᴛ12 = v.Uint();
        printHexPtr(d.w, (uintptr)evalᴛ12);
    }
    else if (kind == reflect.UnsafePointer || kind == reflect.Chan || kind == reflect.Func) {
        var evalᴛ13 = v.Pointer();
        printHexPtr(d.w, evalᴛ13);
    }
    else if (!matchᴛ1) { /* default: */
        if (v.CanInterface()) {
            var evalᴛ14 = v.Interface();
            fmt.Fprintf(d.w, "%v"u8, evalᴛ14);
        } else {
            var evalᴛ15 = v.String();
            fmt.Fprintf(d.w, "%v"u8, evalᴛ15);
        }
    }

}

internal static void fdump(ж<ConfigState> cs, io.Writer w, params ꓸꓸꓸany aʗp) {
    var a = aʗp.sslice();

    foreach (var (_, arg) in range(a)) {
        if (arg == nil) {
            w.Write(interfaceBytes);
            w.Write(spaceBytes);
            w.Write(nilAngleBytes);
            w.Write(newlineBytes);
            continue;
        }

        var d = new dumpState(w: w, cs: cs);
        d.pointers = new map<uintptr, nint>();
        d.dump(reflect.ValueOf(arg));
        d.w.Write(newlineBytes);
    }
}

public static void Fdump(io.Writer w, params ꓸꓸꓸany aʗp) {
    var a = aʗp;

    fdump(ᏑConfig, w, a.ꓸꓸꓸ);
}

public static @string Sdump(params ꓸꓸꓸany aʗp) {
    var a = aʗp;

    ref var buf = ref heap(new bytes.Buffer(), out var Ꮡbuf);
    fdump(ᏑConfig, new bytes_BufferжWriter(Ꮡbuf), a.ꓸꓸꓸ);
    return Ꮡbuf.String();
}

public static void Dump(params ꓸꓸꓸany aʗp) {
    var a = aʗp;

    fdump(ᏑConfig, new os.FileжWriter(os.Stdout), a.ꓸꓸꓸ);
}

} // end spew_package
