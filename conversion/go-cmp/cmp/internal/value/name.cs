// Copyright 2020, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp.cmp.@internal;

using reflect = reflect_package;
using strconv = strconv_package;

partial class value_package {

internal static reflect.Type anyType = reflect.TypeOf((ж<any>)nil).Elem();

public static @string TypeString(reflect.Type t, bool qualified) {
    return (@string)appendTypeName(default, t, qualified, false);
}

internal static slice<byte> appendTypeName(slice<byte> b, reflect.Type t, bool qualified, bool elideFunc) {
    if (AreEqual(t, anyType)) {
        return append(b, ((@string)"any").ꓸꓸꓸ);
    }

    if (t.Name() != ""u8) {
        if (qualified && t.PkgPath() != ""u8) {
            b = append(b, (byte)'"');
            b = append(b, t.PkgPath().ꓸꓸꓸ);
            b = append(b, (byte)'"');
            b = append(b, (byte)'.');
            b = append(b, t.Name().ꓸꓸꓸ);
        } else {
            b = append(b, t.String().ꓸꓸꓸ);
        }
        return b;
    }

    reflect.Kind k = t.Kind();
    switch (k) {
    case var ᴛ when ᴛ == reflect.Bool || ᴛ == reflect.String || ᴛ == reflect.UnsafePointer || ᴛ == reflect.Int || ᴛ == reflect.Int8 || ᴛ == reflect.Int16 || ᴛ == reflect.Int32 || ᴛ == reflect.Int64 || ᴛ == reflect.Uint || ᴛ == reflect.Uint8 || ᴛ == reflect.Uint16 || ᴛ == reflect.Uint32 || ᴛ == reflect.Uint64 || ᴛ == reflect.Uintptr || ᴛ == reflect.Float32 || ᴛ == reflect.Float64 || ᴛ == reflect.Complex64 || ᴛ == reflect.Complex128: {
        b = append(b, k.String().ꓸꓸꓸ);
        break;
    }
    case var ᴛ when ᴛ == reflect.Chan: {
        if (t.ChanDir() == reflect.RecvDir) {
            b = append(b, ((@string)"<-").ꓸꓸꓸ);
        }
        b = append(b, ((@string)"chan").ꓸꓸꓸ);
        if (t.ChanDir() == reflect.SendDir) {
            b = append(b, ((@string)"<-").ꓸꓸꓸ);
        }
        b = append(b, (byte)' ');
        b = appendTypeName(b, t.Elem(), qualified, false);
        break;
    }
    case var ᴛ when ᴛ == reflect.Func: {
        if (!elideFunc) {
            b = append(b, ((@string)"func").ꓸꓸꓸ);
        }
        b = append(b, (byte)'(');
        for (nint i = 0; i < t.NumIn(); i++) {
            if (i > 0) {
                b = append(b, ((@string)", ").ꓸꓸꓸ);
            }
            if (i == t.NumIn() - 1 && t.IsVariadic()) {
                b = append(b, ((@string)"...").ꓸꓸꓸ);
                b = appendTypeName(b, t.In(i).Elem(), qualified, false);
            } else {
                b = appendTypeName(b, t.In(i), qualified, false);
            }
        }
        b = append(b, (byte)')');
        switch (t.NumOut()) {
        case 0: {
            break;
        }
        case 1: {
            b = append(b, (byte)' ');
            b = appendTypeName(b, t.Out(0), qualified, false);
            break;
        }
        default: {
            b = append(b, ((@string)" (").ꓸꓸꓸ);
            for (nint i = 0; i < t.NumOut(); i++) {
                if (i > 0) {
                    b = append(b, ((@string)", ").ꓸꓸꓸ);
                }
                b = appendTypeName(b, t.Out(i), qualified, false);
            }
            b = append(b, (byte)')');
            break;
        }}

        break;
    }
    case var ᴛ when ᴛ == reflect.Struct: {
        b = append(b, ((@string)"struct{ ").ꓸꓸꓸ);
        for (nint i = 0; i < t.NumField(); i++) {
            if (i > 0) {
                b = append(b, ((@string)"; ").ꓸꓸꓸ);
            }
            var sf = t.Field(i);
            if (!sf.Anonymous) {
                if (qualified && sf.PkgPath != ""u8) {
                    b = append(b, (byte)'"');
                    b = append(b, sf.PkgPath.ꓸꓸꓸ);
                    b = append(b, (byte)'"');
                    b = append(b, (byte)'.');
                }
                b = append(b, sf.Name.ꓸꓸꓸ);
                b = append(b, (byte)' ');
            }
            b = appendTypeName(b, sf.Type, qualified, false);
            if (sf.Tag != ""u8) {
                b = append(b, (byte)' ');
                b = strconv.AppendQuote(b, (@string)sf.Tag);
            }
        }
        if (b[len(b) - 1] == ' ') {
            b = b.slice(0, len(b) - 1);
        } else {
            b = append(b, (byte)' ');
        }
        b = append(b, (byte)'}');
        break;
    }
    case var ᴛ when ᴛ == reflect.Slice || ᴛ == reflect.Array: {
        b = append(b, (byte)'[');
        if (k == reflect.Array) {
            b = strconv.AppendUint(b, (uint64)t.Len(), 10);
        }
        b = append(b, (byte)']');
        b = appendTypeName(b, t.Elem(), qualified, false);
        break;
    }
    case var ᴛ when ᴛ == reflect.Map: {
        b = append(b, ((@string)"map[").ꓸꓸꓸ);
        b = appendTypeName(b, t.Key(), qualified, false);
        b = append(b, (byte)']');
        b = appendTypeName(b, t.Elem(), qualified, false);
        break;
    }
    case var ᴛ when ᴛ == reflect.Ptr: {
        b = append(b, (byte)'*');
        b = appendTypeName(b, t.Elem(), qualified, false);
        break;
    }
    case var ᴛ when ᴛ == reflect.Interface: {
        b = append(b, ((@string)"interface{ ").ꓸꓸꓸ);
        for (nint i = 0; i < t.NumMethod(); i++) {
            if (i > 0) {
                b = append(b, ((@string)"; ").ꓸꓸꓸ);
            }
            var m = t.Method(i);
            if (qualified && m.PkgPath != ""u8) {
                b = append(b, (byte)'"');
                b = append(b, m.PkgPath.ꓸꓸꓸ);
                b = append(b, (byte)'"');
                b = append(b, (byte)'.');
            }
            b = append(b, m.Name.ꓸꓸꓸ);
            b = appendTypeName(b, m.Type, qualified, true);
        }
        if (b[len(b) - 1] == ' ') {
            b = b.slice(0, len(b) - 1);
        } else {
            b = append(b, (byte)' ');
        }
        b = append(b, (byte)'}');
        break;
    }
    default: {
        throw panic("invalid kind: " + k.String());
        break;
    }}

    return b;
}

} // end value_package
