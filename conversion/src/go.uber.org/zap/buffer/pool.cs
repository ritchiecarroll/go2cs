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

using pool = global::go.go.uber.org.zap.@internal.pool_package;
using global::go.go.uber.org.zap.@internal;

partial class buffer_package {

partial struct Pool {
    internal ж<pool.Pool<ж<Buffer>>> p;
}

public static Pool NewPool() {
    return new Pool(
        p: pool.New([GoFunc("NewPool.func1")] ж<Buffer> () => Ꮡ(new Buffer(
                bs: new slice<byte>(0, _size)
            )))
    );
}

internal static ж<Buffer> Get⁔(/*this*/ Pool p) {
    var buf = p.p.Get();
    buf.Reset();
    buf.pool = p;
    return buf;
}

internal static void put⁔(/*this*/ Pool p, ж<Buffer> buf) {
    p.p.Put(buf);
}

} // end buffer_package
