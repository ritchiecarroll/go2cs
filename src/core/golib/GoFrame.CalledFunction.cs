// GoFrame.CalledFunction.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.ComponentModel;
using System.Diagnostics;
using System.Diagnostics.CodeAnalysis;
using System.Reflection;
using System.Reflection.Emit;
using System.Runtime.CompilerServices;

namespace go;

// WHICH GO FUNCTION A CLOSURE CALLS. Much of what is deferred reaches golib inside a closure of the converter's,
// `() => lib.CatchAs("a")`, `(ᴛ0, ᴛ1) => ᴛ0.CloseAs(ᴛ1)` or, for a method value, `() => hook.Fire()`, and Go's rule for recover
// asks about the function in it. Only a panic that waits to be recovered asks, so the answer costs a program without one
// nothing. It is read in two places:
//
//   - in the closure's own code: it calls that function, and with it at most the small functions the converter wraps an
//     argument or a result in, so the function that asks is the deferred one where the closure calls one of its name;
//   - where a build keeps no such code (Native AOT), on the stack: a Go function between the closure and the one that asks
//     is the deferred one. Optimized code leaves no frame of a function whose last act is a call, so there a function that
//     only calls another one may not be seen, and the panic is recovered, as it always was before.
//
// Neither ever says "not deferred" for want of an answer: a panic recovered too often is the old behavior, a lost recover is not.
public partial struct GoFrame
{
    private static readonly ConcurrentDictionary<MethodInfo, string[]?> s_calledFunctions = new();

    /// <summary>
    /// Whether the running call of the calling function is the deferred call that Go's <c>recover</c> rule asks about: the
    /// form of an exported function, which another package defers without a mark for it (see
    /// <see cref="TakeDeferredCall(string)"/>). So it compares its name with the function that was deferred.
    /// </summary>
    /// <param name="function">The calling function's name, which the C# compiler writes.</param>
    /// <returns><c>false</c> where another function was deferred, or no panic waits; otherwise, <c>true</c>.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static bool IsDeferredCall([CallerMemberName] string function = "")
    {
        if (GoThreadState.Current.RecoverablePanic is not { Recovered: false } panic)
            return false;

        if (panic.DeferredCall is not { } deferred)
            return true;

        // A function of the deferring package has taken the mark: it is the deferred one, and called this one.
        if (deferred is RecoveringCall { Taken: true })
            return false;

        return StandsFor(RegisteredCall(deferred), function) ?? CalledByAnotherFunction(function) != true;
    }

    // The names of the Go functions that a closure of the converter's calls; none where it calls a func, as the thunk `ᴛ0 => ᴛ0()`
    // does; or null where its code does not say: golib calls something for it, or the build keeps no code.
    [UnconditionalSuppressMessage("Trimming", "IL2026",
        Justification = "Reads the code of a closure that is running, and the names of the methods it calls. Where a build keeps neither, the stack is read.")]
    private static string[]? CalledFunctions(Delegate closure)
    {
        MethodInfo method;

        try
        {
            method = closure.Method;
        }
        catch (Exception ex) when (ex is NotSupportedException or MemberAccessException)
        {
            return null;
        }

        return s_calledFunctions.GetOrAdd(method, static method =>
        {
            List<string> names = [];

            try
            {
                bool callsFunc = false;

                if (!AddCalledFunctions(method, names, ref callsFunc) || callsFunc == names.Count > 0)
                    return null;

                return [.. names];
            }
            catch (Exception ex) when (ex is NotSupportedException or InvalidOperationException or ArgumentException or BadImageFormatException or MemberAccessException)
            {
                return null;
            }
        });
    }

    [RequiresUnreferencedCode("Reads the code of a method, and the methods it calls.")]
    private static bool AddCalledFunctions(MethodBase method, List<string> names, ref bool callsFunc)
    {
        if (method.GetMethodBody()?.GetILAsByteArray() is not { } code || CallsOf(code) is not { } tokens)
            return false;

        foreach (int token in tokens)
        {
            MethodBase? called = method.Module.ResolveMethod(token, method.DeclaringType?.GetGenericArguments(), method.IsGenericMethod ? method.GetGenericArguments() : null);

            if (called?.DeclaringType is not { } declaring)
                return false;

            if (typeof(Delegate).IsAssignableFrom(declaring))
            {
                callsFunc |= called.Name == "Invoke";
            }
            else if (IsInterceptor(declaring.FullName))
            {
                if (!AddCalledFunctions(called, names, ref callsFunc))
                    return false;
            }
            else if (!called.IsSpecialName && IsGoCode(declaring.Assembly)) // a property and the conversion of a result are no Go functions
            {
                names.Add(called.Name);
            }
        }

        return true;
    }

    // The method that go2cs-gen has the compiler call in the place of a call with a constant string (LiteralInterceptorGenerator).
    private static bool IsInterceptor(string? declaringType) => declaringType?.StartsWith("go2cs.Interceptors.", StringComparison.Ordinal) == true;

    // The metadata tokens of the methods that a method's code calls, or null for code that cannot be read. An instruction is
    // its opcode, of one byte or of two that begin with 0xFE, and an operand whose size the opcode gives.
    private static List<int>? CallsOf(byte[] code)
    {
        List<int> tokens = [];

        for (int at = 0; at < code.Length;)
        {
            int value = code[at++];

            if (value == 0xFE && at < code.Length)
                value = 0xFE00 | code[at++];

            if (!OpCodeTable.Operands.TryGetValue(unchecked((short)value), out OperandType operand))
                return null;

            if (operand == OperandType.InlineMethod && value is 0x28 or 0x6F) // call, callvirt
                tokens.Add(BitConverter.ToInt32(code, at));

            at += operand switch
            {
                OperandType.InlineNone => 0,
                OperandType.ShortInlineBrTarget or OperandType.ShortInlineI or OperandType.ShortInlineVar => 1,
                OperandType.InlineVar => 2,
                OperandType.InlineI8 or OperandType.InlineR => 8,
                OperandType.InlineSwitch => 4 + 4 * BitConverter.ToInt32(code, at),
                _ => 4
            };
        }

        return tokens;
    }

    private static class OpCodeTable
    {
        internal static readonly Dictionary<short, OperandType> Operands = Read();

        private static Dictionary<short, OperandType> Read()
        {
            Dictionary<short, OperandType> operands = [];

            foreach (FieldInfo field in typeof(OpCodes).GetFields(BindingFlags.Public | BindingFlags.Static))
            {
                if (field.GetValue(null) is OpCode opcode)
                    operands[opcode.Value] = opcode.OperandType;
            }

            return operands;
        }
    }

    // Whether another Go function stands on the stack between golib, or a closure of the converter's, and the one that asks, or
    // null where the stack does not say. The frames of its own name are the forwarders go2cs-gen writes: a method's by value and by
    // pointer, promoted, and through an interface.
    [MethodImpl(MethodImplOptions.NoInlining)]
    [UnconditionalSuppressMessage("Trimming", "IL2026", Justification = "Reads whether a frame's method carries GoFuncAttribute. Where it cannot be read, the function recovers.")]
    private static bool? CalledByAnotherFunction(string function)
    {
        bool found = false;

        foreach (StackFrame frame in new StackTrace(1, false).GetFrames())
        {
            if (DiagnosticMethodInfo.Create(frame) is not { } method)
                return null;

            if (SameFunction(method.Name, function))
            {
                found = true;
                continue;
            }

            if (IsGolib(method))
            {
                if (found)
                    return false;

                continue;
            }

            // The function itself is inlined in its caller.
            if (!found)
                return null;

            if (IsInterceptor(method.DeclaringTypeName))
                continue;

            if (method.DeclaringTypeName is not { } declaring || declaring.StartsWith("System.", StringComparison.Ordinal))
                return null;

            // A closure of the converter's, or a Go literal, which was then not the function deferred (StandsFor), or is not known as one.
            if (method.Name.StartsWith('<'))
                return !IsConverterClosure(method.Name, frame.GetMethod());

            return method.Name is "Invoke" or "MoveNext" or ".ctor" or ".cctor" ? null : true;
        }

        return null;
    }

    // Converted code, or C# of the program's own: neither golib nor .NET.
    private static bool IsGoCode(Assembly assembly) =>
        assembly != typeof(GoFrame).Assembly && assembly.GetName().Name is { } name && !name.StartsWith("System.", StringComparison.Ordinal);
}
