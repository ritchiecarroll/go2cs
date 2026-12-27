// Copyright (c) 2023 Uber Technologies, Inc.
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

using runtime = runtime_package;
using buffer = global::go.go.uber.org.zap.buffer_package;
using bufferpool = global::go.go.uber.org.zap.@internal.bufferpool_package;
using pool = global::go.go.uber.org.zap.@internal.pool_package;
using global::go.go.uber.org.zap;
using global::go.go.uber.org.zap.@internal;

partial class stacktrace_package {

internal static ж<pool.Pool<ж<Stack>>> _stackPool;
internal static void initᴛ_stackPool() { _stackPool = pool.New([GoFunc("init.func1")] ж<Stack> () => Ꮡ(new Stack(
        storage: new slice<uintptr>(64)
    ))); }

partial struct Stack {
    internal slice<uintptr> pcs;
    internal ж<runtime.Frames> frames;
    internal slice<uintptr> storage;
}

partial struct Depth /*num:nint*/;

public static Depth First => /* iota */ 0;
public static Depth Full => 1;

public static partial ж<Stack> Capture(nint skip, Depth depth) {
    var stack = _stackPool.Get();

    switch (depth) {
    case var ᴛ when ᴛ == First: {
        stack.pcs = stack.storage[..1];
        break;
    }
    case var ᴛ when ᴛ == Full: {
        stack.pcs = stack.storage;
        break;
    }}

    nint numFrames = runtime.Callers(
        skip + 2,
        stack.pcs);

    if (depth == Full) {
        var pcs = stack.pcs;
        while (numFrames == len(pcs)) {
            pcs = new slice<uintptr>(len(pcs) * 2);
            numFrames = runtime.Callers(skip + 2, pcs);
        }

        stack.storage = pcs;
        stack.pcs = pcs.slice(0, numFrames);
    } else {
        stack.pcs = stack.pcs.slice(0, numFrames);
    }

    stack.frames = runtime.CallersFrames(stack.pcs);
    return stack;
}

internal static void Free⁔(/*this*/ ж<Stack> Ꮡst) {
    ref var st = ref Ꮡst.DerefOrNull();

    st.frames = default;
    st.pcs = default;
    _stackPool.Put(Ꮡst);
}

internal static nint Count⁔(/*this*/ ref Stack st) {
    return len(st.pcs);
}

internal static (runtime.Frame, bool more) Next⁔(/*this*/ ref Stack st) {
    return st.frames.Next();
}

public static partial @string Take(nint skip) { GoFrame ᒐ = default; try {
    var stack = Capture(skip + 1, Full);
    var stackʗ1 = stack;
    defer(stackʗ1.Free, ref ᒐ);

    var buffer = bufferpool.Get();
    var bufferʗ1 = buffer;
    defer(bufferʗ1.Free, ref ᒐ);

    var stackfmt = NewFormatter(buffer);
    stackfmt.FormatStack(stack);
    return buffer.String();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

partial struct Formatter {
    internal ж<buffer.Buffer> b;
    internal bool nonEmpty;
}

public static Formatter NewFormatter(ж<buffer.Buffer> b) {
    return new Formatter(b: b);
}

internal static void FormatStack⁔(/*this*/ ref Formatter sf, ж<Stack> Ꮡstack) {
    ref var stack = ref Ꮡstack.DerefOrNull();

    for (var (frame, more) = stack.Next(); more; (frame, more) = stack.Next()) {
        sf.FormatFrame(frame);
    }
}

internal static void FormatFrame⁔(/*this*/ ref Formatter sf, runtime.Frame frame) {
    if (sf.nonEmpty) {
        sf.b.AppendByte((byte)'\n');
    }
    sf.nonEmpty = true;
    sf.b.AppendString(frame.Function);
    sf.b.AppendByte((byte)'\n');
    sf.b.AppendByte((byte)'\t');
    sf.b.AppendString(frame.File);
    sf.b.AppendByte((byte)':');
    sf.b.AppendInt((int64)frame.Line);
}

} // end stacktrace_package
