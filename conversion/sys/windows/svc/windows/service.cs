// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys.windows;

using errors = errors_package;
using sync = sync_package;
using @unsafe = unsafe_package;
using windows = go.golang.org.x.sys.windows_package;
using go.golang.org.x.sys;

partial class svc_package {

partial struct State /*num:uint32*/;

public static State Stopped => /* State(windows.SERVICE_STOPPED) */ 1;
public static State StartPending => /* State(windows.SERVICE_START_PENDING) */ 2;
public static State StopPending => /* State(windows.SERVICE_STOP_PENDING) */ 3;
public static State Running => /* State(windows.SERVICE_RUNNING) */ 4;
public static State ContinuePending => /* State(windows.SERVICE_CONTINUE_PENDING) */ 5;
public static State PausePending => /* State(windows.SERVICE_PAUSE_PENDING) */ 6;
public static State Paused => /* State(windows.SERVICE_PAUSED) */ 7;

partial struct Cmd /*num:uint32*/;

public static Cmd Stop => /* Cmd(windows.SERVICE_CONTROL_STOP) */ 1;
public static Cmd Pause => /* Cmd(windows.SERVICE_CONTROL_PAUSE) */ 2;
public static Cmd Continue => /* Cmd(windows.SERVICE_CONTROL_CONTINUE) */ 3;
public static Cmd Interrogate => /* Cmd(windows.SERVICE_CONTROL_INTERROGATE) */ 4;
public static Cmd Shutdown => /* Cmd(windows.SERVICE_CONTROL_SHUTDOWN) */ 5;
public static Cmd ParamChange => /* Cmd(windows.SERVICE_CONTROL_PARAMCHANGE) */ 6;
public static Cmd NetBindAdd => /* Cmd(windows.SERVICE_CONTROL_NETBINDADD) */ 7;
public static Cmd NetBindRemove => /* Cmd(windows.SERVICE_CONTROL_NETBINDREMOVE) */ 8;
public static Cmd NetBindEnable => /* Cmd(windows.SERVICE_CONTROL_NETBINDENABLE) */ 9;
public static Cmd NetBindDisable => /* Cmd(windows.SERVICE_CONTROL_NETBINDDISABLE) */ 10;
public static Cmd DeviceEvent => /* Cmd(windows.SERVICE_CONTROL_DEVICEEVENT) */ 11;
public static Cmd HardwareProfileChange => /* Cmd(windows.SERVICE_CONTROL_HARDWAREPROFILECHANGE) */ 12;
public static Cmd PowerEvent => /* Cmd(windows.SERVICE_CONTROL_POWEREVENT) */ 13;
public static Cmd SessionChange => /* Cmd(windows.SERVICE_CONTROL_SESSIONCHANGE) */ 14;
public static Cmd PreShutdown => /* Cmd(windows.SERVICE_CONTROL_PRESHUTDOWN) */ 15;

partial struct Accepted /*num:uint32*/;

public static Accepted AcceptStop => /* Accepted(windows.SERVICE_ACCEPT_STOP) */ 1;
public static Accepted AcceptShutdown => /* Accepted(windows.SERVICE_ACCEPT_SHUTDOWN) */ 4;
public static Accepted AcceptPauseAndContinue => /* Accepted(windows.SERVICE_ACCEPT_PAUSE_CONTINUE) */ 2;
public static Accepted AcceptParamChange => /* Accepted(windows.SERVICE_ACCEPT_PARAMCHANGE) */ 8;
public static Accepted AcceptNetBindChange => /* Accepted(windows.SERVICE_ACCEPT_NETBINDCHANGE) */ 16;
public static Accepted AcceptHardwareProfileChange => /* Accepted(windows.SERVICE_ACCEPT_HARDWAREPROFILECHANGE) */ 32;
public static Accepted AcceptPowerEvent => /* Accepted(windows.SERVICE_ACCEPT_POWEREVENT) */ 64;
public static Accepted AcceptSessionChange => /* Accepted(windows.SERVICE_ACCEPT_SESSIONCHANGE) */ 128;
public static Accepted AcceptPreShutdown => /* Accepted(windows.SERVICE_ACCEPT_PRESHUTDOWN) */ 256;

partial struct ActivityStatus /*num:uint32*/;

public static ActivityStatus Active => /* ActivityStatus(windows.SERVICE_ACTIVE) */ 1;
public static ActivityStatus Inactive => /* ActivityStatus(windows.SERVICE_INACTIVE) */ 2;
public static ActivityStatus AnyActivity => /* ActivityStatus(windows.SERVICE_STATE_ALL) */ 3;

partial struct Status {
    public State State;
    public Accepted Accepts;
    public uint32 CheckPoint;
    public uint32 WaitHint;
    public uint32 ProcessId;
    public uint32 Win32ExitCode;
    public uint32 ServiceSpecificExitCode;
}

partial struct StartReason /*num:uint32*/;

public static StartReason StartReasonDemand => /* StartReason(windows.SERVICE_START_REASON_DEMAND) */ 1;
public static StartReason StartReasonAuto => /* StartReason(windows.SERVICE_START_REASON_AUTO) */ 2;
public static StartReason StartReasonTrigger => /* StartReason(windows.SERVICE_START_REASON_TRIGGER) */ 4;
public static StartReason StartReasonRestartOnFailure => /* StartReason(windows.SERVICE_START_REASON_RESTART_ON_FAILURE) */ 8;
public static StartReason StartReasonDelayedAuto => /* StartReason(windows.SERVICE_START_REASON_DELAYEDAUTO) */ 16;

partial struct ChangeRequest {
    public Cmd Cmd;
    public uint32 EventType;
    public uintptr EventData;
    public Status CurrentStatus;
    public uintptr Context;
}

partial interface Handler {
    (bool svcSpecificEC, uint32 exitCode) Execute(slice<@string> args, /*<-*/channel<ChangeRequest> r, channel/*<-*/<Status> s);
}

partial struct ctlEvent {
    internal Cmd cmd;
    internal uint32 eventType;
    internal uintptr eventData;
    internal uintptr context;
    internal uint32 errno;
}

partial struct service {
    internal ж<uint16> namePointer;
    internal windows.Handle h;
    internal channel<ctlEvent> c;
    internal Handler handler;
}

partial struct exitCode {
    internal bool isSvcSpecific;
    internal uint32 errno;
}

internal static error updateStatus⁔(/*this*/ ref service s, ж<Status> Ꮡstatus, ж<exitCode> Ꮡec) {
    ref var status = ref Ꮡstatus.DerefOrNull();
    ref var ec = ref Ꮡec.DerefOrNull();

    if (s.h == 0) {
        return errors.New("updateStatus with no service status handle");
    }
    ref var t = ref heap(new windows.SERVICE_STATUS(), out var Ꮡt);
    t.ServiceType = windows.SERVICE_WIN32_OWN_PROCESS;
    t.CurrentState = (uint32)status.State;
    if ((Accepted)(status.Accepts & AcceptStop) != 0) {
        t.ControlsAccepted |= (uint32)(windows.SERVICE_ACCEPT_STOP);
    }
    if ((Accepted)(status.Accepts & AcceptShutdown) != 0) {
        t.ControlsAccepted |= (uint32)(windows.SERVICE_ACCEPT_SHUTDOWN);
    }
    if ((Accepted)(status.Accepts & AcceptPauseAndContinue) != 0) {
        t.ControlsAccepted |= (uint32)(windows.SERVICE_ACCEPT_PAUSE_CONTINUE);
    }
    if ((Accepted)(status.Accepts & AcceptParamChange) != 0) {
        t.ControlsAccepted |= (uint32)(windows.SERVICE_ACCEPT_PARAMCHANGE);
    }
    if ((Accepted)(status.Accepts & AcceptNetBindChange) != 0) {
        t.ControlsAccepted |= (uint32)(windows.SERVICE_ACCEPT_NETBINDCHANGE);
    }
    if ((Accepted)(status.Accepts & AcceptHardwareProfileChange) != 0) {
        t.ControlsAccepted |= (uint32)(windows.SERVICE_ACCEPT_HARDWAREPROFILECHANGE);
    }
    if ((Accepted)(status.Accepts & AcceptPowerEvent) != 0) {
        t.ControlsAccepted |= (uint32)(windows.SERVICE_ACCEPT_POWEREVENT);
    }
    if ((Accepted)(status.Accepts & AcceptSessionChange) != 0) {
        t.ControlsAccepted |= (uint32)(windows.SERVICE_ACCEPT_SESSIONCHANGE);
    }
    if ((Accepted)(status.Accepts & AcceptPreShutdown) != 0) {
        t.ControlsAccepted |= (uint32)(windows.SERVICE_ACCEPT_PRESHUTDOWN);
    }
    if (ec.errno == 0) {
        t.Win32ExitCode = windows.NO_ERROR;
        t.ServiceSpecificExitCode = windows.NO_ERROR;
    } else if (ec.isSvcSpecific) {
        t.Win32ExitCode = (uint32)windows.ERROR_SERVICE_SPECIFIC_ERROR;
        t.ServiceSpecificExitCode = ec.errno;
    } else {
        t.Win32ExitCode = ec.errno;
        t.ServiceSpecificExitCode = windows.NO_ERROR;
    }
    t.CheckPoint = status.CheckPoint;
    t.WaitHint = status.WaitHint;
    return windows.SetServiceStatus(s.h, Ꮡt);
}

internal static readonly ж<sync.Once> ᏑinitCallbacks = new StaticBox<sync.Once>(default(sync.Once));
internal static ref sync.Once initCallbacks => ref ((StaticBox<sync.Once>)ᏑinitCallbacks).ValueSlot;
internal static uintptr ctlHandlerCallback;
internal static uintptr serviceMainCallback;

internal static uintptr ctlHandler(uintptr ctl, uintptr evtype, uintptr evdata, uintptr context) {
    var e = new ctlEvent(cmd: ((Cmd)(uint32)ctl), eventType: (uint32)evtype, eventData: evdata, context: 123456);
    theService.c.ᐸꟷ(e);
    return 0;
}

internal static readonly ж<service> ᏑtheService = new StaticBox<service>(default(service));
internal static ref service theService => ref ((StaticBox<service>)ᏑtheService).ValueSlot;

internal static partial uintptr serviceMain(uint32 argc, ж<ж<uint16>> argv) { GoFrame ᒐ = default; try {
    var (handle, err) = windows.RegisterServiceCtrlHandlerEx(theService.namePointer, ctlHandlerCallback, 0);
    if (err._<windowsꓸErrno>(out var sysErr)) {
        return (uintptr)sysErr;
    } else if (err != nil) {
        return (uintptr)windows.ERROR_UNKNOWN_EXCEPTION;
    }
    theService.h = handle;
    defer([GoFunc("serviceMain.func1")] () => {
        theService.h = 0;
    }, ref ᒐ);
    var args16 = @unsafe.Slice(argv, (nint)argc);

    var args = new slice<@string>(len(args16));
    foreach (var (i, a) in range(args16)) {
        args[i] = windows.UTF16PtrToString(a);
    }

    var cmdsToHandler = new channel<ChangeRequest>(0);
    var changesFromHandler = new channel<Status>(0);
    var exitFromHandler = new channel<exitCode>(0);

    var argsʗ1 = args;
    var changesFromHandlerʗ1 = changesFromHandler;
    var cmdsToHandlerʗ1 = cmdsToHandler;
    var exitFromHandlerʗ1 = exitFromHandler;
    goǃ([GoFunc("serviceMain.func2")] () => {
        var (ss, errno) = theService.handler.Execute(argsʗ1, cmdsToHandlerʗ1.AsRecvOnly(), changesFromHandlerʗ1.AsSendOnly());
        exitFromHandlerʗ1.ᐸꟷ(new exitCode(ss, errno));
    });

    ref var ec = ref heap<exitCode>(new exitCode(isSvcSpecific: true, errno: 0), out var Ꮡec);
    var outcr = new ChangeRequest(
        CurrentStatus: new Status(State: Stopped)
    );
    channel<ChangeRequest> outch = default;
    var inch = theService.c;
loop:
    for (;;) {
        var inchᴛ1 = inch;
        var outchᴛ1 = outch.ᐸꟷ(outcr, ꓸꓸꓸ);
        var changesFromHandlerᴛ1 = changesFromHandler;
        var exitFromHandlerᴛ1 = exitFromHandler;
        switch (select(ᐸꟷ(inchᴛ1, ꓸꓸꓸ), outchᴛ1, ᐸꟷ(changesFromHandlerᴛ1, ꓸꓸꓸ), ᐸꟷ(exitFromHandlerᴛ1, ꓸꓸꓸ))) {
        case 0 when inchᴛ1.ꟷᐳ(out var r): {
            if (r.errno != 0) {
                ec.errno = r.errno;
                goto break_loop;
            }
            inch = default;
            outch = cmdsToHandler;
            outcr.Cmd = r.cmd;
            outcr.EventType = r.eventType;
            outcr.EventData = r.eventData;
            outcr.Context = r.context;
            break;
        }
        case 1: {
            inch = theService.c;
            outch = default;
            break;
        }
        case 2 when changesFromHandlerᴛ1.ꟷᐳ(out var cᴛ1): {
            ref var c = ref heap(cᴛ1, out var Ꮡc);
            var errΔ1 = theService.updateStatus(Ꮡc, Ꮡec);
            if (errΔ1 != nil) {
                ec.errno = (uint32)windows.ERROR_EXCEPTION_IN_SERVICE;
                var (err2, ok) = errΔ1._<windowsꓸErrno>(ᐧ); if (ok) {
                    ec.errno = (uint32)err2;
                }
                goto break_loop;
            }
            outcr.CurrentStatus = c;
            break;
        }
        case 3 when exitFromHandlerᴛ1.ꟷᐳ(out ec): {
            goto break_loop;
            break;
        }}
continue_loop:;
    }
break_loop:;

    theService.updateStatus(Ꮡ(new Status(State: Stopped)), Ꮡec);

    return windows.NO_ERROR;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

public static error Run(@string name, Handler handler) {
    var (namePointer, err) = windows.UTF16PtrFromString(name);
    if (err != nil) {
        return err;
    }

    ᏑinitCallbacks.Do([GoFunc("Run.func1")] () => {
        ctlHandlerCallback = windows.NewCallback(ctlHandler);
        serviceMainCallback = windows.NewCallback(serviceMain);
    });
    theService.namePointer = namePointer;
    theService.handler = handler;
    theService.c = new channel<ctlEvent>(0);
    var t = slice<windows.SERVICE_TABLE_ENTRY>([
        new(ServiceName: namePointer, ServiceProc: serviceMainCallback),
        new(ServiceName: nil, ServiceProc: 0)
    ]);
    return windows.StartServiceCtrlDispatcher(Ꮡ(t, 0));
}

public static windows.Handle StatusHandle() {
    return theService.h;
}

public static (StartReason, error) DynamicStartReason() {
    ref var allocReason = ref heap<ж<uint32>>(out var ᏑallocReason);
    var err = windows.QueryServiceDynamicInformation(theService.h, windows.SERVICE_DYNAMIC_INFORMATION_LEVEL_START_REASON, @unsafe.Pointer.FromBox(ᏑallocReason));
    if (err != nil) {
        return (0, err);
    }
    var reason = (StartReason)(allocReason.Value);
    windows.LocalFree((windows.Handle)(uintptr)allocReason);
    return (reason, default);
}

} // end svc_package
