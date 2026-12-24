// ImplicitConvTemplate.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Linq;
using static go2cs.Common;
using static go2cs.Symbols;

namespace go2cs.Templates.ImplicitConv;

internal class ImplicitConvTemplate : TemplateBase
{
    // Template Parameters
    public required string SourceTypeName;
    public required string TargetTypeName;
    public required bool Inverted;
    public required bool Indirect;
    public required string? ValueType;
    public required List<(string typeName, string memberName)> StructMembers;

    // Optional overrides for the cross-package numeric inverse case: the source named-numeric type is
    // FOREIGN (declared in another assembly, e.g. `nameOff` aliasing `abi.NameOff`), so it can neither
    // host the operator here (the default `partial struct {SourceTypeName}` would be a phantom local
    // type → CS1729) nor be reached by a direct `ulong`→foreign-named cast (no cross-assembly route →
    // CS0030). When set, the operator is hosted in the LOCAL type and constructs the foreign type
    // through its underlying basic. Null preserves the default behavior byte-for-byte.
    public string? HostTypeNameOverride = null;
    public string? LHTypeNameOverride = null;
    public string? RHTypeNameOverride = null;
    public string? ConvExprOverride = null;

    // The definitions a DEFINED type over a struct is built through, outermost first, when the constructed
    // type is such a wrapper: `type Q pair[int]` constructs as `new Q(new pair<nint>(…))`, and a wrapper over
    // another wrapper adds a level per definition. The wrapper declares no fields of its own, so its members
    // are read from the struct at the end of the chain and that struct is the one built from them. Empty for a
    // struct declared with its own fields.
    public IReadOnlyList<string> ConstructionChain = [];

    // Reads the operand's storage as the result (golib's structcast) instead of building the result from the fields:
    // for a type whose fields this assembly cannot name or set.
    public bool StructCast = false;

    // The name of the static FUNCTION that stands in for the operator when both types are declared in
    // referenced assemblies, where no operator can be declared: `libꓸPitch` for a conversion to `lib.Pitch`.
    // Null writes the operator.
    public string? FunctionName = null;

    public override string TemplateBody => FunctionName is null ?
        $$"""
             partial struct {{HostTypeName}}
             {
                 public static implicit operator {{LHTypeName}}({{RHTypeName}} src) => {{ConvExprValue}};
             }    
         """ :
        $$"""
             internal static {{LHTypeName}} {{FunctionName}}({{RHTypeName}} src) => {{ConvExprValue}};
         """;

    private string HostTypeName => HostTypeNameOverride ?? SourceTypeName;

    // The operand names are type REFERENCES (the host is the declaration), so they are rooted: the generator names a
    // named-numeric target by its plain display string (`go.go.example.org.app_package.Other` under a module path
    // that starts `go.`), which inside a `go.*` namespace binds under `go.go` (CS0234). GlobalQualify is idempotent
    // and leaves a simple name as it is.
    public string LHTypeName => GlobalQualify(LHTypeNameOverride ?? (Inverted ? SourceTypeName : TargetTypeName));

    public string RHTypeName => GlobalQualify(RHTypeNameOverride ?? (Inverted ? TargetTypeName : SourceTypeName));

    private string ConvExprValue => ConvExprOverride ?? ConvExpr;

    // The operator never returns a box: ImplicitConvGenerator refuses a record whose operator would return
    // one from a value (GO2CS0008), since it could only box a copy, and a box parameter has no struct source.
    private string ConvExpr
    {
        get
        {
            if (StructCast)
                return $"global::go.builtin.structcast<{RHTypeName}, {LHTypeName}>(src)";

            if (ConstructionChain.Count == 0)
                return $"new {LHTypeName}({ParamList})";

            string built = $"new {ConstructionChain[^1]}({ParamList})";

            for (int i = ConstructionChain.Count - 2; i >= 0; i--)
                built = $"new {ConstructionChain[i]}({built})";

            return $"new {LHTypeName}({built})";
        }
    }

    private string ParamList => string.IsNullOrWhiteSpace(ValueType) ? 
        string.Join(", ", StructMembers.Select(GetParamExpr)) : 
        $"({ValueType})src.{WrapperValueMember(RHTypeName)}";

    private string GetParamExpr((string, string) member)
    {
        (string typeName, string memberName) = member;
        return Indirect && PointerExpr.IsMatch(typeName) ? $"src.{memberName}?.Value ?? default!" : $"src.{memberName}";
    }
}
