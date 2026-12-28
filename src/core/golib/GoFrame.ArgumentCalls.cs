// GoFrame.ArgumentCalls.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;

namespace go;

// DEFERRED CALLS WITH ARGUMENTS: one class for each rung of the ladder in builtin.DeferRegistrations.cs, which holds the
// function and the arguments Go evaluates at the `defer` statement. A lambda would do the same, `() => action(arg)`, and
// take one object more; but golib must know the function that was deferred to answer Go's rule for recover
// (GoFrame.RegisteredCall), and a lambda does not say. Add a rung's two classes here when it is added there.
public partial struct GoFrame
{
    internal sealed class ArgumentCall<T>(Action<T> call, T arg) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg;
        internal override void Invoke() => call(arg);
    }

    internal sealed class DiscardingCall<T, TResult>(Func<T, TResult> call, T arg) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg;
        internal override void Invoke() => call(arg);
    }

    internal sealed class ArgumentCall<T1, T2>(Action<T1, T2> call, T1 arg1, T2 arg2) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2);
    }

    internal sealed class DiscardingCall<T1, T2, TResult>(Func<T1, T2, TResult> call, T1 arg1, T2 arg2) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2);
    }

    internal sealed class ArgumentCall<T1, T2, T3>(Action<T1, T2, T3> call, T1 arg1, T2 arg2, T3 arg3) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3);
    }

    internal sealed class DiscardingCall<T1, T2, T3, TResult>(Func<T1, T2, T3, TResult> call, T1 arg1, T2 arg2, T3 arg3) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3);
    }

    internal sealed class ArgumentCall<T1, T2, T3, T4>(Action<T1, T2, T3, T4> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4);
    }

    internal sealed class DiscardingCall<T1, T2, T3, T4, TResult>(Func<T1, T2, T3, T4, TResult> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4);
    }

    internal sealed class ArgumentCall<T1, T2, T3, T4, T5>(Action<T1, T2, T3, T4, T5> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5);
    }

    internal sealed class DiscardingCall<T1, T2, T3, T4, T5, TResult>(Func<T1, T2, T3, T4, T5, TResult> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5);
    }

    internal sealed class ArgumentCall<T1, T2, T3, T4, T5, T6>(Action<T1, T2, T3, T4, T5, T6> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6);
    }

    internal sealed class DiscardingCall<T1, T2, T3, T4, T5, T6, TResult>(Func<T1, T2, T3, T4, T5, T6, TResult> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6);
    }

    internal sealed class ArgumentCall<T1, T2, T3, T4, T5, T6, T7>(Action<T1, T2, T3, T4, T5, T6, T7> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7);
    }

    internal sealed class DiscardingCall<T1, T2, T3, T4, T5, T6, T7, TResult>(Func<T1, T2, T3, T4, T5, T6, T7, TResult> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7);
    }

    internal sealed class ArgumentCall<T1, T2, T3, T4, T5, T6, T7, T8>(Action<T1, T2, T3, T4, T5, T6, T7, T8> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8);
    }

    internal sealed class DiscardingCall<T1, T2, T3, T4, T5, T6, T7, T8, TResult>(Func<T1, T2, T3, T4, T5, T6, T7, T8, TResult> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8);
    }

    internal sealed class ArgumentCall<T1, T2, T3, T4, T5, T6, T7, T8, T9>(Action<T1, T2, T3, T4, T5, T6, T7, T8, T9> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8, T9 arg9) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9);
    }

    internal sealed class DiscardingCall<T1, T2, T3, T4, T5, T6, T7, T8, T9, TResult>(Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, TResult> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8, T9 arg9) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9);
    }

    internal sealed class ArgumentCall<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10>(Action<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8, T9 arg9, T10 arg10) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10);
    }

    internal sealed class DiscardingCall<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, TResult>(Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, TResult> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8, T9 arg9, T10 arg10) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10);
    }

    internal sealed class ArgumentCall<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11>(Action<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8, T9 arg9, T10 arg10, T11 arg11) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11);
    }

    internal sealed class DiscardingCall<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, TResult>(Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, TResult> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8, T9 arg9, T10 arg10, T11 arg11) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11);
    }

    internal sealed class ArgumentCall<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12>(Action<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8, T9 arg9, T10 arg10, T11 arg11, T12 arg12) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12);
    }

    internal sealed class DiscardingCall<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, TResult>(Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, TResult> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8, T9 arg9, T10 arg10, T11 arg11, T12 arg12) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12);
    }

    internal sealed class ArgumentCall<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13>(Action<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8, T9 arg9, T10 arg10, T11 arg11, T12 arg12, T13 arg13) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12, arg13);
    }

    internal sealed class DiscardingCall<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, TResult>(Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, TResult> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8, T9 arg9, T10 arg10, T11 arg11, T12 arg12, T13 arg13) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12, arg13);
    }

    internal sealed class ArgumentCall<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14>(Action<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8, T9 arg9, T10 arg10, T11 arg11, T12 arg12, T13 arg13, T14 arg14) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12, arg13, arg14);
    }

    internal sealed class DiscardingCall<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, TResult>(Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, TResult> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8, T9 arg9, T10 arg10, T11 arg11, T12 arg12, T13 arg13, T14 arg14) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12, arg13, arg14);
    }

    internal sealed class ArgumentCall<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15>(Action<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8, T9 arg9, T10 arg10, T11 arg11, T12 arg12, T13 arg13, T14 arg14, T15 arg15) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12, arg13, arg14, arg15);
    }

    internal sealed class DiscardingCall<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, TResult>(Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, TResult> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8, T9 arg9, T10 arg10, T11 arg11, T12 arg12, T13 arg13, T14 arg14, T15 arg15) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12, arg13, arg14, arg15);
    }

    internal sealed class ArgumentCall<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16>(Action<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8, T9 arg9, T10 arg10, T11 arg11, T12 arg12, T13 arg13, T14 arg14, T15 arg15, T16 arg16) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12, arg13, arg14, arg15, arg16);
    }

    internal sealed class DiscardingCall<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16, TResult>(Func<T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T11, T12, T13, T14, T15, T16, TResult> call, T1 arg1, T2 arg2, T3 arg3, T4 arg4, T5 arg5, T6 arg6, T7 arg7, T8 arg8, T9 arg9, T10 arg10, T11 arg11, T12 arg12, T13 arg13, T14 arg14, T15 arg15, T16 arg16) : DeferredCall
    {
        internal override Delegate Call => call;
        internal override object? FirstArgument => arg1;
        internal override void Invoke() => call(arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8, arg9, arg10, arg11, arg12, arg13, arg14, arg15, arg16);
    }
}
