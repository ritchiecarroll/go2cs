// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.time;

using context = context_package;
using fmt = fmt_package;
using math = math_package;
using sync = sync_package;
using time = time_package;

partial class rate_package {

partial struct Limit /*num:float64*/;

public static Limit Inf => /* Limit(math.MaxFloat64) */ 1.7976931348623157e+308;

public static Limit Every(time.Duration interval) {
    if (interval <= 0) {
        return Inf;
    }
    return 1D / ((Limit)interval.Seconds());
}

partial struct Limiter {
    internal sync.Mutex mu;
    internal Limit limit;
    internal nint burst;
    internal float64 tokens;
    internal time.Time last;
    internal time.Time lastEvent;
}

internal static Limit Limit⁔(/*this*/ ж<Limiter> Ꮡlim) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var lim = ref Ꮡlim.DerefOrNull();

    lim.mu.Lock();
    /* defer lim.mu.Unlock() */ ᒐd1 = true;
    return lim.limit;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡlim.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static nint Burst⁔(/*this*/ ж<Limiter> Ꮡlim) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var lim = ref Ꮡlim.DerefOrNull();

    lim.mu.Lock();
    /* defer lim.mu.Unlock() */ ᒐd1 = true;
    return lim.burst;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡlim.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static float64 TokensAt⁔(/*this*/ ж<Limiter> Ꮡlim, time.Time t) {
    ref var lim = ref Ꮡlim.DerefOrNull();

    lim.mu.Lock();
    var tokens = lim.advance(t);
    lim.mu.Unlock();
    return tokens;
}

internal static float64 Tokens⁔(/*this*/ ж<Limiter> Ꮡlim) {
    return Ꮡlim.TokensAt(time.Now());
}

public static ж<Limiter> NewLimiter(Limit r, nint b) {
    return Ꮡ(new Limiter(
        limit: r,
        burst: b,
        tokens: (float64)b
    ));
}

internal static bool Allow⁔(/*this*/ ж<Limiter> Ꮡlim) {
    return Ꮡlim.AllowN(time.Now(), 1);
}

internal static bool AllowN⁔(/*this*/ ж<Limiter> Ꮡlim, time.Time t, nint n) {
    return Ꮡlim.reserveN(t, n, 0).ok;
}

partial struct Reservation {
    internal bool ok;
    internal ж<Limiter> lim;
    internal nint tokens;
    internal time.Time timeToAct;
    internal Limit limit;
}

internal static bool OK⁔(/*this*/ ref Reservation r) {
    return r.ok;
}

internal static time.Duration Delay⁔(/*this*/ ref Reservation r) {
    return r.DelayFrom(time.Now());
}

public static time.Duration InfDuration => /* time.Duration(math.MaxInt64) */ 9223372036854775807;

internal static time.Duration DelayFrom⁔(/*this*/ ref Reservation r, time.Time t) {
    if (!r.ok) {
        return InfDuration;
    }
    var delay = r.timeToAct.Sub(t);
    if (delay < 0) {
        return 0;
    }
    return delay;
}

internal static void Cancel⁔(/*this*/ ж<Reservation> Ꮡr) {
    Ꮡr.CancelAt(time.Now());
}

internal static void CancelAt⁔(/*this*/ ж<Reservation> Ꮡr, time.Time t) { GoFrame ᒐ = default; try {
    ref var r = ref Ꮡr.DerefOrNull();

    if (!r.ok) {
        return;
    }

    r.lim.Ꮡmu.Lock();
    defer(Ꮡr.Value.lim.Ꮡmu.Unlock, ref ᒐ);

    if (r.lim.limit == Inf || r.tokens == 0 || r.timeToAct.Before(t)) {
        return;
    }

    var evalᴛ1 = r.lim.lastEvent.Sub(r.timeToAct);
    var evalᴛ2 = r.limit.tokensFromDuration(evalᴛ1);
    var restoreTokens = (float64)r.tokens - evalᴛ2;
    if (restoreTokens <= 0D) {
        return;
    }
    var tokens = r.lim.advance(t);
    tokens += restoreTokens;
    var burst = (float64)r.lim.burst; if (tokens > burst) {
        tokens = burst;
    }
    r.lim.last = t;
    r.lim.tokens = tokens;
    if (r.timeToAct.Equal(r.lim.lastEvent)) {
        var evalᴛ3 = r.limit.durationFromTokens((float64)(-r.tokens));
        var prevEvent = r.timeToAct.Add(evalᴛ3);
        if (!prevEvent.Before(t)) {
            r.lim.lastEvent = prevEvent;
        }
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static ж<Reservation> Reserve⁔(/*this*/ ж<Limiter> Ꮡlim) {
    return Ꮡlim.ReserveN(time.Now(), 1);
}

internal static ж<Reservation> ReserveN⁔(/*this*/ ж<Limiter> Ꮡlim, time.Time t, nint n) {
    ref var r = ref heap<Reservation>(Ꮡlim.reserveN(t, n, InfDuration), out var Ꮡr);
    return Ꮡr;
}

internal static error /*err*/ Wait⁔(/*this*/ ж<Limiter> Ꮡlim, context.Context ctx) {
    return Ꮡlim.WaitN(ctx, 1);
}

internal static error /*err*/ WaitN⁔(/*this*/ ж<Limiter> Ꮡlim, context.Context ctx, nint n) {
    var newTimer = [GoFunc("(*Limiter).WaitN.func1")] (/*<-*/channel<time.Time>, Func<bool>, Action) (time.Duration d) => {
        var timer = time.NewTimer(d);
        return (timer.C, timer.Stop, [GoFunc("(*Limiter).WaitN.func1.1")] () => {
        });
    };

    return Ꮡlim.wait(ctx, n, time.Now(), newTimer);
}

internal static error wait⁔(/*this*/ ж<Limiter> Ꮡlim, context.Context ctx, nint n, time.Time t, Func<time.Duration, (/*<-*/channel<time.Time>, Func<bool>, Action)> newTimer) { GoFrame ᒐ = default; try {
    ref var lim = ref Ꮡlim.DerefOrNull();

    lim.mu.Lock();
    nint burst = lim.burst;
    var limit = lim.limit;
    lim.mu.Unlock();

    if (n > burst && limit != Inf) {
        return fmt.Errorf("rate: Wait(n=%d) exceeds limiter's burst %d"u8, n, burst);
    }
    var selᴛ1 = ctx.Done();
    switch (builtin.trySelect(ᐸꟷ(selᴛ1, ꓸꓸꓸ))) {
    case 0 when selᴛ1.ꟷᐳ(out _): {
        return ctx.Err();
    }
    default: {
        break;
    }}
    var waitLimit = InfDuration;
    var (deadline, ok) = ctx.Deadline(); if (ok) {
        waitLimit = deadline.Sub(t);
    }
    ref var r = ref heap<Reservation>(Ꮡlim.reserveN(t, n, waitLimit), out var Ꮡr);
    if (!r.ok) {
        return fmt.Errorf("rate: Wait(n=%d) would exceed context deadline"u8, n);
    }
    var delay = r.DelayFrom(t);
    if (delay == 0) {
        return default;
    }
    var (ch, stop, advance) = newTimer(delay);
    var stopʗ1 = stop;
    defer(() => stopʗ1(), ref ᒐ);
    advance();
    var chᴛ1 = ch;
    var selᴛ3 = ctx.Done();
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ3, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out _): {
        return default;
    }
    case 1 when selᴛ3.ꟷᐳ(out _): {
        Ꮡr.Cancel();
        return ctx.Err();
    }}
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static void SetLimit⁔(/*this*/ ж<Limiter> Ꮡlim, Limit newLimit) {
    Ꮡlim.SetLimitAt(time.Now(), newLimit);
}

internal static void SetLimitAt⁔(/*this*/ ж<Limiter> Ꮡlim, time.Time t, Limit newLimit) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var lim = ref Ꮡlim.DerefOrNull();

    lim.mu.Lock();
    /* defer lim.mu.Unlock() */ ᒐd1 = true;

    var tokens = lim.advance(t);

    lim.last = t;
    lim.tokens = tokens;
    lim.limit = newLimit;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡlim.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static void SetBurst⁔(/*this*/ ж<Limiter> Ꮡlim, nint newBurst) {
    Ꮡlim.SetBurstAt(time.Now(), newBurst);
}

internal static void SetBurstAt⁔(/*this*/ ж<Limiter> Ꮡlim, time.Time t, nint newBurst) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var lim = ref Ꮡlim.DerefOrNull();

    lim.mu.Lock();
    /* defer lim.mu.Unlock() */ ᒐd1 = true;

    var tokens = lim.advance(t);

    lim.last = t;
    lim.tokens = tokens;
    lim.burst = newBurst;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡlim.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static Reservation reserveN⁔(/*this*/ ж<Limiter> Ꮡlim, time.Time t, nint n, time.Duration maxFutureReserve) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var lim = ref Ꮡlim.DerefOrNull();

    lim.mu.Lock();
    /* defer lim.mu.Unlock() */ ᒐd1 = true;

    if (lim.limit == Inf) {
        return new Reservation(
            ok: true,
            lim: Ꮡlim,
            tokens: n,
            timeToAct: t
        );
    }

    var tokens = lim.advance(t);

    tokens -= (float64)n;

    time.Duration waitDuration = default;
    if (tokens < 0D) {
        waitDuration = lim.limit.durationFromTokens(-tokens);
    }

    var ok = n <= lim.burst && waitDuration <= maxFutureReserve;

    var r = new Reservation(
        ok: ok,
        lim: Ꮡlim,
        limit: lim.limit
    );
    if (ok) {
        r.tokens = n;
        r.timeToAct = t.Add(waitDuration);

        lim.last = t;
        lim.tokens = tokens;
        lim.lastEvent = r.timeToAct;
    }

    return r;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡlim.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static float64 /*newTokens*/ advance⁔(/*this*/ ref Limiter lim, time.Time t) {
    var last = lim.last;
    if (t.Before(last)) {
        last = t;
    }

    var elapsed = t.Sub(last);
    var delta = lim.limit.tokensFromDuration(elapsed);
    var tokens = lim.tokens + delta;
    var burst = (float64)lim.burst; if (tokens > burst) {
        tokens = burst;
    }
    return tokens;
}

internal static time.Duration durationFromTokens⁔(/*this*/ Limit limit, float64 tokens) {
    if (limit <= 0D) {
        return InfDuration;
    }

    var duration = (tokens / (float64)limit) * (float64)time.Second;

    if (duration > (float64)math.MaxInt64) {
        return InfDuration;
    }

    return (time.Duration)(int64)duration;
}

internal static float64 tokensFromDuration⁔(/*this*/ Limit limit, time.Duration d) {
    if (limit <= 0D) {
        return 0D;
    }
    return d.Seconds() * (float64)limit;
}

} // end rate_package
