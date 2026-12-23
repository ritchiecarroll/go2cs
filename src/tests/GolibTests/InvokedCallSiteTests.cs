// InvokedCallSiteTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Reflection;
using System.Reflection.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

/// <summary>
/// The call a frame is suspended in when it calls through a function VALUE (runtime's invokedCallSite).
/// </summary>
/// <remarks>
/// The IL names the delegate's Invoke and not the function the frame inside is, so the signature is what relates the
/// two. The end-to-end guard is the behavioral CallerLineCallSite (S10 to S13), which runs in Release; this pins the
/// rule from IL emitted exactly, with no C# compiler in between, and holds the Debug half of it.
/// </remarks>
[TestClass]
public class InvokedCallSiteTests
{
    public readonly struct Pair
    {
        public Pair(int a) => A = a;

        public readonly int A;
    }

    public static void Handler(int value) { }

    public static void PairHandler(Pair value) { }

    public static void Text(string value) { }

    public static int Number() => 1;

    private static readonly MethodInfo s_rule = typeof(runtime_package).GetMethod("invokedCallSite", BindingFlags.NonPublic | BindingFlags.Static)
        ?? throw new AssertFailedException("runtime_package.invokedCallSite is missing");

    private static int CallSite(MethodBase method, int ilOffset, string callee) =>
        (int)s_rule.Invoke(null, [method, ilOffset, Named(callee)])!;

    private static MethodInfo Named(string name) => typeof(InvokedCallSiteTests).GetMethod(name)!;

    private static MethodInfo InvokeOf<T>() => typeof(Action<T>).GetMethod("Invoke")!;

    // Emits `body` as a static method of (Action<int>, Action<string>, Action<Pair>) and answers it with the offsets
    // the body recorded.
    private static (MethodInfo Method, List<int> At) Emit(string name, bool debug, Action<ILGenerator, Action> body)
    {
        AssemblyBuilder assembly = AssemblyBuilder.DefineDynamicAssembly(new AssemblyName("invokedcallsite_" + name), AssemblyBuilderAccess.Run);

        if (debug)
        {
            ConstructorInfo attribute = typeof(DebuggableAttribute).GetConstructor([typeof(DebuggableAttribute.DebuggingModes)])!;
            assembly.SetCustomAttribute(new CustomAttributeBuilder(attribute, [DebuggableAttribute.DebuggingModes.Default | DebuggableAttribute.DebuggingModes.DisableOptimizations]));
        }

        TypeBuilder type = assembly.DefineDynamicModule("invokedcallsite").DefineType("plants", TypeAttributes.Public | TypeAttributes.Abstract | TypeAttributes.Sealed);
        MethodBuilder method = type.DefineMethod(name, MethodAttributes.Public | MethodAttributes.Static, typeof(void), [typeof(Action<int>), typeof(Action<string>), typeof(Action<Pair>)]);
        ILGenerator il = method.GetILGenerator();
        List<int> at = [];
        body(il, () => at.Add(il.ILOffset));
        il.Emit(OpCodes.Ret);

        return (type.CreateType().GetMethod(name)!, at);
    }

    // fn(Number()); fn(Number()); -- At: the first Number call, the first Invoke, the second Number call, the second Invoke.
    private static (MethodInfo Method, List<int> At) TwoCalls(string name, bool debug) => Emit(name, debug, static (il, mark) =>
    {
        for (int i = 0; i < 2; i++)
        {
            il.Emit(OpCodes.Ldarg_0);
            mark();
            il.Emit(OpCodes.Call, Named(nameof(Number)));
            mark();
            il.Emit(OpCodes.Callvirt, InvokeOf<int>());
        }
    });

    [TestMethod]
    public void TheFirstInvokeAfterTheReportedOffsetIsTheSuspendedCall()
    {
        (MethodInfo method, List<int> at) = TwoCalls("after", debug: false);

        Assert.AreEqual(at[1], CallSite(method, 0, nameof(Handler)), "from the method's start: the first Invoke");
        Assert.AreEqual(at[1], CallSite(method, at[0], nameof(Handler)), "from the record of the call before it");
        Assert.AreEqual(at[3], CallSite(method, at[2], nameof(Handler)), "from the second statement: the second Invoke");
    }

    [TestMethod]
    public void AnInvokeAtTheReportedOffsetIsThePreviousCallWhereTheCodeIsOptimized()
    {
        (MethodInfo method, List<int> at) = TwoCalls("optimized", debug: false);

        Assert.AreEqual(at[3], CallSite(method, at[1], nameof(Handler)), "the first Invoke's record, so the second is suspended");
        Assert.AreEqual(-1, CallSite(method, at[3], nameof(Handler)), "no Invoke follows the last one: not settled");
    }

    [TestMethod]
    public void AnInvokeAtTheReportedOffsetIsTheSuspendedCallWhereTheCodeIsNotOptimized()
    {
        (MethodInfo method, List<int> at) = TwoCalls("unoptimized", debug: true);

        Assert.AreEqual(at[1], CallSite(method, at[1], nameof(Handler)));
        Assert.AreEqual(at[3], CallSite(method, at[3], nameof(Handler)));
    }

    [TestMethod]
    public void AnInvokeAtTheReportedOffsetAfterAValueTypeNewobjIsTheSuspendedCall()
    {
        (MethodInfo method, List<int> at) = Emit("newobj", debug: false, static (il, mark) =>
        {
            il.Emit(OpCodes.Ldarg_2);
            il.Emit(OpCodes.Ldc_I4_1);
            il.Emit(OpCodes.Newobj, typeof(Pair).GetConstructor([typeof(int)])!);
            mark();
            il.Emit(OpCodes.Callvirt, InvokeOf<Pair>());
        });

        Assert.AreEqual(at[0], CallSite(method, at[0], nameof(PairHandler)));
    }

    [TestMethod]
    public void AnInvokeOfAnotherSignatureOrACallThatNamesTheCalleeSettlesNothing()
    {
        // text("t"); Handler(1); fn(1)
        (MethodInfo method, List<int> at) = Emit("other", debug: false, static (il, mark) =>
        {
            il.Emit(OpCodes.Ldarg_1);
            il.Emit(OpCodes.Ldstr, "t");
            mark();
            il.Emit(OpCodes.Callvirt, InvokeOf<string>());
            il.Emit(OpCodes.Ldc_I4_1);
            mark();
            il.Emit(OpCodes.Call, Named(nameof(Handler)));
            il.Emit(OpCodes.Ldarg_0);
            il.Emit(OpCodes.Ldc_I4_1);
            mark();
            il.Emit(OpCodes.Callvirt, InvokeOf<int>());
        });

        Assert.AreEqual(at[0], CallSite(method, 0, nameof(Text)), "control: the first Invoke has Text's signature");
        Assert.AreEqual(-1, CallSite(method, 0, nameof(Handler)), "the first Invoke is not Handler's");
        Assert.AreEqual(-1, CallSite(method, at[0], nameof(Handler)), "a direct call of Handler comes before the Invoke");
        Assert.AreEqual(at[2], CallSite(method, at[1], nameof(Handler)), "past the direct call, the Invoke is the suspended one");
    }
}
