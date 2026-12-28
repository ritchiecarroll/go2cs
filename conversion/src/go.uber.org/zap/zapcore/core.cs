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

using buffer = global::go.go.uber.org.zap.buffer_package;
using global::go.go.uber.org.zap;
using time = time_package;

partial class zapcore_package {

partial interface Core :
    LevelEnabler
{
    Core With(slice<Field> _);
    ж<CheckedEntry> Check(Entry _Δp0, ж<CheckedEntry> _Δp1);
    error Write(Entry _Δp0, slice<Field> _Δp1);
    error Sync();
}

partial struct nopCore {
}

public static Core NewNopCore() { return new nopCore(); }
internal static bool Enabled⁔(/*this*/ nopCore _Δp0, Level _Δp1) { return false; }
internal static Core With⁔(/*this*/ nopCore n, slice<Field> _) { return n; }
internal static ж<CheckedEntry> Check⁔(/*this*/ nopCore _Δp0, Entry _Δp1, ж<CheckedEntry> ce) { return ce; }
internal static error Write⁔(/*this*/ nopCore _Δp0, Entry _Δp1, slice<Field> _Δp2) { return default; }
internal static error Sync⁔(/*this*/ nopCore _) { return default; }

public static Core NewCore(Encoder enc, WriteSyncer ws, LevelEnabler enab) {
    return new ioCoreжCore(Ꮡ(new ioCore(
        LevelEnabler: enab,
        enc: enc,
        @out: ws
    )));
}

partial struct ioCore {
    /*embed*/ public LevelEnabler LevelEnabler;
    internal Encoder enc;
    internal WriteSyncer @out;
}

internal static Core _ᴛ1ʗ = new ioCoreжCore(((ж<ioCore>)nil));
internal static leveledEnabler _ᴛ2ʗ = new ioCoreжleveledEnabler(((ж<ioCore>)nil));

internal static Level Level⁔(/*this*/ ref ioCore c) {
    return LevelOf(c.LevelEnabler);
}

internal static Core With⁔(/*this*/ ref ioCore c, slice<Field> fields) {
    var clone = c.clone();
    addFields(clone.enc, fields);
    return new ioCoreжCore(clone);
}

internal static ж<CheckedEntry> Check⁔(/*this*/ ж<ioCore> Ꮡc, Entry ent, ж<CheckedEntry> ce) {
    ref var c = ref Ꮡc.DerefOrNull();

    if (c.LevelEnabler.Enabled(ent.Level)) {
        return ce.AddCore(ent, new ioCoreжCore(Ꮡc));
    }
    return ce;
}

internal static partial error Write⁔(/*this*/ ref ioCore c, Entry ent, slice<Field> fields) {
    var (buf, err) = c.enc.EncodeEntry(ent, fields);
    if (err != nil) {
        return err;
    }
    var evalᴛ1 = buf.Bytes();
    (_, err) = c.@out.Write(evalᴛ1);
    buf.Free();
    if (err != nil) {
        return err;
    }
    if (ent.Level > ErrorLevel) {
        _ = c.Sync();
    }
    return default;
}

internal static partial error Sync⁔(/*this*/ ref ioCore c) {
    return c.@out.Sync();
}

internal static partial ж<ioCore> clone⁔(/*this*/ ref ioCore c) {
    var evalᴛ1 = c.enc.Clone();
    return Ꮡ(new ioCore(
        LevelEnabler: c.LevelEnabler,
        enc: evalᴛ1,
        @out: c.@out
    ));
}

} // end zapcore_package
