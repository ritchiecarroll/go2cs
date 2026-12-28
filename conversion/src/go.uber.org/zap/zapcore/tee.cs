// Copyright (c) 2016-2022 Uber Technologies, Inc.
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
using ꓸꓸꓸCore = variadic<zapcore_package.Core>;

partial class zapcore_package {

partial struct multiCore /*[]Core*/;

internal static leveledEnabler _ᴛ10ʗ = ((multiCore)default);
internal static Core _ᴛ11ʗ = ((multiCore)default);

public static Core NewTee(params ꓸꓸꓸCore coresʗp) {
    var cores = coresʗp.slice();

    switch (len(cores)) {
    case 0: {
        return NewNopCore();
    }
    case 1: {
        return cores[0];
    }
    default: {
        return ((multiCore)cores);
    }}

}

internal static Core With⁔(/*this*/ multiCore mc, slice<Field> fields) {
    var clone = new multiCore(len(mc));
    foreach (var i in range(len(mc))) {
        clone[i] = mc[i].With(fields);
    }
    return clone;
}

internal static Level Level⁔(/*this*/ multiCore mc) {
    var minLvl = _maxLevel;
    foreach (var i in range(len(mc))) {
        var lvl = LevelOf(mc[i]); if (lvl < minLvl) {
            minLvl = lvl;
        }
    }
    return minLvl;
}

internal static bool Enabled⁔(/*this*/ multiCore mc, Level lvl) {
    foreach (var i in range(len(mc))) {
        if (mc[i].Enabled(lvl)) {
            return true;
        }
    }
    return false;
}

internal static ж<CheckedEntry> Check⁔(/*this*/ multiCore mc, Entry ent, ж<CheckedEntry> Ꮡce) {
    ref var ce = ref Ꮡce.DerefOrNull();

    foreach (var i in range(len(mc))) {
        Ꮡce = mc[i].Check(ent, Ꮡce); ce = ref Ꮡce.DerefOrNull();
    }
    return Ꮡce;
}

internal static error Write⁔(/*this*/ multiCore mc, Entry ent, slice<Field> fields) {
    error err = default;
    foreach (var i in range(len(mc))) {
        err = multierr.Append(err, mc[i].Write(ent, fields));
    }
    return err;
}

internal static error Sync⁔(/*this*/ multiCore mc) {
    error err = default;
    foreach (var i in range(len(mc))) {
        err = multierr.Append(err, mc[i].Sync());
    }
    return err;
}

} // end zapcore_package
