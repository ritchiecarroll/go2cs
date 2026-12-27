// Copyright (c) 2020 Uber Technologies, Inc.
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

using fmt = fmt_package;

partial class zapcore_package {

partial struct levelFilterCore {
    internal Core core;
    internal LevelEnabler level;
}

internal static Core _ᴛ6ʗ = new levelFilterCoreжCore(((ж<levelFilterCore>)nil));
internal static leveledEnabler _ᴛ7ʗ = new levelFilterCoreжleveledEnabler(((ж<levelFilterCore>)nil));

public static (Core, error) NewIncreaseLevelCore(Core core, LevelEnabler level) {
    for (var l = _maxLevel; l >= _minLevel; l--) {
        if (!core.Enabled(l) && level.Enabled(l)) {
            return (default, fmt.Errorf("invalid increase level, as level %q is allowed by increased level, but not by existing core"u8, l));
        }
    }

    return (new levelFilterCoreжCore(Ꮡ(new levelFilterCore(core, level))), default);
}

internal static partial bool Enabled⁔(/*this*/ ref levelFilterCore c, Level lvl) {
    return c.level.Enabled(lvl);
}

internal static Level Level⁔(/*this*/ ref levelFilterCore c) {
    return LevelOf(c.level);
}

internal static partial Core With⁔(/*this*/ ref levelFilterCore c, slice<Field> fields) {
    return new levelFilterCoreжCore(Ꮡ(new levelFilterCore(c.core.With(fields), c.level)));
}

internal static partial ж<CheckedEntry> Check⁔(/*this*/ ref levelFilterCore c, Entry ent, ж<CheckedEntry> ce) {
    if (!c.Enabled(ent.Level)) {
        return ce;
    }

    return c.core.Check(ent, ce);
}

internal static partial error Write⁔(/*this*/ ref levelFilterCore c, Entry ent, slice<Field> fields) {
    return c.core.Write(ent, fields);
}

internal static partial error Sync⁔(/*this*/ ref levelFilterCore c) {
    return c.core.Sync();
}

} // end zapcore_package
