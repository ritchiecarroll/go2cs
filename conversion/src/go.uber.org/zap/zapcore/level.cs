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

using bytes = bytes_package;
using errors = errors_package;
using fmt = fmt_package;

partial class zapcore_package {

internal static error errUnmarshalNilLevel = errors.New("can't unmarshal a nil *Level");

partial struct Level /*num:int8*/;

public static Level DebugLevel => /* iota - 1 */ -1;
public static Level InfoLevel => 0;
public static Level WarnLevel => 1;
public static Level ErrorLevel => 2;
public static Level DPanicLevel => 3;
public static Level PanicLevel => 4;
public static Level FatalLevel => 5;
internal static Level _minLevel => /* DebugLevel */ -1;
internal static Level _maxLevel => /* FatalLevel */ 5;
public static Level InvalidLevel => /* _maxLevel + 1 */ 6;

public static (Level, error) ParseLevel(@string text) {
    ref var level = ref heap(new Level(), out var Ꮡlevel);
    var err = Ꮡlevel.UnmarshalText(slice<byte>(text));
    return (level, err);
}

partial interface leveledEnabler :
    LevelEnabler
{
    Level Level();
}

public static Level LevelOf(LevelEnabler enab) {
    var (lvler, ok) = enab._<leveledEnabler>(ᐧ); if (ok) {
        return lvler.Level();
    }

    for (var lvl = _minLevel; lvl <= _maxLevel; lvl++) {
        if (enab.Enabled(lvl)) {
            return lvl;
        }
    }

    return InvalidLevel;
}

internal static @string String⁔(/*this*/ Level l) {
    switch (l) {
    case var ᴛ when ᴛ == DebugLevel: {
        return "debug";
    }
    case var ᴛ when ᴛ == InfoLevel: {
        return "info";
    }
    case var ᴛ when ᴛ == WarnLevel: {
        return "warn";
    }
    case var ᴛ when ᴛ == ErrorLevel: {
        return "error";
    }
    case var ᴛ when ᴛ == DPanicLevel: {
        return "dpanic";
    }
    case var ᴛ when ᴛ == PanicLevel: {
        return "panic";
    }
    case var ᴛ when ᴛ == FatalLevel: {
        return "fatal";
    }
    default: {
        return fmt.Sprintf("Level(%d)"u8, l);
    }}

}

internal static @string CapitalString⁔(/*this*/ Level l) {
    switch (l) {
    case var ᴛ when ᴛ == DebugLevel: {
        return "DEBUG";
    }
    case var ᴛ when ᴛ == InfoLevel: {
        return "INFO";
    }
    case var ᴛ when ᴛ == WarnLevel: {
        return "WARN";
    }
    case var ᴛ when ᴛ == ErrorLevel: {
        return "ERROR";
    }
    case var ᴛ when ᴛ == DPanicLevel: {
        return "DPANIC";
    }
    case var ᴛ when ᴛ == PanicLevel: {
        return "PANIC";
    }
    case var ᴛ when ᴛ == FatalLevel: {
        return "FATAL";
    }
    default: {
        return fmt.Sprintf("LEVEL(%d)"u8, l);
    }}

}

internal static (slice<byte>, error) MarshalText⁔(/*this*/ Level l) {
    return (slice<byte>(l.String()), default);
}

internal static error UnmarshalText⁔(/*this*/ ж<Level> Ꮡl, slice<byte> text) {
    ref var l = ref Ꮡl.DerefOrNull();

    if (Ꮡl == nil) {
        return errUnmarshalNilLevel;
    }
    if (!l.unmarshalText(text) && !l.unmarshalText(bytes.ToLower(text))) {
        return fmt.Errorf("unrecognized level: %q"u8, text);
    }
    return default;
}

internal static bool unmarshalText⁔(/*this*/ ref Level l, slice<byte> text) {
    var exprᴛ1 = ((sstring)text);
    switch (ᐧ) {
    case {} when exprᴛ1 == "debug"u8: {
        l = DebugLevel;
        break;
    }
    case {} when exprᴛ1 == "info"u8 || exprᴛ1 == ""u8: {
        l = InfoLevel;
        break;
    }
    case {} when exprᴛ1 == "warn"u8 || exprᴛ1 == "warning"u8: {
        l = WarnLevel;
        break;
    }
    case {} when exprᴛ1 == "error"u8: {
        l = ErrorLevel;
        break;
    }
    case {} when exprᴛ1 == "dpanic"u8: {
        l = DPanicLevel;
        break;
    }
    case {} when exprᴛ1 == "panic"u8: {
        l = PanicLevel;
        break;
    }
    case {} when exprᴛ1 == "fatal"u8: {
        l = FatalLevel;
        break;
    }
    default: {
        return false;
    }}

    return true;
}

internal static error Set⁔(/*this*/ ж<Level> Ꮡl, @string s) {
    return Ꮡl.UnmarshalText(slice<byte>(s));
}

internal static any Get⁔(/*this*/ ref Level l) {
    return l;
}

internal static bool Enabled⁔(/*this*/ Level l, Level lvl) {
    return lvl >= l;
}

partial interface LevelEnabler {
    bool Enabled(Level _);
}

} // end zapcore_package
