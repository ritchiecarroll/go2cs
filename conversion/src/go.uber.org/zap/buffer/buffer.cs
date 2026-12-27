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

using strconv = strconv_package;
using time = time_package;

partial class buffer_package {

internal static UntypedInt _size => 1024;

partial struct Buffer {
    internal slice<byte> bs;
    internal Pool pool;
}

internal static void AppendByte⁔(/*this*/ ref Buffer b, byte v) {
    b.bs = append(b.bs, v);
}

internal static void AppendBytes⁔(/*this*/ ref Buffer b, slice<byte> v) {
    b.bs = appendꓸꓸꓸ(b.bs, v);
}

internal static void AppendString⁔(/*this*/ ref Buffer b, @string s) {
    b.bs = append(b.bs, s.ꓸꓸꓸ);
}

internal static void AppendInt⁔(/*this*/ ref Buffer b, int64 i) {
    b.bs = strconv.AppendInt(b.bs, i, 10);
}

internal static void AppendTime⁔(/*this*/ ref Buffer b, time.Time t, @string layout) {
    b.bs = t.AppendFormat(b.bs, layout);
}

internal static void AppendUint⁔(/*this*/ ref Buffer b, uint64 i) {
    b.bs = strconv.AppendUint(b.bs, i, 10);
}

internal static void AppendBool⁔(/*this*/ ref Buffer b, bool v) {
    b.bs = strconv.AppendBool(b.bs, v);
}

internal static void AppendFloat⁔(/*this*/ ref Buffer b, float64 f, nint bitSize) {
    b.bs = strconv.AppendFloat(b.bs, f, (byte)'f', -1, bitSize);
}

internal static nint Len⁔(/*this*/ ref Buffer b) {
    return len(b.bs);
}

internal static nint Cap⁔(/*this*/ ref Buffer b) {
    return cap(b.bs);
}

internal static slice<byte> Bytes⁔(/*this*/ ref Buffer b) {
    return b.bs;
}

internal static @string String⁔(/*this*/ ref Buffer b) {
    return (@string)b.bs;
}

internal static void Reset⁔(/*this*/ ref Buffer b) {
    b.bs = b.bs[..0];
}

internal static (nint, error) Write⁔(/*this*/ ref Buffer b, slice<byte> bs) {
    b.bs = appendꓸꓸꓸ(b.bs, bs);
    return (len(bs), default);
}

internal static error WriteByte⁔(/*this*/ ref Buffer b, byte v) {
    b.AppendByte(v);
    return default;
}

internal static (nint, error) WriteString⁔(/*this*/ ref Buffer b, @string s) {
    b.AppendString(s);
    return (len(s), default);
}

internal static void TrimNewline⁔(/*this*/ ref Buffer b) {
    nint i = len(b.bs) - 1; if (i >= 0) {
        if (b.bs[i] == '\n') {
            b.bs = b.bs.slice(0, i);
        }
    }
}

internal static void Free⁔(/*this*/ ж<Buffer> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.pool.put(Ꮡb);
}

} // end buffer_package
