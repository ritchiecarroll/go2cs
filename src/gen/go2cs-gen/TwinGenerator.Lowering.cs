// TwinGenerator.Lowering.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.CSharp.Syntax;
using Microsoft.CodeAnalysis.Text;

namespace go2cs;

// M:N scheduler, experimental and opt-in (GoTwins=true to build, GO2CS_MN=1 to run); inert otherwise.
// Waits that are no call with a twin in the converted C#, written as one in the copy of the source the twins are made from.

public sealed partial class TwinGenerator
{
    internal sealed partial class Run
    {
        // The trees the twins are made from: the compilation's own, except that a tree with a wait to lower is replaced by its
        // lowered copy, in m_augmented alike. The plain methods are compiled from the originals and never see this. Every
        // replacement stays on its line, so a twin's #line mapping and its frames' lines are the original's.
        private IReadOnlyList<SyntaxTree> m_trees = [];
        private readonly Dictionary<SyntaxTree, SyntaxTree> m_originals = [];

        private void LowerWaits()
        {
            List<SyntaxTree> trees = [];

            foreach (SyntaxTree tree in Context.Compilation.SyntaxTrees)
            {
                List<TextChange> changes = LoweredWaits(tree);

                if (changes.Count == 0)
                {
                    trees.Add(tree);
                    continue;
                }

                SyntaxTree lowered = tree.WithChangedText(tree.GetText(Context.CancellationToken).WithChanges(changes));

                m_originals[lowered] = tree;
                trees.Add(lowered);
            }

            m_trees = trees;

            if (m_originals.Count == 0)
                return;

            // Models of the compilation before the replacement are dropped with it.
            foreach (KeyValuePair<SyntaxTree, SyntaxTree> pair in m_originals)
                m_augmented = m_augmented.ReplaceSyntaxTree(pair.Value, pair.Key);

            m_models.Clear();
        }

        private List<TextChange> LoweredWaits(SyntaxTree tree)
        {
            List<TextChange> changes = [];
            int count = 0;

            foreach (SyntaxNode node in tree.GetRoot(Context.CancellationToken).DescendantNodes())
            {
                // Go's `for v := range ch`, `foreach (var v in ch) …`: its enumerator receives on the thread, so the loop never
                // parked. It becomes the receive loop Go specifies: the channel is evaluated once, a closed channel ends the
                // loop, and v is a new variable each time round. The body, with its labels, is left as it is:
                //   { channel<T> ᴛrange1 = ch; for (;;) { var (v, ᴛok1) = ᐸꟷ(ᴛrange1, true); if (!ᴛok1) break; … }}
                // true where the converter writes ꟷ: golib then asks no zero value of an element whose length it does not know.
                if (node is ForEachStatementSyntax { Type.IsVar: true, AwaitKeyword.RawKind: 0 } loop && !IsIntegerRange(loop.Expression) &&
                    ChannelElement(Model(tree).GetTypeInfo(loop.Expression, Context.CancellationToken).Type) is { } element)
                {
                    string channel = "ᴛrange" + ++count, ok = "ᴛok" + count, type = element.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);

                    changes.Add(new TextChange(TextSpan.FromBounds(loop.ForEachKeyword.SpanStart, loop.InKeyword.Span.End), "{ global::go.channel<" + type + "> " + channel + " ="));
                    changes.Add(new TextChange(loop.CloseParenToken.Span,
                        "; for (;;) { var (" + loop.Identifier.Text + ", " + ok + ") = global::go.builtin.ᐸꟷ<" + type + ">(" + channel + ", true); if (!" + ok + ") break;"));
                    changes.Add(new TextChange(new TextSpan(loop.Statement.Span.End, 0), " }}"));
                }

                // A send on a DEFINED channel type (`type sem chan struct{}`), `c.ᐸꟷ(v)`: the wrapper's own send has no twin, so it
                // never parked. The channel<T> the wrapper holds has one: `((channel<T>)(c)).ᐸꟷ(v)`.
                if (node is InvocationExpressionSyntax { ArgumentList.Arguments.Count: 1, Expression: MemberAccessExpressionSyntax { Name: IdentifierNameSyntax { Identifier.ValueText: "ᐸꟷ" } } send } &&
                    Model(tree).GetTypeInfo(send.Expression, Context.CancellationToken).Type is INamedTypeSymbol target && !IsChannel(target) && ChannelElement(target) is { } sent)
                {
                    changes.Add(new TextChange(new TextSpan(send.Expression.SpanStart, 0), "((global::go.channel<" + sent.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat) + ">)("));
                    changes.Add(new TextChange(new TextSpan(send.Expression.Span.End, 0), "))"));
                }
            }

            // Nested loops may end at one position; the text takes its changes in order.
            return [.. changes.OrderBy(change => change.Span.Start)];
        }

        // `for range n`, golib's range: no channel, and by far the most common single-variable loop, so its type is not asked.
        private static bool IsIntegerRange(ExpressionSyntax expression) =>
            expression is InvocationExpressionSyntax { Expression: SimpleNameSyntax { Identifier.ValueText: "range" } };

        // The element type of golib's channel<T>, or of a defined channel type, whose wrapper converts to channel<T>.
        private static ITypeSymbol? ChannelElement(ITypeSymbol? type)
        {
            if (type is not INamedTypeSymbol { TypeKind: TypeKind.Struct } named)
                return null;

            if (IsChannel(named))
                return named.TypeArguments[0];

            return named.GetMembers(WellKnownMemberNames.ImplicitConversionName).OfType<IMethodSymbol>()
                .Select(conversion => conversion.ReturnType).OfType<INamedTypeSymbol>().FirstOrDefault(IsChannel)?.TypeArguments[0];
        }

        private static bool IsChannel(INamedTypeSymbol type) =>
            type is { Name: "channel", TypeArguments.Length: 1, ContainingType: null, ContainingNamespace: { Name: "go", ContainingNamespace.IsGlobalNamespace: true } };

        // Where a diagnostic at a node of a lowered tree points in the compilation's own tree: the same line, and the same columns
        // unless the line itself was changed.
        private Location SourceLocation(Location location)
        {
            if (location.SourceTree is not { } tree || !m_originals.TryGetValue(tree, out SyntaxTree? original))
                return location;

            LinePosition start = location.GetLineSpan().StartLinePosition;
            TextLine line = original.GetText(Context.CancellationToken).Lines[start.Line];
            TextLine lowered = tree.GetText(Context.CancellationToken).Lines[start.Line];

            return Location.Create(original, line.ToString() == lowered.ToString() && start.Character + location.SourceSpan.Length <= line.Span.Length
                ? new TextSpan(line.Start + start.Character, location.SourceSpan.Length)
                : line.Span);
        }
    }
}
