// error.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// ReSharper disable InconsistentNaming

using System;
using System.Diagnostics;
using System.Diagnostics.CodeAnalysis;
using System.Reflection;
using System.Runtime.CompilerServices;
using go.golib;

// TODO: Keep error implementation updated to match best interface template pattern

namespace go;

/// <summary>
/// The built-in error interface type is the conventional interface for representing an
/// error condition, with the nil value representing no error.
/// </summary>
/// <remarks>
/// The <see cref="GoInterfaceShellAttribute"/> stamp joins <c>error</c> to the ONE runtime
/// duck-typing mechanism every converted interface uses (see <see cref="AdapterBinder"/>):
/// <see cref="error{T}"/> IS the delegate-bound generic shell, and the attribute is how the binder
/// finds it — a direct stamp rather than reflection over the static <c>As&lt;T&gt;</c> helpers below
/// closed with <c>MakeGenericMethod</c>, which is what that lookup cost before and why
/// <c>builtin.TryTypeAssert</c> no longer needs a reflective closure at all. <see cref="errorObjectShell"/> is
/// the object shell, the tier that closes no generic type: the binder takes it first for a VALUE-typed error,
/// and for a pointer box whenever <see cref="error{T}"/> cannot be closed over the box, which is every box
/// Native AOT did not compile <see cref="error{T}"/> for ahead of time.
/// </remarks>
[GoInterfaceShell(typeof(error<>), typeof(errorObjectShell), nameof(Error))]
public interface error // : IFormattable
{
    /// <summary>
    /// Get string that represents an error.
    /// </summary>
    @string Error();

    public static error As<T>(T target)
    {
        return new error<T>(target!);
    }

    public static error As<T>(ж<T> target_ptr)
    {
        return new error<T>(target_ptr);
    }
}

internal interface IErrorTarget
{
    object? TargetObject { get; }
}

[EditorBrowsable(EditorBrowsableState.Never)] public class error<T> : error, IErrorTarget, IInterfaceAdapter
{
    private T m_target = default!;
    private readonly ж<T>? m_target_ptr;
    private readonly bool m_target_is_ptr;

    public ref T Target
    {
        get
        {
            if (m_target_is_ptr && m_target_ptr is not null)
                return ref m_target_ptr.Value;

            return ref m_target;
        }
    }

    object? IErrorTarget.TargetObject => Target;

    // The BOX when pointer-backed, the wrapped value otherwise — the identical member every
    // go2cs-gen generic shell carries (InterfaceShellEmitter), because this class IS the shell
    // for `error` and must obey the same carrier protocol. Interface equality and type identity
    // are decided on the Go dynamic (type, value), never on which carrier class holds it: two
    // independently minted carriers of AlertError(42) — this shell from fmt's `%w` assert, a
    // generated ᴠ value adapter from a test-assembly cast — must compare equal, and before this
    // member AreEqual could unwrap every carrier EXCEPT this one, so `errors.Is` answered false
    // for equal errors whenever a shell met any other carrier (crypto/tls's
    // TestQUICHandshakeError is the measured consumer: quicError's wrapped AlertError never
    // matched the test's target). Pointer-backed exposes the ж box so pointer-sourced errors
    // keep Go's pointer-identity equality.
    object? IInterfaceAdapter.Value => m_target_is_ptr ? m_target_ptr : (object?)m_target;

    // Declared BY VALUE, not `in T`: an `in` parameter is `T&` in metadata, and AdapterBinder locates
    // a shell's constructor by exact parameter type (GetConstructor([valueType])) — a by-ref
    // constructor is invisible to it, so a value-typed error could not bind.
    public error(T target)
    {
        m_target = target;
    }

    public error(ж<T> target_ptr)
    {
        m_target_ptr = target_ptr;
        m_target_is_ptr = true;
    }

    private delegate @string ErrorByPtr(ж<T> value);
    private delegate @string ErrorByVal(T value);

    private static readonly ErrorByPtr? s_ErrorByPtr;
    private static readonly ErrorByVal? s_ErrorByVal;
    private static readonly MethodInfo? s_ErrorByValMethod;

    // The overload is chosen BEFORE the pointee is read, and the order is load-bearing rather than
    // a tidy-up: a NIL pointer receiver is legal in Go — a method set belongs to the TYPE, so
    // `(*W)(nil).Error()` dispatches normally and the method itself decides what a nil receiver
    // means (`if w == nil { return "nilW" }` is an idiom, not an edge case). Reading
    // `m_target_ptr.Value` first threw on exactly that value, for a pointee the ж-receiver overload
    // selected below never needed. The throw did not surface as a crash either: fmt's handleMethods
    // wraps every Error() call in Go's own catchPanic, which prints <nil> for a nil-pointer arg, so
    // a typed nil that Go renders through its method rendered as `<nil>` here — silently, and only
    // where the pair resolved through this RUNTIME shell rather than through a generated nominal
    // adapter, which never had the defect. text/template's `{{.W2}}` over a nil *W is the measured
    // consumer (exec_test's "(*W)(nil).Error()" row).
    //
    // Dereferencing on the BY-VALUE path is kept, because there Go dereferences too: reaching a
    // value-receiver method through a pointer panics in Go when the pointer is nil, and that panic
    // must still happen. Its text is the (*T).Error wrapper's, read through GoReflect's rule: a
    // declared Error says "value method T.Error called using nil *T pointer" (runtime.panicwrap) and
    // a promoted one faults as a nil dereference, as the object shell and the generated shells say.
    [DebuggerNonUserCode, MethodImpl(MethodImplOptions.AggressiveInlining)]
    public @string Error()
    {
        if (s_ErrorByPtr is not null && m_target_is_ptr)
            return s_ErrorByPtr(m_target_ptr!);

        if (m_target_is_ptr)
            return s_ErrorByVal!(GoReflect.ValueMethodPointee(m_target_ptr, s_ErrorByValMethod!));

        return s_ErrorByVal!(m_target);
    }

    public string ToString(string? format, IFormatProvider? _)
    {
        switch (format)
        {
            case "T":
            {
                string typeName = GetGoTypeName<T>().Replace("_package+", ".");
                return m_target_is_ptr ? $"*{typeName}" : typeName;
            }
            case "v":
            {
                // Go's %v of an error operand calls Error() via handleMethods — NEVER the
                // `&{fields}` pointer rendering: the *T method set includes the value-receiver
                // Error, so the method wins before pointer formatting. The pointee's ToString
                // dispatches the Go method already; the old `&` prefix diverged from Go for
                // every pointer-held error (errors TestAs subtest names).
                if (m_target_is_ptr)
                    return m_target_ptr is null ? "<nil>" : m_target_ptr.Value?.ToString() ?? "<nil>";

                return m_target?.ToString() ?? "<nil>";
            }
            default:
                return ToString() ?? "<nil>";
        }
    }

    [DebuggerStepperBoundary]
    static error()
    {
        Type targetType = typeof(T);
        Type targetTypeByPtr = typeof(ж<T>);

        MethodInfo? extensionMethod = ErrorBinding.PointerMethod(targetType, targetTypeByPtr);

        if (extensionMethod is not null)
            s_ErrorByPtr = extensionMethod.CreateStaticDelegate(typeof(ErrorByPtr)) as ErrorByPtr;

        extensionMethod = closed(targetType.GetExtensionMethod("Error"), pointer: false);

        if (extensionMethod is not null)
        {
            s_ErrorByVal = extensionMethod.CreateStaticDelegate(typeof(ErrorByVal)) as ErrorByVal;
            s_ErrorByValMethod = extensionMethod;

            // Go has one Error per type. Beside a value method, the box overload is the forwarder go2cs-gen writes for
            // calls (RecvGenerator): it reads the pointee itself, so a nil *T would raise the nil-pointer fault there.
            if (s_ErrorByVal is not null)
                s_ErrorByPtr = null;
        }

        if (s_ErrorByPtr is null && s_ErrorByVal is null)
            throw new NotImplementedException($"{targetType.FullName} does not implement error.Error method", new Exception("Error"));

        // A generic type's Error is found OPEN (`Error<T>(this Box<T>)`), which has no delegate: take it closed over T's
        // type arguments from the method-set candidate source instead, the form every shell binds.
        static MethodInfo? closed(MethodInfo? method, bool pointer)
        {
            if (method is not { ContainsGenericParameters: true })
                return method;

            AdapterBinder.ResolveReceiverMethods(typeof(T), "Error", out MethodInfo? byPtr, out MethodInfo? byVal);

            return pointer ? byPtr : byVal;
        }
    }

    public static explicit operator error<T>(in ж<T> target_ptr)
    {
        return new error<T>(target_ptr);
    }

    public static explicit operator error<T>(in T target)
    {
        return new error<T>(target);
    }

    // Enable comparisons between nil and error<T> interface instance
    public static bool operator ==(error<T> value, NilType _)
    {
        return Activator.CreateInstance<error<T>>().Equals(value);
    }

    public static bool operator !=(error<T> value, NilType nil)
    {
        return !(value == nil);
    }

    public static bool operator ==(NilType nil, error<T> value)
    {
        return value == nil;
    }

    public static bool operator !=(NilType nil, error<T> value)
    {
        return value != nil;
    }
}

/// <summary>
/// The object shell for <see cref="error"/>: an <c>error</c> over a Go dynamic value that needs no generic
/// type closed over that value.
/// </summary>
/// <remarks>
/// <para>
/// <see cref="AdapterBinder"/> builds it from the <see cref="GoInterfaceShellAttribute"/> stamp on
/// <see cref="error"/>, exactly as it builds the object shell go2cs-gen emits for a converted interface
/// (InterfaceShellEmitter's ObjectShell, which this mirrors): the value is held as <c>object</c>, the receiver
/// box when pointer-sourced and the boxed value otherwise, and <see cref="Error"/> is forwarded through the
/// <see cref="GoShellBinding"/> resolved once for the (type, <c>error</c>) pair.
/// </para>
/// <para>
/// Without it, a value the binder reached for <c>error</c> could only be wrapped in <see cref="error{T}"/>
/// closed with <c>MakeGenericType</c> over the value's type, and a Native AOT image has code for that
/// instantiation only when it was compiled ahead of time. Under Native AOT,
/// <c>var p any = new(runtime.PanicNilError); _, ok := p.(error)</c> answered <c>false</c>, Go's <c>true</c>
/// being reached only under the JIT.
/// </para>
/// <para>
/// The <c>%v</c>/<c>%T</c> formatting overload is <see cref="error{T}"/>'s, answered from the held value:
/// <c>T</c> names the dynamic type (<c>*T</c> for a box), and <c>v</c> renders the pointee for a box, as Go's
/// <c>%v</c> of an error renders through the value's own method rather than as a pointer. Neither overload has a
/// caller in the tree (read 2026-11-21: <c>error</c> does not inherit <see cref="IFormattable"/>, and nothing names
/// the overload by reflection; fmt reaches <c>%v</c> and <c>%T</c> through the unwrapped value). It is kept so the two
/// shells answer alike if one is added.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)] internal sealed class errorObjectShell : error, IInterfaceAdapter
{
    private readonly object m_target;
    private readonly GoShellBinding m_binding;

    public errorObjectShell(object target, GoShellBinding binding)
    {
        m_target = target;
        m_binding = binding;
    }

    // The Go dynamic value, exactly as stored: the box when pointer-backed, the boxed value otherwise. The unwrap
    // protocol (IInterfaceAdapter) keeps the shell invisible to equality, type switches, %T and re-asserts, as it does
    // for error<T>.
    object? IInterfaceAdapter.Value => m_target;

    // 'error.Error' forwarder. A pointer source binds its ж-receiver method when it has one, else the value-receiver
    // method on the pointee read at each call (GoShellBinding.Invoke), so a nil pointer with a pointer-receiver Error
    // dispatches as Go's does, and one reached only through a value receiver panics as Go's does.
    [DebuggerNonUserCode]
    public @string Error() => (@string)m_binding.Invoke(0, m_target)!;

    public string ToString(string? format, IFormatProvider? _)
    {
        switch (format)
        {
            case "T":
            {
                // As error<T>: the element's name, with a '*' for a box.
                string typeName = GoReflect.TryBoxPointee(m_target.GetType(), out Type? pointee) ?
                    "*" + GetGoTypeName(pointee) :
                    GetGoTypeName(m_target.GetType());

                return typeName.Replace("_package+", ".");
            }
            case "v":
            {
                // As error<T>: a box renders its pointee, whose ToString dispatches the Go method; a nil box renders
                // <nil>, which is what Go's fmt prints when Error() panics on a nil pointer.
                if (m_target is IGoReflectPointer box)
                    return box is IGoReflectBox { IsNilPointer: true } ? "<nil>" : box.ReadReflectSlot()?.ToString() ?? "<nil>";

                return m_target.ToString() ?? "<nil>";
            }
            default:
                return ToString() ?? "<nil>";
        }
    }
}

[EditorBrowsable(EditorBrowsableState.Never)] public static class errorExtensions
{
    public static T _<[DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicMethods |
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] T>(this error target)
    {
        // The `error<T>` carrier is golib's own error box — built by AdapterBinder from the
        // [GoInterfaceShell] stamp on `error`, and by the `error.As` factories. It does NOT hold its
        // Go dynamic value the way every other interface value does, so unwrapping it is the ONLY
        // error-specific part of a typed-error assert.
        if (target is error<T> carrier)
            return builtin.AssertedCopy(carrier.Target);

        // Everything else an `error` can hold IS a normal Go dynamic value — a generated pointer
        // adapter (IжAdapter over the ж<X> receiver box), a value type that implements error
        // directly, an interface-to-interface adapter, or a duck-typed wrapper. Route it through
        // the ONE type-assertion machinery so an assert made on a statically-`error` operand can
        // never disagree with the same assert made on an `any`-typed one.
        //
        // Do NOT shortcut this by casting the carrier to `error<T>` directly: that only matches the
        // carrier shape, so `err.(*fs.PathError)` against a pointer-sourced error throws
        // InvalidCastException ("PathErrorжerror to error<ж<PathError>>") — which is not even a
        // recoverable Go panic, and killed os's dirFS.Open path-fixup (io/fs TestGlob,
        // TestReadDirPath, TestReadFilePath). Commit cb0f58078 closed the INTERFACE half of this
        // same defect; the dispatch above closes the CONCRETE-type half.
        return target._<error, T>();
    }

    public static bool _<[DynamicallyAccessedMembers(
        DynamicallyAccessedMemberTypes.PublicMethods |
        DynamicallyAccessedMemberTypes.PublicConstructors |
        DynamicallyAccessedMemberTypes.PublicFields |
        DynamicallyAccessedMemberTypes.NonPublicFields
    )] T>(this error target, out T result)
    {
        // The two routes of the panicking form above, each asked for its answer: a panic out of here is a refusal of
        // golib's, never a failed assertion, and is not to be answered with false.
        if (target is error<T> carrier)
        {
            result = builtin.AssertedCopy(carrier.Target);
            return true;
        }

        return builtin._<T>(target, out result!);
    }

    // Runtime-Type form of the assert above. It shares the same machinery for the same reason:
    // resolving a Go dynamic value by reflection must not reach a different answer than resolving
    // it by type argument. (The previous body invoked `error<>`'s explicit conversion operator on
    // the interface value, which — exactly like the generic form — only ever matched the legacy
    // carrier.)
    public static object? _(this error target, Type type)
    {
        if (TryAssert(target, type, out object? value))
            return value;

        throw RuntimeErrorPanic.TypeAssertion(typeof(error), target, type);
    }

    // Both runtime-Type forms' answer: false is a failed assertion, and a refusal of golib's leaves as the panic it is.
    private static bool TryAssert(error target, Type type, out object? value)
    {
        if (target is IErrorTarget errorTarget &&
            target.GetType() is { IsGenericType: true } carrierType &&
            carrierType.GetGenericTypeDefinition() == typeof(error<>) &&
            carrierType.GetGenericArguments()[0] == type)
        {
            value = errorTarget.TargetObject;
            return true;
        }

        return TryTypeAssert(target, type, out value);
    }

    public static bool _(this error target, [DynamicallyAccessedMembers(DynamicallyAccessedMemberTypes.PublicParameterlessConstructor)] Type type, out object? result)
    {
        if (TryAssert(target, type, out result))
            return true;

        result = type.IsValueType ? Activator.CreateInstance(type) : null;
        return false;
    }
}

/// <summary>
/// Finds the method <see cref="error{T}"/> binds for a pointer-held target.
/// </summary>
internal static class ErrorBinding
{
    /// <summary>
    /// The <c>Error</c> method that takes <paramref name="box"/>, the <c>ж&lt;T&gt;</c> of <paramref name="target"/>, as
    /// its receiver, or <c>null</c> when <paramref name="target"/> has none.
    /// </summary>
    /// <remarks>
    /// <para>
    /// The method is the type's OWN: one whose receiver is exactly <c>ж&lt;T&gt;</c>, read from the hosts of
    /// <c>T</c>'s homes (<see cref="TypeExtensions.GetBoxExtensionMethod"/>). A generic type's is declared open
    /// (<c>Error&lt;K&gt;(this ж&lt;Box&lt;K&gt;&gt;)</c>), which no receiver comparison finds and no delegate binds,
    /// so it is taken closed over <c>T</c>'s type arguments from the method-set candidate source, the form every
    /// shell binds.
    /// </para>
    /// <para>
    /// This once asked <c>typeof(ж&lt;T&gt;).GetExtensionMethod("Error")</c>, which reads every extension method of
    /// every loaded package to answer about one type (a box matches every box receiver by its generic definition),
    /// and, when the type declared no such method, returned the first unrelated box's <c>Error</c> in scan order:
    /// whether a generic type's pointer <c>Error</c> was then found depended on which package had loaded first.
    /// </para>
    /// </remarks>
    internal static MethodInfo? PointerMethod(Type target, Type box)
    {
        if (!target.IsGenericType)
            return go.golib.TypeExtensions.GetBoxExtensionMethod(target, box, "Error");

        AdapterBinder.ResolveReceiverMethods(target, "Error", out MethodInfo? byPtr, out _);

        return byPtr;
    }
}
