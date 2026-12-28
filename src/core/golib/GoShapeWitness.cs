// GoShapeWitness.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;
using System.Diagnostics.CodeAnalysis;
using System.Reflection;
using System.Threading;

namespace go.golib;

/// <summary>
/// The binder of a DYNAMIC shape witness, <c>IΔshapeDyn&lt;T&gt;</c>: the witness go2cs names where no assembly can
/// place a per-pair witness for a type argument (a pointer to a type the generic's own package cannot see, from a
/// package the type's own package cannot see). Each of its methods calls T's method through a delegate taken from
/// the generated method set of T's element (go2cs-gen's <see cref="IGoMethodSet"/>), bound at the first call and kept
/// in the witness's own static slot for that T.
/// </summary>
/// <remarks>
/// ⚠ NATIVE AOT: nothing is instantiated at run time. Every <c>IΔshapeDyn&lt;T&gt;</c> a program uses is named in its
/// source; the arm is the element type's compiled one, reached through its zero value
/// (<see cref="GoReflect.GeneratedMethodSet"/> over <see cref="GoTypeOps.Uninitialized"/>), as AdapterBinder reaches it.
/// An interface type argument has no generated method set: its arm is the interface's own method, bound as an open
/// delegate through the method's metadata, so a call dispatches on the value's dynamic type.
/// A method that an embedded interface promotes has no arm either, and is bound from the method table reflect reads.
/// A type with no arm for the method panics with a Go runtime error naming the type and the method, at every call that
/// finds no arm, and binds nothing wrong.
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public static class GoShapeWitness
{
    /// <summary>
    /// The delegate in <paramref name="slot"/>, binding it first from the generated method set of <paramref name="type"/>
    /// (a <c>ж&lt;E&gt;</c> box for <c>*E</c>, or a value type <c>E</c>): <paramref name="method"/>'s unbound arm, its
    /// receiver first.
    /// </summary>
    public static TDelegate Bind<TDelegate>(ref TDelegate? slot, Type type, string method) where TDelegate : Delegate
    {
        TDelegate? bound = Volatile.Read(ref slot);

        if (bound is not null)
            return bound;

        // An INTERFACE type argument (tools/cache forwarding its T = runtime.Object into another package's carrier):
        // the arm is the interface's own method, bound open over its receiver, so each call dispatches on the value's
        // dynamic type as Go's method call through the interface does.
        if (type.IsInterface)
        {
            MethodInfo? member = InterfaceMethod(type, method);
            Delegate? dispatch = member is null ? null : Delegate.CreateDelegate(typeof(TDelegate), member, throwOnBindFailure: false);

            if (dispatch is not TDelegate typedDispatch)
            {
                string goInterface = GoReflect.GoTypeName(type);
                throw RuntimeErrorPanic.PlainError(member is null ?
                    $"shape witness: {goInterface} has no method {method}" :
                    $"shape witness: {goInterface}'s method {method} has no overload with the witness's signature");
            }

            Interlocked.CompareExchange(ref slot, typedDispatch, null);

            return typedDispatch;
        }

        bool pointer = type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>);
        Type element = pointer ? type.GetGenericArguments()[0] : type;
        Delegate? arm = GoReflect.GeneratedMethodSet(element)?.ᴛMethod(method, pointer, false, null);

        // A method that an embedded INTERFACE promotes (`type e struct{ fmt.Stringer }`) has no arm: the method table that
        // reflect reads holds it. TDelegate is named in compiled code, so Native AOT has it too.
        if (arm is not TDelegate)
            arm = GoReflect.GoMethodFuncNamed(type, method) ?? arm;

        if (arm is not TDelegate typed)
        {
            string goType = (pointer ? "*" : "") + GoReflect.GoTypeName(element);

            throw RuntimeErrorPanic.PlainError(arm is null ?
                $"shape witness: {goType} has no method {method} in its generated method set" :
                $"shape witness: {goType}'s method {method} has no overload with the witness's signature");
        }

        Interlocked.CompareExchange(ref slot, typed, null);

        return typed;
    }

    /// <summary>
    /// <paramref name="self"/> as <typeparamref name="I"/>, the constraint a dynamic witness serves. The witness of a
    /// constraint with an UNEXPORTED method calls its methods through this conversion: a generated method set holds the
    /// exported ones only. The package that names the witness records the conversion, whose adapter reaches the method.
    /// </summary>
    public static I As<T, [DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicMethods |
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] I>(T self) where I : class
    {
        if (self is I implementation)
            return implementation;

        // A nil interface argument has no method to call.
        return self.OrTypedNilOf() is { } value ? value._<I>() : throw RuntimeErrorPanic.NilPointerDereference();
    }

    // InterfaceMethod is the method an interface declares or inherits from an embedded interface, by its Go name. Every
    // Go interface, embedded ones included, is registered with GoTypeRegistry.InterfaceMembers (its public methods and
    // the interfaces it embeds), which is what keeps both reads below under trimming.
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2070", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2075", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    private static MethodInfo? InterfaceMethod(Type type, string method)
    {
        MethodInfo? member = type.GetMethod(method);

        if (member is not null)
            return member;

        foreach (Type embedded in type.GetInterfaces())
        {
            member = embedded.GetMethod(method);

            if (member is not null)
                return member;
        }

        return null;
    }
}
