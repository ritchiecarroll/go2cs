// ReflectOffsetResolutionTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Linq;
using System.Reflection;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using abi = go.@internal.abi_package;
using reflect = go.reflect_package;
using runtime = go.runtime_package;
using @unsafe = go.unsafe_package;

namespace GolibTests;

/// <summary>
/// Pins what reflect's <c>rtype.nameOff</c>, <c>typeOff</c> and <c>textOff</c> answer, as converted: each hands the
/// runtime <c>unsafe.Pointer(t)</c> of its <c>*rtype</c> receiver (<c>resolveNameOff</c>, <c>resolveTypeOff</c>,
/// <c>resolveTextOff</c>).
/// </summary>
/// <remarks>
/// <para>
/// Until W11 the converter emitted that pointer as <c>(uintptr)FromRef(ref t)</c>, a transient address of the rtype,
/// and since W11 it is <c>FromPinnedBox(Ꮡt)</c>, the box, whose number is the rtype's ORDER TOKEN (rtype holds
/// references). The runtime reads that number only to ask which module's type range holds it, and resolves an offset
/// no module holds through <c>reflectOffs</c>, the table <c>reflect.addReflectOff</c> fills. So a token and an address
/// take one path, and each method answers the target registered under the offset. This test asserts that answer
/// identically against the corpus before W11's apply (FromRef) and after it (the box): the same value on the token as
/// at base.
/// </para>
/// <para>
/// typeOff is where the token mattered. reflect's rtype for a type is a view over the storage abi.TypeOf answers, so
/// pinning the receiver made that view its root's current box, and <c>To&lt;T&gt;</c> over the registered token answered
/// a view of the same storage instead of the registered box, unequal to it under golib's pointer equality (measured
/// 2026-12-07 on the applied corpus). <c>To&lt;T&gt;</c> now answers the box a pointer carries wherever the pointer
/// names it at offset 0, by its current token as by its address.
/// </para>
/// <para>
/// The three methods are reached here directly, by reflection over reflect's own compiled members, because no program
/// reaches them through the public API in go2cs: <c>Type.Method</c>, <c>Value.Method</c>, <c>Call</c>, a method value's
/// <c>Type</c> and a method value called through <c>Interface</c> are answered by the managed bridge (measured
/// 2026-12-07 with a marker planted in each of the three; none fired). Offset -1 is the linker's sentinel for
/// unreachable code in both <c>resolveTypeOff</c> and <c>textOff</c>, so a registered offset of -1 is skipped.
/// </para>
/// </remarks>
[TestClass]
public class ReflectOffsetResolutionTests
{
    private static MethodInfo ReflectMember(string name) =>
        typeof(reflect).GetMethods(BindingFlags.Static | BindingFlags.NonPublic | BindingFlags.Public)
            .Single(method => method.Name == name + "⁔" && method.GetParameters() is [var receiver, _] &&
                receiver.ParameterType.IsGenericType && receiver.ParameterType.GetGenericTypeDefinition() == typeof(ж<>) &&
                receiver.ParameterType.GetGenericArguments()[0].Name == "rtype");

    private static bool IsRTypeBox(Type type) =>
        type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>) && type.GetGenericArguments()[0].Name == "rtype";

    // The *rtype behind a converted struct's reflect.Type: reflect's own descriptor box, as nameOff's receiver. The
    // interface value is the generated wrapper over it, so the box is read from the wrapper's one *rtype field.
    private static object RTypeOf(object value)
    {
        object wrapper = reflect.TypeOf(value);

        if (IsRTypeBox(wrapper.GetType()))
            return wrapper;

        FieldInfo[] boxes = wrapper.GetType().GetFields(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic)
            .Where(field => IsRTypeBox(field.FieldType)).ToArray();

        Assert.AreEqual(1, boxes.Length, $"reflect.TypeOf answered {wrapper.GetType()}, which holds {boxes.Length} *rtype fields");

        return boxes[0].GetValue(wrapper) ?? throw new AssertFailedException("the reflect.Type wrapper holds a nil *rtype");
    }

    // An offset reflect.addReflectOff registers for target, never the sentinel -1: a throwaway pointer takes the
    // table's first offset when it is still empty.
    private static int Register(@unsafe.Pointer target)
    {
        builtin.heap((byte)0, out ж<byte> throwaway);
        runtime.reflect_addReflectOff(@unsafe.Pointer.FromPinnedBox(throwaway));

        int id = runtime.reflect_addReflectOff(target);

        Assert.AreNotEqual(-1, id, "reflect.addReflectOff answered the sentinel offset for the target");

        return id;
    }

    private static object Offset(MethodInfo method, int id)
    {
        Type offset = method.GetParameters()[1].ParameterType;
        MethodInfo convert = offset.GetMethods(BindingFlags.Static | BindingFlags.Public)
            .First(op => op.Name is "op_Implicit" or "op_Explicit" && op.ReturnType == offset && op.GetParameters() is [var p] && p.ParameterType == typeof(int));

        return convert.Invoke(null, [id])!;
    }

    [TestMethod]
    public void NameOffAnswersTheRegisteredNameThroughItsReceiversPointer()
    {
        MethodInfo nameOff = ReflectMember("nameOff");
        builtin.heap((byte)0x2A, out ж<byte> bytes);
        int id = Register(@unsafe.Pointer.FromPinnedBox(bytes));

        object rtype = RTypeOf(default(time_package.Time));
        abi.Name name = (abi.Name)nameOff.Invoke(null, [rtype, Offset(nameOff, id)])!;

        Assert.AreSame(bytes, name.Bytes, "rtype.nameOff did not answer the registered name's bytes");
        Assert.AreEqual(0x2A, name.Bytes.Value, "rtype.nameOff's name reads another byte");
    }

    [TestMethod]
    public void TypeOffAnswersTheRegisteredTypeThroughItsReceiversPointer()
    {
        MethodInfo typeOff = ReflectMember("typeOff");
        ж<abi.Type> descriptor = abi.TypeOf(default(time_package.Time));
        int id = Register(@unsafe.Pointer.FromPinnedBox(descriptor));

        // reflect's rtype for time.Time is a view over the very storage abi.TypeOf answers, so the receiver and the
        // target share one order token. Over the token the receiver's mint pins the view, and the answer must still be
        // the registered box: a pointer answers the box it carries, not the box its token's root last pinned.
        object rtype = RTypeOf(default(time_package.Time));
        ж<abi.Type> resolved = (ж<abi.Type>)typeOff.Invoke(null, [rtype, Offset(typeOff, id)])!;

        Assert.AreSame(descriptor, resolved, "rtype.typeOff did not answer the registered descriptor");
    }

    [TestMethod]
    public void TextOffAnswersTheRegisteredCodePointerThroughItsReceiversPointer()
    {
        MethodInfo textOff = ReflectMember("textOff");
        builtin.heap((nint)7, out ж<nint> code);
        @unsafe.Pointer target = @unsafe.Pointer.FromPinnedBox(code);
        int id = Register(target);

        object rtype = RTypeOf(default(time_package.Time));
        @unsafe.Pointer resolved = (@unsafe.Pointer)textOff.Invoke(null, [rtype, Offset(textOff, id)])!;

        Assert.AreEqual((uintptr)target, (uintptr)resolved, "rtype.textOff did not answer the registered code pointer");
        Assert.AreSame(code, resolved.RetainedSource, "rtype.textOff's pointer does not keep the registered box");
    }
}
