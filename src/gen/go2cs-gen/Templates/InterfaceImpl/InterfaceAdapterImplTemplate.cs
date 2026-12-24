// InterfaceAdapterImplTemplate.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.Text;
using static go2cs.Common;

namespace go2cs.Templates.InterfaceImpl;

/// <summary>
/// Generates an interface-sourced implementation adapter for a
/// <c>GoImplement&lt;TSourceInterface, TTargetInterface&gt;</c> attribute.
/// </summary>
/// <remarks>
/// Go interface assignability is structural, so an interface value whose method set is a superset
/// of another interface can flow into the smaller interface even when the declarations live in
/// different packages. C# only permits nominal interface conversion, so this adapter wraps the
/// source interface value and forwards the target interface methods to it.
/// <para>
/// The converter emits a conversion site as <c>SᴠT.ᐧFrom(x)</c>, never <c>new SᴠT(x)</c>: <c>ᐧFrom</c> keeps a nil
/// interface nil and hands back a level of the value's adapter chain that already is the target, which is how
/// converting back to the source interface finds the original value (golib <c>builtin.AdaptInterface</c>). Its
/// lambda is <c>static</c>, so the compiler caches the delegate once per adapter type: no allocation per call.
/// </para>
/// </remarks>
internal class InterfaceAdapterImplTemplate : TemplateBase
{
    // Template Parameters
    public required string SourceInterfaceName;
    public required string InterfaceName;
    public required string AdapterName;
    public required string AdapterScope;
    public bool ImplementsFormattable;
    public required List<MethodInfo> Methods;

    // An interface source recorded by its DEFINITION (the converter's open generic-source pair) takes ONE adapter over
    // the source's type parameters: TypeParameters is the `<T>` list appended to the class NAME (the ctor keeps the bare
    // AdapterName) and ConstraintClause repeats the source's own constraints, as ValueAdapterImplTemplate does for a
    // generic delegate. Both are empty for every other source.
    public string TypeParameters = "";
    public string ConstraintClause = "";

    public override string TemplateBody =>
        $$"""
             /// <summary>
             /// Interface-sourced '{{GetSimpleName(InterfaceName)}}' implementation adapter for '{{SourceInterfaceName}}'.
             /// </summary>
             [{{NonUserCodeAttribute}}, {{HiddenAttribute}}]
             {{AdapterScope}} sealed class {{AdapterName}}{{TypeParameters}} : {{InterfaceName}}, IInterfaceAdapter{{ConstraintClause}}
             {
                 private readonly {{SourceInterfaceName}} m_value;

                 public {{AdapterName}}({{SourceInterfaceName}} value) => m_value = value;

                 public static {{InterfaceName}}? ᐧFrom({{SourceInterfaceName}}? value) => global::go.builtin.AdaptInterface<{{SourceInterfaceName}}, {{InterfaceName}}>(value, static source => new {{AdapterName}}{{TypeParameters}}(source));

                 public object? Value => m_value;

                 {{MethodsImplementation}}

                 public override bool Equals(object? obj) => obj switch
                 {
                     IInterfaceAdapter adapter => object.Equals(m_value, adapter.Value),
                     _ => object.Equals(m_value, obj)
                 };

                 public override int GetHashCode() => m_value?.GetHashCode() ?? 0;

                 public override string? ToString() => m_value?.ToString();{{FormattableImplementation}}
             }
         """;

    private string FormattableImplementation =>
        ImplementsFormattable
            ? "\r\n\r\n        string global::System.IFormattable.ToString(string? format, global::System.IFormatProvider? formatProvider) => m_value?.ToString() ?? \"\";"
            : string.Empty;

    private string MethodsImplementation
    {
        get
        {
            StringBuilder result = new();

            foreach (MethodInfo method in Methods)
            {
                string simpleMethodName = GetSimpleName(method.Name);

                if (result.Length > 0)
                    result.Append("\r\n\r\n        ");

                // The wrapped interface has the method, and dispatches to the value's: the one Go calls.
                if (method.ForeignPromotion is { } held)
                {
                    result.Append($"{method.ReturnType} {method.GetSignature()} => {held.Text("m_value", isBox: false, open: false, method.CallParameters)};");
                    continue;
                }

                if (method.IsInaccessibleMarker && method.ForwardTargetReachable != true)
                {
                    result.Append($"{method.ReturnType} {method.GetSignature()}{(method.ReturnType == "void" ? " { }" : " => default!;")}");
                    continue;
                }

                result.Append($"{method.ReturnType} {method.GetSignature()} => m_value.{simpleMethodName}{method.GetGenericSignature()}({method.CallParameters});");
            }

            return result.ToString();
        }
    }
}