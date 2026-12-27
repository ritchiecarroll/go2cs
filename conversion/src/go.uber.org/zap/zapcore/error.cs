// Copyright (c) 2017 Uber Technologies, Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

namespace go.go.uber.org.zap;

using fmt = fmt_package;
using reflect = reflect_package;
using pool = global::go.go.uber.org.zap.@internal.pool_package;
using global::go.go.uber.org.zap.@internal;

partial class zapcore_package {

internal static error /*retErr*/ encodeError(@string key, error err, ObjectEncoder enc) { error retErr = default; GoFrame ᒐ = default; try {
    defer([GoFunc("encodeError.func1")] () => {
        var rerr = recover(); if (rerr != nil) {
            ref var v = ref heap<reflect.Value>(reflect.ValueOf(err), out var Ꮡv); if (v.Kind() == reflect.Ptr && v.IsNil()) {
                enc.AddString(key, "<nil>");
                return;
            }

            retErr = fmt.Errorf("PANIC=%v"u8, rerr);
        }
    }, ref ᒐ);

    @string basic = err.Error();
    enc.AddString(key, basic);

    switch (err.type()) {
    case {} Δe when Δe._<errorGroup>(out var e): {
        retErr = enc.AddArray(key + "Causes"u8, (errArray)e.Errors()); goto ᒐdone;
    }
    case {} Δe when Δe._<fmt.Formatter>(out var e): {
        @string verbose = fmt.Sprintf("%+v"u8, e);
        if (verbose != basic) {
            enc.AddString(key + "Verbose"u8, verbose);
        }
        break;
    }}
    retErr = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return retErr; }

partial interface errorGroup {
    slice<error> Errors();
}

partial struct errArray /*[]error*/;

internal static error MarshalLogArray⁔(/*this*/ errArray errs, ArrayEncoder arr) {
    foreach (var i in range(len(errs))) {
        if (errs[i] == nil) {
            continue;
        }

        var el = newErrArrayElem(errs[i]);
        var err = arr.AppendObject(new errArrayElemжObjectMarshaler(el));
        el.Free();
        if (err != nil) {
            return err;
        }
    }
    return default;
}

internal static ж<pool.Pool<ж<errArrayElem>>> _errArrayElemPool;
internal static void initᴛ_errArrayElemPool() { _errArrayElemPool = pool.New([GoFunc("init.func3")] ж<errArrayElem> () => Ꮡ(new errArrayElem())); }

partial struct errArrayElem {
    internal error err;
}

internal static ж<errArrayElem> newErrArrayElem(error err) {
    var e = _errArrayElemPool.Get();
    e.err = err;
    return e;
}

internal static partial error MarshalLogArray⁔(/*this*/ ж<errArrayElem> Ꮡe, ArrayEncoder arr) {
    return arr.AppendObject(new errArrayElemжObjectMarshaler(Ꮡe));
}

internal static error MarshalLogObject⁔(/*this*/ ref errArrayElem e, ObjectEncoder enc) {
    return encodeError("error", e.err, enc);
}

internal static void Free⁔(/*this*/ ж<errArrayElem> Ꮡe) {
    ref var e = ref Ꮡe.DerefOrNull();

    e.err = default;
    _errArrayElemPool.Put(Ꮡe);
}

} // end zapcore_package
