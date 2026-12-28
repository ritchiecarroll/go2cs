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

namespace go.go.uber.org.zap;

using sync = sync_package;

partial class zapcore_package {

partial struct lazyWithCore {
    internal Core core;
    internal Core originalCore;
    /*embed*/ public sync_package.Once Once;
    internal slice<Field> fields;
}

public static Core NewLazyWith(Core core, slice<Field> fields) {
    return new lazyWithCoreжCore(Ꮡ(new lazyWithCore(
        core: default,
        originalCore: core,
        fields: fields
    )));
}

internal static void initOnce⁔(/*this*/ ж<lazyWithCore> Ꮡd) {
    Ꮡd.ᏑOnce.Do([GoFunc("(*lazyWithCore).initOnce.func1")] () => {
        Ꮡd.Value.core = Ꮡd.Value.originalCore.With(Ꮡd.Value.fields);
    });
}

internal static partial Core With⁔(/*this*/ ж<lazyWithCore> Ꮡd, slice<Field> fields) {
    ref var d = ref Ꮡd.DerefOrNull();

    Ꮡd.initOnce();
    return d.core.With(fields);
}

internal static partial ж<CheckedEntry> Check⁔(/*this*/ ж<lazyWithCore> Ꮡd, Entry e, ж<CheckedEntry> ce) {
    ref var d = ref Ꮡd.DerefOrNull();

    if (!d.originalCore.Enabled(e.Level)) {
        return ce;
    }
    Ꮡd.initOnce();
    return d.core.Check(e, ce);
}

internal static partial bool Enabled⁔(/*this*/ ref lazyWithCore d, Level level) {
    return d.originalCore.Enabled(level);
}

internal static partial error Write⁔(/*this*/ ж<lazyWithCore> Ꮡd, Entry e, slice<Field> fields) {
    ref var d = ref Ꮡd.DerefOrNull();

    Ꮡd.initOnce();
    return d.core.Write(e, fields);
}

internal static partial error Sync⁔(/*this*/ ж<lazyWithCore> Ꮡd) {
    ref var d = ref Ꮡd.DerefOrNull();

    Ꮡd.initOnce();
    return d.core.Sync();
}

} // end zapcore_package
