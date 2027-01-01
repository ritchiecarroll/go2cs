// ConstraintProxyImplTemplate.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using static go2cs.Common;
using static go2cs.Symbols;

namespace go2cs.Templates.InterfaceImpl;

/// <summary>
/// Generates the SELF-REFERENTIAL constraint proxy for a
/// <c>GoImplement&lt;TElement, TInterface&gt;(ConstraintProxy = true)</c> attribute.
/// </summary>
/// <remarks>
/// Go's <c>nistCurve[Point nistPoint[Point]]</c> instantiated with a pointer type
/// (<c>nistCurve[*P224Point]</c>) needs a C# type argument that NOMINALLY implements
/// <c>nistPoint&lt;itself&gt;</c>. The golib box <c>ж&lt;P224Point&gt;</c> can't (it's a sealed
/// golib type in another assembly, and Go's structural satisfaction has no C# nominal analog), so
/// this proxy wraps the box and implements the constraint interface over ITSELF. Implicit
/// <c>ж&lt;P224Point&gt;</c>↔proxy conversions marshal every self-typed (<c>T</c>) parameter and
/// result automatically, so each interface method just forwards to the box's extension method.
/// The proxy is substituted for the type argument at the constrained instantiation; a value
/// (<c>ж&lt;P224Point&gt;</c>) flowing into a <c>Point</c>-typed position converts implicitly.
/// </remarks>
internal class ConstraintProxyImplTemplate : TemplateBase
{
    // Template Parameters
    public required string ProxyName;       // e.g. "P224PointжnistPoint"
    public string TypeParameters = "";      // e.g. "<T>", a generic element's own parameters
    public string OpenTypeParameters = "";  // e.g. "<>", the same list as a typeof names it
    public string TypeConstraints = "";     // e.g. " where T : …", the element's own constraints
    public required string InterfaceRef;    // e.g. "global::go.crypto.elliptic_package.nistPoint<P224PointжnistPoint>"
    public required string ElementName;     // e.g. "global::go.crypto.@internal.nistec_package.P224Point"
    public required string AdapterScope;
    public required string MethodsImplementation;

    public override string TemplateBody =>
        $$"""
             /// <summary>
             /// Constraint proxy: '{{ElementName}}' satisfies its method-set constraint interface by
             /// wrapping the box 'ж&lt;{{ElementName}}&gt;' and implementing the interface (a generic one over
             /// ITSELF), so it can serve as a constrained generic type argument.
             /// </summary>
             [global::System.Diagnostics.DebuggerNonUserCode, {{HiddenAttribute}}]
             {{AdapterScope}} sealed class {{ProxyName}}{{TypeParameters}} : {{InterfaceRef}}, IжAdapter{{TypeConstraints}}
             {
                 private readonly ж<{{ElementName}}> m_box;

                 // The dependency registers this proxy for trimming (golib's GoTypeRegistry) whenever it is constructed.
                 {{string.Format(AdapterRegistration, ProxyName + OpenTypeParameters)}}
                 // A nil pointer is held as its canonical typed nil, as AdapterImplTemplate holds it, so the
                 // proxy keeps the dynamic type *T: asserted to an interface the constraint does not name
                 // (`any(v).(namer)`) it re-derives from the box, where a null box read as Go's nil interface.
                 public {{ProxyName}}(ж<{{ElementName}}> box) => m_box = box ?? ж<{{ElementName}}>.NilBox;

                 public object? Box => m_box;

                 // Implicit conversions marshal every self-typed (T) boundary automatically: a box
                 // flows INTO the proxy at the constrained instantiation, and the forwarders below
                 // unwrap T-typed arguments to the box and rewrap T-typed results back to the proxy.
                 public static implicit operator {{ProxyName}}{{TypeParameters}}(ж<{{ElementName}}> box) => new {{ProxyName}}{{TypeParameters}}(box);

                 // A NULL proxy is Go's zero value of the type parameter (`var zero O`, default(proxy)): a nil pointer.
                 public static implicit operator ж<{{ElementName}}>({{ProxyName}}{{TypeParameters}} proxy) => proxy is null ? null! : proxy.m_box;

                 {{MethodsImplementation}}

                 // Go pointer-interface equality is pointer identity: proxies over the same box compare equal.
                 public override bool Equals(object? obj) => obj switch
                 {
                     IжAdapter adapter => object.Equals(m_box, adapter.Box),
                     ж<{{ElementName}}> box => object.Equals(m_box, box),
                     _ => ReferenceEquals(obj, this)
                 };

                 public override int GetHashCode() => m_box?.GetHashCode() ?? 0;

                 public override string? ToString() => m_box?.ToString();
             }

             // Registers the proxy for trimming (golib's GoTypeRegistry): `v.(T)` in a generic function builds one through its
             // constructor, and only the type argument may name the class. Nothing executes.
             [global::System.Runtime.CompilerServices.ModuleInitializer]
             [global::System.Diagnostics.CodeAnalysis.DynamicDependency(global::System.Diagnostics.CodeAnalysis.DynamicallyAccessedMemberTypes.PublicConstructors, typeof({{ProxyName}}{{OpenTypeParameters}}))]
             internal static void {{TempVarMarker}}Register{{ProxyName}}() { }
         """;
}
