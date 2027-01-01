// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go;

using fmt = fmt_package;
using strings = strings_package;
using time = time_package;
using svc = golang.org.x.sys.windows.svc_package;
using debug = golang.org.x.sys.windows.svc.debug_package;
using eventlog = golang.org.x.sys.windows.svc.eventlog_package;
using golang.org.x.sys.windows;
using golang.org.x.sys.windows.svc;

partial class main_package {

internal static debug.Log elog;

partial struct exampleService {
}

internal static (bool ssec, uint32 errno) Execute(this ref exampleService m, slice<@string> args, /*<-*/channel<svc.ChangeRequest> r, channel/*<-*/<svc.Status> changes) {
    bool ssec = default;
    uint32 errno = default;

    svc.Accepted cmdsAccepted = /* svc.AcceptStop | svc.AcceptShutdown | svc.AcceptPauseAndContinue */ 7;
    changes.ᐸꟷ(new svc.Status(State: svc.StartPending));
    var fasttick = time.Tick(500 * time.Millisecond);
    var slowtick = time.Tick(2 * time.Second);
    var tick = fasttick;
    changes.ᐸꟷ(new svc.Status(State: svc.Running, Accepts: cmdsAccepted));
loop:
    for (;;) {
        var tickᴛ1 = tick;
        var rᴛ1 = r;
        switch (select(ᐸꟷ(tickᴛ1, ꓸꓸꓸ), ᐸꟷ(rᴛ1, ꓸꓸꓸ))) {
        case 0 when tickᴛ1.ꟷᐳ(out _): {
            beep();
            elog.Info(1, "beep");
            break;
        }
        case 1 when rᴛ1.ꟷᐳ(out var c): {
            switch (c.Cmd) {
            case var ᴛ when ᴛ == svc.Interrogate: {
                changes.ᐸꟷ(c.CurrentStatus);
                time.Sleep(100 * time.Millisecond);
                changes.ᐸꟷ(c.CurrentStatus);
                break;
            }
            case var ᴛ when ᴛ == svc.Stop || ᴛ == svc.Shutdown: {
                @string testOutput = strings.Join(args, "-");
                testOutput += fmt.Sprintf("-%d"u8, c.Context);
                elog.Info(1, testOutput);
                goto break_loop;
                break;
            }
            case var ᴛ when ᴛ == svc.Pause: {
                changes.ᐸꟷ(new svc.Status(State: svc.Paused, Accepts: cmdsAccepted));
                tick = slowtick;
                break;
            }
            case var ᴛ when ᴛ == svc.Continue: {
                changes.ᐸꟷ(new svc.Status(State: svc.Running, Accepts: cmdsAccepted));
                tick = fasttick;
                break;
            }
            default: {
                var evalᴛ1 = fmt.Sprintf("unexpected control request #%d"u8, c);
                elog.Error(1, evalᴛ1);
                break;
            }}

            break;
        }}
continue_loop:;
    }
break_loop:;
    changes.ᐸꟷ(new svc.Status(State: svc.StopPending));
    return (ssec, errno);
}

internal static void runService(@string name, bool isDebug) { GoFrame ᒐ = default; try {
    error err = default;
    if (isDebug) {
        elog = new debug.ConsoleLogжLog(debug.New(name));
    } else {
        var (ᴛ1, ᴛ2) = eventlog.Open(name);
        (elog, err) = (new eventlog_LogжLog(ᴛ1), ᴛ2);
        if (err != nil) {
            return;
        }
    }
    deferᶠ(elog.Close, ref ᒐ);

    var evalᴛ1 = fmt.Sprintf("starting %s service"u8, name);
    elog.Info(1, evalᴛ1);
    var run = svc.Run;
    if (isDebug) {
        run = debug.Run;
    }
    err = run(name, new exampleServiceжHandler(Ꮡ(new exampleService())));
    if (err != nil) {
        var evalᴛ2 = fmt.Sprintf("%s service failed: %v"u8, name, err);
        elog.Error(1, evalᴛ2);
        return;
    }
    var evalᴛ3 = fmt.Sprintf("%s service stopped"u8, name);
    elog.Info(1, evalᴛ3);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
