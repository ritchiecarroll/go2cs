namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static void exitFromHelper(channel/*<-*/<@string> log) { GoFrame ᒐ = default; try {
    var logʗ1 = log;
    defer([GoFunc("exitFromHelper.func1")] () => {
        logʗ1.ᐸꟷ("helper defer ran");
    }, ref ᒐ);

    log.ᐸꟷ("helper calling runtime.Goexit");
    runtime.Goexit();
    log.ᐸꟷ("helper resumed (UNREACHABLE)");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    var log = new channel<@string>(16);
    var done = new channel<EmptyStruct>(0);

    var doneʗ1 = done;
    var logʗ1 = log;
    goǃ([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => close(ᴛ1), doneʗ1, ref ᒐ);

        var logʗ2 = logʗ1;
        defer([GoFunc("main.func1.1")] () => {
            logʗ2.ᐸꟷ("goroutine defer 2 ran");
        }, ref ᒐ);

        var logʗ3 = logʗ1;
        defer([GoFunc("main.func1.2")] () => {
            if (recover() == nil) {
                logʗ3.ᐸꟷ("recover() during Goexit returned nil");
            } else {
                logʗ3.ᐸꟷ("recover() during Goexit returned a value (WRONG)");
            }
            logʗ3.ᐸꟷ("goroutine defer 1 ran");
        }, ref ᒐ);

        exitFromHelper(logʗ1.AsSendOnly());
        logʗ1.ᐸꟷ("goroutine resumed (UNREACHABLE)");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });

    ᐸꟷ(done);

    close(log);
    foreach (var line in log) {
        fmt.Println(line);
    }

    var after = new channel<@string>(0);
    var afterʗ1 = after;
    goǃ([GoFunc("main.func2")] () => {
        afterʗ1.ᐸꟷ("a later goroutine still runs");
    });
    fmt.Println(ᐸꟷ(after));

    fmt.Println("main continues past the exited goroutine");

    recoveredFurtherOut();
}

internal partial struct recoveredFurtherOut_arms /*dyn*/ {
    internal @string name;
    internal Action<Action<@string>> run;
}

internal static partial void recoveredFurtherOut() {
    var arms = slice<recoveredFurtherOut_arms>([
        new("the caller recovers", callerRecovers),
        new("the caller has more deferred calls", moreDeferredCalls),
        new("a frame in between replaces the panic", panicReplaced),
        new("the recovering call panics itself", recoveringCallPanics),
        new("the panic leaves a deferred call", leavesADeferredCall),
        new("the Goexit replaced a panic", goexitReplacedAPanic),
        new("a run-time error in the deferred call", runtimeErrorDeferred),
        new("recovered inside the deferred call", recoveredInside),
        new("the function that called Goexit recovers", ownFrameRecovers),
        new("no Goexit", noGoexit),
        new("an iterator recovers the loop body's panic", iteratorRecovers),
        new("an iterator replaces the loop body's panic", iteratorReplaces),
        new("an iterator panics as the loop body exits", iteratorPanics)
    ]);

    foreach (var (_, vᴛ1) in range(arms)) {
        ref var arm = ref heap(new recoveredFurtherOut_arms(), out var Ꮡarm);
        arm = vᴛ1;

        ref var lines = ref heap<slice<@string>>(out var Ꮡlines);
        var done = new channel<EmptyStruct>(0);

        var armʗ1 = arm;
        var doneʗ1 = done;
        goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("recoveredFurtherOut.func1")] () => { GoFrame ᒐ = default; try {
            defer(ᴛ1 => close(ᴛ1), doneʗ1, ref ᒐ);
            defer([GoFunc("recoveredFurtherOut.func1.1")] () => {
                var evalᴛ1 = fmt.Sprint("root: recover() = ", recover());
                Ꮡlines.ValueSlot = append(Ꮡlines.ValueSlot, evalᴛ1);
            }, ref ᒐ);

            armʗ1.run([GoFunc("recoveredFurtherOut.func1.2")] (@string line) => {
                Ꮡlines.ValueSlot = append(Ꮡlines.ValueSlot, line);
            });
            Ꮡlines.ValueSlot = append(Ꮡlines.ValueSlot, (@string)"returned");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });

        ᐸꟷ(done);
        fmt.Printf("%s: %q\n"u8, arm.name, lines);
    }
}

internal static void exitThenPanic(@string value) { GoFrame ᒐ = default; try {
    defer([GoFunc("exitThenPanic.func1")] () => {
        throw panic(value);
    }, ref ᒐ);
    runtime.Goexit();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void recoverAndLog(Action<@string> log, @string who) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    log(fmt.Sprint(who, " recovered ", recover(calledByDefer)));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void callerRecovers(Action<@string> log) {
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("callerRecovers.func1")] () => { GoFrame ᒐ = default; try {
        defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("callerRecovers.func1.1")] () => {
            log(fmt.Sprint("recovered ", recover()));
        }, ref ᒐ);
        exitThenPanic("x");
        log("after exitThenPanic");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    log("after the caller");
}

internal static partial void moreDeferredCalls(Action<@string> log) { GoFrame ᒐ = default; try {
    defer(ᴛ1 => recoverAndLog(ᴛ1, "outermost"), log, ref ᒐ, recovers: true);
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("moreDeferredCalls.func1")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => recoverAndLog(ᴛ1, "last"), log, ref ᒐ, recovers: true);
        defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("moreDeferredCalls.func1.1")] () => {
            func([GoFunc("moreDeferredCalls.func1.1.1")] () => { GoFrame ᒐ = default; try {
                defer(ᴛ1 => recoverAndLog(ᴛ1, "own"), log, ref ᒐ, recovers: true);
                throw panic("y");
            } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
            log("the deferred call goes on");
        }, ref ᒐ);
        defer(ᴛ1 => recoverAndLog(ᴛ1, "first"), log, ref ᒐ, recovers: true);
        exitThenPanic("x");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    log("after the caller");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void panicReplaced(Action<@string> log) { GoFrame ᒐ = default; try {
    defer(ᴛ1 => recoverAndLog(ᴛ1, "caller"), log, ref ᒐ, recovers: true);
    func([GoFunc("panicReplaced.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("panicReplaced.func1.1")] () => {
            throw panic("second");
        }, ref ᒐ);
        exitThenPanic("first");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    log("after the replaced panic");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void recoveringCallPanics(Action<@string> log) { GoFrame ᒐ = default; try {
    defer(ᴛ1 => recoverAndLog(ᴛ1, "caller"), log, ref ᒐ, recovers: true);
    func([GoFunc("recoveringCallPanics.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("recoveringCallPanics.func1.1")] () => {
            recoverAndLog(log, "not the deferred call:");
            throw panic(fmt.Sprint("again ", recover()));
        }, ref ᒐ);
        exitThenPanic("x");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    log("after the second panic");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void leavesADeferredCall(Action<@string> log) {
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("leavesADeferredCall.func1")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => recoverAndLog(ᴛ1, "earlier deferred call"), log, ref ᒐ, recovers: true);
        defer(() => exitThenPanic("from a deferred call"), ref ᒐ);
        log("body");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    log("after the function that defers it");
}

internal static partial void goexitReplacedAPanic(Action<@string> log) {
    func([GoFunc("goexitReplacedAPanic.func1")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => recoverAndLog(ᴛ1, "caller"), log, ref ᒐ, recovers: true);
        func([GoFunc("goexitReplacedAPanic.func1.1")] () => { GoFrame ᒐ = default; try {
            defer([GoFunc("goexitReplacedAPanic.func1.1.1")] () => {
                throw panic("third");
            }, ref ᒐ);
            defer(runtime.Goexit, ref ᒐ);
            throw panic("first");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    log("after the caller");
}

internal static partial void runtimeErrorDeferred(Action<@string> log) {
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("runtimeErrorDeferred.func1")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => recoverAndLog(ᴛ1, "caller"), log, ref ᒐ, recovers: true);
        func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("runtimeErrorDeferred.func1.1")] () => { GoFrame ᒐ = default; try {
            slice<nint> none = default;
            var noneʗ1 = none;
            defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("runtimeErrorDeferred.func1.1.1")] () => {
                log(fmt.Sprint(noneʗ1[len(noneʗ1)]));
            }, ref ᒐ);
            runtime.Goexit();
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    log("after the caller");
}

internal static partial void recoveredInside(Action<@string> log) { GoFrame ᒐ = default; try {
    defer(log, (@string)"deferred by the function", ref ᒐ);
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("recoveredInside.func1")] () => {
        func([GoFunc("recoveredInside.func1.1")] () => { GoFrame ᒐ = default; try {
            defer(ᴛ1 => recoverAndLog(ᴛ1, "inside"), log, ref ᒐ, recovers: true);
            throw panic("z");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
        log("the deferred call goes on");
    }, ref ᒐ);
    runtime.Goexit();
    log("after Goexit");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void ownFrameRecovers(Action<@string> log) {
    func([GoFunc("ownFrameRecovers.func1")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => recoverAndLog(ᴛ1, "itself"), log, ref ᒐ, recovers: true);
        defer([GoFunc("ownFrameRecovers.func1.1")] () => {
            throw panic("x");
        }, ref ᒐ);
        runtime.Goexit();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    log("after the function");
}

internal static partial void noGoexit(Action<@string> log) {
    func([GoFunc("noGoexit.func1")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => recoverAndLog(ᴛ1, "caller"), log, ref ᒐ, recovers: true);
        func([GoFunc("noGoexit.func1.1")] () => { GoFrame ᒐ = default; try {
            defer([GoFunc("noGoexit.func1.1.1")] () => {
                throw panic("second");
            }, ref ᒐ);
            throw panic("first");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    log("after the caller");
}

internal static partial void iteratorRecovers(Action<@string> log) {
    var seq = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("iteratorRecovers.func1")] (Func<nint, bool> yield) => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => recoverAndLog(ᴛ1, "iterator"), log, ref ᒐ, recovers: true);
        yield(1);
        log("after yield");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    var seqʗ1 = seq;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("iteratorRecovers.func2")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => recoverAndLog(ᴛ1, "caller"), log, ref ᒐ, recovers: true);
        // range over func on a coroutine: defer in body
        var loopᴛ1 = new golib.RangeFuncLoop();
        try { foreach (var v in range(seqʗ1, loopᴛ1)) {
            defer(log, fmt.Sprint("deferred in the body ", v), ref ᒐ);
            exitThenPanic("x");
        } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
        log("after the loop");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    log("after the caller");
}

internal static partial void iteratorReplaces(Action<@string> log) {
    var seq = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("iteratorReplaces.func1")] (Func<nint, bool> yield) => { GoFrame ᒐ = default; try {
        defer([GoFunc("iteratorReplaces.func1.1")] () => {
            throw panic("from the iterator");
        }, ref ᒐ);
        yield(1);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    var seqʗ1 = seq;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("iteratorReplaces.func2")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => recoverAndLog(ᴛ1, "caller"), log, ref ᒐ, recovers: true);
        // range over func on a coroutine: defer in body
        var loopᴛ1 = new golib.RangeFuncLoop();
        try { foreach (var v in range(seqʗ1, loopᴛ1)) {
            defer(log, fmt.Sprint("deferred in the body ", v), ref ᒐ);
            exitThenPanic("x");
        } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    log("after the caller");
}

internal static partial void iteratorPanics(Action<@string> log) {
    var seq = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("iteratorPanics.func1")] (Func<nint, bool> yield) => { GoFrame ᒐ = default; try {
        defer([GoFunc("iteratorPanics.func1.1")] () => {
            throw panic("from the iterator");
        }, ref ᒐ);
        yield(1);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    var seqʗ1 = seq;
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("iteratorPanics.func2")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => recoverAndLog(ᴛ1, "caller"), log, ref ᒐ, recovers: true);
        // range over func on a coroutine: defer in body
        var loopᴛ1 = new golib.RangeFuncLoop();
        try { foreach (var v in range(seqʗ1, loopᴛ1)) {
            defer(log, fmt.Sprint("deferred in the body ", v), ref ᒐ);
            runtime.Goexit();
        } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    log("after the caller");
}

} // end main_package
