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

namespace go.go.uber.org.zap;

using color = global::go.go.uber.org.zap.@internal.color_package;
using global::go.go.uber.org.zap.@internal;

partial class zapcore_package {

[GoLazy] partial class lazyᴛ_levelToColor { internal static map<Level, color.Color> _levelToColor = new map<Level, color.Color>{
    [DebugLevel] = color.Magenta,
    [InfoLevel] = color.Blue,
    [WarnLevel] = color.Yellow,
    [ErrorLevel] = color.Red,
    [DPanicLevel] = color.Red,
    [PanicLevel] = color.Red,
    [FatalLevel] = color.Red
}; }
internal static color.Color _unknownLevelColor = color.Red;
internal static map<Level, @string> _levelToLowercaseColorString;
internal static void initᴛ_levelToLowercaseColorString() { _levelToLowercaseColorString = new map<Level, @string>(len(_levelToColor)); }
internal static map<Level, @string> _levelToCapitalColorString;
internal static void initᴛ_levelToCapitalColorString() { _levelToCapitalColorString = new map<Level, @string>(len(_levelToColor)); }

internal static void init() {
    foreach (var (level, color) in _levelToColor) {
        var evalᴛ1 = level.String();
        var evalᴛ2 = color.Add(evalᴛ1);
        _levelToLowercaseColorString[level] = evalᴛ2;
        var evalᴛ3 = level.CapitalString();
        var evalᴛ4 = color.Add(evalᴛ3);
        _levelToCapitalColorString[level] = evalᴛ4;
    }
}

} // end zapcore_package
