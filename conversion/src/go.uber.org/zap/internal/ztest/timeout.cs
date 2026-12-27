// Copyright (c) 2016 Uber Technologies, Inc.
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

namespace go.go.uber.org.zap.@internal;

using log = log_package;
using os = os_package;
using strconv = strconv_package;
using time = time_package;

partial class ztest_package {

internal static float64 _timeoutScale = 1.0D;

public static time.Duration Timeout(time.Duration @base) {
    return (time.Duration)(int64)((float64)@base * _timeoutScale);
}

public static void Sleep(time.Duration @base) {
    time.Sleep(Timeout(@base));
}

public static Action Initialize(@string factor) {
    var (fv, err) = strconv.ParseFloat(factor, 64);
    if (err != nil) {
        throw panic(err);
    }
    var original = _timeoutScale;
    _timeoutScale = fv;
    return [GoFunc("Initialize.func1")] () => {
        _timeoutScale = original;
    };
}

internal static void init() {
    @string v = os.Getenv("TEST_TIMEOUT_SCALE"); if (v != ""u8) {
        Initialize(v);
        log.Printf("Scaling timeouts by %vx.\n", _timeoutScale);
    }
}

} // end ztest_package
