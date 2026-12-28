// GoReflect.MethodSets.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.ComponentModel;
using System.Linq;
using System.Linq.Expressions;
using System.Reflection;
using System.Runtime.CompilerServices;
using System.Text;
using go.golib;
using static go2cs.Symbols;

#pragma warning disable IL2026
#pragma warning disable IL2060
#pragma warning disable IL2070

namespace go;

// ---------------------------------------------------------------------------------------------
// THE METHOD TABLE — what reflect.Type.NumMethod / Method(i) / MethodByName and Value.Method(i)
// read, and what a method VALUE is once bound.
//
// WHY IT EXISTS
//   Go's reflect answers all of these out of the type descriptor's `uncommon()` method tables:
//   a name offset into the linker-built name blob, a type offset for the signature, and a text
//   offset for the code pointer. A SYNTHESIZED descriptor (the bridge stamps a System.Type onto an
//   abi.Type and nothing else) never populates any of them — so `NumMethod` answered 0 for every
//   concrete type, `Method(i)` panicked "reflect: Method index out of range", and `MethodByName`
//   answered not-found. The first was SILENT (0 is most types' correct count), the second is loud.
//
// THE ATOMIC-PAIR LESSON — WHY COUNT AND ENUMERATION SHIP TOGETHER
//   The count landed one increment ahead of the enumeration and had to be reverted. Answering
//   `NumMethod() > 0` truthfully is what lets a consumer's `for i := 0; i < n; i++` loop get as far
//   as `Type.Method(i)` at all: encoding/json's indirect() only reads the count, but math/rand and
//   math/rand/v2's TestRegress WALK the set — `typ.Method(i).Name`, `rv.Method(i)`, `mv.Type()`,
//   `mv.Call(args)` — and both packages regressed from validated to panicking on the very next
//   sweep. A truthful count is a promise that the table behind it can be indexed.
//
// THE ONE SOURCE RULE (inherited from golib TypeExtensions.GoMethodSets)
//   Every answer here comes from `GetGoMethodSetEntries` / `GetGoInterfaceMethodEntries` — the same
//   candidate machinery `StructurallyImplements` (the duck-typing assert) and `AdapterBinder` (the
//   shell binder) resolve through. Reflection therefore cannot believe in a method the assert would
//   not bind, nor miss one it would; and the count is that table's `.Count`, not a parallel
//   derivation.
//
// A METHOD VALUE IS AN ORDINARY BOUND DELEGATE — THAT IS THE WHOLE DESIGN
//   Go represents `v.Method(i)` as the receiver's Value with a `flagMethod` bit and the method
//   index packed into the flag's high bits; `Type()` then rebuilds the signature through
//   `typeSlow()` and `Call` re-resolves the receiver through `methodReceiver` — all descriptor
//   reads. The bridge instead BINDS the receiver into a managed delegate at Method(i) time, so the
//   result is an ordinary Kind-Func Value carrying a Delegate. Everything downstream is then reuse,
//   not new surface: `mv.Type()` is the ordinary canonical Type of a delegate, `mv.Type().NumIn/In/
//   NumOut/Out` are the existing TryFuncShape readers, and `mv.Call(args)` is the existing
//   Value.Call unchanged (with the receiver already gone from the signature, which is exactly Go's
//   contract for a method value). `Type.Method(i).Func` is the same delegate UNBOUND — receiver
//   first — which is Go's contract for the type-side Func.
//
// BINDING IS EXPRESSION-COMPILED, AND THAT IS NOT A PREFERENCE
//   `Delegate.CreateDelegate(type, firstArgument, method)` cannot close over a VALUE-type first
//   argument (measured: ArgumentException) and Go value receivers are by-value structs, so the
//   closed-delegate form would fail for every value-receiver method — time.Time's whole method set
//   among them. A compiled expression lambda binds both cases. Each MethodInfo is compiled ONCE
//   into a `Func<object?, Delegate>` factory (a nested lambda: the outer takes the receiver, the
//   inner IS the bound Go-signature delegate), so per-bind cost is a closure allocation rather than
//   a compile — the same memoization rule the bridge's ValueSlot accessors already follow.
//
// CACHES
//   s_boundFactories / s_pointeeBoundFactories / s_methodFuncs / s_methodFuncTypes / s_methodValueTypes
//   are keyed by MethodInfo and are NOT on ClearTypeCaches' list, correctly so: a MethodInfo's
//   signature is fixed when its type loads, and a late-loading assembly cannot change it. Only the
//   TABLES (which methods belong to a set) are derived from the extension-method scan, and those are
//   cleared in golib beside the scan itself.
// ---------------------------------------------------------------------------------------------
public static partial class GoReflect
{
    private static readonly ConcurrentDictionary<MethodInfo, Func<object?, Delegate>> s_boundFactories = [];
    private static readonly ConcurrentDictionary<MethodInfo, Func<object?, Delegate>> s_pointeeBoundFactories = [];
    private static readonly ConcurrentDictionary<MethodInfo, Type> s_methodFuncTypes = [];
    private static readonly ConcurrentDictionary<MethodInfo, Type> s_methodValueTypes = [];

    // The pointer-lookup form of s_methodFuncTypes, and the reason it needs its OWN cache: the same
    // MethodInfo yields a DIFFERENT Go func type depending on whether it was reached through T or
    // through *T, so the receiver type has to be part of the key. (The note above about these caches
    // being MethodInfo-keyed "correctly so" holds for a method's own fixed signature; Go's type-side
    // Func is not that signature — it is the signature with the LOOKUP type as its receiver.)
    private static readonly ConcurrentDictionary<(Type Receiver, MethodInfo Method), Type> s_pointerReceiverFuncTypes = [];

    // Its delegate counterpart, keyed the same way and for the same reason.
    private static readonly ConcurrentDictionary<(Type Receiver, MethodInfo Method), Delegate> s_pointerReceiverFuncs = [];
    private static readonly ConcurrentDictionary<MethodInfo, Delegate> s_methodFuncs = [];

    /// <summary>
    /// The number of methods <c>reflect.Type.NumMethod</c> reports for the Go type
    /// <paramref name="t"/> represents: for an interface type ALL of its methods (exported and
    /// unexported — Go's interface contract), for a concrete type the EXPORTED methods in its
    /// method set — where a pointer box <c>ж&lt;X&gt;</c> sees X's value- AND pointer-receiver
    /// methods and a plain X only the value-receiver ones.
    /// </summary>
    /// <param name="t">Managed type standing for the Go type, or <c>null</c>.</param>
    /// <returns>Size of the method set.</returns>
    /// <remarks>
    /// The auto <c>rtype.NumMethod</c> reads <c>uncommon()</c> method tables a synthesized
    /// descriptor never populates, so it answered 0 for every concrete type — and
    /// <c>encoding/json</c>'s <c>indirect()</c> gates its Unmarshaler/TextUnmarshaler discovery on
    /// <c>NumMethod() &gt; 0</c>, so no custom <c>UnmarshalJSON</c> was ever dispatched
    /// ("json: cannot unmarshal string into Go value of type time.Time"). This is the SIZE of the
    /// table <see cref="GoMethodName"/>/<see cref="GoMethodValue"/> index, so a truthful count is
    /// always backed by an indexable table. An adapter shell answers as the Go dynamic type it
    /// stands for — a pointer-sourced adapter as <c>*T</c>, a value-sourced one as the wrapped
    /// struct — mirroring the <see cref="KindOf"/>/<see cref="ElementType"/> unwrap (R10).
    /// </remarks>
    public static int GoMethodCount(Type? t)
    {
        return GoMethodTable(t).Length;
    }

    /// <summary>
    /// Whether the Go type <paramref name="t"/> declares ANY method — value- OR pointer-receiver —
    /// which is what Go's <c>rtype.Uncommon() != nil</c> reports.
    /// </summary>
    /// <remarks>
    /// NOT the same question as <see cref="GoMethodCount"/>, and the difference is load-bearing where
    /// Go's own guards are phrased over <c>Uncommon()</c>: the method SET of a value <c>T</c> excludes
    /// pointer-receiver methods, so a struct whose only method is <c>func (p *T) Set(int)</c> answers
    /// <c>GoMethodCount == 0</c> while Go still sees an uncommon section and applies its
    /// <c>StructOf</c> refusals to it (<c>reflect.TestStructOfWithInterface</c>'s <c>SettablePointer</c>
    /// arm, whose two-field embed Go rejects and a method-count test does not).
    /// </remarks>
    /// <param name="t">Managed type standing for the Go type, or <c>null</c>.</param>
    /// <returns><c>true</c> when either method set is non-empty.</returns>
    public static bool GoHasAnyMethods(Type? t)
    {
        if (t is null)
            return false;

        if (GoMethodTable(t).Length > 0)
            return true;

        // The pointer view of the same element: `ж<T>` sees T's value- AND pointer-receiver methods.
        // An interface or an already-pointer type has nothing further to ask about.
        if (t.IsInterface || TryBoxPointee(t, out _))
            return false;

        return golib.TypeExtensions.GetGoMethodSetEntries(t, valueIsPointer: true).Length > 0;
    }

    /// <summary>
    /// The Go NAME of the <paramref name="index"/>'th method of <paramref name="t"/>'s method set,
    /// in Go's method order (sorted by name).
    /// </summary>
    /// <param name="t">Managed type standing for the Go type.</param>
    /// <param name="index">Method index, <c>0 &lt;= index &lt; GoMethodCount(t)</c>.</param>
    /// <returns>The Go method name.</returns>
    public static string GoMethodName(Type? t, int index)
    {
        return MethodAt(t, index).GoName;
    }

    /// <summary>
    /// The index of the method named <paramref name="name"/> in <paramref name="t"/>'s method set,
    /// or <c>-1</c> when the method set does not contain it.
    /// </summary>
    /// <param name="t">Managed type standing for the Go type.</param>
    /// <param name="name">Go method name.</param>
    /// <returns>Method index, or <c>-1</c>.</returns>
    public static int GoMethodIndex(Type? t, string name)
    {
        GoMethodSetEntry[] table = GoMethodTable(t);

        for (int i = 0; i < table.Length; i++)
        {
            if (string.Equals(table[i].GoName, name, StringComparison.Ordinal))
                return i;
        }

        return -1;
    }

    /// <summary>
    /// The managed delegate type of the <paramref name="index"/>'th method viewed as
    /// <c>reflect.Type.Method(i).Type</c> — the Go func type WITH the receiver as its first
    /// parameter for a concrete type, and WITHOUT one for an interface method (Go's contract).
    /// </summary>
    /// <param name="t">Managed type standing for the Go type.</param>
    /// <param name="index">Method index.</param>
    /// <returns>Delegate type describing the method's Go signature.</returns>
    public static Type GoMethodFuncType(Type? t, int index)
    {
        // A signature with no delegate form here is a GO panic naming the type and the method, as GoMethodFunc raises,
        // never a CLR exception that ends the process (seat #34: under Native AOT the family closed over a value type
        // escaped as a raw NotSupportedException).
        try
        {
            return MethodFuncType(t, index);
        }
        catch (Exception ex) when (ex is NotSupportedException or NotImplementedException)
        {
            throw builtin.panic($"go2cs: reflect: no func type for method {MethodAt(t, index).GoName} of {GoTypeName(t)}: {ex.Message}");
        }
    }

    private static Type MethodFuncType(Type? t, int index)
    {
        MethodInfo method = MethodAt(t, index).Method;
        ParameterInfo[] parameters = method.GetParameters();

        // Go's Type.Method(i).Func describes "a function whose first argument is the receiver", and
        // that receiver is the type the method was LOOKED UP ON, never the one it was declared with
        // — reflect's own rtype.Method builds the signature with `in = append(in, t)`, t being the
        // type Method was called on. A VALUE-receiver method belongs to *T's method set as well as
        // T's, so reaching it through TypeOf(&p) must present *Point as argument 0. Presenting the
        // declared Point there is what made Value.Call reject ValueOf(&p) with
        // "reflect: Call using *Point as type Point" (TestMethod, TestDirectIfaceMethod).
        //
        // Exactly one substitution, and only where it is provable: t is a POINTER whose pointee is
        // precisely the declared receiver. A pointer-receiver method already declares ж<X> and is
        // untouched; an interface method carries no receiver parameter to substitute, which is also
        // Go's rule (interfaceType.Method prepends nothing).
        //
        // The receiver compared is the one GO sees: a copy-bound `this ref X` method (see
        // IsCopyBoundReceiver) is a value-receiver method of X, so its by-ref is read through.
        golib.TypeExtensions.IsCopyBoundReceiver(method, out Type receiverType);

        if (t is not null && parameters.Length > 0 &&
            KindOf(t) == Pointer && ElementType(t) == receiverType)
        {
            return s_pointerReceiverFuncTypes.GetOrAdd((t, method), static key =>
            {
                Type[] ins = [.. key.Method.GetParameters().Select(static p => p.ParameterType)];
                ins[0] = key.Receiver;
                return DelegateTypeOrGenerated(ins, key.Method.ReturnType, key, static key => GeneratedMethod(key.Receiver, key.Method, false, null));
            });
        }

        // A copy-bound receiver presents its VALUE type as argument 0 — Go's func(X, …) — where the
        // declared `ref X` has no delegate form at all (the reflect walk over a value whose only
        // shape for a promoted pointer-receiver method is the by-ref forwarder died here).
        return s_methodFuncTypes.GetOrAdd(method, static m =>
        {
            Type[] ins = [.. m.GetParameters().Select(static p => p.ParameterType)];

            if (golib.TypeExtensions.IsCopyBoundReceiver(m, out Type valueReceiver))
                ins[0] = valueReceiver;

            // An interface method's parameters carry no receiver, and no generated method set answers for it.
            Type? receiver = m.DeclaringType is { IsInterface: true } || ins.Length == 0 ? null : ins[0];

            return DelegateTypeOrGenerated(ins, m.ReturnType, (Receiver: receiver, Method: m),
                static key => key.Receiver is null ? null : GeneratedMethod(key.Receiver, key.Method, false, null));
        });
    }

    // A method's delegate type: the Func/Action family closed over its signature, the route on every runtime. Where Native
    // AOT cannot close the family (one over a value type it never compiled: NotSupportedException, which MakeDelegateType
    // reports as its NotImplementedException), the receiver type's generated method set (go2cs-gen's IGoMethodSet) answers
    // with a delegate compiled code created, whose type is that same family closed in compiled code (seat #34). The
    // binders already take that delegate when its type matches; this is the type they compare against.
    private static Type DelegateTypeOrGenerated<TState>(Type[] parameterTypes, Type returnType, TState state, Func<TState, Delegate?> generated)
    {
        try
        {
            return MakeDelegateType(parameterTypes, returnType);
        }
        catch (Exception ex) when (ex is NotSupportedException or NotImplementedException && generated(state) is { } compiled)
        {
            return compiled.GetType();
        }
    }

    /// <summary>
    /// The <paramref name="index"/>'th method as an UNBOUND func value — receiver first — which is
    /// <c>reflect.Type.Method(i).Func</c>. An interface method has no such value (Go leaves
    /// <c>Method.Func</c> the zero Value there), reported as <c>null</c>.
    /// </summary>
    /// <param name="t">Managed type standing for the Go type.</param>
    /// <param name="index">Method index.</param>
    /// <returns>The unbound delegate, or <c>null</c> for an interface method.</returns>
    public static Delegate? GoMethodFunc(Type? t, int index)
    {
        // A method that cannot be bound is a GO panic naming the type and the method, which reflect's callers can
        // recover, never a CLR exception that ends the process: CreateDelegate over the OPEN method of a generic type
        // threw ArgumentException here, uncatchable by recover, until the candidate source closed it.
        try
        {
            return BindMethodFunc(t, index);
        }
        catch (Exception ex) when (ex is ArgumentException or NotSupportedException or NotImplementedException or InvalidOperationException or MemberAccessException)
        {
            throw builtin.panic($"go2cs: reflect: cannot bind method {MethodAt(t, index).GoName} of {GoTypeName(t)}: {ex.Message}");
        }
    }

    // GoMethodFunc of the method whose EMITTED name is `method`, or null where the type's method set has none.
    internal static Delegate? GoMethodFuncNamed(Type t, string method)
    {
        int index = System.Array.FindIndex(GoMethodTable(t), entry => entry.Method.Name == method.TrimStart('@'));

        return index < 0 ? null : GoMethodFunc(t, index);
    }

    /// <summary>
    /// Whether the <paramref name="index"/>'th method has an unbound func value at all, answered from the method
    /// table without binding one: a concrete type's method does, and an interface method does not (Go leaves its
    /// <c>Method.Func</c> the zero Value).
    /// </summary>
    /// <param name="t">Managed type standing for the Go type.</param>
    /// <param name="index">Method index.</param>
    /// <returns><c>true</c> when <see cref="GoMethodFunc"/> has a func to bind.</returns>
    public static bool GoMethodHasFunc(Type? t, int index) =>
        MethodAt(t, index).Method.DeclaringType is not { IsInterface: true };

    /// <summary>
    /// <c>reflect.Type.Method(i).Func</c>, bound on its first use. Go reads a method's name, type and index without
    /// building its func, so <c>NumMethod</c>, <c>Method(i).Name</c> and <c>MethodByName</c>'s lookup must not bind
    /// one either: binding is where a method with no delegate form fails (under Native AOT, every method whose
    /// <c>Func</c>/<c>Expression</c> instantiation has no native code), and that failure belongs to the use of the
    /// func, as the Go panic <see cref="GoMethodFunc"/> raises.
    /// </summary>
    public sealed class LazyMethodFunc : IEquatable<LazyMethodFunc>
    {
        private readonly Type? m_type;
        private readonly int m_index;
        private Delegate? m_func;

        /// <summary>
        /// Names the <paramref name="index"/>'th method of <paramref name="t"/> without binding it.
        /// </summary>
        /// <param name="t">Managed type standing for the Go type.</param>
        /// <param name="index">Method index.</param>
        public LazyMethodFunc(Type? t, int index)
        {
            m_type = t;
            m_index = index;
        }

        /// <summary>
        /// The unbound func, bound by <see cref="GoMethodFunc"/> on first read.
        /// </summary>
        public Delegate Func => m_func ??= GoMethodFunc(m_type, m_index)!;

        /// <inheritdoc />
        public bool Equals(LazyMethodFunc? other) =>
            other is not null && other.m_type == m_type && other.m_index == m_index;

        /// <inheritdoc />
        public override bool Equals(object? obj) => Equals(obj as LazyMethodFunc);

        /// <inheritdoc />
        public override int GetHashCode() => System.HashCode.Combine(m_type, m_index);
    }

    private static readonly ConcurrentDictionary<Type, IGoMethodSet?> s_generatedMethodSets = [];

    // The generated method set (go2cs-gen's IGoMethodSet) of value type `element`, or null when it has none: the zero
    // value of the type, as GeneratedMethod reads it. AdapterBinder's object shell binds a variadic member through it.
    internal static IGoMethodSet? GeneratedMethodSet(Type element) =>
        element.IsValueType ? s_generatedMethodSets.GetOrAdd(element, static type => GoTypeOps.Uninitialized(type) as IGoMethodSet) : null;

    // The method's delegate from the generated method set of the type it is reached through (go2cs-gen's IGoMethodSet),
    // or null when the type has none or no arm for it. The set is the element type's zero value, read only here: a
    // table that registration filled would root every arm in every program, and this way only a program that reaches
    // reflect's method paths compiles one.
    private static Delegate? GeneratedMethod(Type? t, MethodInfo method, bool bound, object? receiver)
    {
        if (t is null)
            return null;

        bool pointer = KindOf(t) == Pointer;

        if ((pointer ? ElementType(t) : t) is not { IsValueType: true } element)
            return null;

        return s_generatedMethodSets.GetOrAdd(element, static type => GoTypeOps.Uninitialized(type) as IGoMethodSet)?
            .ᴛMethod(method.Name, pointer, bound, receiver);
    }

    private static Delegate? BindMethodFunc(Type? t, int index)
    {
        GoMethodSetEntry entry = MethodAt(t, index);

        if (entry.Method.DeclaringType is { IsInterface: true })
            return null;

        Type funcType = MethodFuncType(t, index);

        // The type's generated method set (IGoMethodSet) answers with a delegate compiled code created, which Native AOT
        // can always hand out; the binders below remain the route for a method it has no arm for.
        if (GeneratedMethod(t, entry.Method, false, null) is { } generated && generated.GetType() == funcType)
            return generated;

        ParameterInfo[] parameters = entry.Method.GetParameters();

        // When GoMethodFuncType retyped the receiver to the POINTER it was looked up through (see
        // there), the method itself still takes the pointee by value, so CreateDelegate would refuse
        // the signature. Compile a thin adapter that dereferences the box and calls through — the
        // same expression-compiled route the bound factories use, and keyed by receiver AND method
        // for the same reason the type cache is.
        //
        // A copy-bound `this ref X` method (IsCopyBoundReceiver) is read through to its value
        // receiver here too, and takes the same adapter with nothing to dereference: argument 0 is
        // the lambda's own by-value parameter, so the by-ref call lands on a COPY — Go's value
        // receiver. An expression tree passes a non-addressable argument to a by-ref parameter
        // through a temporary, which is that same copy for the dereferenced arm.
        bool copyBound = golib.TypeExtensions.IsCopyBoundReceiver(entry.Method, out Type receiverType);

        if (t is not null && parameters.Length > 0 &&
            KindOf(t) == Pointer && ElementType(t) == receiverType)
        {
            return s_pointerReceiverFuncs.GetOrAdd((t, entry.Method), key =>
            {
                ParameterInfo[] ps = key.Method.GetParameters();
                ParameterExpression[] args = new ParameterExpression[ps.Length];
                args[0] = Expression.Parameter(key.Receiver, "recv");

                for (int i = 1; i < ps.Length; i++)
                    args[i] = Expression.Parameter(ps[i].ParameterType, ps[i].Name);

                Expression[] call = new Expression[ps.Length];
                // ValueMethodPointee reads every box shape the bridge mints, so the adapter does not need to know
                // which one it was handed, and raises Go's panic for a nil one.
                call[0] = Pointee(args[0], key.Method, receiverType);

                for (int i = 1; i < ps.Length; i++)
                    call[i] = args[i];

                return Expression.Lambda(funcType, Expression.Call(key.Method, call), key.Method.Name, args).Compile();
            });
        }

        if (copyBound)
        {
            return s_methodFuncs.GetOrAdd(entry.Method, m =>
            {
                ParameterExpression[] args =
                [
                    Expression.Parameter(receiverType, "recv"),
                    .. m.GetParameters().Skip(1).Select(static p => Expression.Parameter(p.ParameterType, p.Name))
                ];

                return Expression.Lambda(funcType, Expression.Call(m, args), m.Name, args).Compile();
            });
        }

        return s_methodFuncs.GetOrAdd(entry.Method, m => Delegate.CreateDelegate(funcType, m));
    }

    /// <summary>
    /// The receiver of a generated method-set arm (go2cs-gen's <c>IGoMethodSet</c>) for a value method the type
    /// DECLARES, reached through <c>*T</c>: read at each call, a nil <c>*T</c> is Go's panicwrap, raised with Go's
    /// message ("value method pkg.T.M called using nil *T pointer"), as reflect's call through Go's autogenerated
    /// <c>(*T).M</c> wrapper raises it. A non-nil box passes through.
    /// </summary>
    /// <param name="recv">The pointer the method value holds.</param>
    /// <param name="method">The method's emitted name, as golib's method table holds it.</param>
    /// <returns><paramref name="recv"/>, when it is not nil.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static ж<T> ValueMethodRecv<T>(ж<T>? recv, string method) =>
        recv is null || recv.IsNilPointer ? throw RuntimeErrorPanic.Panicwrap(PanicwrapText(typeof(T), method)) : recv;

    // The binder's form of ValueMethodRecv, for a box of any shape: the pointee a value method reached through a pointer
    // is called on, read at the call. A nil pointer is Go's panicwrap for a method the type declares and the
    // nil-pointer fault for one it promotes from an embedded field (Go's wrapper dereferences the embed there), which
    // go2cs-gen's forwarder says with [GoPromoted]: a declared method shadows an embedded one of the same name.
    private static object? ValueMethodPointee(object? box, MethodInfo method)
    {
        if (box is null || box is INilPointer { IsNilPointer: true })
            throw NilValueMethodReceiver(method);

        return ReadPointerSlot(box);
    }

    /// <summary>
    /// The pointee a value method reached through <c>*T</c> is called on, for go2cs-gen's typed interface shell: read
    /// at the call, by the rule of the binder's own form above. A nil <c>*T</c> is Go's panicwrap for a method the
    /// type declares and the nil-pointer fault for one it promotes (<see cref="GoPromotedAttribute"/>).
    /// </summary>
    /// <param name="box">The pointer the shell holds.</param>
    /// <param name="method">The by-value method the shell bound.</param>
    /// <returns>The pointee, when <paramref name="box"/> is not nil.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static T ValueMethodPointee<T>(ж<T>? box, MethodInfo method) =>
        // ValueSlot, not Value: a func variable may hold nil, and Go calls the method on that nil func.
        box is null || box.IsNilPointer ? throw NilValueMethodReceiver(method) : box.ValueSlot;

    // Go's panic for a value method called through a nil *T: panicwrap for a declared method, the nil-pointer fault
    // for a [GoPromoted] one (Go's wrapper dereferences the embed there). GoShellBinding raises it too.
    internal static PanicException NilValueMethodReceiver(MethodInfo method)
    {
        golib.TypeExtensions.IsCopyBoundReceiver(method, out Type receiverType);

        return method.IsDefined(typeof(GoPromotedAttribute), inherit: false)
            ? RuntimeErrorPanic.WrapperNilReceiver()
            : RuntimeErrorPanic.Panicwrap(PanicwrapText(receiverType, method.Name));
    }

    private static readonly MethodInfo s_valueMethodPointee =
        typeof(GoReflect).GetMethod(nameof(ValueMethodPointee), BindingFlags.NonPublic | BindingFlags.Static)!;

    private static Expression Pointee(Expression box, MethodInfo method, Type receiverType) =>
        Expression.Convert(Expression.Call(s_valueMethodPointee, Expression.Convert(box, typeof(object)), Expression.Constant(method)), receiverType);

    // Go's panicwrap text for a value method of `element` called through a nil pointer: the package path, the type's
    // name (a generic type's arguments elided, "T[...]", as Go's wrapper names it) and the method's Go name.
    private static string PanicwrapText(Type element, string method)
    {
        string name = GoTypeName(element);

        if (name.IndexOf('.') is var dot and >= 0)
            name = name[(dot + 1)..];

        if (name.IndexOf('[') is var bracket and >= 0)
            name = name[..bracket] + "[...]";

        string goMethod = method;

        foreach (GoMethodSetEntry entry in golib.TypeExtensions.GetGoMethodSetEntries(element, valueIsPointer: true))
        {
            if (entry.Emitted.Name == method)
            {
                goMethod = entry.GoName;
                break;
            }
        }

        return $"value method {SymbolPackagePath(GoPackagePath(element))}.{name}.{goMethod} called using nil *{name} pointer";
    }

    // A package path as Go's symbol names spell it (cmd/internal/objabi.PathToPrefix), the form panicwrap reads back
    // from the wrapper's name: a byte that is a control, a space, '%', '"' or non-ASCII, or a '.' after the last '/',
    // is written %xx ("example.com/probe/v%2ex").
    private static string SymbolPackagePath(string path)
    {
        const string Hex = "0123456789abcdef";
        int slash = path.LastIndexOf('/');
        StringBuilder result = new(path.Length);
        Span<byte> bytes = stackalloc byte[4];

        for (int i = 0; i < path.Length; i++)
        {
            char c = path[i];

            if (c < 0x7F && !(c <= ' ' || c == '.' && i > slash || c == '%' || c == '"'))
            {
                result.Append(c);
                continue;
            }

            // A non-ASCII rune's UTF-8 bytes are each escaped, as Go escapes the path's bytes.
            Rune rune = Rune.GetRuneAt(path, i);
            int count = rune.EncodeToUtf8(bytes);

            foreach (byte b in bytes[..count])
                result.Append('%').Append(Hex[b >> 4]).Append(Hex[b & 0xF]);

            i += rune.Utf16SequenceLength - 1;
        }

        return result.ToString();
    }

    /// <summary>
    /// Delegate type of the <paramref name="index"/>'th method's METHOD VALUE: its Go signature with the receiver
    /// removed, the type <see cref="GoMethodValue"/> hands back whichever route binds it.
    /// </summary>
    /// <param name="t">Managed type standing for the Go type.</param>
    /// <param name="index">Method index.</param>
    /// <returns>Delegate type describing the method value's Go signature.</returns>
    public static Type GoMethodValueType(Type? t, int index)
    {
        // As GoMethodFuncType: no delegate form is a Go panic naming the method, never a raw CLR exception.
        try
        {
            return MethodValueType(MethodAt(t, index).Method);
        }
        catch (Exception ex) when (ex is NotSupportedException or NotImplementedException)
        {
            throw builtin.panic($"go2cs: reflect: no method value type for method {MethodAt(t, index).GoName} of {GoTypeName(t)}: {ex.Message}");
        }
    }

    // The method value's type does not depend on the receiver bound into it, so the generated set's arm through *X with a
    // nil box answers it for a value- and a pointer-receiver method alike: the arm only casts the box (DelegateTypeOrGenerated).
    private static Type MethodValueType(MethodInfo method) =>
        s_methodValueTypes.GetOrAdd(method, static m => DelegateTypeOrGenerated([.. m.GetParameters().Skip(1).Select(static p => p.ParameterType)], m.ReturnType, m,
            static m => m.DeclaringType is { IsInterface: true } || m.GetParameters().Length == 0 ? null : GeneratedMethodValue(m)));

    private static Delegate? GeneratedMethodValue(MethodInfo method)
    {
        golib.TypeExtensions.IsCopyBoundReceiver(method, out Type receiverType);

        if ((KindOf(receiverType) == Pointer ? ElementType(receiverType) : receiverType) is not { IsValueType: true } element)
            return null;

        return s_generatedMethodSets.GetOrAdd(element, static type => GoTypeOps.Uninitialized(type) as IGoMethodSet)?
            .ᴛMethod(method.Name, true, true, null);
    }

    /// <summary>
    /// Binds <paramref name="receiver"/> to the <paramref name="index"/>'th method of
    /// <paramref name="staticType"/>'s method set and returns the resulting METHOD VALUE — a
    /// delegate carrying the Go signature with the receiver removed, which is what
    /// <c>reflect.Value.Method(i)</c> hands back.
    /// </summary>
    /// <param name="staticType">The Value's type — the type whose method table <paramref name="index"/> indexes.</param>
    /// <param name="index">Method index.</param>
    /// <param name="receiver">The receiver value to bind.</param>
    /// <returns>The bound method value.</returns>
    /// <remarks>
    /// An INTERFACE-typed slot indexes the interface's table but dispatches to the DYNAMIC value,
    /// exactly as Go does: the name is taken from the interface table and re-resolved against the
    /// receiver's own method set, so a method value obtained through an interface calls the same
    /// implementation a direct call would. A value-receiver method reached through a pointer takes a
    /// COPY of the pointee (Go's rule), which is why the box is dereferenced when the receiver
    /// parameter is the element type rather than the box.
    /// </remarks>
    public static Delegate GoMethodValue(Type? staticType, int index, object? receiver)
    {
        Delegate bound = bindMethodValue(staticType, index, receiver, out MethodInfo method);

        if (s_takesChannel.GetOrAdd(method, static m => System.Array.Exists(m.GetParameters(), static p => typeof(IChannel).IsAssignableFrom(p.ParameterType))))
            s_boundMethods.AddOrUpdate(bound, method);

        return bound;
    }

    // The method each func value of GoMethodValue stands for, where one of its parameters is a channel: the delegate's own
    // method is a lambda, which has no record of the directions (CalleeChanDirs).
    private static readonly ConditionalWeakTable<Delegate, MethodInfo> s_boundMethods = [];

    private static readonly ConcurrentDictionary<MethodInfo, bool> s_takesChannel = new();

    private static Delegate bindMethodValue(Type? staticType, int index, object? receiver, out MethodInfo method)
    {
        object? bindTarget = GoDynamicValueOf(receiver);
        GoMethodSetEntry entry;
        Type? methodOwner = staticType;

        if (IsGoInterfaceType(staticType))
        {
            GoMethodSetEntry interfaceEntry = MethodAt(staticType, index);
            string name = interfaceEntry.GoName;
            method = interfaceEntry.Method;

            // Go's methodReceiver decides this refusal from the INTERFACE's own table, before it
            // resolves anything against the dynamic value (reflect/value.go, the abi.Interface arm).
            // Mirroring that order matters: the answer must not depend on whether the dynamic type
            // happens to expose the method, or a same-package receiver that DOES expose it would
            // dispatch where Go refuses.
            //
            // The refusal does not belong at THIS call, though. Go's Value.Method(i) succeeds — it
            // only sets flagMethod — and the panic comes later, from Call, recoverably. So it is bound
            // INTO the returned method value and raised on INVOCATION, which puts it back exactly
            // where Go has it and leaves the Value itself obtainable.
            //
            // Throwing MissingMethodException here got BOTH halves wrong, and the second is why the
            // symptom was unrecognizable: a managed exception is not a Go panic, so the deferred
            // recover() in reflect's own shouldPanic saw nil and raised its own "did not panic",
            // masking the real exception entirely. A wrong-KIND failure does not even surface as
            // itself — which is the argument for the thunk over any eager throw.
            //
            // An interface's table carries its unexported methods — go2cs emits them as ordinary C#
            // interface members, so NumMethod counts them as Go documents. A concrete type's table is
            // exported-only, in golib BY DESIGN (GetGoMethodSetEntries skips a non-uppercase projected
            // name) and in Go by ExportedMethods(), which is why the non-interface arm below needs no
            // equivalent: an exported-only list cannot yield an unexported name.
            //
            // Go's OTHER interface-arm refusal — "of method on nil interface value" — is deliberately
            // absent: Value.Method already refuses a nil interface receiver before reaching here, as
            // Go's own Value.Method does, so an arm for it would be unreachable.
            if (name.Length > 0 && !isExportedGoName(name))
                return UnexportedMethodRefusal(interfaceEntry, "reflect: Call of unexported method");

            // The dynamic TYPE is read off the receiver as the interface holds it, not off
            // bindTarget: a nil-wrapped named func unwraps to a null bind target (its Go value IS
            // nil), and only its adapter still carries the type. GoDynamicTypeOf answers that
            // shell from the adapter's declared wrapped type; handed the null it dereferenced it.
            Type dynamicType = GoDynamicTypeOf(receiver!);
            int dynamicIndex = GoMethodIndex(dynamicType, name);

            // Past both of Go's refusals, a miss has no Go meaning left — it is a genuine lookup
            // failure and still fails loud, rather than being swallowed by the arms above.
            if (dynamicIndex < 0)
                throw new MissingMethodException(GoTypeName(dynamicType), name);

            entry = MethodAt(dynamicType, dynamicIndex);
            methodOwner = dynamicType;
        }
        else
        {
            entry = MethodAt(staticType, index);
        }

        method = entry.Method;

        // The receiver GO sees: a copy-bound `this ref X` method is a value-receiver method of X.
        golib.TypeExtensions.IsCopyBoundReceiver(entry.Method, out Type receiverType);

        // The type's generated method set binds the receiver in compiled code (IGoMethodSet), as it is. Taken only when it
        // is of the type the binder below builds, as the unbound func is, so a method value's type does not depend on
        // which route answered.
        if (GeneratedMethod(methodOwner, entry.Method, true, bindTarget) is { } generatedValue &&
            generatedValue.GetType() == MethodValueType(entry.Method))
        {
            return generatedValue;
        }

        // A value-receiver method reached through *X keeps the POINTER and reads the pointee at each call, as Go's
        // reflect does (its method value holds the receiver word, and the autogenerated (*X).M wrapper dereferences it
        // when called): a write after the bind is seen, and a nil *X binds and panics only when called. Fix W: the box
        // test walks the base chain, so a per-kind subclass instance is still read through (@unsafe.Pointer is inert
        // here — it has no methods to reach).
        bool throughPointer =
            methodOwner is not null && KindOf(methodOwner) == Pointer && ElementType(methodOwner) == receiverType ||
            bindTarget is not null && !receiverType.IsInstanceOfType(bindTarget) && TryBoxPointee(bindTarget.GetType(), out _);

        // A bind failure is a Go panic naming the type and the method, as in GoMethodFunc: under Native AOT the
        // compiled binder can lack code for the method's delegate type, and its NotSupportedException ended the process.
        try
        {
            return throughPointer
                ? s_pointeeBoundFactories.GetOrAdd(entry.Method, static m => CompileBoundFactory(m, throughPointer: true))(bindTarget)
                : s_boundFactories.GetOrAdd(entry.Method, static m => CompileBoundFactory(m, throughPointer: false))(bindTarget);
        }
        catch (Exception ex) when (ex is ArgumentException or NotSupportedException or NotImplementedException or InvalidOperationException or MemberAccessException)
        {
            throw builtin.panic($"go2cs: reflect: cannot bind method {entry.GoName} of {GoTypeName(methodOwner)}: {ex.Message}");
        }
    }

    private static readonly ConcurrentDictionary<Type, Func<Func<object?[], object?>, Delegate>> s_goFuncDelegateFactories = [];

    /// <summary>
    /// Builds a delegate of EXACTLY <paramref name="delegateType"/> whose invocation boxes its
    /// arguments into an <c>object?[]</c>, hands them to <paramref name="invoker"/>, and returns the
    /// invoker's result cast to the delegate's declared return type — the delegate-side half of
    /// <c>reflect.MakeFunc</c>, and the exact inverse of <c>Value.Call</c>'s DynamicInvoke direction.
    /// </summary>
    /// <param name="delegateType">The delegate type the result must have (a converted Go func type).</param>
    /// <param name="invoker">Receives the boxed arguments; its result becomes the call's result
    /// (ignored for a void delegate, a <c>ValueTuple</c> for a Go multi-return).</param>
    /// <returns>A delegate of <paramref name="delegateType"/> backed by <paramref name="invoker"/>.</returns>
    /// <remarks>
    /// Expression-compiled for the same reason the method-value binder is (see this file's header):
    /// the wrapper must exist for ANY delegate type, and only a compiled lambda can take on an
    /// arbitrary delegate's exact signature. The LAMBDA is compiled once per delegate type into a
    /// factory (outer lambda takes the invoker, inner IS the typed delegate), so per-MakeFunc cost is
    /// a closure allocation rather than a compile — the s_boundFactories memoization rule. The cache
    /// is keyed by the delegate type and is correctly absent from ClearTypeCaches' list: a delegate
    /// type's Invoke signature is fixed when its type loads. A VARIADIC func type is refused loud:
    /// its tail is <c>params variadic&lt;T&gt;</c>, a byref-like type expression trees reject outright —
    /// the route that exists is the reverse of <see cref="InvokeVariadic"/>'s typed family
    /// trampolines (one generic factory per golib <c>Actionꓸꓸꓸ</c>/<c>Funcꓸꓸꓸ</c> arity, rebound onto
    /// the natural type through <c>Invoke</c>), left unbuilt for want of a demonstrated consumer.
    /// Under Native AOT a func type no compiled code constructs (one only <c>reflect.FuncOf</c> built)
    /// has no native type handle, so no delegate of it can exist; a non-variadic one is refused by name as a
    /// Go panic (a variadic one meets the family registry's refusal first, in its own branch).
    /// </remarks>
    public static Delegate MakeGoFuncDelegate(Type delegateType, Func<object?[], object?> invoker)
    {
        return s_goFuncDelegateFactories.GetOrAdd(delegateType, static t => CompileGoFuncFactory(t))(invoker);
    }

    // The function reflect.MakeFunc was given for each delegate it made. A recover in that function is right where the made
    // func is the deferred one, and the delegate itself names no Go function (GoFrame.RegisteredCall).
    private static readonly ConditionalWeakTable<Delegate, Delegate> s_madeFrom = [];

    /// <summary>
    /// <see cref="MakeGoFuncDelegate(Type, Func{object[], object})"/> for a func value that <paramref name="body"/>
    /// implements, as <c>reflect.MakeFunc</c> makes one: deferred, it stands for that function where Go's <c>recover</c>
    /// asks which function was deferred.
    /// </summary>
    /// <param name="delegateType">The delegate type the result must have (a converted Go func type).</param>
    /// <param name="invoker">Receives the boxed arguments and calls <paramref name="body"/> with them.</param>
    /// <param name="body">The Go function the made func calls.</param>
    /// <returns>A delegate of <paramref name="delegateType"/> backed by <paramref name="invoker"/>.</returns>
    [EditorBrowsable(EditorBrowsableState.Never)]
    public static Delegate MakeGoFuncDelegate(Type delegateType, Func<object?[], object?> invoker, Delegate body)
    {
        Delegate made = MakeGoFuncDelegate(delegateType, invoker);
        s_madeFrom.Add(made, body);

        return made;
    }

    internal static bool TryMadeFrom(Delegate made, [System.Diagnostics.CodeAnalysis.NotNullWhen(true)] out Delegate? body) =>
        s_madeFrom.TryGetValue(made, out body);

    // Compiles the ONE-per-delegate-type wrapper factory: an outer lambda taking the invoker, whose
    // body IS the typed delegate boxing its arguments through to that invoker.
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = global::go.GoTypeRegistry.AotReferenceTypeJustification)]
    private static Func<Func<object?[], object?>, Delegate> CompileGoFuncFactory(Type delegateType)
    {
        MethodInfo? invoke = typeof(Delegate).IsAssignableFrom(delegateType) ? delegateType.GetMethod("Invoke") : null;

        if (invoke is null)
            throw new ArgumentException($"'{GoTypeName(delegateType)}' is not a delegate type", nameof(delegateType));

        ParameterInfo[] parameters = invoke.GetParameters();

        // `Array` alone is the GoReflect.Array Kind constant in this scope, so System.Array is qualified.
        // A byref-like `params variadic<T>` variadic tail cannot ride an expression tree, so the typed
        // makeVariadicFunc{N}/makeVariadicAction{N} family carries it in a LAMBDA instead -- the reverse
        // of InvokeVariadic's call family (GoReflect.MakeVariadicDelegate.cs).
        if (System.Array.Exists(parameters, static p => p.ParameterType.IsByRef || p.ParameterType.IsByRefLike))
        {
            return BuildVariadicMakeFactory(delegateType, invoke, parameters);
        }

        // Under Native AOT a func type that only reflect.FuncOf built has no native type handle: its
        // value-type instantiation (Func<float64, ValueTuple<...>>) was never compiled, and nothing can
        // create one at run time, so no delegate of the type can exist by any route (the runtime's own
        // object-array delegate refuses it at the same handle). Refused by name, as a Go panic, never
        // the runtime's missing-native-code exception. Under the JIT the handle always exists.
        if (!HasTypeHandle(delegateType))
            throw refuseUnconstructedFunc(delegateType);

        return CompileGoFuncExpressionFactory(delegateType, invoke, parameters);
    }

    private static bool HasTypeHandle(Type type)
    {
        try
        {
            return type.TypeHandle.Value != IntPtr.Zero;
        }
        catch (NotSupportedException)
        {
            return false;
        }
    }

    private static PanicException refuseUnconstructedFunc(Type delegateType) =>
        builtin.panic($"go2cs: reflect cannot make the func {GoTypeName(delegateType)}: no compiled code constructs this func " +
            "type and this runtime cannot create it");

    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = global::go.GoTypeRegistry.AotReferenceTypeJustification)]
    private static Func<Func<object?[], object?>, Delegate> CompileGoFuncExpressionFactory(Type delegateType, MethodInfo invoke, ParameterInfo[] parameters)
    {
        ParameterExpression invokerParameter = Expression.Parameter(typeof(Func<object?[], object?>), "invoker");
        ParameterExpression[] arguments = [.. parameters.Select(static (p, i) => Expression.Parameter(p.ParameterType, p.Name ?? $"arg{i}"))];

        Expression argumentArray = arguments.Length == 0
            ? Expression.Constant(System.Array.Empty<object?>(), typeof(object[]))
            : Expression.NewArrayInit(typeof(object), arguments.Select(static a => Expression.Convert(a, typeof(object))));

        Expression body = Expression.Invoke(invokerParameter, argumentArray);

        if (invoke.ReturnType != typeof(void))
            body = Expression.Convert(body, invoke.ReturnType);

        LambdaExpression made = Expression.Lambda(delegateType, body, arguments);

        return Expression.Lambda<Func<Func<object?[], object?>, Delegate>>(Expression.Convert(made, typeof(Delegate)), invokerParameter).Compile();
    }

    // The ordered method table of the Go type `t` stands for — the ONE source every answer above
    // reads (see this file's header). An adapter shell answers as the Go dynamic type it stands for
    // (R10); the EMPTY interface (`any` is object) has no methods.
    private static GoMethodSetEntry[] GoMethodTable(Type? t)
    {
        if (t is null)
            return [];

        t = StoredTypeOf(t);

        if (t == typeof(object))
            return [];

        if (TryAdapterWrappedType(t, out Type? adapterWrapped, out bool adapterPointerSourced))
        {
            return adapterPointerSourced
                ? golib.TypeExtensions.GetGoMethodSetEntries(adapterWrapped, valueIsPointer: true)
                : GoMethodTable(adapterWrapped);
        }

        if (t.IsInterface)
            return golib.TypeExtensions.GetGoInterfaceMethodEntries(t);

        golib.TypeExtensions.ResolveReceiverElement(t, out Type element, out bool isPointer);

        return golib.TypeExtensions.GetGoMethodSetEntries(element, isPointer);
    }

    private static GoMethodSetEntry MethodAt(Type? t, int index)
    {
        GoMethodSetEntry[] table = GoMethodTable(t);

        if (index < 0 || index >= table.Length)
            throw new ArgumentOutOfRangeException(nameof(index));

        return table[index];
    }

    // Whether the Go type `t` stands for is an interface — including the EMPTY interface, which is
    // System.Object and reports IsInterface false (the same arm KindOf carries).
    private static bool IsGoInterfaceType(Type? t)
    {
        if (t is null)
            return false;

        if (TryAdapterWrappedType(t, out Type? wrapped, out bool pointerSourced))
            return !pointerSourced && IsGoInterfaceType(wrapped);

        return t.IsInterface || t == typeof(object);
    }

    // Unwraps a value to the one its GO DYNAMIC TYPE describes — the value-level mirror of
    // GoDynamicTypeOf: an interface-carrier chain unwraps to the original value, a pointer-sourced
    // adapter to its receiver box, a value-sourced adapter to the struct copy it wraps.
    //
    // The value-adapter tier unwraps UNCONDITIONALLY, unlike GoDynamicTypeOf's own null-guarded
    // gate: a nil-wrapped delegate's Go dynamic VALUE genuinely is null (a nil Greeter IS a null
    // delegate), and the sole caller, GoMethodValue, binds this result as the receiver Expression
    // it compiles against the delegate's OWN type — the shell is never assignable to it. Left
    // gated here as GoDynamicTypeOf is, a nil-wrapped receiver reached GoMethodValue as the shell
    // and crashed with an uncaught InvalidCastException from inside the compiled receiver cast
    // ("Unable to cast object of type 'GreeterᴠGreetable' to type 'Greeter'") — never reaching
    // Go's real panic at all. Unwrapping to null instead lets the cast succeed and the eventual
    // call correctly fail invoking a null delegate, which Go's own semantics already expect
    // (calling a nil func panics with "invalid memory address or nil pointer dereference").
    // Rhymes with the registererr chip's Defect A (GoDynamicTypeOf): the same null-Value shell
    // leaking into a path that needs the value it stands for, not the wrapper itself.
    //
    // A typed nil func in any of its interface-space shapes (NilFuncOf: the carrier, or a shell over
    // a null func) is the same null delegate, for the same reason: the carrier handed on as it was
    // died in that cast too ("Unable to cast object of type 'go.NilFuncValue' to type ...").
    internal static object? GoDynamicValueOf(object? value)
    {
        while (value is IInterfaceAdapter { Value: not null } interfaceAdapter)
            value = interfaceAdapter.Value;

        if (value is NilFuncValue or IInterfaceAdapter && NilFuncOf(value) is not null)
            return null;

        if (value is IжAdapter { Box: not null } pointerAdapter)
            return pointerAdapter.Box;

        if (value is IValueAdapter valueAdapter)
            return valueAdapter.Value;

        return value;
    }

    // Compiles the ONE-per-method receiver binder: an outer lambda taking the receiver as `object`,
    // whose body IS the bound Go-signature delegate. Compiling once and closing per bind keeps a
    // method value cheap; see this file's header for why CreateDelegate cannot serve here. Bound
    // through a pointer, the receiver is the box and the delegate reads its pointee at each call.
    private static Func<object?, Delegate> CompileBoundFactory(MethodInfo method, bool throughPointer)
    {
        ParameterInfo[] parameters = method.GetParameters();

        // A copy-bound `this ref X` receiver (IsCopyBoundReceiver) binds as the value receiver it is
        // in Go: the converted receiver below is not addressable, so the expression tree hands the
        // by-ref parameter a TEMPORARY — a fresh copy per call, which is Go's value-receiver rule.
        golib.TypeExtensions.IsCopyBoundReceiver(method, out Type receiverType);

        // What is left by-ref is a [GoRecv] POINTER-receiver method with no ж<T> twin beside it. It
        // has no value to copy from, so it is refused — as a Go PANIC, the form recover() sees. It
        // was a NotImplementedException, which no Go frame adopts (RuntimeErrorPanic.TryAsPanic), so
        // a deferred recover() watched it go by and the process died on a managed exception instead.
        if (receiverType.IsByRef)
        {
            throw builtin.panic(
                $"reflect: method value for '{method.DeclaringType?.Name}.{method.Name}' — the only emitted shape " +
                "takes its receiver by reference, which a delegate cannot carry (the generated ж<T> overload is absent)");
        }

        ParameterExpression receiver = Expression.Parameter(typeof(object), "receiver");
        ParameterExpression[] arguments = [.. parameters.Skip(1).Select(static (p, i) => Expression.Parameter(p.ParameterType, p.Name ?? $"arg{i}"))];
        Type delegateType = MethodValueType(method);

        Expression self = throughPointer ? Pointee(receiver, method, receiverType) : Expression.Convert(receiver, receiverType);
        Expression body = Expression.Call(method, [self, .. arguments]);

        // The delegate has the method's name: a function that recovers asks which one was deferred (GoFrame.StandsFor).
        LambdaExpression bound = Expression.Lambda(delegateType, body, method.Name, arguments);

        return Expression.Lambda<Func<object?, Delegate>>(Expression.Convert(bound, typeof(Delegate)), receiver).Compile();
    }

    // A METHOD VALUE that carries one of Go's two interface-method refusals instead of an
    // implementation: the delegate has the method's own signature, so it is an ordinary method value
    // to everything that inspects it, and raises the panic only when INVOKED — which is where Go
    // raises it. Go's Value.Method(i) hands back a refusing method value just like this one; nothing
    // observes the difference until Call.
    //
    // The panic state is a bare string, the form the converter emits for a Go string panic
    // (`throw panic("unknown type kind")` and its ~200 siblings in the corpus), so recover() sees
    // what it sees for any other reflect panic.
    private static Delegate UnexportedMethodRefusal(GoMethodSetEntry entry, string message) =>
        s_refusalThunks.GetOrAdd((entry.Method, message), static key => CompileRefusalThunk(key.Method, key.Message));

    private static readonly ConcurrentDictionary<(MethodInfo Method, string Message), Delegate> s_refusalThunks = new();

    private static Delegate CompileRefusalThunk(MethodInfo method, string message)
    {
        // An INTERFACE method's receiver is `this`, not a leading parameter — unlike the static
        // emission CompileBoundFactory takes apart — so every parameter here is a real one and none
        // is skipped. The signature is reproduced exactly rather than approximated, because Call
        // measures the method value against it before the body ever runs.
        ParameterExpression[] arguments =
            [.. method.GetParameters().Select(static (p, i) => Expression.Parameter(p.ParameterType, p.Name ?? $"arg{i}"))];

        Type delegateType = MakeDelegateType([.. arguments.Select(static a => a.Type)], method.ReturnType);

        MethodInfo panicMethod = typeof(builtin).GetMethod(nameof(builtin.panic), [typeof(object)])!;

        Expression body = Expression.Throw(
            Expression.Call(panicMethod, Expression.Constant(message, typeof(object))),
            method.ReturnType);

        return Expression.Lambda(delegateType, body, arguments).Compile();
    }

    // The delegate type for a Go signature — a DECLARED family wherever one exists, a MINTED type
    // for the residual.
    //
    // DECLARED-FIRST IS A CONTRACT, NOT A PREFERENCE. Go INTERNS func types, so `FuncOf(in, out,
    // variadic)` must answer the SAME type a converted package spells that signature with — which is
    // exactly what reflect's own TestFuncOf asserts (checkSameType). A converted `func(T1) string`
    // IS `Func<T1, @string>`, so a freshly minted type of the same shape would be a different
    // System.Type and the identity would fail. Three families declare, in widening order: the BCL's
    // Func<>/Action<> through 16 parameters, golib's own ladder continuing them through 24
    // (funcArity.cs), and the variadic families whose tail is `params variadic<T>` through 8 fixed
    // parameters (variadic.cs). Every one of those ceilings is ASKED OF THE METADATA below rather
    // than restated here, so a rung added to either file is reached the day it is written and this
    // routing cannot drift from what the corpus actually binds.
    //
    // Past every ceiling nothing declares a delegate — and nothing could, since a converted package
    // could not spell one either — so the type is MINTED (GoDelegateSynthesis). Go's own limit is 128
    // parameters, and its reflect suite drives a 51-parameter FuncOf (all_test.go, issue #54669).
    //
    // A shape no family can take as a TYPE ARGUMENT — a by-ref or pointer parameter — still fails
    // LOUD, at every width, rather than yielding a delegate that would misinterpret the signature.
    // The mint is reached by WIDTH, never by shape: an expression tree carries neither of those, so
    // a minted delegate of that shape is one MakeGoFuncDelegate and CompileBoundFactory would refuse
    // anyway, and a type that exists but cannot be bound is worse than the refusal this has always
    // been. The `variadic<T>` variadic tail is the ONE exception, and it is not a shape the mint invents:
    // the variadic families carry it themselves and InvokeVariadic's typed trampolines consume it.
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = global::go.GoTypeRegistry.AotReflectOnlyJustification)]
    private static Type MakeDelegateType(Type[] parameterTypes, Type returnType)
    {
        bool isAction = returnType == typeof(void);

        // A trailing `variadic<T>` IS Go's variadic tail. MakeGoFuncType writes it and TryFuncShape reads
        // it; this is the third and last place that convention is known, and it is read here only to
        // pick the family — the tail is passed to the mint untouched. The variadic families take the
        // tail's ELEMENT as their type argument, because a byref-like type cannot be one at all.
        if (parameterTypes.Length > 0 && parameterTypes[^1] is { IsGenericType: true } tail &&
            tail.GetGenericTypeDefinition() == typeof(variadic<>))
        {
            int fixedArity = parameterTypes.Length - 1;

            Type? family = GolibFamily((isAction ? "go.Action" : "go.Func") + EllipsisOperator + '`' +
                                       (isAction ? fixedArity + 1 : fixedArity + 2));

            if (family is null)
                return GoDelegateSynthesis.SynthesizeDelegateType(parameterTypes, returnType);

            Type[] withElement = [.. parameterTypes[..fixedArity], tail.GetGenericArguments()[0]];
            Type[] arguments = isAction ? withElement : [.. withElement, returnType];

            return InstantiateFamily(family, arguments, parameterTypes, returnType);
        }

        // The BCL family, through its own ceiling — the route every signature the corpus has ever
        // produced takes, unchanged, and the one whose loud refusal a by-ref or pointer parameter
        // meets. Native AOT refuses a family over a value type it never compiled with
        // NotSupportedException, which takes the same refusal (seat #34): a method's type then comes
        // from its generated method set (DelegateTypeOrGenerated), and FuncOf re-raises it as a panic.
        if (BclDeclaresFamily(parameterTypes.Length, isAction))
        {
            try
            {
                RefuseFamilyIfTesting();

                return isAction
                    ? Expression.GetActionType(parameterTypes)
                    : Expression.GetFuncType([.. parameterTypes, returnType]);
            }
            catch (Exception ex) when (ex is ArgumentException or TypeLoadException or NotSupportedException)
            {
                throw NoDelegateForm(parameterTypes, returnType, ex);
            }
        }

        Type? rung = GolibFamily((isAction ? "go.Action`" : "go.Func`") +
                                 (isAction ? parameterTypes.Length : parameterTypes.Length + 1));

        if (rung is null)
            return GoDelegateSynthesis.SynthesizeDelegateType(parameterTypes, returnType);

        return InstantiateFamily(rung, isAction ? parameterTypes : [.. parameterTypes, returnType], parameterTypes, returnType);
    }

    // One family rung instantiated, with the SAME loud refusal the BCL arm raises — a parameter a
    // generic family cannot take is exactly what MakeGenericType rejects here, and so is a family
    // Native AOT cannot close (NotSupportedException).
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2055", Justification = GoTypeRegistry.RegisteredGenericJustification)]
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = global::go.GoTypeRegistry.AotReflectOnlyJustification)]
    private static Type InstantiateFamily(Type family, Type[] arguments, Type[] parameterTypes, Type returnType)
    {
        try
        {
            RefuseFamilyIfTesting();

            return family.MakeGenericType(arguments);
        }
        catch (Exception ex) when (ex is ArgumentException or TypeLoadException or NotSupportedException)
        {
            throw NoDelegateForm(parameterTypes, returnType, ex);
        }
    }

    // GolibTests' seam: while set, closing a delegate family fails as Native AOT fails it for a value type it never compiled,
    // so the JIT can drive the routes that answer then (DelegateTypeOrGenerated, the Go panic floor). MSTest runs that
    // assembly serially, which is what makes a static switch safe for the length of an arm.
    internal static bool RefuseFamiliesForTest;

    private static void RefuseFamilyIfTesting()
    {
        if (RefuseFamiliesForTest)
            throw new NotSupportedException("a delegate family closed at run time (refused for test, as Native AOT refuses it)");
    }

    // The refusal, unchanged in text: a signature that reaches it has no delegate form the bridge can
    // bind, and `reflect.FuncOf` re-raises this message as its own panic.
    private static NotImplementedException NoDelegateForm(Type[] parameterTypes, Type returnType, Exception inner)
    {
        return new NotImplementedException(
            $"reflect: Go method signature ({string.Join(", ", parameterTypes.Select(static p => p.Name))}) -> " +
            $"{returnType.Name} has no Func<>/Action<> delegate form", inner);
    }

    private static readonly ConcurrentDictionary<string, Type?> s_declaredFamilies = new(StringComparer.Ordinal);

    // Whether the BCL declares a delegate family rung of this width — i.e. where
    // Expression.GetActionType/GetFuncType stop. Asked of corelib rather than written down as a 16
    // here: a ceiling recorded in two places drifts, and this one is not ours to record. (`Func` with
    // no parameters is `Func`1`, so the formula covers arity zero; `Action` with none is the
    // non-generic type, which is the one name that carries no arity suffix.)
    private static bool BclDeclaresFamily(int arity, bool isAction)
    {
        string name = isAction
            ? arity == 0 ? "System.Action" : "System.Action`" + arity
            : "System.Func`" + (arity + 1);

        return DeclaredFamily(typeof(object).Assembly, name) is not null;
    }

    // A DECLARED family rung, by metadata name, memoized: the routing asks per call and the answer is
    // fixed when the assembly loads — the s_boundFactories rule, and correctly absent from
    // ClearTypeCaches for the same reason (a late-loading assembly cannot add a rung to corelib or to
    // golib itself).
    private static Type? GolibFamily(string name)
    {
        return DeclaredFamily(typeof(GoReflect).Assembly, name);
    }

    private static Type? DeclaredFamily(Assembly assembly, string name)
    {
        return s_declaredFamilies.GetOrAdd(name, (n, a) => a.GetType(n, throwOnError: false), assembly);
    }
}
