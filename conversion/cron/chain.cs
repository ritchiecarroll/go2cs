namespace go.github.com.robfig.cron.v3;

using fmt = fmt_package;
using runtime = runtime_package;
using sync = sync_package;
using time = time_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸJobWrapper = variadic<cron_package.JobWrapper>;

partial class cron_package {

public delegate Job JobWrapper(Job _);

partial struct Chain {
    internal slice<JobWrapper> wrappers;
}

public static Chain NewChain(params ꓸꓸꓸJobWrapper cʗp) {
    var c = cʗp.slice();

    return new Chain(c);
}

internal static Job Then⁔(/*this*/ Chain c, Job j) {
    foreach (var i in range(len(c.wrappers))) {
        j = c.wrappers[len(c.wrappers) - i - 1](j);
    }
    return j;
}

public static JobWrapper Recover(Logger logger) {
    return [GoFunc("Recover.func1")] (Job j) => new FuncJobᴠJob(new FuncJob([GoFunc("Recover.func1.1")] () => { GoFrame ᒐ = default; try {
            defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("Recover.func1.1.1")] () => {
                var r = recover(); if (r != nil) {
                    const nint size = /* 64 << 10 */ 65536;
                    var buf = new slice<byte>(size);
                    buf = buf.slice(0, runtime.Stack(buf, false));
                    var (err, ok) = r._<error>(ᐧ);
                    if (!ok) {
                        err = fmt.Errorf("%v"u8, r);
                    }
                    logger.Error(err, "panic", "stack", "...\n" + ((sstring)buf));
                }
            }, ref ᒐ);
            j.Run();
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }));
}

public static JobWrapper DelayIfStillRunning(Logger logger) {
    return [GoFunc("DelayIfStillRunning.func1")] (Job j) => {
        ref var mu = ref heap(new sync.Mutex(), out var Ꮡmu);
        return new FuncJobᴠJob(new FuncJob([GoFunc("DelayIfStillRunning.func1.1")] () => { GoFrame ᒐ = default; try {
            var start = time.Now();
            Ꮡmu.Lock();
            defer(Ꮡmu.Unlock, ref ᒐ);
            var dur = time.Since(start); if (dur > time.Minute) {
                logger.Info("delay", "duration", dur);
            }
            j.Run();
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }));
    };
}

public static JobWrapper SkipIfStillRunning(Logger logger) {
    return [GoFunc("SkipIfStillRunning.func1")] (Job j) => {
        channel<EmptyStruct> ch = new channel<EmptyStruct>(1);
        ch.ᐸꟷ(new EmptyStruct());
        var chʗ1 = ch;
        return new FuncJobᴠJob(new FuncJob([GoFunc("SkipIfStillRunning.func1.1")] () => {
            var chᴛ1 = chʗ1;
            switch (builtin.trySelect(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
            case 0 when chᴛ1.ꟷᐳ(out var v): {
                j.Run();
                chʗ1.ᐸꟷ(v);
                break;
            }
            default: {
                logger.Info("skip");
                break;
            }}
        }));
    };
}

} // end cron_package
