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

namespace go.go.uber.org;

using atomic = global::go.sync.atomic_package;
using @internal = global::go.go.uber.org.zap.internal_package;
using zapcore = global::go.go.uber.org.zap.zapcore_package;
using global::go.go.uber.org.zap;
using global::go.sync;

partial class zap_package {

public static zapcore.Level DebugLevel => /* zapcore.DebugLevel */ -1;
public static zapcore.Level InfoLevel => /* zapcore.InfoLevel */ 0;
public static zapcore.Level WarnLevel => /* zapcore.WarnLevel */ 1;
public static zapcore.Level ErrorLevel => /* zapcore.ErrorLevel */ 2;
public static zapcore.Level DPanicLevel => /* zapcore.DPanicLevel */ 3;
public static zapcore.Level PanicLevel => /* zapcore.PanicLevel */ 4;
public static zapcore.Level FatalLevel => /* zapcore.FatalLevel */ 5;

public delegate bool LevelEnablerFunc(zapcore.Level _);

internal static partial bool Enabled⁔(/*this*/ LevelEnablerFunc f, zapcore.Level lvl) { return f(lvl); }

partial struct AtomicLevel {
    internal ж<atomic.Int32> l;
}

internal static @internal.LeveledEnabler _ᴛ1ʗ = new AtomicLevel();

public static AtomicLevel NewAtomicLevel() {
    var lvl = new AtomicLevel(l: @new<atomic.Int32>());
    lvl.l.Store((int32)InfoLevel);
    return lvl;
}

public static AtomicLevel NewAtomicLevelAt(zapcore.Level l) {
    var a = NewAtomicLevel();
    a.SetLevel(l);
    return a;
}

public static (AtomicLevel, error) ParseAtomicLevel(@string text) {
    var a = NewAtomicLevel();
    var (l, err) = zapcore.ParseLevel(text);
    if (err != nil) {
        return (a, err);
    }

    a.SetLevel(l);
    return (a, default);
}

internal static bool Enabled⁔(/*this*/ AtomicLevel lvl, zapcore.Level l) {
    return lvl.Level().Enabled(l);
}

internal static zapcore.Level Level⁔(/*this*/ AtomicLevel lvl) {
    return (zapcore.Level)(int8)lvl.l.Load();
}

internal static void SetLevel⁔(/*this*/ AtomicLevel lvl, zapcore.Level l) {
    lvl.l.Store((int32)l);
}

internal static @string String⁔(/*this*/ AtomicLevel lvl) {
    return lvl.Level().String();
}

internal static error UnmarshalText⁔(/*this*/ ж<AtomicLevel> Ꮡlvl, slice<byte> text) {
    ref var lvl = ref Ꮡlvl.DerefOrNull();

    if (lvl.l == nil) {
        lvl.l = Ꮡ(new atomic.Int32());
    }

    ref var l = ref heap(new zapcore.Level(), out var Ꮡl);
    var err = Ꮡl.UnmarshalText(text); if (err != nil) {
        return err;
    }

    Ꮡlvl.SetLevel(l);
    return default;
}

internal static (slice<byte> text, error err) MarshalText⁔(/*this*/ AtomicLevel lvl) {
    return lvl.Level().MarshalText();
}

} // end zap_package
