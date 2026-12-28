// StringLiteralBindingAnalyzer.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.Collections.Immutable;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.CSharp.Syntax;
using Microsoft.CodeAnalysis.Diagnostics;
using Microsoft.CodeAnalysis.Operations;

namespace go2cs;

/// <summary>
/// Fails the build when a C# string literal in CONVERTED code binds a C# type Go's `string` is not.
/// </summary>
/// <remarks>
/// The converter emits Go's `"hello"` in a `string` slot as the bare C# literal (plain string literals,
/// owner ruling 2026-10-17), which reaches go.@string through its implicit conversion. Unlike a `u8`
/// span, a bare C# string ALSO converts to object, binds a C# type parameter and binds a System.String
/// overload, each without a compile error, and each delivers System.String where Go has a string. So
/// every such binding is an error here, unless the bound parameter is marked
/// <c>[GoTakesCSharpString]</c>: golib's declaration that it takes a C# string on purpose (panic
/// normalizes one to @string; len(string) counts its UTF-8 bytes).
/// <list type="bullet">
/// <item>A1, an object or interface target: the dynamic type would be System.String, which no Go type
/// switch, assertion or comparison matches. The one exception is an invocation LiteralInterceptorGenerator
/// intercepted (its interceptor, in namespace go2cs.Interceptors, writes a cached Go string into the object
/// slot): the converter renders an interceptable any-slot argument bare (owner ruling 2026-10-17, part 2). So
/// when the generator does not run, every such literal is still an error here, never a silent System.String.</item>
/// <item>A2, a type parameter inferred from the literal: `Echo("x")` makes T = System.String (and
/// `Pair("k", 1)` a map&lt;string, nint&gt;), which compiles and diverges.</item>
/// <item>A3, an unmarked System.String parameter where the method group also takes @string at that
/// position: overload resolution picked the C# overload over the Go one.</item>
/// </list>
/// It reads converted sources (<see cref="Common.IsConvertedSourceFile"/>) of a converted package
/// (never golib, which has no analyzer reference, nor a hand-owned package), and a C# file that a person added beside them
/// (<see cref="Common.IsUserSourceFile"/>) only where its literal goes into Go. Attribute arguments, nameof
/// and parameter defaults (the [Caller*] ones) are not value slots and are not read.
/// </remarks>
[DiagnosticAnalyzer(LanguageNames.CSharp)]
public sealed class StringLiteralBindingAnalyzer : DiagnosticAnalyzer
{
    // GO2CS0004, declared with every other go2cs-gen code in GeneratorDiagnostics.
    public override ImmutableArray<DiagnosticDescriptor> SupportedDiagnostics => [GeneratorDiagnostics.StringLiteralBindsWrongType];

    public override void Initialize(AnalysisContext context)
    {
        context.ConfigureGeneratedCodeAnalysis(GeneratedCodeAnalysisFlags.None);
        context.EnableConcurrentExecution();

        context.RegisterCompilationStartAction(start =>
        {
            INamedTypeSymbol? goString = start.Compilation.GetTypeByMetadataName("go.string");

            if (goString is null || Common.IsHandOwnedAssembly(start.Compilation))
                return;

            INamedTypeSymbol? marker = start.Compilation.GetTypeByMetadataName("go.GoTakesCSharpStringAttribute");

            start.RegisterOperationAction(operation => Analyze(operation, goString, marker), OperationKind.Literal);
        });
    }

    // Whether the literal goes into golib or a converted package within its own statement: as an argument of a method, constructor
    // or indexer of one, as the new value of a variable, field or element of one, or as part of a Go slice or map written there.
    // The way up passes what hands a value on: an array or a collection, a side of `??` or `?:`, an arm of a switch, a tuple that
    // is taken apart, and the result of a lambda. A literal kept in a variable of the user's first is not followed.
    private static bool ReachesGo(IOperation literal)
    {
        Stack<int> elements = new();

        for (IOperation value = literal; value.Parent is { } parent; value = parent)
        {
            switch (parent)
            {
                case IConversionOperation { OperatorMethod: { } conversion } when Common.IsGoMember(conversion):
                case ICollectionExpressionOperation { Type: { } collection } when Common.IsGoMember(collection):
                    return true;
                case IArgumentOperation argument:
                    return argument.Parameter is { } parameter && Common.IsGoMember(parameter.ContainingSymbol);
                case IAssignmentOperation and not IDeconstructionAssignmentOperation:
                    IAssignmentOperation assignment = (IAssignmentOperation)parent;
                    return assignment.Value == value && IsGoVariable(assignment.Target);
                case ITupleOperation tuple:
                    elements.Push(tuple.Elements.IndexOf(value));
                    break;
                case IDeconstructionAssignmentOperation deconstruction:
                    return deconstruction.Value == value && IsGoVariable(TargetOf(deconstruction.Target, elements));
                case IReturnOperation:
                    // The lambda it returns from, whose delegate goes on as a value. A method or local function ends the way.
                    while (parent is not (IAnonymousFunctionOperation or ILocalFunctionOperation or null))
                        parent = parent.Parent;

                    if (parent is not IAnonymousFunctionOperation)
                        return false;

                    break;
                case IParenthesizedOperation or IConversionOperation or IArrayInitializerOperation or IArrayCreationOperation or
                    ICollectionExpressionOperation or ICoalesceOperation or IConditionalOperation or ISwitchExpressionArmOperation or
                    ISwitchExpressionOperation or IDelegateCreationOperation:
                    break;
                default:
                    return false;
            }
        }

        return false;
    }

    // The part of a deconstruction's target that the element of its value at these places, the outermost first, goes to.
    private static IOperation? TargetOf(IOperation? target, Stack<int> elements)
    {
        foreach (int element in elements)
        {
            while (target is IConversionOperation or IDeclarationExpressionOperation)
                target = target is IConversionOperation conversion ? conversion.Operand : ((IDeclarationExpressionOperation)target).Expression;

            target = target is ITupleOperation tuple && element >= 0 && element < tuple.Elements.Length ? tuple.Elements[element] : null;
        }

        return target;
    }

    private static bool IsGoVariable(IOperation? target) =>
        target is IMemberReferenceOperation { Member: { } member } && Common.IsGoMember(member);

    private static void Analyze(OperationAnalysisContext context, INamedTypeSymbol goString, INamedTypeSymbol? marker)
    {
        ILiteralOperation literal = (ILiteralOperation)context.Operation;

        if (literal.Type?.SpecialType != SpecialType.System_String || literal.ConstantValue.Value is not string)
            return;

        SyntaxNode syntax = literal.Syntax;

        bool userFile = Common.IsUserSourceFile(syntax.SyntaxTree);

        if (!userFile && !Common.IsConvertedSourceFile(syntax.SyntaxTree) || syntax.Ancestors().Any(IsNotAValueSlot))
            return;

        // A C# file of the user's own is read where a literal goes into Go, and nowhere else.
        if (userFile && !ReachesGo(literal))
            return;

        IOperation? parent = literal.Parent;

        while (parent is IParenthesizedOperation)
            parent = parent.Parent;

        // A1: string -> object / interface is an implicit REFERENCE conversion (no operator method).
        if (parent is IConversionOperation { OperatorMethod: null } conversion &&
            conversion.Type is { } target &&
            (target.SpecialType == SpecialType.System_Object || target.TypeKind == TypeKind.Interface))
        {
            if (conversion.Parent is IArgumentOperation { Parameter: { } boxedParameter } && IsMarked(boxedParameter, marker))
                return;

            if (target.SpecialType == SpecialType.System_Object && IsIntercepted(context, conversion))
                return;

            Report(context, literal, $"'{target.ToDisplayString()}' (its dynamic type would be System.String)");
            return;
        }

        if (parent is not IArgumentOperation { Parameter: { } parameter } argument || parameter.Type.SpecialType != SpecialType.System_String)
            return;

        // A2: the parameter's declared type is a METHOD type parameter, inferred here as System.String.
        if (parameter.OriginalDefinition.Type is ITypeParameterSymbol { TypeParameterKind: TypeParameterKind.Method } typeParameter)
        {
            Report(context, literal, $"type parameter '{typeParameter.Name}' of '{parameter.ContainingSymbol.OriginalDefinition.ToDisplayString()}', inferred as System.String");
            return;
        }

        // A3: an unmarked System.String parameter whose method group also takes @string at that position.
        if (IsMarked(parameter, marker) || argument.Parent is not IInvocationOperation invocation)
            return;

        IMethodSymbol method = invocation.TargetMethod;
        int ordinal = parameter.Ordinal;

        bool goOverloadExists = method.ContainingType.GetMembers(method.Name)
            .OfType<IMethodSymbol>()
            .Any(candidate => !SymbolEqualityComparer.Default.Equals(candidate.OriginalDefinition, method.OriginalDefinition) &&
                              candidate.Parameters.Length > ordinal &&
                              SymbolEqualityComparer.Default.Equals(candidate.Parameters[ordinal].Type, goString));

        if (goOverloadExists)
            Report(context, literal, $"the System.String parameter '{parameter.Name}' of '{method.OriginalDefinition.ToDisplayString()}' where an @string overload exists");
    }

    // Whether the invocation a boxed literal is an argument of (directly, or as an element of a params collection) is
    // intercepted by a go2cs-gen interceptor.
    private static bool IsIntercepted(OperationAnalysisContext context, IOperation boxed)
    {
        IOperation? current = boxed.Parent;

        while (current is not null and not IInvocationOperation)
        {
            if (current is not (IArgumentOperation or ICollectionExpressionOperation or IArrayCreationOperation or IArrayInitializerOperation))
                return false;

            current = current.Parent;
        }

        return current is IInvocationOperation { Syntax: InvocationExpressionSyntax invocation } &&
               context.Operation.SemanticModel?.GetInterceptorMethod(invocation, context.CancellationToken) is { } interceptor &&
               interceptor.ContainingNamespace?.ToDisplayString() == "go2cs.Interceptors";
    }

    private static bool IsNotAValueSlot(SyntaxNode node) =>
        node is AttributeSyntax or ParameterSyntax ||
        node is InvocationExpressionSyntax { Expression: IdentifierNameSyntax { Identifier.ValueText: "nameof" } };

    private static bool IsMarked(IParameterSymbol parameter, INamedTypeSymbol? marker) =>
        marker is not null &&
        parameter.OriginalDefinition.GetAttributes().Any(attribute => SymbolEqualityComparer.Default.Equals(attribute.AttributeClass, marker));

    private static void Report(OperationAnalysisContext context, ILiteralOperation literal, string binding) =>
        context.ReportDiagnostic(Diagnostic.Create(GeneratorDiagnostics.StringLiteralBindsWrongType, literal.Syntax.GetLocation(), literal.Syntax.ToString(), binding));
}
