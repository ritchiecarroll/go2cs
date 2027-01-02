// AdapterBinder.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using System.Reflection;
using System.Runtime.CompilerServices;
using GoTypeExtensions = go.golib.TypeExtensions;
using static go2cs.Symbols;

#pragma warning disable IL2055 // MakeGenericType is belted by the object-shell fallback below
#pragma warning disable IL2070
#pragma warning disable IL2072
#pragma warning disable IL2075

namespace go;

/// <summary>
/// Builds a runtime duck-typing implementation of a converted NAMED interface over a Go dynamic
/// value whose (type, interface) pair has no compile-time adapter.
/// </summary>
/// <remarks>
/// <para>
/// <b>Why this exists.</b> Go's interface satisfaction is structural and resolved at run time; C#'s
/// is nominal and resolved at compile time. go2cs closes most of that gap with generated adapters
/// recorded at conversion time, but the recorders are a structurally incomplete approximation: a
/// dynamic type may live in an assembly converted AFTER the interface's own, and then no record can
/// exist by construction. <c>io/fs</c> is converted before <c>os</c>, so <c>fs</c> can never record
/// <c>os.dirFS</c> — every <c>fsys.(ReadDirFS)</c> against a <c>DirFS</c> silently missed.
/// </para>
/// <para>
/// <b>Two tiers.</b> With no dynamic code generation available, the per-interface compile-time shell
/// is the irreducible minimum; go2cs-gen emits two of them per interface (see
/// <see cref="GoInterfaceShellAttribute"/>) and this class picks one:
/// </para>
/// <list type="number">
/// <item>
/// <b>Delegate-bound generic shell</b> for a REFERENCE-typed dynamic value — every receiver box
/// <c>ж&lt;X&gt;</c>, i.e. every pointer-sourced Go interface value, the dominant case. Each interface
/// method is a pre-bound delegate, so a forwarded call is an ordinary delegate invocation
/// (single-digit ns) rather than a reflective one. This is the tier a duck-typed <c>io.Reader</c>
/// inside <c>io.Copy</c>, or a wrapped <c>sort.Interface</c>, pays PER CALL — the whole reason the
/// reflective shape is not used everywhere.
/// </item>
/// <item>
/// <b>Reflective object shell</b> for a VALUE-typed dynamic value (the <c>os.dirFS</c> forcing case —
/// a <c>[GoType("@string")]</c> struct). It holds the value as <c>object</c> and dispatches through a
/// cached <see cref="MethodInvoker"/>, so it needs no generic instantiation at all. Under Native AOT,
/// a <see cref="Type.MakeGenericType"/> driven by <see cref="object.GetType"/> can only succeed for an
/// instantiation the compiler already rooted, and a value-type close reached from a run-time
/// <c>GetType()</c> is never one — the object shell is the tier that is unconditionally available.
/// </item>
/// </list>
/// <para>
/// The kind branch is on <see cref="Type.IsValueType"/>, and EITHER tier belts to the other when
/// construction fails: AOT rooting is source-shape sensitive, so "we never hit that instantiation"
/// cannot be asserted, only constructed. (Note the honest limit: the generic shell closes over the
/// ELEMENT type — the pointee — because that is what makes both receiver forms bindable, and a
/// pointee is usually a struct. So the pointer tier is AOT-GRACEFUL, not AOT-guaranteed; when the
/// instantiation is unavailable it degrades to the object shell rather than to a miss.)
/// </para>
/// <para>
/// <b>Fail-soft.</b> <see cref="TryCreate"/> answers <c>false</c> for anything it cannot build. A MISS
/// is normal control flow at every emitted assertion and type-switch site. The structural probe that
/// gates this call compares a generic type's method by full signature, closed over the value's type
/// arguments (<see cref="go.golib.TypeExtensions.StructurallyImplements"/>), so a Go <c>box[int]</c>
/// whose <c>Get() T</c> returns an <c>int</c> does not match <c>interface{ Get() string }</c>, as Go
/// answers <c>ok=false</c> there. A construction failure past that gate must still read as a miss,
/// never escape as an exception.
/// </para>
/// <para>
/// <b>Method-set discipline.</b> Binding resolves through
/// <see cref="go.golib.TypeExtensions.GetGoMethodSetCandidates"/>, the same receiver rule
/// <see cref="go.golib.TypeExtensions.StructurallyImplements"/> applies — so a value-sourced shell binds only
/// value-receiver methods and can never widen a Go method set.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public static class AdapterBinder
{
    private static readonly ConcurrentDictionary<Type, GoInterfaceShellAttribute?> s_shellSpecs = [];

    private const BindingFlags CtorFlags = BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic;
    private const BindingFlags ShellStateFlags = BindingFlags.Static | BindingFlags.Public | BindingFlags.NonPublic;

    // Static-field names the generated delegate shell exposes so the binder can tell, WITHOUT
    // forwarding a call first, whether every interface method bound for the receiver form it is
    // about to use. Reading either one runs the shell's static binder, so a binding failure surfaces
    // here (as a TypeInitializationException the caller catches) instead of as a
    // NullReferenceException on the first forwarded call. OPTIONAL: a hand-written shell that
    // predates the flags signals the same failure by throwing from its static binder.
    private const string BoundByPtrField = $"{TempVarMarker}BoundByPtr";
    private const string BoundByValField = $"{TempVarMarker}BoundByVal";

    // The public static field go2cs-gen writes on a GENERIC interface (InterfaceShellEmitter), named for the object shell
    // (`ΔSourceᴛObjᴛNew` for `ΔSourceᴛObj<T>`): a delegate that builds that shell closed over the interface's own type arguments. The binder reads it instead of closing
    // the shell by MakeGenericType, which Native AOT refuses for a value-type argument it never compiled (Go's `int` is
    // nint). An assertion keeps it: golib's `_<T>` keeps T's public fields, so the program's own `x.(Source[int])`
    // makes Native AOT compile Source<nint>'s field, and with it the shell over nint.
    private const string ObjectShellFieldSuffix = $"{TempVarMarker}New";

    // GolibTests' seam: while set, closing a generic interface's shell fails as Native AOT fails it for a type argument
    // it never compiled, and the object-shell field reads as not kept, so the JIT can drive the routes that answer then.
    internal static bool RefuseShellClosingForTest;

    /// <summary>
    /// Attempts to build a runtime duck-typing implementation of <paramref name="interfaceType"/>
    /// over Go dynamic value <paramref name="dynamicValue"/>.
    /// </summary>
    /// <param name="dynamicValue">Go dynamic value — a receiver box <c>ж&lt;X&gt;</c> or a plain value.</param>
    /// <param name="interfaceType">Target converted interface type.</param>
    /// <param name="shell">Constructed implementation, if one could be built.</param>
    /// <returns><c>true</c> when a shell was built; otherwise, <c>false</c> (a MISS).</returns>
    public static bool TryCreate(object dynamicValue, Type interfaceType, [NotNullWhen(true)] out object? shell)
    {
        return TryCreate(dynamicValue, dynamicValue.GetType(), interfaceType, out shell);
    }

    /// <summary>
    /// Attempts to build a runtime duck-typing implementation of <paramref name="interfaceType"/>
    /// over a Go dynamic value whose type is named explicitly.
    /// </summary>
    /// <param name="dynamicValue">Go dynamic value, which may be <c>null</c> for a typed nil func.</param>
    /// <param name="valueType">Go dynamic type of <paramref name="dynamicValue"/>.</param>
    /// <param name="interfaceType">Target converted interface type.</param>
    /// <param name="shell">Constructed implementation, if one could be built.</param>
    /// <returns><c>true</c> when a shell was built; otherwise, <c>false</c> (a MISS).</returns>
    /// <remarks>
    /// A typed nil func (<see cref="NilFuncValue"/>) has a dynamic type and no instance to read it
    /// from: <c>any(Fn(nil))</c> holds type <c>Fn</c> and a nil value, and <c>Fn</c>'s methods run
    /// on that nil receiver. The shell wraps the null delegate for exactly that call.
    /// </remarks>
    public static bool TryCreate(object? dynamicValue, Type valueType, Type interfaceType, [NotNullWhen(true)] out object? shell)
    {
        shell = null;

        if (!AdapterRegistry.TryGetShellFactory(valueType, interfaceType, out Func<object, object>? factory))
        {
            factory = BuildFactory(valueType, interfaceType);

            // Memoized unconditionally, including the negative. Go fixes a type's method set at
            // COMPILE time, so a pair that cannot bind now can never bind later; and the extension
            // methods that carry a type's method set live in that type's own assembly, which is
            // loaded by definition — we are holding an instance of it. Extension-method discovery
            // caches ARE invalidated on AssemblyLoad (see GoTypeExtensions.ClearTypeCaches); this
            // decision cache deliberately is NOT.
            AdapterRegistry.MemoizeShellFactory(valueType, interfaceType, factory);
        }

        if (factory is null)
            return false;

        try
        {
            shell = factory(dynamicValue!);
        }
        catch (Exception ex) when (IsBindingFailure(ex))
        {
            return false;
        }

        return shell is not null;
    }

    /// <summary>
    /// Resolves the extension methods implementing Go method <paramref name="name"/> on element type
    /// <paramref name="element"/>, split by receiver form.
    /// </summary>
    /// <param name="element">Go element type — the pointee for a pointer-sourced value.</param>
    /// <param name="name">Bare Go method name.</param>
    /// <param name="byPtr">The <c>ж&lt;element&gt;</c>-receiver overload, if any.</param>
    /// <param name="byVal">The by-value <c>element</c>-receiver method, if any.</param>
    /// <remarks>
    /// Called from the generated delegate shell's static binder — it is public for that reason. The
    /// <c>[GoRecv] this ref X</c> primary form is skipped: it is a POINTER-receiver method whose
    /// by-ref receiver no delegate or reflective invoker can carry, and the RecvGenerator always
    /// emits its <c>ж&lt;X&gt;</c> twin, which is the form bound here.
    /// <para>
    /// The EXACT emitted name is a full first pass; only when it resolves NEITHER receiver form does
    /// the Go-name projection run, matching the two-pass rule the structural probe applies (see
    /// <see cref="go.golib.TypeExtensions.GoMethodNameMatches"/>). The two must agree — a shell that
    /// bound a method the probe would not have counted is exactly the disagreement
    /// <see cref="go.golib.TypeExtensions.GetGoMethodSetCandidates"/> exists to prevent.
    /// </para>
    /// </remarks>
    public static void ResolveReceiverMethods(Type element, string name, out MethodInfo? byPtr, out MethodInfo? byVal)
    {
        FindReceiverMethods(element, name, out byPtr, out byVal);

        // The caller binds what it is handed: a method this program cannot close is refused by name.
        if (byPtr is not null && GoTypeExtensions.IsRefusedGoMethod(byPtr))
            throw GoTypeExtensions.CannotCloseGoMethod(byPtr, element);

        if (byVal is not null && GoTypeExtensions.IsRefusedGoMethod(byVal))
            throw GoTypeExtensions.CannotCloseGoMethod(byVal, element);
    }

    // ResolveReceiverMethods without the refusal: either method may be one that could not be closed
    // (GoTypeExtensions.IsRefusedGoMethod), and the caller asks once it knows which of the two it binds.
    private static void FindReceiverMethods(Type element, string name, out MethodInfo? byPtr, out MethodInfo? byVal)
    {
        ResolveReceiverMethods(element, name, false, out byPtr, out byVal);

        if (byPtr is null && byVal is null)
            ResolveReceiverMethods(element, name, true, out byPtr, out byVal);
    }

    private static void ResolveReceiverMethods(Type element, string name, bool projectGoName, out MethodInfo? byPtr, out MethodInfo? byVal)
    {
        byPtr = null;
        byVal = null;

        MethodInfo? copyBound = null;

        // The *X method set — value AND pointer receivers. A VALUE-sourced shell narrows this to the
        // by-value half by simply never using byPtr (see BuildObjectShellFactory and the generated
        // delegate shell's dispatch), which is exactly Go's rule.
        foreach (MethodInfo candidate in GoTypeExtensions.GetGoMethodSetCandidates(element, true))
        {
            if (!GoTypeExtensions.GoMethodNameMatches(candidate, name, projectGoName))
                continue;

            Type receiver = candidate.GetParameters()[0].ParameterType;

            if (receiver.IsByRef)
            {
                // `this ref X` marked [GoCopyBound] is a VALUE-set method whose receiver is bound
                // through a copy (GoTypeExtensions.IsCopyBoundReceiver): the probe counts it for a value
                // source, so the shell must bind it, or the two disagree and an assertion Go ACCEPTS
                // misses — bufio.ReadWriter held by value, asserted to io.Reader. Every other by-ref
                // receiver stays skipped: it is a pointer-receiver method, bound through its ж<X> twin.
                if (GoTypeExtensions.IsCopyBoundReceiver(candidate, out _))
                    copyBound ??= candidate;

                continue;
            }

            if (receiver.IsGenericType && receiver.GetGenericTypeDefinition() == typeof(ж<>))
                byPtr ??= candidate;
            else if (candidate.GetCustomAttribute<GoRecvAttribute>() is null)
                byVal ??= candidate;
        }

        // A true by-value method wins; Go has one method per name, so both existing would be the
        // converter's own doing and the by-value form is the one every binder already carries.
        byVal ??= copyBound;
    }

    // Resolves the shell spec for an interface, or null when it carries none (an empty,
    // constraint or non-converted interface — all of which keep today's nominal-only resolution).
    internal static GoInterfaceShellAttribute? ShellSpec(Type interfaceType)
    {
        return s_shellSpecs.GetOrAdd(interfaceType, static type => type.GetCustomAttribute<GoInterfaceShellAttribute>());
    }

    private static Func<object, object>? BuildFactory(Type valueType, Type interfaceType)
    {
        GoInterfaceShellAttribute? spec = ShellSpec(interfaceType);

        if (spec is null)
            return null;

        // Set when a generic interface's shell could not be closed over the asserted type arguments (Native AOT).
        bool closeRefused = false;
        Func<object, object>? factory = BuildFactory(valueType, interfaceType, spec, ref closeRefused);

        // Go answers by the method set, so a value whose method set satisfies the interface must not read as a miss
        // because this build has no code for the shell: that is a silent wrong answer. It fails loud, by name. A value
        // that does not satisfy the interface still answers false, here and in a type switch.
        if (factory is null && closeRefused && TryBindMethodSet(valueType, interfaceType, spec, true, out _))
            throw ShellUnavailable(valueType, interfaceType);

        // The same for a value that has a method of the interface through an embedded struct alone, which only the object shell can call. A shell that
        // go2cs-gen wrote before it could be bound at the call keeps the answer that it was compiled with, a miss.
        if (factory is null && spec.BindsAtCall && FirstEmbeddedMethod(valueType, interfaceType) is { } method && GoTypeExtensions.StructurallyImplements(valueType, interfaceType))
            throw EmbeddedMethodUnavailable(valueType, interfaceType, method);

        return factory;
    }

    private static PanicException ShellUnavailable(Type valueType, Type interfaceType)
    {
        return builtin.panic(
            $"go2cs: {GoReflect.GoTypeName(valueType)} implements {GoReflect.GoTypeName(interfaceType)}, but this build has no " +
            "code for that interface's shell over its type arguments, so the assertion cannot answer as Go does (Native AOT " +
            "compiles a generic interface's shell only for an instantiation the program asserts to by name)");
    }

    private static Func<object, object>? BuildFactory(Type valueType, Type interfaceType, GoInterfaceShellAttribute spec, ref bool closeRefused)
    {
        bool isValueType = valueType.IsValueType;

        // Only the object shell can call a method through the fields that lead to it. The generic one binds by the name, which another
        // package's method of the value can have too.
        if (FirstEmbeddedMethod(valueType, interfaceType) is not null)
        {
            Func<object, object>? shell = BuildObjectShellFactory(valueType, interfaceType, spec, ref closeRefused);

            // A generic interface with a variadic method has no object shell where go2cs-gen wrote it before BindsAtCall. Its generic shell answers as
            // it did, where the method that it binds by the name is the interface's.
            if (shell is null && !spec.BindsAtCall && BindsByName(valueType, interfaceType, spec))
            {
                shell = BuildGenericShellFactory(valueType, interfaceType, spec, ref closeRefused);

                if (isValueType)
                    return shell;
            }

            return shell is null ? null : CacheShellInstances(shell);
        }

        // Reference-typed (every ж<X> box): the delegate tier, belting to the reflective one.
        // Value-typed: the reflective tier first — it needs no generic instantiation, which is the
        // only form guaranteed available under Native AOT — belting to the delegate tier when the
        // interface has a member the invoker cannot forward and no object shell was emitted.
        if (isValueType)
        {
            // P3 eligibility (DESIGN-iface-shell-caching 6.4): the object shell holds the boxed value
            // by reference, so it is cached; the generic shell over a value type COPIES the struct in
            // its constructor, so it is never cached.
            Func<object, object>? objectShell = ObjectShellFactory(valueType, interfaceType, spec, false, ref closeRefused);

            if (objectShell is null && BuildGenericShellFactory(valueType, interfaceType, spec, ref closeRefused) is { } genericShell)
                return genericShell;

            // Native AOT cannot close the generic shell over a struct. A generic interface with a variadic method has this one left.
            objectShell ??= BuildObjectShellFactory(valueType, interfaceType, spec, ref closeRefused);

            return objectShell is null ? null : CacheShellInstances(objectShell);
        }

        // A reference-typed dynamic value: either tier holds the same reference.
        Func<object, object>? factory = BuildGenericShellFactory(valueType, interfaceType, spec, ref closeRefused) ?? BuildObjectShellFactory(valueType, interfaceType, spec, ref closeRefused);

        return factory is null ? null : CacheShellInstances(factory);
    }

    // The last shell this factory built, with the value it wraps (DESIGN-iface-shell-caching 12, the
    // 2026-10-21 rework). A re-assert of that same value returns that same shell instead of building a
    // new one; any other value is a miss that builds its shell and takes the slot. A miss costs one small
    // pair and a handle write, so a new value per assert costs about what it cost with no cache at all.
    // The table this replaced paid an insert and a dependent handle per new value, and kept growing.
    //
    // The pair is held WEAKLY, because the shell holds its value: a strong slot would keep the last value
    // asserted through each factory alive, which Go can observe through a finalizer or a weak pointer. A
    // collection may therefore empty the slot while the value lives; the next assert of it is a miss.
    // A null value (a typed nil func) has no identity to key on and is built fresh every time.
    private static Func<object, object> CacheShellInstances(Func<object, object> factory)
    {
#if GO2CS_NO_SHELL_CACHE
        // The control arm of src/tests/Performance/run-shell-churn-bound.ps1 (golib.csproj's
        // Go2csNoShellCache): every assert builds its shell, as before the cache existed.
        return factory;
#else
        WeakReference<LastShell> slot = new(null!);

        return value =>
        {
            if (value is null)
                return factory(value!);

            if (slot.TryGetTarget(out LastShell? last) && ReferenceEquals(last.Value, value))
                return last.Shell;

            object shell = factory(value);
            slot.SetTarget(new LastShell(value, shell));

            return shell;
        };
#endif
    }

    // One immutable pair, so a reader racing a writer sees an old pair or a new one, never a value from
    // one beside a shell from the other.
    private sealed class LastShell(object value, object shell)
    {
        public readonly object Value = value;
        public readonly object Shell = shell;
    }

    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2059", Justification = GoTypeRegistry.RegisteredGenericJustification)]
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("AOT", "IL3050", Justification = global::go.GoTypeRegistry.AotGuardedJustification)]
    private static Func<object, object>? BuildGenericShellFactory(Type valueType, Type interfaceType, GoInterfaceShellAttribute spec, ref bool closeRefused)
    {
        GoTypeExtensions.ResolveReceiverElement(valueType, out Type element, out bool isPointer);

        Type closed;

        try
        {
            if (RefuseShellClosingForTest && interfaceType.IsConstructedGenericType)
                throw new NotSupportedException("a generic interface's shell closed at run time (refused for test, as Native AOT refuses it)");

            closed = spec.GenericShell.MakeGenericType([.. InterfaceTypeArguments(interfaceType), element]);
        }
        catch (Exception ex) when (IsBindingFailure(ex))
        {
            // The shell's parameters carry the interface's own constraints and the target none, so a valid
            // instantiation always closes under the JIT; a refusal here is Native AOT having no code for it.
            closeRefused |= interfaceType.IsConstructedGenericType;
            return null;
        }

        try
        {
            FieldInfo? boundFlag = closed.GetField(isPointer ? BoundByPtrField : BoundByValField, ShellStateFlags);

            if (boundFlag is null)
            {
                // A HAND-WRITTEN shell (golib's error, the baseline stubs' fmt.Stringer and
                // io.Reader) carries no bound-flags: it signals an unbindable pair the older way, by
                // throwing from its static binder. Force that binder now so the failure is decided —
                // and memoized — HERE, rather than being rediscovered on every construction.
                RuntimeHelpers.RunClassConstructor(closed.TypeHandle);
            }
            else if (boundFlag.GetValue(null) is not true)
            {
                // Reading the flag runs the generated shell's static binder; false means at least one
                // interface method has no receiver method for this form, so it would null-dispatch.
                return null;
            }

            ConstructorInfo? ctor = closed.GetConstructor(CtorFlags, null, [valueType], null);

            if (ctor is null)
                return null;

            // ConstructorInvoker, not ConstructorInfo.Invoke: the memoized factory runs on EVERY
            // assert of the pair, and the reflective invoke dominated the measurement (~90 ns of a
            // ~120 ns memoized assert). Same AOT-safety, no dynamic code.
            ConstructorInvoker invoker = ConstructorInvoker.Create(ctor);

            return value => invoker.Invoke(value);
        }
        catch (Exception ex) when (IsBindingFailure(ex))
        {
            return null;
        }
    }

    private static Func<object, object>? BuildObjectShellFactory(Type valueType, Type interfaceType, GoInterfaceShellAttribute spec, ref bool closeRefused) =>
        ObjectShellFactory(valueType, interfaceType, spec, true, ref closeRefused);

    private static Func<object, object>? ObjectShellFactory(Type valueType, Type interfaceType, GoInterfaceShellAttribute spec, bool typedAtCall, ref bool closeRefused)
    {
        if (spec.ObjectShell is null)
            return null;

        try
        {
            if (!TryBindMethodSet(valueType, interfaceType, spec, typedAtCall, out GoShellBinding? binding))
                return null;

            // A GENERIC interface's object shell is generic over the interface's own type parameters. The interface
            // carries a builder closed over its arguments (ObjectShellFieldSuffix), so no MakeGenericType is needed.
            if (spec.ObjectShell.IsGenericTypeDefinition)
            {
                if (ObjectShellBuilder(interfaceType, spec.ObjectShell) is not { } build)
                {
                    closeRefused = true;
                    return null;
                }

                return value => build(value, binding);
            }

            ConstructorInfo? ctor = spec.ObjectShell.GetConstructor(CtorFlags, null, [typeof(object), typeof(GoShellBinding)], null);

            if (ctor is null)
                return null;

            ConstructorInvoker invoker = ConstructorInvoker.Create(ctor);

            return value => invoker.Invoke(value, binding);
        }
        catch (Exception ex) when (IsBindingFailure(ex))
        {
            return null;
        }
    }

    // The builder a generic interface's instantiation carries for its object shell; null where the field was not kept
    // (Native AOT keeps it for an instantiation the program asserts to through `_<T>`) or the test seam withholds it.
    [System.Diagnostics.CodeAnalysis.UnconditionalSuppressMessage("Trimming", "IL2075", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    private static Func<object, GoShellBinding, object>? ObjectShellBuilder(Type interfaceType, Type objectShell)
    {
        if (RefuseShellClosingForTest)
            return null;

        string name = objectShell.Name;
        int arity = name.IndexOf('`');
        string field = (arity < 0 ? name : name[..arity]) + ObjectShellFieldSuffix;

        return interfaceType.GetField(field, BindingFlags.Public | BindingFlags.Static | BindingFlags.DeclaredOnly)?.GetValue(null) as Func<object, GoShellBinding, object>;
    }

    // A GENERIC interface's shells are generic over the interface's own type parameters ahead of the target
    // (InterfaceShellEmitter), so they close over the asserted instantiation's type arguments: an assertion's
    // target is always a closed type, `Source<nint>` for Go's `x.(Source[int])`. Empty for a non-generic one.
    private static Type[] InterfaceTypeArguments(Type interfaceType)
    {
        return interfaceType.IsConstructedGenericType ? interfaceType.GenericTypeArguments : [];
    }

    // Resolves one receiver method per interface method, honoring Go's receiver rule: a pointer
    // source prefers its ж-receiver overload and otherwise calls the value-receiver method on the
    // DEREFERENCED pointee; a value source has only the by-value half to draw from.
    // The delegate type of a generic interface's variadic member is known to its shell alone, which names it at the call. Without typedAtCall such a
    // member of the value's own binds nothing here: the delegate shell answers where it can.
    private static bool TryBindMethodSet(Type valueType, Type interfaceType, GoInterfaceShellAttribute spec, bool typedAtCall, [NotNullWhen(true)] out GoShellBinding? binding)
    {
        GoTypeExtensions.ResolveReceiverElement(valueType, out Type element, out bool isPointer);

        binding = null;

        string[] methodNames = spec.MethodNames;
        MethodInvoker?[] invokers = new MethodInvoker?[methodNames.Length];
        bool[] dereference = new bool[methodNames.Length];
        MethodInfo?[] valueMethods = new MethodInfo?[methodNames.Length];
        Func<object, Delegate>?[]? variadic = null;
        Func<Type, object, Delegate>?[]? atCall = null;
        GoTypeExtensions.EmbeddedMethod?[]? embedded = null;
        MethodInfo? refused = null;

        for (int i = 0; i < methodNames.Length; i++)
        {
            FindReceiverMethods(element, methodNames[i], out MethodInfo? byPtr, out MethodInfo? byVal);

            MethodInfo? bound = isPointer ? byPtr ?? byVal : byVal;

            // The value can have another package's method of the name, which is not the one that the interface asks for.
            if (bound is not null && !GoTypeExtensions.IsMethodOf(bound, interfaceType, methodNames[i]))
                bound = null;

            // A forwarder of a variadic method that a struct of another package embeds has no delegate of its own here: the embedded fields lead to one.
            if (bound is not null && spec.BindsAtCall && IsVariadic(spec, methodNames[i]) && EmbeddedMethodOf(interfaceType, methodNames[i], element, isPointer) is { IsOfEmbedded: true })
                bound = null;

            if (bound is null)
            {
                if (EmbeddedMethodOf(interfaceType, methodNames[i], element, isPointer) is not { } found)
                    return false;

                embedded ??= new GoTypeExtensions.EmbeddedMethod?[methodNames.Length];
                embedded[i] = found;

                if (!IsVariadic(spec, methodNames[i]))
                {
                    invokers[i] = MethodInvoker.Create(found.Method);
                    continue;
                }

                if (!spec.BindsAtCall)
                    return false;

                // The assertion holds, as in Go. A variadic method that no delegate can be bound to is refused by name where it is called.
                TakeAtCall(i, type => PromotedVariadicBinder(found, type), () => EmbeddedMethodUnavailable(valueType, interfaceType, found.Method));
                continue;
            }

            // A generic type's method arrives CLOSED over the value's type arguments, or as one that could not be closed
            // (GoTypeExtensions.CloseGoMethod). That one is refused below, once no other method turns out to be missing.
            if (GoTypeExtensions.IsRefusedGoMethod(bound))
            {
                refused ??= bound;
                continue;
            }

            // A member the shell forwards through a bound delegate: its variadic tail is a Span no invoker can box.
            if (VariadicDelegateType(spec, methodNames[i]) is { } delegateType)
            {
                if (VariadicBinder(element, isPointer, bound, byPtr, delegateType) is not { } bind)
                    return false;

                variadic ??= new Func<object, Delegate>?[methodNames.Length];
                variadic[i] = bind;
                continue;
            }

            if (IsVariadic(spec, methodNames[i]))
            {
                if (!typedAtCall)
                    return false;

                TakeAtCall(i, type => VariadicBinder(element, isPointer, bound, byPtr, type), () => EmbeddedMethodUnavailable(valueType, interfaceType, bound));
                continue;
            }

            invokers[i] = MethodInvoker.Create(bound);
            dereference[i] = isPointer && ReferenceEquals(bound, byVal);
            valueMethods[i] = dereference[i] ? bound : null;
        }

        if (refused is not null)
            throw GoTypeExtensions.CannotCloseGoMethod(refused, element);

        binding = new GoShellBinding(invokers, dereference, valueMethods, isPointer ? valueType : null, variadic, embedded, atCall);
        return true;

        void TakeAtCall(int index, Func<Type, Func<object, Delegate>?> binder, Func<PanicException> unavailable)
        {
            atCall ??= new Func<Type, object, Delegate>?[methodNames.Length];
            atCall[index] = BindAtCall(binder, unavailable);
        }
    }

    private static GoTypeExtensions.EmbeddedMethod? EmbeddedMethodOf(Type interfaceType, string name, Type element, bool isPointer)
    {
        foreach (MethodInfo method in GoTypeExtensions.GetInterfaceMethods(interfaceType))
        {
            if (method.Name == name && GoTypeExtensions.FindEmbeddedMethod(element, isPointer, method) is { } found)
                return found;
        }

        return null;
    }

    // The first method of the interface that the value has from a type it embeds, and not by itself.
    private static MethodInfo? FirstEmbeddedMethod(Type valueType, Type interfaceType)
    {
        GoTypeExtensions.ResolveReceiverElement(valueType, out Type element, out bool isPointer);

        foreach (MethodInfo method in GoTypeExtensions.GetInterfaceMethods(interfaceType))
        {
            if (GoTypeExtensions.FindEmbeddedMethod(element, isPointer, method) is { IsOfEmbedded: true } found)
                return found.Method;
        }

        return null;
    }

    // Whether every method that the value has by an interface method's name is that one, and not another package's.
    private static bool BindsByName(Type valueType, Type interfaceType, GoInterfaceShellAttribute spec)
    {
        GoTypeExtensions.ResolveReceiverElement(valueType, out Type element, out bool isPointer);

        foreach (string name in spec.MethodNames)
        {
            FindReceiverMethods(element, name, out MethodInfo? byPtr, out MethodInfo? byVal);

            if ((isPointer ? byPtr ?? byVal : byVal) is not { } bound || !GoTypeExtensions.IsMethodOf(bound, interfaceType, name))
                return false;
        }

        return true;
    }

    private static PanicException EmbeddedMethodUnavailable(Type valueType, Type interfaceType, MethodInfo method)
    {
        return builtin.panic(
            $"go2cs: {GoReflect.GoTypeName(valueType)} implements {GoReflect.GoTypeName(interfaceType)} with the method {GoNameAttribute.GoNameOf(method)} of a type it embeds, " +
            "and the converted program cannot call that one through the interface");
    }

    private static bool IsVariadic(GoInterfaceShellAttribute spec, string name) => spec.VariadicMethods is { } names && Array.IndexOf(names, name) >= 0;

    // A binder for the delegate type that the shell names at a call: one interface type names one, so it is made once.
    private static Func<Type, object, Delegate> BindAtCall(Func<Type, Func<object, Delegate>?> binder, Func<PanicException> unavailable)
    {
        Func<object, Delegate>? made = null;

        return (type, receiver) => (made ??= binder(type) ?? throw unavailable())(receiver);
    }

    // The delegate type the object shell casts member `name` to, when the shell forwards it through a bound delegate.
    private static Type? VariadicDelegateType(GoInterfaceShellAttribute spec, string name)
    {
        if (spec.VariadicMethods is not { } names || spec.VariadicDelegates is not { } types)
            return null;

        int index = Array.IndexOf(names, name);

        return index >= 0 && index < types.Length ? types[index] : null;
    }

    // Binds a variadic member to a dynamic value: the bound delegate of type `delegateType` over that value, built by
    // code compiled ahead of time, so neither tier needs a MakeGenericType over a struct, which Native AOT cannot close.
    // Decided here, once per (type, interface), by building one over a zero receiver; null when neither route answers,
    // which the caller reads as a MISS before any shell is handed out.
    //  1. The element type's generated method set (go2cs-gen's IGoMethodSet): its bound arm for the method, reached
    //     through *T for a pointer source. It covers every converted value type, a promoted method included.
    //  2. For a pointer source, the method's ж<X>-receiver form closed over the box: CreateDelegate needs no
    //     instantiation for a reference-typed first argument. It covers a hand-owned type with no generated method set
    //     (testing's T, B and F), whose pointer methods are written with a ж<X> overload.
    private static Func<object, Delegate>? VariadicBinder(Type element, bool isPointer, MethodInfo bound, MethodInfo? byPtr, Type delegateType)
    {
        if (GoReflect.GeneratedMethodSet(element) is { } methodSet)
        {
            string name = bound.Name;
            object? zero = isPointer ? null : GoTypeOps.Uninitialized(element);

            if ((isPointer || zero is not null) && methodSet.ᴛMethod(name, isPointer, true, zero)?.GetType() == delegateType)
                return target => methodSet.ᴛMethod(name, isPointer, true, target)!;
        }

        if (isPointer && byPtr is not null && !byPtr.ContainsGenericParameters &&
            Delegate.CreateDelegate(delegateType, null, byPtr, false) is not null)
        {
            return target => Delegate.CreateDelegate(delegateType, target, byPtr);
        }

        return null;
    }

    // Binds a variadic method of a type that the value embeds to a receiver (EmbeddedMethod.Receiver) of the type that declares it.
    private static Func<object, Delegate>? PromotedVariadicBinder(GoTypeExtensions.EmbeddedMethod found, Type delegateType)
    {
        MethodInfo method = found.Method;

        if (found.OfInterface)
            return receiver => Delegate.CreateDelegate(delegateType, receiver, method);

        GoTypeExtensions.ResolveReceiverElement(method.GetParameters()[0].ParameterType, out Type declaring, out _);

        return VariadicBinder(declaring, found.TakesPointer, method, found.TakesPointer ? method : null, delegateType);
    }

    // Every way a shell can fail to materialize is a MISS: an AOT-unavailable instantiation
    // (NotSupportedException / PlatformNotSupportedException / TypeLoadException), a constraint or
    // argument mismatch, a static binder that threw (TypeInitializationException), a constructor that
    // threw (TargetInvocationException), or an inaccessible member.
    // One exception is never a miss: A6's refusal of C bindings converted for another target (GoCgoTargetMismatchException,
    // a PlatformNotSupportedException), anywhere in the chain. A type assertion that is a cgo assembly's first touch runs
    // its module initializer, which throws it wrapped in a TypeInitializationException; reading that as "does not implement"
    // would let a wrong-target program print the default form and carry on (review of cgo INC 3, MUST 1; 77e91b3c0c). The filter
    // returning false rethrows it as it is.
    // A6's refusal anywhere in the chain: an InnerException, or any of an AggregateException's InnerExceptions.
    private static bool CarriesCgoTargetMismatch(Exception? ex)
    {
        for (; ex is not null; ex = ex.InnerException)
        {
            if (ex is global::go.golib.GoCgoTargetMismatchException)
                return true;

            if (ex is AggregateException aggregate)
            {
                foreach (Exception inner in aggregate.InnerExceptions)
                {
                    if (CarriesCgoTargetMismatch(inner))
                        return true;
                }
            }
        }

        return false;
    }

    internal static bool IsBindingFailure(Exception ex)
    {
        if (CarriesCgoTargetMismatch(ex))
            return false;

        return ex is NotSupportedException
            or PlatformNotSupportedException
            or TypeLoadException
            or ArgumentException
            or InvalidOperationException
            or TypeInitializationException
            or TargetInvocationException
            or MemberAccessException;
    }
}

/// <summary>
/// The per-(dynamic type, interface) method binding a generated reflective object shell forwards
/// through.
/// </summary>
/// <remarks>
/// Resolved once by <see cref="AdapterBinder"/> and shared by every shell instance built for the
/// pair, so the reflective cost is paid at binding time, not per instance. Indices are the positions
/// of <see cref="GoInterfaceShellAttribute.MethodNames"/>, which is the order the generated shell's
/// forwarders were emitted in.
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] public sealed class GoShellBinding
{
    private readonly MethodInvoker?[] m_invokers;
    private readonly bool[] m_dereference;
    private readonly MethodInfo?[] m_valueMethods;
    private readonly PropertyInfo? m_pointee;
    private readonly bool m_pointeeIsFunc;
    private readonly Func<object, Delegate>?[]? m_variadic;
    private readonly GoTypeExtensions.EmbeddedMethod?[]? m_embedded;
    private readonly Func<Type, object, Delegate>?[]? m_atCall;

    internal GoShellBinding(MethodInvoker?[] invokers, bool[] dereference, MethodInfo?[] valueMethods, Type? boxType, Func<object, Delegate>?[]? variadic = null,
        GoTypeExtensions.EmbeddedMethod?[]? embedded = null, Func<Type, object, Delegate>?[]? atCall = null)
    {
        m_invokers = invokers;
        m_dereference = dereference;
        m_valueMethods = valueMethods;
        m_pointee = boxType?.GetProperty(nameof(ж<int>.Value));
        m_pointeeIsFunc = typeof(Delegate).IsAssignableFrom(m_pointee?.PropertyType.GetElementType());
        m_variadic = variadic;
        m_embedded = embedded;
        m_atCall = atCall;
    }

    /// <summary>
    /// Binds the members forwarded through a bound delegate (<see cref="GoInterfaceShellAttribute.VariadicMethods"/>)
    /// to <paramref name="target"/>, once, when a shell is built for it.
    /// </summary>
    /// <param name="target">The Go dynamic value as held by the shell — a receiver box or a boxed value.</param>
    /// <returns>
    /// The delegates at their interface method indices, <c>null</c> at every other index; <c>null</c> when the
    /// interface has no such member.
    /// </returns>
    /// <remarks>
    /// A delegate bound over a boxed value holds a COPY of it, the copy Go's interface value holds; one bound over a
    /// receiver box reads the pointee at each call, as Go's method value through a pointer does.
    /// </remarks>
    public Delegate?[]? BindVariadic(object target)
    {
        if (m_variadic is null)
            return null;

        Delegate?[] delegates = new Delegate?[m_variadic.Length];

        for (int i = 0; i < delegates.Length; i++)
            delegates[i] = m_variadic[i]?.Invoke(target);

        return delegates;
    }

    /// <summary>
    /// The delegate that the variadic member at <paramref name="index"/> is called through: the one that <see cref="BindVariadic"/> bound, or for a
    /// method of a type that the value embeds one over the receiver that the embedded fields give now, as Go's forwarder reads it.
    /// </summary>
    /// <typeparam name="TDelegate">The delegate type of the member's signature, as in <see cref="GoInterfaceShellAttribute.VariadicDelegates"/>.</typeparam>
    /// <param name="index">Interface method index.</param>
    /// <param name="bound">The delegates of <see cref="BindVariadic"/>.</param>
    /// <param name="target">The Go dynamic value as held by the shell — a receiver box or a boxed value.</param>
    /// <returns>The delegate to call.</returns>
    public TDelegate Variadic<TDelegate>(int index, Delegate?[]? bound, object target) where TDelegate : Delegate
    {
        if (m_atCall?[index] is not { } bind)
            return (TDelegate)bound![index]!;

        return (TDelegate)bind(typeof(TDelegate), m_embedded?[index] is { } embedded ? embedded.Receiver(target, m_pointee is not null)! : target);
    }

    /// <summary>
    /// Invokes the receiver method bound at <paramref name="index"/> against <paramref name="target"/>.
    /// </summary>
    /// <param name="index">Interface method index.</param>
    /// <param name="target">The Go dynamic value as held by the shell — a receiver box or a boxed value.</param>
    /// <param name="args">Forwarded call arguments.</param>
    /// <returns>The method's result, or <c>null</c> for a void method.</returns>
    public object? Invoke(int index, object target, params object?[] args)
    {
        // A value-receiver method reached through a pointer source runs on the CURRENT pointee: Go
        // copies the value at the call, so the deref has to happen per call, never once at binding.
        // DoNotWrapExceptions: a NIL pointer's Value getter raises Go's nil-dereference panic, which
        // must reach the caller as itself. Wrapped in a TargetInvocationException, recover() and fmt's
        // catchPanic do not match it (builtin.AreEqual's operator invoke, the same rule). The invokers
        // below need no flag: MethodInvoker does not wrap what the method throws.
        // A nil pointer is Go's panic for a value method called through one, by GoReflect.ValueMethodPointee's rule:
        // panicwrap for a method the type declares, the nil-pointer fault for a promoted one. A C# null target is the
        // same nil pointer, as ValueMethodPointee reads it.
        if (m_dereference[index] && m_pointee is not null)
        {
            if (target is null || target is INilPointer { IsNilPointer: true })
                throw GoReflect.NilValueMethodReceiver(m_valueMethods[index]!);

            // A func variable may hold nil, and Go calls the method on that nil func: its slot is read without the nil
            // check of the Value getter, as GoReflect.ValueMethodPointee reads it.
            target = m_pointeeIsFunc ? GoReflect.ReadPointerSlot(target)! : m_pointee.GetValue(target, BindingFlags.DoNotWrapExceptions, null, null, null)!;
        }

        MethodInvoker invoker = m_invokers[index]!;

        if (m_embedded?[index] is { } embedded)
        {
            // The receiver is read anew at each call, as Go's forwarder reads it.
            target = embedded.Receiver(target, m_pointee is not null)!;

            if (embedded.OfInterface)
                return invoker.Invoke(target, (Span<object?>)args);
        }

        // The bound members are static extension methods, so MethodInvoker's `obj` is always null
        // and the RECEIVER occupies the first invoker argument -- which is why each arm below is
        // offset by one, and why arity 3 is the last fixed one (the BCL tops out at four arguments).
        // Taking those overloads avoids allocating and zeroing a fresh object?[] on every forwarded
        // call. A Go method with no parameters -- Len, Error, String, Less -- is the common case and
        // now allocates nothing here at all. It matters most under Native AOT, where the binder's
        // belt degrades BOTH shell tiers to this reflective one, so the cost is paid twice per
        // interface value rather than once.
        switch (args.Length)
        {
            case 0:
                return invoker.Invoke(null, target);
            case 1:
                return invoker.Invoke(null, target, args[0]);
            case 2:
                return invoker.Invoke(null, target, args[0], args[1]);
            case 3:
                return invoker.Invoke(null, target, args[0], args[1], args[2]);
        }

        object?[] arguments = new object?[args.Length + 1];
        arguments[0] = target;
        args.CopyTo(arguments, 1);

        // Span overload chosen explicitly: the object?[] would otherwise be ambiguous with the
        // single-argument overload.
        return invoker.Invoke(null, (Span<object?>)arguments);
    }
}
