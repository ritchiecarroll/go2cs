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

using atomic = global::go.sync.atomic_package;
using time = time_package;
using global::go.sync;
using ꓸꓸꓸSamplerOption = variadic<zapcore_package.SamplerOption>;

partial class zapcore_package {

internal static Level _numLevels => /* _maxLevel - _minLevel + 1 */ 7;
internal static UntypedInt _countersPerLevel => 4096;

partial struct counter {
    internal atomic.Int64 resetAt;
    internal atomic.Uint64 Δcounter;
}

/* [_numLevels]array<counter> */
/*[7][4096]*/ partial struct counters /*[7]array<counter>*/;

internal static ж<counters> newCounters() {
    return Ꮡ(new counters(new array<array<counter>>(7, () => new(4096))));
}

internal static ж<counter> get⁔(/*this*/ ref counters cs, Level lvl, @string key) {
    var i = (Level)(lvl - _minLevel);
    var j = fnv32a(key) % (uint32)_countersPerLevel;
    return Ꮡ(cs.Value[i], j);
}

internal static uint32 fnv32a(@string s) {
    UntypedInt offset32 = 2166136261;
    const uint32 prime32 = 16777619;
    var hash = (uint32)offset32;
    for (nint i = 0; i < len(s); i++) {
        hash ^= (uint32)((uint32)s[i]);
        hash *= prime32;
    }
    return hash;
}

internal static uint64 IncCheckReset⁔(/*this*/ ж<counter> Ꮡc, time.Time t, time.Duration tick) {
    var tn = t.UnixNano();
    var resetAfter = Ꮡc.ᏑresetAt.Load();
    if (resetAfter > tn) {
        return Ꮡc.ᏑΔcounter.Add(1);
    }

    Ꮡc.ᏑΔcounter.Store(1);

    var newResetAfter = tn + tick.Nanoseconds();
    if (!Ꮡc.ᏑresetAt.CompareAndSwap(resetAfter, newResetAfter)) {
        return Ꮡc.ᏑΔcounter.Add(1);
    }

    return 1;
}

partial struct SamplingDecision /*num:uint32*/;

public static SamplingDecision LogDropped => /* 1 << iota */ 1;
public static SamplingDecision LogSampled => 2;

internal delegate void optionFunc(ж<sampler> _);

internal static partial void apply⁔(/*this*/ optionFunc f, ж<sampler> s) {
    f(s);
}

partial interface SamplerOption {
    void apply(ж<sampler> _);
}

internal static void nopSamplingHook(Entry _Δp0, SamplingDecision _Δp1) { }

public static SamplerOption SamplerHook(Action<Entry, SamplingDecision> hook) {
    return new optionFuncᴠSamplerOption(new optionFunc([GoFunc("SamplerHook.func1")] (ж<sampler> s) => {
        s.hook = hook;
    }));
}

public static Core NewSamplerWithOptions(Core core, time.Duration tick, nint first, nint thereafter, params ꓸꓸꓸSamplerOption optsʗp) {
    var opts = optsʗp.sslice();

    var s = Ꮡ(new sampler(
        Core: core,
        tick: tick,
        counts: newCounters(),
        first: (uint64)first,
        thereafter: (uint64)thereafter,
        hook: nopSamplingHook
    ));
    foreach (var (_, opt) in range(opts)) {
        opt.apply(s);
    }

    return new samplerжCore(s);
}

public partial struct sampler {
    /*embed*/ public Core Core;
    internal ж<counters> counts;
    internal time.Duration tick;
    internal uint64 first, thereafter;
    internal Action<Entry, SamplingDecision> hook;
}

// Go method set entry for the promoted 'Core.Enabled()' - provided ONLY by the embedded
// interface field in *sampler's method set; see the pointer-only satisfaction record.
internal static bool Enabled⁔(/*this*/ sampler recvᴛ, Level arg1ᴛ) => recvᴛ.Core.Enabled(arg1ᴛ);

// Go method set entry for the promoted 'Core.Sync()' - provided ONLY by the embedded
// interface field in *sampler's method set; see the pointer-only satisfaction record.
internal static error Sync⁔(/*this*/ sampler recvᴛ) => recvᴛ.Core.Sync();

// Go method set entry for the promoted 'Core.Write()' - provided ONLY by the embedded
// interface field in *sampler's method set; see the pointer-only satisfaction record.
internal static error Write⁔(/*this*/ sampler recvᴛ, Entry arg1ᴛ, slice<Field> arg2ᴛ) => recvᴛ.Core.Write(arg1ᴛ, arg2ᴛ);

internal static Core _ᴛ8ʗ = new samplerжCore(((ж<sampler>)nil));
internal static leveledEnabler _ᴛ9ʗ = new samplerжleveledEnabler(((ж<sampler>)nil));

public static Core NewSampler(Core core, time.Duration tick, nint first, nint thereafter) {
    return NewSamplerWithOptions(core, tick, first, thereafter);
}

internal static Level Level⁔(/*this*/ ref sampler s) {
    return LevelOf(s.Core);
}

internal static partial Core With⁔(/*this*/ ref sampler s, slice<Field> fields) {
    return new samplerжCore(Ꮡ(new sampler(
        Core: s.Core.With(fields),
        tick: s.tick,
        counts: s.counts,
        first: s.first,
        thereafter: s.thereafter,
        hook: s.hook
    )));
}

internal static partial ж<CheckedEntry> Check⁔(/*this*/ ref sampler s, Entry ent, ж<CheckedEntry> ce) {
    if (!s.Core.Enabled(ent.Level)) {
        return ce;
    }

    if (ent.Level >= _minLevel && ent.Level <= _maxLevel) {
        var counter = s.counts.get(ent.Level, ent.Message);
        var n = counter.IncCheckReset(ent.Time, s.tick);
        if (n > s.first && (s.thereafter == 0 || (n - s.first) % s.thereafter != 0)) {
            s.hook(ent, LogDropped);
            return ce;
        }
        s.hook(ent, LogSampled);
    }
    return s.Core.Check(ent, ce);
}

} // end zapcore_package
