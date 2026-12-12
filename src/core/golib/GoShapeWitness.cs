// GoShapeWitness.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.ComponentModel;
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

        bool pointer = type.IsGenericType && type.GetGenericTypeDefinition() == typeof(ж<>);
        Type element = pointer ? type.GetGenericArguments()[0] : type;
        Delegate? arm = GoReflect.GeneratedMethodSet(element)?.ᴛMethod(method, pointer, false, null);

        if (arm is not TDelegate typed)
        {
            string goType = (pointer ? "*" : "") + GoReflect.GoTypeName(element);

            throw RuntimeErrorPanic.PlainError(arm is null ?
                $"shape witness: {goType} has no method {method} in its generated method set" :
                $"shape witness: {goType}'s method {method} has no arm of the witness's signature");
        }

        Interlocked.CompareExchange(ref slot, typed, null);

        return typed;
    }
}
