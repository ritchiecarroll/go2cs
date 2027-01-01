// Copyright 2018 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys.windows.svc;

using errors = errors_package;
using syscall = syscall_package;
using time = time_package;
using @unsafe = unsafe_package;
using windows = go.golang.org.x.sys.windows_package;
using go.golang.org.x.sys;

partial class mgr_package {

public static UntypedInt NoAction => /* windows.SC_ACTION_NONE */ 0;
public static UntypedInt ComputerReboot => /* windows.SC_ACTION_REBOOT */ 2;
public static UntypedInt ServiceRestart => /* windows.SC_ACTION_RESTART */ 1;
public static UntypedInt RunCommand => /* windows.SC_ACTION_RUN_COMMAND */ 3;

partial struct RecoveryAction {
    public nint Type;
    public time.Duration Delay;
}

internal static error SetRecoveryActions⁔(/*this*/ ref Service s, slice<RecoveryAction> recoveryActions, uint32 resetPeriod) {
    var actionsᴷ = new stackAppend<windows.SC_ACTION>();

    if (recoveryActions == nil) {
        return errors.New("recoveryActions cannot be nil");
    }
    var actions = slice<windows.SC_ACTION>([]);
    foreach (var (_, a) in range(recoveryActions)) {
        var action = new windows.SC_ACTION(
            Type: (uint32)a.Type,
            Delay: (uint32)(a.Delay.Nanoseconds() / 1000000)
        );
        actions = append(actionsᴷ, actions, action);
    }
    ref var rActions = ref heap<windows.SERVICE_FAILURE_ACTIONS>(new windows.SERVICE_FAILURE_ACTIONS(
        ActionsCount: (uint32)len(actions),
        Actions: Ꮡ(actions, 0),
        ResetPeriod: resetPeriod
    ), out var ᏑrActions);
    return windows.ChangeServiceConfig2(s.Handle, windows.SERVICE_CONFIG_FAILURE_ACTIONS, ᏑrActions.Reinterpret<windows.SERVICE_FAILURE_ACTIONS, byte>());
}

internal static (slice<RecoveryAction>, error) RecoveryActions⁔(/*this*/ ref Service s) {
    var recoveryActionsᴷ = new stackAppend<RecoveryAction>(moves: true);

    var (b, err) = s.queryServiceConfig2(windows.SERVICE_CONFIG_FAILURE_ACTIONS);
    if (err != nil) {
        return (default, err);
    }
    var p = Ꮡ(b, 0).Reinterpret<byte, windows.SERVICE_FAILURE_ACTIONS>();
    if (p.Actions == nil) {
        return (default, err);
    }

    var actions = @unsafe.Slice(p.Actions, (nint)p.ActionsCount);
    slice<RecoveryAction> recoveryActions = default;
    foreach (var (_, action) in range(actions)) {
        recoveryActions = append(recoveryActionsᴷ, recoveryActions, new RecoveryAction(Type: (nint)action.Type, Delay: ((time.Duration)(int64)action.Delay) * time.Millisecond));
    }
    recoveryActions = builtin.move2heap(recoveryActionsᴷ, recoveryActions);
    return (recoveryActions, default);
}

internal static error ResetRecoveryActions⁔(/*this*/ ref Service s) {
    var actions = new slice<windows.SC_ACTION>(1);
    ref var rActions = ref heap<windows.SERVICE_FAILURE_ACTIONS>(new windows.SERVICE_FAILURE_ACTIONS(
        Actions: Ꮡ(actions, 0)
    ), out var ᏑrActions);
    return windows.ChangeServiceConfig2(s.Handle, windows.SERVICE_CONFIG_FAILURE_ACTIONS, ᏑrActions.Reinterpret<windows.SERVICE_FAILURE_ACTIONS, byte>());
}

internal static (uint32, error) ResetPeriod⁔(/*this*/ ref Service s) {
    var (b, err) = s.queryServiceConfig2(windows.SERVICE_CONFIG_FAILURE_ACTIONS);
    if (err != nil) {
        return (0, err);
    }
    var p = Ꮡ(b, 0).Reinterpret<byte, windows.SERVICE_FAILURE_ACTIONS>();
    return (p.ResetPeriod, default);
}

internal static error SetRebootMessage⁔(/*this*/ ref Service s, @string msg) {
    var (msgPointer, err) = syscall.UTF16PtrFromString(msg);
    if (err != nil) {
        return err;
    }

    ref var rActions = ref heap<windows.SERVICE_FAILURE_ACTIONS>(new windows.SERVICE_FAILURE_ACTIONS(
        RebootMsg: msgPointer
    ), out var ᏑrActions);
    return windows.ChangeServiceConfig2(s.Handle, windows.SERVICE_CONFIG_FAILURE_ACTIONS, ᏑrActions.Reinterpret<windows.SERVICE_FAILURE_ACTIONS, byte>());
}

internal static (@string, error) RebootMessage⁔(/*this*/ ref Service s) {
    var (b, err) = s.queryServiceConfig2(windows.SERVICE_CONFIG_FAILURE_ACTIONS);
    if (err != nil) {
        return ("", err);
    }
    var p = Ꮡ(b, 0).Reinterpret<byte, windows.SERVICE_FAILURE_ACTIONS>();
    return (windows.UTF16PtrToString(p.RebootMsg), default);
}

internal static error SetRecoveryCommand⁔(/*this*/ ref Service s, @string cmd) {
    var (cmdPointer, err) = syscall.UTF16PtrFromString(cmd);
    if (err != nil) {
        return err;
    }

    ref var rActions = ref heap<windows.SERVICE_FAILURE_ACTIONS>(new windows.SERVICE_FAILURE_ACTIONS(
        Command: cmdPointer
    ), out var ᏑrActions);
    return windows.ChangeServiceConfig2(s.Handle, windows.SERVICE_CONFIG_FAILURE_ACTIONS, ᏑrActions.Reinterpret<windows.SERVICE_FAILURE_ACTIONS, byte>());
}

internal static (@string, error) RecoveryCommand⁔(/*this*/ ref Service s) {
    var (b, err) = s.queryServiceConfig2(windows.SERVICE_CONFIG_FAILURE_ACTIONS);
    if (err != nil) {
        return ("", err);
    }
    var p = Ꮡ(b, 0).Reinterpret<byte, windows.SERVICE_FAILURE_ACTIONS>();
    return (windows.UTF16PtrToString(p.Command), default);
}

internal static error SetRecoveryActionsOnNonCrashFailures⁔(/*this*/ ref Service s, bool flag) {
    ref var setting = ref heap(new windows.SERVICE_FAILURE_ACTIONS_FLAG(), out var Ꮡsetting);
    if (flag) {
        setting.FailureActionsOnNonCrashFailures = 1;
    }
    return windows.ChangeServiceConfig2(s.Handle, windows.SERVICE_CONFIG_FAILURE_ACTIONS_FLAG, Ꮡsetting.Reinterpret<windows.SERVICE_FAILURE_ACTIONS_FLAG, byte>());
}

internal static (bool, error) RecoveryActionsOnNonCrashFailures⁔(/*this*/ ref Service s) {
    var (b, err) = s.queryServiceConfig2(windows.SERVICE_CONFIG_FAILURE_ACTIONS_FLAG);
    if (err != nil) {
        return (false, err);
    }
    var p = Ꮡ(b, 0).Reinterpret<byte, windows.SERVICE_FAILURE_ACTIONS_FLAG>();
    return (p.FailureActionsOnNonCrashFailures != 0, default);
}

} // end mgr_package
