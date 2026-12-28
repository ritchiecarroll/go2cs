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

namespace go.go.uber.org.zap.zaptest;

using strings = strings_package;
using sync = sync_package;
using time = time_package;
using @internal = global::go.go.uber.org.zap.internal_package;
using zapcore = global::go.go.uber.org.zap.zapcore_package;
using global::go.go.uber.org.zap;

partial class observer_package {

partial struct ObservedLogs {
    internal sync.RWMutex mu;
    internal slice<LoggedEntry> logs;
}

internal static nint Len⁔(/*this*/ ж<ObservedLogs> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    Ꮡo.Ꮡmu.RLock();
    nint n = len(o.logs);
    Ꮡo.Ꮡmu.RUnlock();
    return n;
}

internal static slice<LoggedEntry> All⁔(/*this*/ ж<ObservedLogs> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    Ꮡo.Ꮡmu.RLock();
    var ret = new slice<LoggedEntry>(len(o.logs), () => new(nil));
    copy(ret, o.logs);
    Ꮡo.Ꮡmu.RUnlock();
    return ret;
}

internal static slice<LoggedEntry> TakeAll⁔(/*this*/ ж<ObservedLogs> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    Ꮡo.Ꮡmu.Lock();
    var ret = o.logs;
    o.logs = default;
    Ꮡo.Ꮡmu.Unlock();
    return ret;
}

internal static slice<LoggedEntry> AllUntimed⁔(/*this*/ ж<ObservedLogs> Ꮡo) {
    var ret = Ꮡo.All();
    foreach (var i in range(len(ret))) {
        ret[i].Time = new time.Time();
    }
    return ret;
}

internal static ж<ObservedLogs> FilterLevelExact⁔(/*this*/ ж<ObservedLogs> Ꮡo, zapcore.Level level) {
    return Ꮡo.Filter([GoFunc("(*ObservedLogs).FilterLevelExact.func1")] (LoggedEntry e) => e.Level == level);
}

internal static ж<ObservedLogs> FilterMessage⁔(/*this*/ ж<ObservedLogs> Ꮡo, @string msg) {
    return Ꮡo.Filter([GoFunc("(*ObservedLogs).FilterMessage.func1")] (LoggedEntry e) => e.Message == msg);
}

internal static ж<ObservedLogs> FilterLoggerName⁔(/*this*/ ж<ObservedLogs> Ꮡo, @string name) {
    return Ꮡo.Filter([GoFunc("(*ObservedLogs).FilterLoggerName.func1")] (LoggedEntry e) => e.LoggerName == name);
}

internal static ж<ObservedLogs> FilterMessageSnippet⁔(/*this*/ ж<ObservedLogs> Ꮡo, @string snippet) {
    return Ꮡo.Filter([GoFunc("(*ObservedLogs).FilterMessageSnippet.func1")] (LoggedEntry e) => strings.Contains(e.Message, snippet));
}

internal static ж<ObservedLogs> FilterField⁔(/*this*/ ж<ObservedLogs> Ꮡo, zapcore.Field field) {
    var fieldʗ1 = field;
    return Ꮡo.Filter([GoFunc("(*ObservedLogs).FilterField.func1")] (LoggedEntry e) => {
        foreach (var (_, ctxField) in range(e.Context)) {
            if (ctxField.ΔEquals(fieldʗ1)) {
                return true;
            }
        }
        return false;
    });
}

internal static ж<ObservedLogs> FilterFieldKey⁔(/*this*/ ж<ObservedLogs> Ꮡo, @string key) {
    return Ꮡo.Filter([GoFunc("(*ObservedLogs).FilterFieldKey.func1")] (LoggedEntry e) => {
        foreach (var (_, ctxField) in range(e.Context)) {
            if (ctxField.Key == key) {
                return true;
            }
        }
        return false;
    });
}

internal static ж<ObservedLogs> Filter⁔(/*this*/ ж<ObservedLogs> Ꮡo, Func<LoggedEntry, bool> keep) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var o = ref Ꮡo.DerefOrNull();

    Ꮡo.Ꮡmu.RLock();
    /* defer o.mu.RUnlock() */ ᒐd1 = true;

    slice<LoggedEntry> filtered = default;
    foreach (var (_, entry) in range(o.logs)) {
        if (keep(entry)) {
            filtered = append(filtered, entry);
        }
    }
    return Ꮡ(new ObservedLogs(logs: filtered));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡo.Ꮡmu.RUnlock(); ᒐ.Run(); } }

internal static void add⁔(/*this*/ ж<ObservedLogs> Ꮡo, LoggedEntry log) {
    ref var o = ref Ꮡo.DerefOrNull();

    Ꮡo.Ꮡmu.Lock();
    o.logs = append(o.logs, log);
    Ꮡo.Ꮡmu.Unlock();
}

public static (zapcore.Core, ж<ObservedLogs>) New(zapcore.LevelEnabler enab) {
    var ol = Ꮡ(new ObservedLogs());
    return (new contextObserverжCore(Ꮡ(new contextObserver(
        LevelEnabler: enab,
        logs: ol
    ))), ol);
}

partial struct contextObserver {
    /*embed*/ public global::go.go.uber.org.zap.zapcore_package.LevelEnabler LevelEnabler;
    internal ж<ObservedLogs> logs;
    internal slice<zapcore.Field> context;
}

internal static zapcore.Core _ᴛ1ʗ = new contextObserverжCore(((ж<contextObserver>)nil));
internal static @internal.LeveledEnabler _ᴛ2ʗ = new contextObserverжLeveledEnabler(((ж<contextObserver>)nil));

internal static zapcore.Level Level⁔(/*this*/ ref contextObserver co) {
    return zapcore.LevelOf(co.LevelEnabler);
}

internal static ж<zapcore.CheckedEntry> Check⁔(/*this*/ ж<contextObserver> Ꮡco, zapcore.Entry ent, ж<zapcore.CheckedEntry> ce) {
    ref var co = ref Ꮡco.DerefOrNull();

    if (co.LevelEnabler.Enabled(ent.Level)) {
        return ce.AddCore(ent, new contextObserverжCore(Ꮡco));
    }
    return ce;
}

internal static zapcore.Core With⁔(/*this*/ ref contextObserver co, slice<zapcore.Field> fields) {
    return new contextObserverжCore(Ꮡ(new contextObserver(
        LevelEnabler: co.LevelEnabler,
        logs: co.logs,
        context: appendꓸꓸꓸ(co.context.slice(0, len(co.context), len(co.context)), fields)
    )));
}

internal static error Write⁔(/*this*/ ref contextObserver co, zapcore.Entry ent, slice<zapcore.Field> fields) {
    var all = new slice<zapcore.Field>(0, len(fields) + len(co.context));
    all = appendꓸꓸꓸ(all, co.context);
    all = appendꓸꓸꓸ(all, fields);
    co.logs.add(new LoggedEntry(ent, all));
    return default;
}

internal static error Sync⁔(/*this*/ ref contextObserver co) {
    return default;
}

} // end observer_package
