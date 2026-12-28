// MethodDeclarationSyntaxExtensions.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Collections.Immutable;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.CSharp.Syntax;
using static go2cs.Common;
using static go2cs.Templates.TemplateBase;
using static go2cs.Symbols;

namespace go2cs;

public record MethodInfo
{
    public required string Name { get; init; }

    // The method's [GoName] stamp (Common.GetGoNameStamp): its Go name where that starts with the Δ rename marker,
    // else null. A forwarder minted for the method carries the same stamp, and Go-name comparisons read it.
    public string? GoName { get; init; }

    // The method's Go name as golib projects it: the stamp, else the emitted name with one leading Δ removed.
    public string ProjectedGoName => GoName ?? (Name.StartsWith(ShadowVarMarker, System.StringComparison.Ordinal) && Name.Length > ShadowVarMarker.Length ? Name[ShadowVarMarker.Length..] : Name);

    public required string ReturnType { get; init; }

    public required (string type, string name)[] Parameters { get; init; }

    public required string GenericTypes { get; init; }

    public required Dictionary<string, string[]> TypeConstraints { get; init; }

    public bool IsRefRecv { get; init; }

    // How many embeds below its receiver type Go reaches the method, from a [GoPromoted(Depth = N)] mark: the converter
    // writes one on each Go method set entry of a defined type over a struct (`type D Gn[int]`, whose Decode Gn promotes
    // from X: Depth 1). 0 for a method the type declares and for a forwarder that does not say. A walk that ranks
    // promotions by depth reads the entry there, not as a method the type declares (EntryDepthOf).
    public int EntryDepth { get; init; }

    // Whether the converter wrote this method for one of another package's interface, embedded further down
    // ([GoPromotedFrom(typeof(Iface))]): the method Go tells apart from this package's own of its name.
    public bool IsPromotedFromInterface { get; init; }

    // Whether Go reads the frame of the method's caller through it (NoInliningPartials.KeepsCallerFrame). A forwarder
    // minted for it is the caller .NET sees, so it takes the marks on, or the Go function above it is inlined and log's
    // Lshortfile names the wrong line.
    public bool KeepsCallerFrame { get; init; }

    // How far below the enclosing struct Go reaches a method the struct promotes from another package: the embed's depth
    // plus the method's own EntryDepth. The cross-package forwarder writes it in its [GoPromoted(Depth = N)] mark.
    public int GoDepth { get; init; }

    // Each parameter's by-ref modifier as source spells it ("ref ", "out ", "in " or ""), parallel to Parameters, so a
    // forwarder that passes the parameters on keeps them by reference (RecvGenerator's box overload of a `this ref`
    // method with another `ref` parameter was CS1620). Filled by the syntax harvest; empty where a builder leaves it.
    public string[] ParameterRefKinds { get; init; } = [];

    // True when the return type is a PUBLIC C# type transitively (see IsEffectivelyPublicType). The
    // name-based GetScope heuristic reads every Go-lowercase-named type as unexported, but golib
    // builtins (@string, error, bool, nint, slice<T>, …) are PUBLIC C# types despite their lowercase
    // names. A promoted forwarder returning such a type was wrongly downgraded to `internal` and so
    // was invisible cross-assembly (testing.T.Name → @string → CS1929 in x/net/nettest). This lets the
    // promotion machinery keep such a forwarder public where the return type is genuinely accessible.
    // Defaults false so any MethodInfo built without semantic type info falls back to the heuristic.
    public bool ReturnTypeIsPublic { get; init; }

    // The parameter-side twin of ReturnTypeIsPublic — true when every parameter EXCEPT the receiver
    // is a PUBLIC C# type transitively. The receiver slot (Parameters[0] of the extension-shaped
    // symbols Go methods compile to) is excluded by the harvest: its type is the embed itself, which
    // for an unexported embed is internal by design and says nothing about the promoted signature.
    // Both harvest paths — the syntax-tree walk and GetMetadataPromotedMethods' referenced-assembly
    // symbols — route through the symbol-based GetMethodInfo, so both compute this for real.
    public bool ParametersArePublic { get; init; }

    // The two flags above, read as they will stand once go2cs-gen has written its own part of each Go type. The
    // converter states a type's accessibility in package_info.cs, and such a type reads as declared. A hand-written
    // file may declare a Go type with the GoType attribute and no modifier: its modifier is then in TypeGenerator's
    // part, its symbol reads private while a generator runs, and the two flags above are false for every signature
    // that names it inside a tuple or as a type argument (`(ж<Node>, error)`). These read the type by the rule that
    // part follows (Common.EffectiveScopeIsPublic): a modifier written in source wins, and the Go export case of
    // the name answers for a declaration that carries none. StructTypeTemplate reads them for the forwarder of an
    // EXPORTED promoted method, where Go's rule is that the method's name decides its visibility.
    public bool ReturnTypeIsGoPublic { get; init; }

    public bool ParametersAreGoPublic { get; init; }

    // Set when this is a direct-ж (box-receiver, `this ж<T>`) primary being promoted through a POINTER
    // embed: the promoted forwarder must call it on the embed's BOX hop (`target.<embed>`), not the
    // deref'd value (`target.<embed>.Value`) a value-receiver method uses — the box receiver needs ж<T>.
    public bool IsBoxRecv { get; init; }

    // Set when this is a direct-ж (box-receiver) primary promoted through an UNEXPORTED VALUE embed
    // (`testing.T.common`'s `Errorf`). Unlike a POINTER embed (whose hop `target.<embed>` is already a
    // ж<T>), a VALUE embed hop is a value that cannot bind a ж-receiver, so the converter renders the
    // in-package call as the box-field descent `Ꮡt.of(T.Ꮡ<embed>).M(…)`. That descent uses the embed's
    // `Ꮡ<embed>` box accessor, which is `internal` (matching the unexported embed) and thus invisible
    // cross-assembly (CS0117 — crypto/internal/cryptotest reaching testing.T.common). This flag makes
    // the promoted forwarder emit that descent in a PUBLIC shim, so a foreign package can reach the
    // exported promoted method by the plain `t.M(…)` call.
    public bool IsValueEmbedBoxRecv { get; init; }

    // With IsValueEmbedBoxRecv: the embedded FIELD that holds the type declaring the method, and the depth of
    // that type below the enclosing struct (1 = the direct embed). A shim deeper than one level names the
    // enclosing struct's promoted accessor reference for that field (`Ꮡt.of(T.Ꮡ<field>).M()`): one view of the
    // receiver, where descending through each level's own shim mints one view per level.
    public string? ViaField { get; init; }

    public int PromotedDepth { get; init; }

    // Set on a PROMOTED method when the embed path from the enclosing struct down to the type that
    // declares it crosses a POINTER embed at any depth. It is Go's method-set rule in one bit: a
    // pointer-receiver method reached through a pointer hop belongs to the enclosing type's VALUE
    // method set (the embedded pointer is what it mutates through), and reached through value hops
    // only it belongs to the POINTER set alone. The forwarder emission reads it to decide whether a
    // `this ref` forwarder carries [GoRecv] or [GoCopyBound]; it is a property of the PATH, never of a
    // method name.
    public bool PathHasPointer { get; init; }

    // Set for a cross-assembly UNEXPORTED interface method — Go's package-sealing markers such as
    // ast.Expr's `exprNode()`, ast.Stmt's `stmtNode()`, ast.Decl's `declNode()`, or
    // text/template/parse.Node's `tree()`/`writeTo()`. Its C# implementation is an INTERNAL extension
    // method in the INTERFACE's own assembly (ast's `internal static void exprNode(this ref IndexExpr)`),
    // so an adapter generated in a DIFFERENT assembly (go/internal/typeparams casting go/ast's *IndexExpr
    // to ast.Expr) cannot see it — forwarding `m_box.Value.exprNode()` is CS1061. Go never lets such a
    // method be called from outside its defining package, so the adapter satisfies the still-required
    // (public) interface member with a STUB body instead of forwarding to the inaccessible impl.
    public bool IsInaccessibleMarker { get; init; }

    // With IsInaccessibleMarker: whether this assembly can reach the type that provides the member, the depth-1 embed
    // the forward goes through (or the wrapped type itself for a foreign struct or interface). True where that type is
    // in this assembly or in one that grants it internals access (an internal test assembly's InternalsVisibleTo),
    // false where it is not, null where no single type is known. A stub stands in for the member only where the
    // answer is false: a stub that compiles where a forward exists answers a silent zero value.
    public bool? ForwardTargetReachable { get; init; }

    // The call of a method the type has by promotion from another package under an unexported name, from the converter's
    // GoForeignPromotion record (ForeignPromotions), or null. It is the whole implementation of the member: neither the
    // stub of an inaccessible marker nor a method of that bare name the type declares of its own, which Go keeps apart.
    internal ForeignPromotions.Call? ForeignPromotion { get; init; }

    // Whether the implementing type can have another method of a recorded member's bare name (ForeignPromotions.NameHasRival).
    internal bool NameHasRival { get; init; }

    // True when this method can be forwarded through a REFLECTIVE invoker — every parameter and the
    // return type round-trip through `object`. False for a ref-struct (a Go variadic tail lowers to
    // `params variadic<T>`, a ref struct that cannot be boxed), a by-ref parameter or return, a pointer type, or a
    // generic method. The non-generic object shell is emitted only when every interface method
    // qualifies; the delegate-bound shell, which forwards through a typed delegate, is unaffected.
    // Defaults true so a MethodInfo built without semantic type info keeps the prior behavior.
    public bool IsInvokerForwardable { get; init; } = true;

    // For an interface member that is not invoker-forwardable ONLY because its last parameter is a Go variadic tail
    // (`params variadic<T>`, or a hand-written `params Span<T>`): the delegate type golib's reflect builds for its
    // signature, which is the type a generated method-set arm's bound delegate has (MethodSet.DelegateType). The
    // object shell forwards such a member through that
    // delegate, bound per dynamic value by golib's AdapterBinder, so an interface with a variadic method still gets the
    // shell that needs no MakeGenericType, the one Native AOT can always build. Null otherwise, and when no delegate
    // family declares the signature.
    public string? VariadicDelegate { get; init; }

    // True when this method's signature can be re-declared faithfully from the recorded Parameters:
    // those carry the parameter TYPE only, so a member declared with a ref-kind modifier (`in`/`ref`/
    // `out`) — which no converted Go interface has, but a hand-written base such as the io stub's
    // `Reader.Read(in slice<byte>)` does — would re-declare without it and fail to implement the
    // member (CS0535). An interface with such a member gets no runtime shell rather than a shell that
    // does not compile. Defaults true so a MethodInfo built without semantic info keeps prior behavior.
    public bool IsSignatureRenderable { get; init; } = true;

    // True for a Go POINTER-receiver method, by the rule golib's run-time method-set readers apply
    // (TypeExtensions.IsPointerSetByRefReceiver): a by-ref receiver not marked [GoCopyBound], or any
    // method marked [GoRecv]. Converted code writes neither mark on a declared method (a Go pointer
    // receiver is emitted `this ref T`, a value receiver `this T`); hand-written files keep [GoRecv],
    // and the generated forwarder of a pointer-receiver method promoted through an embedded POINTER
    // is `[GoCopyBound] this ref T`, a VALUE-set method. Read the same way from syntax and from
    // metadata, because a generated forwarder is declared in one assembly and harvested from
    // METADATA in the next.
    public bool IsGoRecv { get; init; }

    // Set on a PROMOTED method harvested through an embed of ANOTHER Go package at some hop of its
    // path. Its forwarder goes to the struct's sibling `{pkg}ᴛ{Struct}ᴛxpkg` class, never into the
    // package class, and is minted only when its name is unique across the struct's whole tree.
    public bool IsCrossPackage { get; init; }

    // The namespace of the class that declares a method harvested from METADATA (`go.os` for os/exec's
    // ExitError.Error), or null. A cross-package forwarder calls it in extension form, which binds only where that
    // class's namespace is in scope.
    public string? HostNamespace { get; init; }

    // The name a FORWARDING call must spell on the receiver, when that differs from the interface
    // member's own name. The member being IMPLEMENTED always carries the interface's name — an
    // explicit implementation of `Stringer.String` is spelled `String` and may never be renamed —
    // but the implementation it forwards TO carries whatever name the converter emitted for it, and
    // a `-tests` whitebox compilation Δ-renames a test-file method declarator whose bare name would
    // hijack a same-named member the file carries via `using static` (flag_test.go's five
    // `flag.Value` types each declare `String`/`Set`, colliding with the production `flag` package
    // the test variant dot-imports, so all ten emit as `ΔString`/`ΔSet`). Resolved against the
    // methods the struct actually DECLARES — exact name first, the Δ-projection only as a second
    // pass — which is the same two-pass rule golib's shell binder and method-set probe already
    // apply, so the compile-time adapter, the binder and the structural probe cannot disagree about
    // one name (see TypeExtensions.GoMethodNameMatches). Null whenever the emitted name IS the
    // interface member's name, which is every member the collision pass left alone.
    public string? ForwardName { get; init; }

    // The name to spell on the receiver of a forwarding call: the emitted name when the
    // implementation was collision-renamed, otherwise the interface member's own simple name.
    public string ForwardMemberName(string simpleMethodName) => ForwardName ?? simpleMethodName;

    public bool IsGeneric => GenericTypes.Length > 0;

    public string CallParameters => GetCallParameters(true);
    
    // A recorded parameter may carry its DEFAULT in the name slot (the declaration emit is
    // `{type} {name}` and a default has no other legal position), so every CALL emit strips it:
    // passing `method = ""` as an argument is a syntax error.
    public static string ParameterIdentifier(string name)
    {
        int assign = name.IndexOf(" = ", System.StringComparison.Ordinal);
        return assign < 0 ? name : name.Substring(0, assign);
    }

    public string GetCallParameters(bool allowDiscarded)
    {
        return string.Join(", ", Parameters.Select((param, index) =>
        {
            string name = ParameterIdentifier(param.name);

            if (name == "_")
                return allowDiscarded ? "_" : $"p{TempVarMarker}{index}";

            return name;
        }));
    }

    public string TypedParameters => GetTypedParameters(true);

    // Set for an interface member whose last parameter is a Go variadic (`params variadic<T>`). Parameters holds its bare
    // type, which is what an explicit implementation declares; a forwarder that Go code calls by name asks for the
    // `params` form (callable: true), so a call can list the elements or leave them out.
    public bool IsVariadic { get; init; }

    public string GetTypedParameters(bool allowDiscarded, bool callable = false)
    {
        if (callable && IsVariadic && Parameters.Length > 0)
        {
            (string type, string name)[] parameters = [.. Parameters];
            parameters[^1] = ($"params {parameters[^1].type}", parameters[^1].name);
            return (this with { Parameters = parameters }).GetTypedParameters(allowDiscarded);
        }

        return string.Join(", ", Parameters.Select((param, index) =>
        {
            if (ParameterIdentifier(param.name) == "_")
                return allowDiscarded ? $"{param.type} _" : $"{param.type} p{TempVarMarker}{index}";
            
            return $"{param.type} {param.name}";
        }));
    }

    public string GetSignature(bool allowDiscarded = true, bool callable = false)
    {
        // The method name is emitted here as its own declaration-identifier token, so a Go
        // "sealing" method whose name is a C# reserved keyword — testing.TB.private(), the
        // ast.Node markers, encoding/gob's string() — must be `@`-escaped. Names read from
        // Roslyn (IMethodSymbol.Name) arrive UNescaped, so an inherited `private()` pulled in
        // through AllInterfaces would otherwise emit `void private()` (CS1520), corrupting the
        // enclosing class body. EscapeCsKeyword is a no-op for non-keywords and for names that
        // are already escaped or qualified, so this is safe for every caller.
        return $"{EscapeCsKeyword(Name)}{GetGenericSignature()}({GetTypedParameters(allowDiscarded, callable)}){GetWhereConstraints()}";
    }

    public string GetGenericSignature()
    {
        return IsGeneric ? $"<{GenericTypes}>" : "";
    }

    public string GetWhereConstraints()
    {
        if (!IsGeneric || TypeConstraints.Count == 0)
            return string.Empty;

        List<string> constraints = [];

        foreach (KeyValuePair<string, string[]> kvp in TypeConstraints)
        {
            string typeParam = kvp.Key;
            string[] typeConstraints = kvp.Value;

            // Every producer spells a constraint with the symbol's plain display string, which roots a converted
            // type at `go.`. Under a module path that starts `go.` (go.uber.org) the namespace `go.go` exists, and a
            // bare `go.X` inside any `go.*` namespace binds to `go.go.X` (CS0234). GlobalQualify roots it as every
            // other type spelling in a generated signature is; it is idempotent, and a keyword constraint is untouched.
            if (typeConstraints.Length > 0)
                constraints.Add($"where {typeParam} : {string.Join(", ", typeConstraints.Select(GlobalQualify))}");
        }

        return $"\r\n{TypeElemIndent}{string.Join("\r\n        ", constraints)}";
    }

    public bool IsSameSignature(IMethodSymbol methodSymbol)
    {
        // Compare method names
        if (Name != methodSymbol.Name)
            return false;

        // Compare return types - convert ITypeSymbol to string representation
        string returnTypeString = GlobalQualify(methodSymbol.ReturnType.ToDisplayString());

        if (ReturnType != returnTypeString)
            return false;

        // Compare parameter counts
        if (Parameters.Length != methodSymbol.Parameters.Length)
            return false;

        // Compare parameter types
        for (int i = 0; i < Parameters.Length; i++)
        {
            string paramType = GlobalQualify(methodSymbol.Parameters[i].Type.ToDisplayString());

            if (Parameters[i].type != paramType)
                return false;
        }

        // Compare generic type parameters count
        int genericTypesCount = methodSymbol.TypeParameters.Length;

        string[] genericTypes = string.IsNullOrEmpty(GenericTypes) ?
            [] : GenericTypes.Split(',').Select(type => type.Trim()).ToArray();

        return genericTypes.Length == genericTypesCount;
    }
}

public static class MethodSyntaxExtensions
{
    // True when a type is a PUBLIC C# type transitively — the type itself and every type argument /
    // tuple element / array-or-pointer element is public (or a use-site-bound type parameter, or a
    // builtin special type). golib builtins (@string, error, bool, nint, slice<T>, …) are PUBLIC
    // despite their Go-lowercase names, which the name-based GetScope heuristic misreads as
    // unexported. Used to keep a promoted forwarder returning such a type PUBLIC (visible
    // cross-assembly) rather than wrongly downgrading it to internal (testing.T.Name → CS1929).
    //
    // With goScope, a type that carries no accessibility of its own is read as go2cs-gen will declare it: public
    // when its Go name is exported (Common.EffectiveScopeIsPublic, the rule every sibling generator shares). That is
    // a hand-written Go type declared with the GoType attribute and no modifier, whose modifier is in TypeGenerator's
    // part and so in no symbol a generator can read. Without goScope such a type reads private, as it is declared.
    internal static bool IsEffectivelyPublicType(ITypeSymbol? type, bool goScope = false)
    {
        switch (type)
        {
            case null:
                return false;
            case ITypeParameterSymbol:
                return true;                            // accessibility is bound at the use site
            case IArrayTypeSymbol array:
                return IsEffectivelyPublicType(array.ElementType, goScope);
            case IPointerTypeSymbol pointer:
                return IsEffectivelyPublicType(pointer.PointedAtType, goScope);
        }

        // A builtin special type (int, string primitive, void, …) is always public.
        if (type.SpecialType != SpecialType.None)
            return true;

        // A public type must not be nested inside a less-accessible one.
        for (ITypeSymbol? enclosing = type; enclosing is not null; enclosing = enclosing.ContainingType)
        {
            if (enclosing.DeclaredAccessibility is Accessibility.Public or Accessibility.NotApplicable)
                continue;

            if (goScope && ReferenceEquals(enclosing, type) && Common.EffectiveScopeIsPublic(type, Common.GetSimpleName(type.Name, dropCollisionPrefix: true)))
                continue;

            return false;
        }

        if (type is INamedTypeSymbol named)
        {
            // A ValueTuple's own accessibility is public even when an element is internal, so a Go
            // multi-return forwarder must check each element (CS0051 fires on the least-accessible one).
            if (named.IsTupleType)
                return named.TupleElements.All(element => IsEffectivelyPublicType(element.Type, goScope));

            return named.TypeArguments.All(argument => IsEffectivelyPublicType(argument, goScope));
        }

        return true;
    }

    // Renders a SYMBOL's parameter list into MethodInfo's (type, name) tuples.
    //
    // Parameter NAMES read from a symbol arrive UNescaped — unlike the syntax path below, whose
    // ParameterSyntax.Identifier.Text preserves the converter's own `@`. A Go parameter named with
    // a C# reserved keyword (sync.Map's `CompareAndSwap(key, old, new any)`, which the converter
    // emits as `any @new`) must therefore be escaped HERE: every consumer of these tuples renders
    // the name straight into a declaration or a call argument, where a bare `new` is a parse error
    // that surfaces as CS0501 on the enclosing member. EscapeCsKeyword is a no-op for every
    // non-keyword and for an already-escaped name, so this is safe for all callers.
    //
    // `withRefKind` prefixes the rendered type with the parameter's `in`/`ref`/`out` modifier: an
    // explicit interface implementation must reproduce it or it matches no member (CS0539).
    public static (string type, string name)[] ToParameterInfos(this ImmutableArray<IParameterSymbol> parameters, bool withRefKind = false)
    {
        return parameters
            .Select(parameter => (
                type: $"{(withRefKind ? RefKindPrefix(parameter.RefKind) : "")}{GlobalQualify(parameter.Type.ToDisplayString())}",
                name: EscapeCsKeyword(parameter.Name)))
            .ToArray();
    }

    // True when a type survives the object round-trip a reflective invoker performs. A ref-struct
    // cannot be boxed at all (the Go variadic tail `params ꓸꓸꓸT` resolves to `go.variadic<T>`), and
    // a pointer type has no boxed form the invoker can carry back.
    internal static bool IsInvokerForwardableType(ITypeSymbol? type)
    {
        return type switch
        {
            null => false,
            IPointerTypeSymbol => false,
            IFunctionPointerTypeSymbol => false,
            _ => !type.IsRefLikeType
        };
    }

    // MethodInfo.VariadicDelegate's rule: every parameter but a last variadic tail (`variadic<T>` or `Span<T>`) and the
    // return survive the invoker's object round-trip, nothing is by-ref or generic, and golib declares a delegate family
    // for the signature.
    internal static string? VariadicDelegateType(IMethodSymbol method, Compilation compilation)
    {
        if (method.IsGenericMethod || method.ReturnsByRef || method.ReturnsByRefReadonly || method.Parameters.Length == 0 ||
            !method.ReturnsVoid && !IsInvokerForwardableType(method.ReturnType))
        {
            return null;
        }

        IParameterSymbol tail = method.Parameters[method.Parameters.Length - 1];

        if (tail.RefKind != RefKind.None || MethodSet.SpanElement(tail.Type) is not { } element)
            return null;

        List<string> parameters = [];

        for (int i = 0; i < method.Parameters.Length - 1; i++)
        {
            IParameterSymbol parameter = method.Parameters[i];

            if (parameter.RefKind != RefKind.None || parameter.HasExplicitDefaultValue || !IsInvokerForwardableType(parameter.Type))
                return null;

            parameters.Add(parameter.Type.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat));
        }

        return MethodSet.DelegateType(compilation, parameters, element.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat),
            method.ReturnsVoid ? "" : method.ReturnType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat));
    }

    public static MethodInfo GetMethodInfo(this MethodDeclarationSyntax methodDeclaration, Compilation compilation)
    {
        SemanticModel semanticModel = compilation.GetSemanticModel(methodDeclaration.SyntaxTree);

        string[] typeParameters = methodDeclaration.TypeParameterList?.Parameters
            .Select(param => param.Identifier.Text)
            .ToArray() ?? [];

        Dictionary<string, string[]> typeConstraints = [];

        // Initialize dictionary with empty constraint arrays for each type parameter
        foreach (string typeParam in typeParameters)
            typeConstraints[typeParam] = [];

        // Process constraints if they exist
        if (methodDeclaration.ConstraintClauses.Any())
        {
            foreach (TypeParameterConstraintClauseSyntax constraintClause in methodDeclaration.ConstraintClauses)
            {
                string typeParamName = constraintClause.Name.Identifier.Text;

                if (!typeConstraints.ContainsKey(typeParamName))
                    continue;

                string[] constraints = constraintClause.Constraints
                    .Select(constraint => GetConstraintText(constraint, semanticModel))
                    .Where(text => !string.IsNullOrEmpty(text))
                    .ToArray();

                typeConstraints[typeParamName] = constraints;
            }
        }

        bool signatureRenderable = methodDeclaration.ParameterList.Parameters.All(param =>
            !param.Modifiers.Any(SyntaxKind.RefKeyword) &&
            !param.Modifiers.Any(SyntaxKind.OutKeyword) &&
            !param.Modifiers.Any(SyntaxKind.InKeyword));

        bool invokerForwardable = signatureRenderable &&
            typeParameters.Length == 0 &&
            IsInvokerForwardableType(semanticModel.GetTypeInfo(methodDeclaration.ReturnType).Type) &&
            methodDeclaration.ParameterList.Parameters.All(param =>
                param.Type is null || IsInvokerForwardableType(semanticModel.GetTypeInfo(param.Type).Type));

        string? variadicDelegate = signatureRenderable && typeParameters.Length == 0 && !invokerForwardable &&
            semanticModel.GetDeclaredSymbol(methodDeclaration) is IMethodSymbol { IsExtensionMethod: false } declared
                ? VariadicDelegateType(declared, semanticModel.Compilation)
                : null;

        return new MethodInfo()
        {
            Name = methodDeclaration.Identifier.Text,
            GoName = GetGoNameStamp(methodDeclaration.AttributeLists),
            VariadicDelegate = variadicDelegate,
            ReturnType = methodDeclaration.GetReturnType(semanticModel),
            ReturnTypeIsPublic = IsEffectivelyPublicType(semanticModel.GetTypeInfo(methodDeclaration.ReturnType).Type),
            ReturnTypeIsGoPublic = IsEffectivelyPublicType(semanticModel.GetTypeInfo(methodDeclaration.ReturnType).Type, goScope: true),
            // Receiver excluded (the `this`-modified parameter): its type is the embed itself,
            // internal by design for an unexported embed — see the symbol-based harvest below.
            ParametersArePublic = methodDeclaration.ParameterList.Parameters
                .Where(param => !param.Modifiers.Any(SyntaxKind.ThisKeyword))
                .All(param => param.Type is null || IsEffectivelyPublicType(semanticModel.GetTypeInfo(param.Type).Type)),
            ParametersAreGoPublic = methodDeclaration.ParameterList.Parameters
                .Where(param => !param.Modifiers.Any(SyntaxKind.ThisKeyword))
                .All(param => param.Type is null || IsEffectivelyPublicType(semanticModel.GetTypeInfo(param.Type).Type, goScope: true)),
            IsInvokerForwardable = invokerForwardable,
            IsSignatureRenderable = signatureRenderable,
            GenericTypes = string.Join(", ", typeParameters),
            TypeConstraints = typeConstraints,
            IsGoRecv = methodDeclaration.IsPointerSetMethod(semanticModel.Compilation.Assembly.IsHandOwnedPackage()),
            EntryDepth = methodDeclaration.EntryDepth(),
            KeepsCallerFrame = RecvGenerator.HasNoInliningMark(methodDeclaration, semanticModel),
            IsPromotedFromInterface = methodDeclaration.AttributeLists.SelectMany(list => list.Attributes).Any(attribute => GetSimpleName(attribute.Name.ToString()) is "GoPromotedFrom" or "GoPromotedFromAttribute"),

            Parameters = methodDeclaration.ParameterList.Parameters.Select(param =>
            {
                if (param.Type is null)
                    return (type: "object", name: param.Identifier.Text);

                TypeInfo typeInfo = semanticModel.GetTypeInfo(param.Type);
                ITypeSymbol? typeSymbol = typeInfo.Type;
                string fullyQualifiedTypeName = GlobalQualify(typeSymbol?.ToDisplayString() ?? "object");

                // Preserve a `params` (variadic) modifier: the converter emits a Go variadic method
                // as `add(this ref Builder b, params ꓸꓸꓸbyte bytesʗp)`, but the resolved type is the
                // bare `Span<byte>` — dropping `params` makes the generated ж<Builder> overload reject
                // a call passing individual elements (`c.add(0xff)` → CS1929, falling back to the
                // ref-receiver value method). The Go variadic is always the LAST, non-receiver
                // parameter, so `params` never lands on the `this ж<T>` receiver.
                if (param.Modifiers.Any(SyntaxKind.ParamsKeyword))
                    fullyQualifiedTypeName = $"params {fullyQualifiedTypeName}";

                // Caller-info ATTRIBUTES and a parameter DEFAULT are dropped by the (type, name)
                // shape unless carried here, and both are load-bearing on a promoted forwarder for
                // the same reason `params` is above. A dropped default turns an N-argument call
                // into an (N+1)-argument one, so every promoted call site stops binding -- CS1929
                // raised in the CONSUMER, pointing away from the embed that caused it. A dropped
                // [CallerMemberName] is worse because it is SILENT: the forwarder still compiles
                // and still carries a name parameter, but it can no longer capture its own caller,
                // so the value quietly falls back to the default with no diagnostic anywhere.
                foreach (AttributeListSyntax attributeList in param.AttributeLists)
                {
                    foreach (AttributeSyntax attribute in attributeList.Attributes)
                    {
                        string? attributeName = semanticModel.GetSymbolInfo(attribute).Symbol?
                            .ContainingType?.ToDisplayString();

                        if (attributeName is "System.Runtime.CompilerServices.CallerMemberNameAttribute" or
                                             "System.Runtime.CompilerServices.CallerFilePathAttribute" or
                                             "System.Runtime.CompilerServices.CallerLineNumberAttribute" or
                                             "System.Runtime.CompilerServices.CallerArgumentExpressionAttribute")
                        {
                            fullyQualifiedTypeName = $"[global::{attributeName}] {fullyQualifiedTypeName}";
                        }
                    }
                }

                string parameterName = param.Identifier.Text;

                if (param.Default is not null)
                    parameterName = $"{parameterName} = {param.Default.Value}";

                return (type: fullyQualifiedTypeName, name: parameterName);
            }).ToArray(),

            ParameterRefKinds = methodDeclaration.ParameterList.Parameters.Select(param =>
                param.Modifiers.Any(SyntaxKind.RefKeyword) ? "ref " :
                param.Modifiers.Any(SyntaxKind.OutKeyword) ? "out " :
                param.Modifiers.Any(SyntaxKind.InKeyword) ? "in " : "").ToArray(),

            IsRefRecv = methodDeclaration.ParameterList.Parameters.Any(param =>
                param.Modifiers.Any(SyntaxKind.ThisKeyword) &&
                param.Modifiers.Any(SyntaxKind.RefKeyword))
        };
    }

    private static string GetConstraintText(TypeParameterConstraintSyntax constraint, SemanticModel semanticModel)
    {
        return constraint switch
        {
            ClassOrStructConstraintSyntax classOrStruct => classOrStruct.ClassOrStructKeyword.IsKind(SyntaxKind.ClassKeyword) ? "class" : "struct",
            ConstructorConstraintSyntax => "new()",
            DefaultConstraintSyntax => "default",
            TypeConstraintSyntax typeConstraint =>
                semanticModel.GetTypeInfo(typeConstraint.Type).Type?.ToDisplayString() ?? typeConstraint.Type.ToString(),
            _ => string.Empty
        };
    }

    private static string GetReturnType(this MethodDeclarationSyntax methodDeclaration, SemanticModel semanticModel)
    {
        TypeSyntax returnSyntax = methodDeclaration.ReturnType;
        string refPrefix = "";

        // A `ref T` return (a B′-S0 ref-return primary) wraps its type in RefTypeSyntax, which is
        // not itself a type expression — GetTypeInfo answers null on it and the fallback said
        // "object", silently mis-typing the generated twin. Unwrap and carry the modifier; the
        // ReceiverMethodTemplate keys its own-box-returning twin variant on this prefix.
        if (returnSyntax is RefTypeSyntax refReturn)
        {
            refPrefix = "ref ";
            returnSyntax = refReturn.Type;
        }

        TypeInfo typeInfo = semanticModel.GetTypeInfo(returnSyntax);
        ITypeSymbol? typeSymbol = typeInfo.Type;

        return refPrefix + GlobalQualify(typeSymbol?.ToDisplayString() ?? "object");
    }

    public static MethodInfo GetMethodInfo(this IMethodSymbol methodSymbol, Compilation? compilation = null)
    {
        // Convert parameters to the required tuple format
        (string type, string name)[] parameters = methodSymbol.Parameters.ToParameterInfos();

        // Extract generic type parameters
        string genericTypes = string.Join(", ", methodSymbol.TypeParameters.Select(typeParameter => typeParameter.Name));

        // Extract type constraints for generic parameters
        Dictionary<string, string[]> typeConstraints = new();

        foreach (ITypeParameterSymbol? typeParam in methodSymbol.TypeParameters)
        {
            List<string> constraints = [];

            // Add class/struct constraint
            if (typeParam.HasReferenceTypeConstraint)
                constraints.Add("class");
            else if (typeParam.HasValueTypeConstraint)
                constraints.Add("struct");

            // Add notnull constraint
            if (typeParam.HasNotNullConstraint)
                constraints.Add("notnull");

            // Add interface and type constraints
            constraints.AddRange(typeParam.ConstraintTypes.Select(constraintType => constraintType.ToDisplayString()));

            // Add unmanaged constraint
            if (typeParam.HasUnmanagedTypeConstraint)
                constraints.Add("unmanaged");

            // Add constructor constraint
            if (typeParam.HasConstructorConstraint)
                constraints.Add("new()");

            typeConstraints[typeParam.Name] = constraints.ToArray();
        }

        bool signatureRenderable = methodSymbol.Parameters.All(parameter => parameter.RefKind == RefKind.None);

        bool invokerForwardable = signatureRenderable &&
            methodSymbol.TypeParameters.Length == 0 &&
            !methodSymbol.ReturnsByRef &&
            !methodSymbol.ReturnsByRefReadonly &&
            IsInvokerForwardableType(methodSymbol.ReturnType) &&
            methodSymbol.Parameters.All(parameter => IsInvokerForwardableType(parameter.Type));

        return new MethodInfo
        {
            Name = methodSymbol.Name,
            GoName = GetGoNameStamp(methodSymbol),
            VariadicDelegate = compilation is not null && !invokerForwardable && !methodSymbol.IsExtensionMethod ? VariadicDelegateType(methodSymbol, compilation) : null,
            ReturnType = GlobalQualify(methodSymbol.ReturnType.ToDisplayString()),
            ReturnTypeIsPublic = IsEffectivelyPublicType(methodSymbol.ReturnType),
            ReturnTypeIsGoPublic = IsEffectivelyPublicType(methodSymbol.ReturnType, goScope: true),
            // The parameter-side twin of ReturnTypeIsPublic (W3a's promoted-member-forwarding site,
            // docs/phase4/DESIGN-w3a-wrapper-scaffolding.md's own arc): StructTypeTemplate's
            // promoted-method forwarder downgrade only ever consulted the RETURN type, so a void
            // method whose PARAMETER touches an unexported production type (runtime's white-box
            // `AddrRanges` embeds `addrRanges`, whose promoted `cloneInto(*addrRanges)` takes an
            // `*addrRanges` argument) stayed unconditionally public regardless — CS0051. The RECEIVER
            // slot must be skipped for the extension-shaped symbols Go methods compile to (`this ref
            // conn c` / `this ж<T>`): the receiver's type is the EMBED, which for an unexported embed
            // is internal BY DESIGN — counting it demoted every promotion out of an unexported embed
            // regardless of its real signature (net's public (*TCPConn).Read/Write went internal and
            // every cross-assembly consumer lost them — CS1929). Only instance-member callers
            // (interface adapters) have no receiver slot here.
            ParametersArePublic = (methodSymbol.IsExtensionMethod ? methodSymbol.Parameters.Skip(1) : methodSymbol.Parameters)
                .All(parameter => IsEffectivelyPublicType(parameter.Type)),
            ParametersAreGoPublic = (methodSymbol.IsExtensionMethod ? methodSymbol.Parameters.Skip(1) : methodSymbol.Parameters)
                .All(parameter => IsEffectivelyPublicType(parameter.Type, goScope: true)),
            IsInvokerForwardable = invokerForwardable,
            IsSignatureRenderable = signatureRenderable,
            Parameters = parameters,
            GenericTypes = genericTypes,
            TypeConstraints = typeConstraints,
            IsRefRecv = methodSymbol.ReturnsByRef,
            IsGoRecv = methodSymbol.IsPointerSetMethod(),
            EntryDepth = EntryDepthOf(methodSymbol),
            KeepsCallerFrame = NoInliningPartials.KeepsCallerFrame(methodSymbol)
        };
    }

    // MethodInfo.IsGoRecv's rule, read from a declaration: [GoRecv], or a by-ref receiver (`this ref`
    // or `this in`) not marked [GoCopyBound] — the latter only outside a hand-owned package, where a
    // method is a pointer receiver by [GoRecv] alone.
    public static bool IsPointerSetMethod(this MethodDeclarationSyntax methodDeclaration, bool handOwnedPackage)
    {
        if (methodDeclaration.HasGoAttribute("GoRecv"))
            return true;

        if (handOwnedPackage)
            return false;

        if (methodDeclaration.ParameterList.Parameters.FirstOrDefault() is not { } receiver ||
            !receiver.Modifiers.Any(SyntaxKind.ThisKeyword) ||
            !(receiver.Modifiers.Any(SyntaxKind.RefKeyword) || receiver.Modifiers.Any(SyntaxKind.InKeyword)))
            return false;

        return !methodDeclaration.HasGoAttribute("GoCopyBound");
    }

    // MethodInfo.IsGoRecv's rule, read from metadata.
    public static bool IsPointerSetMethod(this IMethodSymbol methodSymbol)
    {
        if (hasAttribute("GoRecvAttribute"))
            return true;

        return !methodSymbol.ContainingAssembly.IsHandOwnedPackage() &&
               methodSymbol.IsExtensionMethod && methodSymbol.Parameters.Length > 0 &&
               methodSymbol.Parameters[0].RefKind != RefKind.None && !hasAttribute("GoCopyBoundAttribute");

        bool hasAttribute(string name) =>
            methodSymbol.GetAttributes().Any(attribute => attribute.AttributeClass?.Name == name);
    }

    // Whether the assembly opts out of the converted shapes with `[assembly: GoHandOwnedPackage]`
    // (golib's GoHandOwnedPackageAttribute): a hand-owned package, never converted, where a declaration
    // is a Go method or a Go type only by its attribute. A project that says nothing is converted.
    public static bool IsHandOwnedPackage(this IAssemblySymbol? assembly) =>
        assembly is not null && assembly.GetAttributes().Any(attribute => attribute.AttributeClass is
        {
            Name: "GoHandOwnedPackageAttribute",
            ContainingNamespace: { Name: "go", ContainingNamespace.IsGlobalNamespace: true }
        });

    // StrGenerator's twin rule (docs/PLAN-marker-comment-parity.md, 5.7), read from a declaration: [GoStr],
    // or a parameter typed golib's `sstring` view in any spelling (`sstring`, `go.sstring`,
    // `global::go.sstring`) -- the latter only outside a hand-owned package, where a method is a twin by
    // [GoStr] alone. The converter types each twinned parameter `sstring` and nothing else in converted code
    // takes one, so the signature says what the attribute said. Read from syntax alone, so the selection costs
    // no semantic model per node; the template confirms the type is golib's (StrTemplate.IsRenderable).
    public static bool IsSStringTwinBody(this MethodDeclarationSyntax methodDeclaration, bool handOwnedPackage)
    {
        if (methodDeclaration.HasGoAttribute("GoStr"))
            return true;

        if (handOwnedPackage)
            return false;

        return methodDeclaration.ParameterList.Parameters.Any(parameter => parameter.Type switch
        {
            IdentifierNameSyntax { Identifier.Text: "sstring" } => true,
            QualifiedNameSyntax { Right.Identifier.Text: "sstring" } qualified => qualified.Left.ToString() is "go" or "global::go",
            _ => false
        });
    }

    // Whether a declaration carries go.<name>Attribute, in any spelling the converter, the generators
    // or a hand-written file use: `GoRecv`, `GoRecvAttribute`, `go.GoRecv`, `global::go.GoRecv`.
    // The Depth of a declaration's [GoPromoted(Depth = N)] mark (MethodInfo.EntryDepth), or 0.
    private static int EntryDepth(this MethodDeclarationSyntax methodDeclaration)
    {
        foreach (AttributeSyntax attribute in methodDeclaration.AttributeLists.SelectMany(list => list.Attributes))
        {
            string text = attribute.Name.ToString();

            if (text.StartsWith("global::", StringComparison.Ordinal))
                text = text["global::".Length..];

            if (text.StartsWith("go.", StringComparison.Ordinal))
                text = text["go.".Length..];

            if (text is not ("GoPromoted" or "GoPromotedAttribute") || attribute.ArgumentList is null)
                continue;

            foreach (AttributeArgumentSyntax argument in attribute.ArgumentList.Arguments)
            {
                if (argument.NameEquals?.Name.Identifier.Text == "Depth" && argument.Expression is LiteralExpressionSyntax { Token.Value: int depth })
                    return depth;
            }
        }

        return 0;
    }

    // The Depth of a method symbol's [GoPromoted(Depth = N)] mark (MethodInfo.EntryDepth), or 0: a method of a
    // referenced assembly, or one a walk reads by symbol.
    public static int EntryDepthOf(IMethodSymbol methodSymbol)
    {
        foreach (AttributeData attribute in methodSymbol.GetAttributes())
        {
            if (attribute.AttributeClass is not { Name: "GoPromotedAttribute", ContainingNamespace.Name: "go" })
                continue;

            foreach (KeyValuePair<string, TypedConstant> argument in attribute.NamedArguments)
            {
                if (argument.Key == "Depth" && argument.Value.Value is int depth)
                    return depth;
            }
        }

        return 0;
    }

    private static bool HasGoAttribute(this MethodDeclarationSyntax methodDeclaration, string name) =>
        methodDeclaration.AttributeLists.SelectMany(list => list.Attributes).Any(attribute =>
        {
            string text = attribute.Name.ToString();

            if (text.StartsWith("global::", StringComparison.Ordinal))
                text = text["global::".Length..];

            if (text.StartsWith("go.", StringComparison.Ordinal))
                text = text["go.".Length..];

            return text == name || text == $"{name}Attribute";
        });
}
