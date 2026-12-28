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

namespace go.go.uber.org.zap.zaptest;

using zapcore = global::go.go.uber.org.zap.zapcore_package;
using global::go.go.uber.org.zap;

partial class observer_package {

partial struct LoggedEntry {
    /*embed*/ public global::go.go.uber.org.zap.zapcore_package.Entry Entry;
    public slice<zapcore.Field> Context;
}

internal static map<@string, any> ContextMap⁔(/*this*/ LoggedEntry e) {
    var encoder = zapcore.NewMapObjectEncoder();
    foreach (var (_, f) in range(e.Context)) {
        f.AddTo(new zapcore.MapObjectEncoderжObjectEncoder(encoder));
    }
    return encoder.Fields;
}

} // end observer_package
