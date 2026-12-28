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

using sort = sort_package;
using sync = sync_package;
using time = time_package;

partial class ztest_package {

partial struct MockClock {
    internal sync.RWMutex mu;
    internal time.Time now;
    internal slice<waiter> waiters;
}

public static ж<MockClock> NewMockClock() {
    return Ꮡ(new MockClock(
        now: time.Now()
    ));
}

internal static time.Time Now⁔(/*this*/ ж<MockClock> Ꮡc) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡmu.RLock();
    /* defer c.mu.RUnlock() */ ᒐd1 = true;
    return c.now;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.Ꮡmu.RUnlock(); ᒐ.Run(); } }

internal static ж<time.Ticker> NewTicker⁔(/*this*/ ж<MockClock> Ꮡc, time.Duration d) {
    var ch = new channel<time.Time>(1);

    ref var tick = ref heap<Action<time.Time>>(out var Ꮡtick);
    var chʗ1 = ch;
    tick = [GoFunc("(*MockClock).NewTicker.func1")] (time.Time now) => {
        ref var next = ref heap<time.Time>(now.Add(d), out var Ꮡnext);
        var chʗ2 = chʗ1;
        var nextʗ1 = next;
        Ꮡc.runAt(next, [GoFunc("(*MockClock).NewTicker.func1.1")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡtick.ValueSlot, nextʗ1, ref ᒐ);

            var chᴛ1 = chʗ2.ᐸꟷ(nextʗ1, ꓸꓸꓸ);
            switch (builtin.trySelect(chᴛ1)) {
            case 0: {
                break;
            }
            default: {
                break;
            }}
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    };
    tick(Ꮡc.Now());

    return Ꮡ(new time.Ticker(C: ch.AsRecvOnly()));
}

internal static void runAt⁔(/*this*/ ж<MockClock> Ꮡc, time.Time t, Action fn) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.Ꮡmu.Lock();
    /* defer c.mu.Unlock() */ ᒐd1 = true;
    c.waiters = append(c.waiters, new waiter(until: t, fn: fn));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡc.Ꮡmu.Unlock(); ᒐ.Run(); } }

partial struct waiter {
    internal time.Time until;
    internal Action fn;
}

internal static void Add⁔(/*this*/ ж<MockClock> Ꮡc, time.Duration d) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    if (d < 0) {
        throw panic("cannot add negative duration");
    }

    Ꮡc.Ꮡmu.Lock();
    /* defer c.mu.Unlock() */ ᒐd1 = true;

    sort.Slice(c.waiters, [GoFunc("(*MockClock).Add.func1")] (nint i, nint j) => Ꮡc.Value.waiters[i].until.Before(Ꮡc.Value.waiters[j].until));

    var newTime = c.now.Add(d);

    while (len(c.waiters) > 0) {
        var w = c.waiters[0];
        if (w.until.After(newTime)) {
            break;
        }
        c.waiters[0] = new waiter();
        c.waiters = c.waiters[1..];

        c.now = w.until;

        Ꮡc.Ꮡmu.Unlock();
        w.fn();
        time.Sleep(1 * time.Millisecond);
        Ꮡc.Ꮡmu.Lock();
    }

    c.now = newTime;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡc.Ꮡmu.Unlock(); ᒐ.Run(); } }

} // end ztest_package
