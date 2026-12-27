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

namespace go.go.uber.org;

using pool = global::go.go.uber.org.zap.@internal.pool_package;
using zapcore = global::go.go.uber.org.zap.zapcore_package;
using global::go.go.uber.org.zap;
using global::go.go.uber.org.zap.@internal;

partial class zap_package {

internal static ж<pool.Pool<ж<errArrayElem>>> _errArrayElemPool;
internal static void initᴛ_errArrayElemPool() { _errArrayElemPool = pool.New([GoFunc("init.func3")] ж<errArrayElem> () => Ꮡ(new errArrayElem())); }

public static Field Error(error err) {
    return NamedError("error", err);
}

public static Field NamedError(@string key, error err) {
    if (err == nil) {
        return Skip();
    }
    return new Field(Key: key, Type: zapcore.ErrorType, Interface: err);
}

partial struct errArray /*[]error*/;

internal static error MarshalLogArray⁔(/*this*/ errArray errs, zapcore.ArrayEncoder arr) {
    foreach (var i in range(len(errs))) {
        if (errs[i] == nil) {
            continue;
        }
        var elem = _errArrayElemPool.Get();
        elem.error = errs[i];
        var err = arr.AppendObject(new errArrayElemжObjectMarshaler(elem));
        elem.error = default;
        _errArrayElemPool.Put(elem);
        if (err != nil) {
            return err;
        }
    }
    return default;
}

partial struct errArrayElem {
    /*embed*/ internal error error;
}

internal static error MarshalLogObject⁔(/*this*/ ref errArrayElem e, zapcore.ObjectEncoder enc) {
    Error(e.error).AddTo(enc);
    return default;
}

} // end zap_package
