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

using os = os_package;

partial class exit_package {

internal static Action<nint> _exit = os.Exit;

public static partial void With(nint code) {
    _exit(code);
}

partial struct StubbedExit {
    public bool Exited;
    public nint Code;
    internal Action<nint> prev;
}

public static ж<StubbedExit> Stub() {
    var s = Ꮡ(new StubbedExit(prev: _exit));
    var sʗ1 = s;
        _exit = (nint p1) => sʗ1.exit(p1);
    return s;
}

public static ж<StubbedExit> WithStub(Action f) { GoFrame ᒐ = default; try {
    var s = Stub();
    var sʗ1 = s;
    defer(sʗ1.Unstub, ref ᒐ);
    f();
    return s;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static void Unstub⁔(/*this*/ ref StubbedExit se) {
    _exit = se.prev;
}

internal static void exit⁔(/*this*/ ref StubbedExit se, nint code) {
    se.Exited = true;
    se.Code = code;
}

} // end exit_package
