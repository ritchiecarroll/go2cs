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

using multierr = global::go.go.uber.org.multierr_package;
using global::go.go.uber.org;

partial class zapcore_package {

partial struct hooked {
    /*embed*/ public Core Core;
    internal slice<Func<Entry, error>> funcs;
}

// Go method set entry for the promoted 'Core.Enabled()' - provided ONLY by the embedded
// interface field in *hooked's method set; see the pointer-only satisfaction record.
internal static bool Enabled⁔(/*this*/ hooked recvᴛ, Level arg1ᴛ) => recvᴛ.Core.Enabled(arg1ᴛ);

// Go method set entry for the promoted 'Core.Sync()' - provided ONLY by the embedded
// interface field in *hooked's method set; see the pointer-only satisfaction record.
internal static error Sync⁔(/*this*/ hooked recvᴛ) => recvᴛ.Core.Sync();

internal static Core _ᴛ4ʗ = new hookedжCore(((ж<hooked>)nil));
internal static leveledEnabler _ᴛ5ʗ = new hookedжleveledEnabler(((ж<hooked>)nil));

public static Core RegisterHooks(Core core, params variadic<Func<Entry, error>> hooksʗp) {
    var hooks = hooksʗp.sslice();

    var funcs = appendꓸꓸꓸ(slice<Func<Entry, error>>([]), hooks);
    return new hookedжCore(Ꮡ(new hooked(
        Core: core,
        funcs: funcs
    )));
}

internal static Level Level⁔(/*this*/ ref hooked h) {
    return LevelOf(h.Core);
}

internal static partial ж<CheckedEntry> Check⁔(/*this*/ ж<hooked> Ꮡh, Entry ent, ж<CheckedEntry> ce) {
    ref var h = ref Ꮡh.DerefOrNull();

    var downstream = h.Core.Check(ent, ce); if (downstream != nil) {
        return downstream.AddCore(ent, new hookedжCore(Ꮡh));
    }
    return ce;
}

internal static partial Core With⁔(/*this*/ ref hooked h, slice<Field> fields) {
    return new hookedжCore(Ꮡ(new hooked(
        Core: h.Core.With(fields),
        funcs: h.funcs
    )));
}

internal static error Write⁔(/*this*/ ref hooked h, Entry ent, slice<Field> _) {
    error err = default;
    foreach (var i in range(len(h.funcs))) {
        err = multierr.Append(err, h.funcs[i](ent));
    }
    return err;
}

} // end zapcore_package
