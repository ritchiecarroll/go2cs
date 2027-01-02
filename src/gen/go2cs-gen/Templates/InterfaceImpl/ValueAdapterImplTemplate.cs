// ValueAdapterImplTemplate.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.Text;
using static go2cs.Common;

namespace go2cs.Templates.InterfaceImpl;

/// <summary>
/// Generates the VALUE-sourced interface implementation adapter for a
/// <c>GoImplement&lt;TStruct, TInterface&gt;</c> attribute whose struct is FOREIGN — declared in
/// another assembly, so the value-boxing partial-struct implementation is impossible there and
/// unknowable here (os's <c>Signal</c> interface is downstream of <c>syscall.Signal</c>; neither
/// assembly can partial the other).
/// </summary>
/// <remarks>
/// A Go interface value created from a VALUE holds a copy, so the adapter wraps a COPY of the
/// struct and forwards interface members to its methods. Forwarding calls the extension methods
/// in their CONTAINER-QUALIFIED static form (<c>global::go.encoding.binary_package.Uint32(m_value, …)</c>):
/// instance-form extension calls require a <c>using</c> for the foreign package's namespace, which
/// the generated file only has for root-namespace packages (<c>using go;</c>) — a sub-namespace
/// package like encoding/binary never resolved (debug/plan9obj CS1061 ×6). Equality is VALUE
/// equality, matching Go's value-interface comparison semantics.
/// </remarks>
internal class ValueAdapterImplTemplate : TemplateBase
{
    // Template Parameters
    public required string StructName;
    public required string InterfaceName;
    public required string AdapterName;
    public required string AdapterScope;
    public bool ImplementsFormattable;
    public required List<MethodInfo> Methods;

    // The bodies of a local type's own marked methods, which a member calls past the forwarder (MarkedMethodBodies).
    public Dictionary<string, string> MarkedValueBodies = [];

    // A GENERIC delegate's adapter is ONE generic class over the delegate's open type parameters (go.uber.org/zap's
    // `anyFieldCᴠAny_c<T>` wrapping `anyFieldC<T>`), NOT a class per instantiation, as the pointer adapter of a generic
    // struct is (AdapterImplTemplate). TypeParameters is the `<T>` list appended to the class NAME (the ctor keeps the
    // bare AdapterName); ConstraintClause repeats the delegate's own constraints so the wrapped field satisfies them
    // (CS0314). Both are empty for a non-generic adapter.
    public string TypeParameters = "";
    public string ConstraintClause = "";

    // `<T>` as an open generic's `<>`, `<K, V>` as `<,>`: the adapter's own definition, for typeof.
    private string OpenTypeParameters => TypeParameters.Length == 0 ? "" : $"<{new string(',', TypeParameters.Split(',').Length - 1)}>";

    /// <summary>
    /// Members the wrapped struct satisfies by PROMOTION through an embedded interface FIELD rather
    /// than by a method of its own, mapped to that field's name.
    /// </summary>
    /// <remarks>
    /// net/http's <c>type nothingWrittenError struct { error }</c> is the shape: its only declared
    /// method is <c>Unwrap</c>, and <c>Error()</c> lives on the embedded <c>error</c> VALUE. Composed
    /// as an extension call on the copy (<c>http_package.Error(m_value)</c>) it bound whatever
    /// one-argument <c>Error</c> the package happened to declare — <c>http2ConnectionError</c>'s —
    /// and reported CS1503 against a type the source never mentions. Forward through the field.
    /// </remarks>
    public Dictionary<string, string>? PromotedFieldForwards;

    /// <summary>
    /// The simple names of the methods no static form takes the wrapped struct for, called through the interface
    /// that declares each, which the struct implements.
    /// </summary>
    public HashSet<string>? InterfaceForwards;

    /// <summary>
    /// The class that holds each method the wrapped type does not keep in the class it nests in, by the method's
    /// simple name: the type's method holder, or its promoted-method class (GoMethodHosts.HostOf).
    /// </summary>
    /// <remarks>
    /// The converter declares a type's methods in the type's holder, beside the package class, so the
    /// container-qualified call names that class: the package class holds no such method (CS0117), or holds a
    /// function of the name with other parameters (CS1501).
    /// </remarks>
    public Dictionary<string, string>? MethodClasses;

    /// <summary>
    /// The simple names of the methods whose static form takes the wrapped struct BY REF.
    /// </summary>
    /// <remarks>
    /// A method promoted through a POINTER embed is in the struct's VALUE method set, and its forwarder is
    /// <c>[GoCopyBound] this ref T</c>: lib's <c>Outer{base; *obj}</c> promoting <c>(*obj).IncO</c>. The wrapped copy
    /// is a readonly field, which cannot be passed <c>ref</c> (CS1620), so the call goes through a local copy of it.
    /// That is Go's own semantics: a value interface calls the method on a copy, the copy carries the same pointer,
    /// and the write lands beyond it, where the original's and every other copy's reads see it.
    /// </remarks>
    public HashSet<string>? ByRefReceivers;

    /// <summary>
    /// The simple names of the methods a struct of THIS assembly promotes from an embedded struct.
    /// </summary>
    /// <remarks>
    /// Their forwarders are extension methods TypeGenerator writes in the same pass, so no symbol names the class that
    /// holds them, and the package class holds only the embedded type's own method (CS1503). They are in the package's
    /// own namespace, so the call takes the instance form, on a local copy: one promoted through a pointer embed is
    /// declared on a <c>ref</c> receiver (see <see cref="ByRefReceivers"/>).
    /// </remarks>
    public HashSet<string>? LocalPromotions;

    public override string TemplateBody =>
        $$"""
             /// <summary>
             /// Value-sourced '{{GetSimpleName(InterfaceName)}}' implementation adapter for the foreign
             /// '{{StructName}}' — wraps a COPY, exactly as Go's interface holds a value.
             /// </summary>
             [{{NonUserCodeAttribute}}, {{HiddenAttribute}}]
             {{AdapterScope}} sealed class {{AdapterName}}{{TypeParameters}} : {{InterfaceName}}, IValueAdapter{{ConstraintClause}}
             {
                 private readonly {{StructName}} m_value;

                 // The dependency registers this adapter for trimming (golib's GoTypeRegistry) whenever it is constructed.
                 {{string.Format(AdapterRegistration, AdapterName + OpenTypeParameters)}}
                 public {{AdapterName}}({{StructName}} value) => m_value = value;

                 // The Go DYNAMIC TYPE of this interface value is the wrapped struct, never this
                 // class: the golib runtime unwraps here for `==`, type asserts, type switches and
                 // %T. Implemented EXPLICITLY so it can never collide with a forwarded Go method
                 // named Value (a promoted adapter binds its members by bare name).
                 object? IValueAdapter.Value => m_value;

                 {{MethodsImplementation}}

                 // Go value-interface equality compares the held values.
                 public override bool Equals(object? obj) => obj switch
                 {
                     {{AdapterName}}{{TypeParameters}} adapter => m_value.Equals(adapter.m_value),
                     {{StructName}} value => m_value.Equals(value),
                     _ => false
                 };

                 public override int GetHashCode() => m_value.GetHashCode();

                 public override string? ToString() => m_value.ToString();{{FormattableImplementation}}
             }
         """;

    // The interface may inherit System.IFormattable (the hand-finished io stub's Reader);
    // its member cannot forward through the copy uncast — implement directly.
    private string FormattableImplementation =>
        ImplementsFormattable
            ? "\r\n\r\n        string global::System.IFormattable.ToString(string? format, global::System.IFormatProvider? formatProvider) => m_value.ToString() ?? \"\";"
            : string.Empty;

    // The static class containing the wrapped struct's extension methods — the struct's own
    // container (converted Go methods are extensions on the package class the struct nests in).
    // Empty when StructName has no qualifier; forwarding then falls back to instance form.
    private string ExtensionContainer
    {
        get
        {
            // Derive from the OPEN name — a dot inside generic type arguments is not a
            // container separator.
            string baseName = StructName;
            int genericStart = baseName.IndexOf('<');

            if (genericStart > 0)
                baseName = baseName.Substring(0, genericStart);

            int lastDot = baseName.LastIndexOf('.');
            return lastDot > 0 ? baseName.Substring(0, lastDot) : string.Empty;
        }
    }

    private string MethodsImplementation
    {
        get
        {
            StringBuilder result = new();
            string container = ExtensionContainer;

            foreach (MethodInfo method in Methods)
            {
                string simpleMethodName = GetSimpleName(method.Name);

                // Implemented under the interface's name, forwarded under the EMITTED one — see
                // MethodInfo.ForwardName. Inert unless the collision pass renamed the implementation.
                string forwardName = method.ForwardMemberName(simpleMethodName);

                if (result.Length > 0)
                    result.Append("\r\n\r\n        ");

                if (method.ForeignPromotion is { } promotion)
                {
                    result.Append($"{method.ReturnType} {method.GetSignature()} => {promotion.Text("m_value", isBox: false, open: TypeParameters.Length > 0, method.CallParameters)};");
                    continue;
                }

                // Promoted through an embedded interface FIELD — the member is on the field's
                // interface value, not on the struct, so no extension form can reach it. Ahead of the
                // inaccessible-marker stub below: the field's member is public in C# and dispatches to the
                // dynamic value's own method, the one Go calls, even when the interface's member is internal.
                // An EMPTY field is one this assembly cannot reach (an unexported embed of another package): the forward
                // names the struct's own public promoted member instead, which its assembly declares.
                if (PromotedFieldForwards is not null && PromotedFieldForwards.TryGetValue(simpleMethodName, out string? promotedField))
                {
                    string promotedTarget = promotedField.Length > 0 ? $"m_value.{promotedField}" : "m_value";
                    result.Append($"{method.ReturnType} {method.GetSignature()} => {promotedTarget}.{forwardName}{method.GetGenericSignature()}({method.CallParameters});");
                    continue;
                }

                // A cross-assembly unexported interface marker (Go's package-sealing exprNode()/tree()
                // etc.) has no accessible implementation to forward to (CS1061) and is never callable
                // from outside its package — satisfy the required member with a no-op / default stub.
                if (method.IsInaccessibleMarker && method.ForwardTargetReachable != true)
                {
                    result.Append($"{method.ReturnType} {method.GetSignature()}{(method.ReturnType == "void" ? " { }" : " => default!;")}");
                    continue;
                }

                if (LocalPromotions is not null && LocalPromotions.Contains(simpleMethodName))
                {
                    result.Append($"{method.ReturnType} {method.GetSignature()}\r\n        {{\r\n            var copy‿ = m_value;\r\n            {(method.ReturnType == "void" ? "" : "return ")}copy‿.{forwardName}{method.GetGenericSignature()}({method.CallParameters});\r\n        }}");
                    continue;
                }

                if (MarkedValueBodies.TryGetValue(forwardName, out string? markedBody))
                {
                    string bodyArguments = string.IsNullOrEmpty(method.CallParameters) ? "m_value" : $"m_value, {method.CallParameters}";
                    result.Append($"{method.ReturnType} {method.GetSignature()} => {markedBody}({bodyArguments});");
                    continue;
                }

                if (InterfaceForwards is not null && InterfaceForwards.Contains(simpleMethodName))
                {
                    int memberDot = method.Name.LastIndexOf('.');
                    result.Append($"{method.ReturnType} {method.GetSignature()} => (({method.Name.Substring(0, memberDot)})m_value).{method.Name.Substring(memberDot + 1)}{method.GetGenericSignature()}({method.CallParameters});");
                    continue;
                }

                string methodContainer = MethodClasses is not null && MethodClasses.TryGetValue(simpleMethodName, out string? methodClass) ? methodClass : container;

                if (methodContainer.Length > 0)
                {
                    string callParameters = method.CallParameters;
                    bool byRef = ByRefReceivers is not null && ByRefReceivers.Contains(simpleMethodName);
                    string receiver = byRef ? "ref copy‿" : "m_value";
                    string forwardedParameters = callParameters.Length > 0 ? $"{receiver}, {callParameters}" : receiver;
                    string call = $"{methodContainer}.{forwardName}{method.GetGenericSignature()}({forwardedParameters});";

                    if (byRef)
                        result.Append($"{method.ReturnType} {method.GetSignature()}\r\n        {{\r\n            var copy‿ = m_value;\r\n            {(method.ReturnType == "void" ? "" : "return ")}{call}\r\n        }}");
                    else
                        result.Append($"{method.ReturnType} {method.GetSignature()} => {call}");
                }
                else
                {
                    result.Append($"{method.ReturnType} {method.GetSignature()} => m_value.{forwardName}{method.GetGenericSignature()}({method.CallParameters});");
                }
            }

            return result.ToString();
        }
    }
}
