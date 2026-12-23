// TwinGenerator.Rewriter.cs - Gbtc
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
using static Microsoft.CodeAnalysis.CSharp.SyntaxFactory;

namespace go2cs;

public sealed partial class TwinGenerator
{
    // Turns a function's body into its twin's: awaits each call that has a twin, routes each go statement to
    // goǃtwin, and derives a ref local again after an await, since a ref local does not live across one.
    private sealed class Rewriter : CSharpSyntaxRewriter
    {
        private readonly Run m_run;
        private readonly SemanticModel m_model;
        private readonly RefAliases m_aliases;
        private List<List<string>> m_scopes = [];
        private int m_awaits, m_passive, m_temps;
        private StatementSyntax? m_current;
        private List<StatementSyntax> m_spills = [];
        private readonly HashSet<SyntaxNode> m_spilled = [];

        // The spill (12.1 item 5, section 12.4): each call this visit turns into a byref-param box twin call, with the box
        // each argument hands (null for a by-value argument). Such an argument is a VALUE in the rewritten call, so a
        // later awaitable in the same argument list holds no reference across its await: C# evaluates the box once, in
        // argument order, and keeps it in a temp over the await.
        private readonly Dictionary<SyntaxNode, string?[]> m_boxCalls = [];

        // The spill's second rule (12.4): each awaited call this visit moves ahead of its statement (`var ᴛ = await …`).
        // A call inside one of its arguments is judged against that moved statement, not the original one.
        private readonly HashSet<SyntaxNode> m_moving = [];

        // M:N row 19, M1 (DESIGN-mn-row19-movability.md): the earlier calls the plan pass (PlanEarlierSpills) found
        // blocking a parking call that could otherwise move, each spilled ahead in text order when it is visited; and,
        // while the plan pass runs RefLikeBefore, the list Earlier adds such calls to instead of blocking on them.
        private readonly HashSet<SyntaxNode> m_spillEarlier = [];
        private List<InvocationExpressionSyntax>? m_plan;

        // M:N row 19, M9: the right operand of a logical operator being lowered to an if. A call's walk stops there, as at
        // the store statement `ᴛ = <right operand>;` the lowering writes for it.
        private SyntaxNode? m_lowerRoot;

        public int Awaits, GoTwinned, Unrederivable, Literals, IfaceAwaits, Spills, RefBlocked;

        // The ref-blocked census (row 7, DATA-mn-row7-refblock.md): one row per call left plain because it could not
        // move ahead of its statement, `file|line|caller|callee|reasons|blocker`; and the last RefLikeBefore's verdict.
        public List<string> RefBlockedRows { get; } = [];
        private string LastRefBlockWhy = "";

        // A value call through a func value the designation scope guard left plain (PairDesignationsMovable): the twins
        // report's pair-guard-plain count and G rows, written only where there is one.
        public List<string> PairGuardPlainRows { get; } = [];

        // Row 7, inline re-derivation: whether the last RefLikeBefore's only reason was a ref read after the call, the
        // call it stopped at, the reads to rewrite (each to its re-derivation source), and how many calls were served.
        private bool LastOnlyReadAfter;
        private SyntaxNode? LastMoved;
        private readonly Dictionary<IdentifierNameSyntax, string> m_inline = [];
        public int InlineRederived;

        // 7d (DATA-mn-origin-table.md): the line of each await the current state machine writes, in the order written,
        // which is source order and the compiler's state numbering (TwinStampTests holds every stamp to the compiler). The
        // method's own list is the twin's [GoTwinOf] stamp; an async literal swaps in a list of its own while its body is
        // visited and carries that list in its own stamp.
        private List<int> m_sites = [];

        public IReadOnlyList<int> Sites => m_sites;

        // Beside each line: the awaited call's place among its statement's calls of the same name ((ordinal << 16) | total).
        private List<int> m_calls = [];

        public IReadOnlyList<int> Calls => m_calls;

        // The line the compiler's sequence point for this await starts on: its statement's, or the clause of a
        // for statement or the expression body it sits in. A parked frame's line is read from it, as from the PDB before.
        private static int SequenceLine(SyntaxNode node) => SequenceNode(node).GetLocation().GetLineSpan().StartLinePosition.Line + 1;

        private static SyntaxNode SequenceNode(SyntaxNode node)
        {
            SyntaxNode at = node;

            for (SyntaxNode? current = node; current is not null; current = current.Parent)
            {
                if (current.Parent is ForStatementSyntax loop && (current == loop.Condition || loop.Incrementors.Contains(current) ||
                        loop.Declaration == current || loop.Initializers.Contains(current)))
                {
                    at = current;
                    break;
                }

                // Row 7 piece 6: the deconstructing form (two-variable range) alike.
                if (current.Parent is CommonForEachStatementSyntax each && current == each.Expression)
                {
                    at = current;
                    break;
                }

                if (current.Parent is DoStatementSyntax doLoop && current == doLoop.Condition)
                {
                    at = current;
                    break;
                }

                // A case guard (`case X when cond:`, or a switch expression arm's `when`) is a sequence point of its own.
                if (current.Parent is WhenClauseSyntax)
                {
                    at = current.Parent;
                    break;
                }

                if (current.Parent is ArrowExpressionClauseSyntax or LambdaExpressionSyntax && current is ExpressionSyntax)
                {
                    at = current;
                    break;
                }

                if (current is StatementSyntax and not BlockSyntax)
                {
                    at = current;
                    break;
                }
            }

            return at;
        }

        // The awaited call's place among the calls of its name in the sequence point's span, in evaluation order (a call's
        // arguments are evaluated before it): what the runtime counted in the plain method's IL, now counted here.
        private int CallOrdinal(SyntaxNode original)
        {
            // A call's Go name as the runtime reads it (managed_impl.cs goCalleeName): a [GoName] stamp, else every leading Δ off.
            static string GoCalleeName(IMethodSymbol method) =>
                method.Name.StartsWith("Δ", System.StringComparison.Ordinal) && Common.GetGoNameStamp(method) is { } stamp ? stamp : method.Name.TrimStart('Δ');

            if (original is not InvocationExpressionSyntax call || m_model.GetSymbolInfo(call).Symbol is not IMethodSymbol target)
                return 0;

            string name = GoCalleeName(target);
            int ordinal = 0, total = 0;

            foreach (InvocationExpressionSyntax other in PostOrder(SequenceNode(original)))
            {
                if (m_model.GetSymbolInfo(other).Symbol is not IMethodSymbol callee || GoCalleeName(callee) != name)
                    continue;

                total++;

                if (other == call)
                    ordinal = total;
            }

            return ordinal == 0 ? 0 : (ordinal << 16) | total;
        }

        private static IEnumerable<InvocationExpressionSyntax> PostOrder(SyntaxNode node)
        {
            foreach (SyntaxNode child in node.ChildNodes())
            {
                // A lambda's body runs later, not as part of this statement.
                if (child is LambdaExpressionSyntax or AnonymousMethodExpressionSyntax or LocalFunctionStatementSyntax)
                    continue;

                foreach (InvocationExpressionSyntax inner in PostOrder(child))
                    yield return inner;
            }

            if (node is InvocationExpressionSyntax invocation)
                yield return invocation;
        }

        private void NoteSite(SyntaxNode original)
        {
            m_sites.Add(SequenceLine(original));
            m_calls.Add(CallOrdinal(original));
            m_noting?.Add(original);
        }

        // While a pair call's argument list is visited (BuildPairCall): every await site noted in it, in the order noted.
        private List<SyntaxNode>? m_noting;

        // The [GoTwinOf] stamp of the function this twin is generated from, with the given await lines.
        public string Stamp() => m_method is IMethodSymbol origin ? StampFor(origin, m_sites, m_calls) : "";

        // A trimmed build keeps the methods the stamp names while it keeps the twin (condition 2 on M:N item 7d): the runtime
        // reads the origin by reflection, and a trimmed-away origin would leave the frame without its Go name.
        public string KeepOrigin() => m_method is IMethodSymbol origin
            ? "[global::System.Diagnostics.CodeAnalysis.DynamicDependency(\"" + origin.Name + (origin.Arity > 0 ? "``" + origin.Arity : "") + "\", typeof(" + HostText(origin.ContainingType) + "))]"
            : "";

        private static string HostText(INamedTypeSymbol host) =>
            (host.IsGenericType ? host.ConstructUnboundGenericType() : host).ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);

        internal static string StampFor(IMethodSymbol origin, IReadOnlyList<int> sites, IReadOnlyList<int> calls)
        {
            string hostText = HostText(origin.ContainingType);

            return "[global::go.golib.GoTwinOf(typeof(" + hostText + "), \"" + origin.Name + "\", new global::System.Type[] { " +
                   string.Join(", ", origin.Parameters.Select(parameter => StampType(parameter.Type))) + " }, new int[] { " +
                   string.Join(", ", sites) + " }, new int[] { " + string.Join(", ", calls) + " })]";
        }

        // A parameter's type as the stamp writes it: null where it is or holds a type parameter (an attribute cannot name
        // one), a generic type as its open definition, anything else as itself.
        private static string StampType(ITypeSymbol type) => type switch
        {
            ITypeParameterSymbol => "null",
            INamedTypeSymbol { IsGenericType: true } generic => "typeof(" + generic.ConstructUnboundGenericType().ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat) + ")",
            IArrayTypeSymbol or IPointerTypeSymbol when MentionsTypeParameter(type) => "null",
            IFunctionPointerTypeSymbol => "null",
            _ => "typeof(" + type.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat) + ")"
        };

        private static bool MentionsTypeParameter(ITypeSymbol type) => type switch
        {
            ITypeParameterSymbol => true,
            IArrayTypeSymbol array => MentionsTypeParameter(array.ElementType),
            IPointerTypeSymbol pointer => MentionsTypeParameter(pointer.PointedAtType),
            _ => false
        };

        // An async literal's twin, stamped with its own await lines (and the enclosing function as its origin).
        private ExpressionSyntax StampLiteral(ExpressionSyntax twin, IReadOnlyList<int> sites, IReadOnlyList<int> calls)
        {
            if (m_method is not IMethodSymbol origin)
                return twin;

            AttributeListSyntax stamp = ParseAttributeList(StampFor(origin, sites, calls)).WithTrailingTrivia(Space);

            return twin switch
            {
                // The stamp joins the literal's own attribute lists, never replaces them: the converter's [GoFunc] name and
                // no-inlining mark belong to the twin as much as to the plain half.
                ParenthesizedLambdaExpressionSyntax parenthesized => parenthesized.WithAttributeLists(parenthesized.AttributeLists.Add(stamp)),
                SimpleLambdaExpressionSyntax simple => ParenthesizedLambdaExpression(simple.AsyncKeyword, ParameterList(SingletonSeparatedList(simple.Parameter)),
                        simple.ArrowToken, simple.Block, simple.ExpressionBody)
                    .WithAttributeLists(simple.AttributeLists.Add(stamp)),
                _ => twin
            };
        }

        private static AttributeListSyntax ParseAttributeList(string text) =>
            ((CompilationUnitSyntax)ParseCompilationUnit(text + " class ᴛstamp { }")).Members[0].AttributeLists[0];

        // N3's D3 core: the method's own func-value parameters whose pair test is HOISTED to the twin's entry (never
        // reassigned), the awaits that pair tests added (they never make a literal can-park), and the method itself.
        public readonly List<string> HoistedPairs = [];

        // The static-pair cache fields this twin is the first to need, declared in its class after it.
        public readonly List<string> CacheFields = [];
        private readonly ISymbol? m_method;
        private readonly bool m_blockBody;
        private int m_pairAwaits;

        // Row 19 ruling 2: awaits of a weak target (a member that never parks, such as crypto's Hash.New) do not make a
        // literal park, so PairLiteral leaves a literal whose only awaits are weak target calls plain.
        // The two counts are disjoint: m_pairAwaits counts func-value pair tests, m_weakAwaits the two site awaits of a
        // direct call, so no await is subtracted twice.
        private int m_weakAwaits;

        // N2: the box twin's receiver (`this ref T t` becomes `this ж<T> Ꮡt`), whose ref the prologue declares; Rule R
        // derives it again after each await from the box (or, under GoTwinsBoxCopy, the probe's control, from a copy).
        public string? BoxReceiver { get; init; }

        // byref-param (12.1): the boxed `ref` parameters (`ref T p` becomes `ж<T> Ꮡp`), each a ref local of the twin as the
        // receiver is, declared by the prologue and derived again by Rule R.
        public List<string>? BoxParams { get; init; }

        // PB-5 (12.5): the stack locals this twin declares as heap locals (`ref var x = ref heap<T>(init, out var Ꮡx)`),
        // each then a ref local over its box that Rule R derives again after each await.
        public Dictionary<string, ITypeSymbol>? Promoted { get; init; }
        private bool m_boxSeeded, m_paramsSeeded;

        public Rewriter(Run run, SemanticModel model, MethodDeclarationSyntax method)
        {
            m_run = run;
            m_model = model;
            m_method = model.GetDeclaredSymbol(method);
            m_blockBody = method.Body is not null;

            // A box or path that is assigned anywhere in the function may name another variable after an await, unless
            // every assignment of it is the converter's own re-alias form (C1, TwinGenerator.RefAliases.cs).
            m_aliases = new RefAliases(method);
        }

        private static SyntaxToken Twin(SyntaxToken identifier) =>
            ParseToken(identifier.Text + Suffix).WithLeadingTrivia(identifier.LeadingTrivia).WithTrailingTrivia(identifier.TrailingTrivia);

        private static ExpressionSyntax Rename(ExpressionSyntax expression) => expression switch
        {
            IdentifierNameSyntax name => name.WithIdentifier(Twin(name.Identifier)),
            GenericNameSyntax generic => generic.WithIdentifier(Twin(generic.Identifier)),
            MemberAccessExpressionSyntax access => access.WithName((SimpleNameSyntax)Rename(access.Name)),
            _ => expression
        };

        public override SyntaxNode? VisitInvocationExpression(InvocationExpressionSyntax node)
        {
            if (m_passive > 0 || !m_run.Sites.TryGetValue(node, out Site? site))
                return m_passive == 0 && m_spillEarlier.Contains(node) ? SpillEarlier(node) : base.VisitInvocationExpression(node);

            if (site.Go == GoKind.Literal)
                return m_run.LiteralLaunches(site) ? GoLiteral(node) : base.VisitInvocationExpression(node);

            if (site.Go == GoKind.Group && m_run.CanPark(site.GoTarget))
                return GoGroup(node);

            // A call through a func value in this (existing) twin: test its target for a pair and await the twin. A
            // void call is rewritten at its statement (VisitExpressionStatement); a value call here.
            // A value call inside a larger statement moves ahead of it into a temp, as an awaited call spills, so nothing
            // evaluated before it (a ref returned by a slice's indexer, say) lives across the await; where the call
            // cannot move, it stays plain.
            if (site is { Active: true, Delegate: true, Go: GoKind.None } && node.Parent is not ExpressionStatementSyntax &&
                m_current is not null && PairShape(node) is { Void: false } shape)
            {
                RefLikeBefore(node, out bool pairMovable);

                // The spill writes the arguments into both arms of one statement: a variable an argument declares is
                // renamed in the twin arm's copy, or, where its name is used anywhere else in the block, the call stays
                // plain (PairDesignationsMovable).
                if (pairMovable && !PairDesignationsMovable(node))
                {
                    PairGuardPlainRows.Add(System.IO.Path.GetFileName(node.SyntaxTree.FilePath) + "|" + (node.GetLocation().GetLineSpan().StartLinePosition.Line + 1) + "|" +
                                           (m_method?.Name ?? "?") + "|" + node.Expression.WithoutTrivia().ToFullString());
                }
                else if (pairMovable)
                {
                    (string test, string twin, string plain, string? read) = BuildPairCall(node, shape, renameDesignations: true);
                    string temp = "ᴛtwin" + ++m_temps;

                    m_spilled.Add(node);
                    NotePairSite(node);

                    // A field or element callee is read once, ahead of the test (the func-value fix).
                    if (read is not null)
                        m_spills.Add(ParseStatement(read));

                    m_spills.Add(ParseStatement("var " + temp + " = " + test + " ? await " + twin + " : " + plain + ";"));
                    Spills++;

                    return IdentifierName(temp).WithLeadingTrivia(node.GetLeadingTrivia()).WithTrailingTrivia(node.GetTrailingTrivia());
                }
            }

            if (!m_run.ShouldAwait(site))
            {
                // N2: a call to a box twin with no box to name stays plain, and is named in the report (SN-7).
                if (site.Active && !site.PairBody && m_run.IsBoxTwinTarget(site.Target) && !m_run.BoxCallable(site))
                    m_run.NoteBoxPlain(node, site.Target!, text: site.ArgPlain);

                return m_spillEarlier.Contains(node) ? SpillEarlier(node) : base.VisitInvocationExpression(node);
            }

            // A ref struct value evaluated before the await (a u8 literal passed as a format, say) cannot live
            // across it. Where everything evaluated earlier is inert, the awaited call moves ahead of its
            // statement; anywhere else the call stays a blocking one, which hands its P off as a thread park does.
            bool spill = RefLikeBefore(node, out bool movable);

            // M:N row 19, M1: a parking call the plan pass spills ahead of a later one moves even when nothing ref-like
            // pins it, so it keeps its place in Go's call order before the later call.
            if (m_spillEarlier.Contains(node) && movable)
                spill = true;

            // Row 7, inline re-derivation (DATA-mn-row7-refblock.md): a call that cannot move only because a ref local is read
            // after it in the same evaluation (an if, else-if or while header, a case guard) is awaited in place, and each
            // such read becomes its re-derivation source, read through the box after the await. Every ref must have one.
            if (spill && !movable && LastOnlyReadAfter && InlineSources(node, LastMoved) is { } sources)
            {
                foreach ((IdentifierNameSyntax read, string source) in sources)
                    m_inline[read] = source;

                InlineRederived++;
                spill = false;
            }

            if (spill && !movable)
            {
                RefBlocked++;
                RefBlockedRows.Add(System.IO.Path.GetFileName(node.SyntaxTree.FilePath) + "|" + (node.GetLocation().GetLineSpan().StartLinePosition.Line + 1) + "|" +
                                   (m_method?.Name ?? "?") + "|" + (site.Target?.Name ?? "?") + "|" + LastRefBlockWhy);
                return base.VisitInvocationExpression(node);
            }

            if (spill)
                m_moving.Add(node);

            if (HandsArgBoxes(site, node.ArgumentList.Arguments.Count) is { } handsBoxes)
                m_boxCalls[node] = handsBoxes;

            InvocationExpressionSyntax visited = (InvocationExpressionSyntax)base.VisitInvocationExpression(node)!;

            // An interface call reaches its twin through the hidden interface's call helper, or by name where the
            // twin is a default-bodied member of the interface itself.
            InvocationExpressionSyntax call = site.Interface && m_run.IfaceHidden
                ? m_run.IfaceCall(site.IfaceTarget!, visited)
                : visited.WithExpression(Rename(visited.Expression)).WithoutTrivia();

            // The Gosched park: runtime.Gosched's twin is golib's builtin.Goschedꞏtwin, not a member of runtime.
            if (m_run.IsGoschedIntrinsic(site.Target))
                call = call.WithExpression(ParseExpression("global::go.builtin.Goschedꞏtwin"));

            // N2: a call to a box twin through a `this ref` receiver hands the twin the receiver's box (9.1) instead.
            if (site.BoxOf is { } box && !site.ViaBoxOverload && m_run.IsBoxTwinTarget(site.Target) && call.Expression is MemberAccessExpressionSyntax member)
            {
                call = call.WithExpression(member.WithExpression(ParseExpression(box)));
                m_run.BoxCalls++;
            }
            else if (site.ViaBoxOverload && m_run.IsBoxTwinTarget(site.Target))
            {
                m_run.BoxCalls++;
            }
            // byref-param (12.1): each by-ref argument becomes the box it names, read once, at the call; under
            // GoTwinsBoxArgCopy (the call-site control) a fresh COPY of the argument's value instead.
            else if (HandsArgBoxes(site, call.ArgumentList.Arguments.Count) is { } boxes)
            {
                SeparatedSyntaxList<ArgumentSyntax> arguments = call.ArgumentList.Arguments;

                for (int i = 0; i < boxes.Length; i++)
                {
                    if (boxes[i] is not { } argumentBox)
                        continue;

                    ExpressionSyntax handed = m_run.BoxArgCopy
                        ? ParseExpression("global::go.builtin.Ꮡ(" + arguments[i].Expression.WithoutTrivia().ToFullString() + ")")
                        : ParseExpression(argumentBox);

                    arguments = arguments.Replace(arguments[i], arguments[i].WithRefKindKeyword(default).WithExpression(handed.WithTriviaFrom(arguments[i].Expression)));
                }

                call = call.WithArgumentList(call.ArgumentList.WithArguments(arguments));
                m_run.BoxCalls++;
            }

            ExpressionSyntax awaited = AwaitExpression(Token(SyntaxKind.AwaitKeyword).WithTrailingTrivia(Space), call);
            NoteSite(node);

            if (site.Interface)
                IfaceAwaits++;

            if (spill)
            {
                string temp = "ᴛtwin" + ++m_temps;

                m_spilled.Add(node);
                m_spills.Add(ParseStatement("var " + temp + " = " + awaited.ToFullString() + ";"));
                m_awaits++;
                if (m_run.WeakTarget(site))
                    m_weakAwaits++;
                Awaits++;
                Spills++;

                return IdentifierName(temp).WithLeadingTrivia(node.GetLeadingTrivia()).WithTrailingTrivia(node.GetTrailingTrivia());
            }

            // Row 7 piece 6: an await that IS a for statement's iterator stays a statement expression (CS0201 when
            // parenthesized: go/parser's `for (; p.tok != token.EOF; Ꮡp.next())`); VisitForStatement adds the re-derivations.
            // The closure cure: an awaited for INITIALIZER is a statement expression too (runtime's unwinder, `for (Ꮡu.initAt(…);`).
            if (node.Parent is not (ExpressionStatementSyntax or ArrowExpressionClauseSyntax or LambdaExpressionSyntax) &&
                !(node.Parent is ForStatementSyntax loop && (loop.Incrementors.Contains(node) || loop.Initializers.Contains(node))))
                awaited = ParenthesizedExpression(awaited);

            m_awaits++;
            if (m_run.WeakTarget(site))
                m_weakAwaits++;
            Awaits++;

            return awaited.WithLeadingTrivia(node.GetLeadingTrivia()).WithTrailingTrivia(node.GetTrailingTrivia());
        }

        // The boxes an awaited call hands its byref-param box twin, when the call becomes one: the branch order above (a
        // receiver box and a box overload come first).
        private string?[]? HandsArgBoxes(Site site, int arguments) =>
            site.BoxOf is not null && !site.ViaBoxOverload && m_run.IsBoxTwinTarget(site.Target) ? null :
            site.ViaBoxOverload && m_run.IsBoxTwinTarget(site.Target) ? null :
            site.ArgBoxes is { } boxes && m_run.IsParamBoxTwin(site.Target) && boxes.Length == arguments ? boxes : null;

        // Whether a ref struct value is evaluated before this call inside its statement, and whether the call can
        // move ahead of that statement: it can when the enclosing statement list is visiting the statement, the
        // statement reaches the call unconditionally, and nothing is evaluated before the call but constants,
        // static method names and calls that already moved.
        private bool RefLikeBefore(InvocationExpressionSyntax node, out bool movable)
        {
            bool refLike = false, refTarget = false;
            bool inert = true;
            SyntaxNode child = node;

            // The ref-blocked census (row 7, DATA-mn-row7-refblock.md): the FIRST thing that made the call unmovable.
            string? blocker = null;

            void Block(string why)
            {
                if (inert)
                    blocker = why;

                inert = false;
            }

            void Earlier(ExpressionSyntax expression)
            {
                TypeInfo info = m_model.GetTypeInfo(expression);
                // M:N row 19, rule 2: the value C# holds is the CONVERTED one. A u8 literal handed to an @string
                // parameter (gob's getBaseType(""u8, …)) is converted where it is evaluated, so the span never lives
                // across a later await; one handed to a ref struct parameter (fmt's sstring format) still does.
                refLike |= (info.ConvertedType ?? info.Type) is { IsRefLikeType: true };

                ExpressionSyntax bare = expression;

                while (bare is ParenthesizedExpressionSyntax parenthesized)
                    bare = parenthesized.Expression;

                // Row 7, the Go-order move (DATA-mn-row7-refblock.md, design decision): a PURE READ evaluated before the call
                // no longer pins it. Go orders only calls, method calls, receives and logical operators; a variable's read
                // is unordered against a call, and gc reads after the calls (go1.26.11, MnGoOrder: a local, a parameter,
                // a field of a value or through a pointer, a unary operand, a binary left operand and a numeric cast all
                // read the call's write; a nil pointer panics after the call's side effect). So the call moves ahead, as
                // gc runs it, and Rule S derives the refs again before the read.
                // M:N row 19, rule 1: a cast of a call that already moved reads the spilled temporary, so it is
                // a pure read too (debug/elf's `Off: (uint64)bo.Uint32(…)` arguments, math/big's `(Word)(nuint)r.Uint32()`).
                // A COPYING conversion was probed too: gc runs `string(f())` after a later call in the same statement
                // (`use(string(f()), h())` with h writing f's bytes prints "Nld", go1.26.11), the order this move gives.
                ExpressionSyntax core = bare;

                while (core is ParenthesizedExpressionSyntax or CastExpressionSyntax)
                    core = core is ParenthesizedExpressionSyntax inner ? inner.Expression : ((CastExpressionSyntax)core).Expression;

                if (m_spilled.Contains(bare) || m_spilled.Contains(core) || bare.IsKind(SyntaxKind.Utf8StringLiteralExpression) || m_model.GetConstantValue(bare).HasValue ||
                    IsConvertedConstant(bare) || IsPureRead(bare))
                    return;

                // M:N row 19, M1: while the plan pass runs, an earlier call that can spill by value is planned, not a blocker.
                if (m_plan is not null && core is InvocationExpressionSyntax call && SpillableEarlier(call))
                {
                    m_plan.Add(call);
                    return;
                }

                Block("earlier:" + bare.Kind());
            }

            // Go calls what a store's target holds (`*f() = g()`, `a[i()] = <-c`) before what its right side holds. A left call
            // that awaits is not a spill of the plan pass, so it stops the move by name.
            void EarlierInTarget(ExpressionSyntax target)
            {
                foreach (InvocationExpressionSyntax call in target.DescendantNodesAndSelf(inner => inner is not (InvocationExpressionSyntax or AnonymousFunctionExpressionSyntax) || inner is InvocationExpressionSyntax outer && !IsGoCall(outer))
                             .OfType<InvocationExpressionSyntax>().Where(IsGoCall))
                {
                    if (m_run.Sites.TryGetValue(call, out Site? site) && site.Go == GoKind.None && m_run.ShouldAwait(site))
                        Block("store-left-call");
                    else
                        Earlier(call);
                }
            }

            SyntaxNode? moved = null;

            for (SyntaxNode? parent = node.Parent; parent is not null && moved is null; child = parent, parent = parent.Parent)
            {
                if (ReferenceEquals(child, m_lowerRoot))
                    break;

                if (parent is StatementSyntax statement)
                {
                    // M:N row 19 (DESIGN-mn-row19-movability.md): a call moves only out of a statement that is a direct
                    // member of a statement list (m_current), so an else-if's condition, which runs only when the first is
                    // false, and a brace-less body stay blocked by name. M5: a throw evaluates its operand and then throws,
                    // as a return does. M6: an if condition runs once, before either branch, so a ref-like value before a
                    // call in it moves the call ahead of the if; a call blocked only by a ref read after it keeps row 7's
                    // inline re-derivation.
                    if (!ReferenceEquals(statement, m_current))
                        Block("nested:" + statement.Kind());
                    else if (statement is not (ExpressionStatementSyntax or LocalDeclarationStatementSyntax or ReturnStatementSyntax or ThrowStatementSyntax) &&
                             !(statement is IfStatementSyntax && refLike))
                        Block("stmt:" + statement.Kind());

                    break;
                }

                if (parent is ArrowExpressionClauseSyntax or MemberDeclarationSyntax or AnonymousFunctionExpressionSyntax)
                {
                    Block("in:" + parent.Kind());
                    break;
                }

                switch (parent)
                {
                    case ArgumentSyntax or ParenthesizedExpressionSyntax or CastExpressionSyntax or EqualsValueClauseSyntax or VariableDeclaratorSyntax or MemberAccessExpressionSyntax:
                        break;
                    case BaseObjectCreationExpressionSyntax when child is ArgumentListSyntax:
                        break;
                    // Stage (c): nothing is evaluated before a call's receiver, nor before a binary operator's left
                    // operand (`parksT().Next(…)`, `parksB() && …`), so a call there moves ahead of its statement.
                    case InvocationExpressionSyntax invocation when child == invocation.Expression:
                        break;
                    case BinaryExpressionSyntax binary when child == binary.Left:
                        break;
                    // Row 7, the Go-order move: a call in a binary operator's RIGHT operand moves when the left operand is a
                    // pure read (`b + f()` reads b after f in gc). A logical operator stays ordered (Go orders `&&` and `||`,
                    // and the right side runs only on the left's value), as does `??`.
                    case BinaryExpressionSyntax binary when child == binary.Right &&
                                                           !binary.IsKind(SyntaxKind.LogicalAndExpression) && !binary.IsKind(SyntaxKind.LogicalOrExpression) &&
                                                           !binary.IsKind(SyntaxKind.CoalesceExpression):
                        Earlier(binary.Left);
                        break;
                    // A unary operator applies after its operand: nothing is evaluated before a call under `-`, `!`, `~`, `+`.
                    case PrefixUnaryExpressionSyntax unary when unary.IsKind(SyntaxKind.UnaryMinusExpression) || unary.IsKind(SyntaxKind.UnaryPlusExpression) ||
                                                                unary.IsKind(SyntaxKind.LogicalNotExpression) || unary.IsKind(SyntaxKind.BitwiseNotExpression):
                        break;
                    case VariableDeclarationSyntax declaration:
                        if (declaration.Variables.Count != 1)
                            Block("multi-declarator");

                        break;
                    // M:N row 19, M3: a tuple literal's elements evaluate left to right, as a Go multi-value return's
                    // operands do, so the elements before the call are earlier exactly as arguments are. A deconstruction
                    // TARGET is not a literal and stays under the store rules.
                    case TupleExpressionSyntax tuple when child is ArgumentSyntax && !(tuple.Parent is AssignmentExpressionSyntax target && target.Left == tuple):
                        foreach (ArgumentSyntax element in tuple.Arguments)
                        {
                            if (element == child)
                                break;

                            Earlier(element.Expression);
                        }

                        break;
                    case BaseArgumentListSyntax list:
                        m_boxCalls.TryGetValue(list.Parent!, out string?[]? handed);

                        for (int index = 0; index < list.Arguments.Count; index++)
                        {
                            ArgumentSyntax argument = list.Arguments[index];

                            if (argument == child)
                                break;

                            // Stage (c): net/http's `refererForURL(…, ref (req.URL).DerefOrNull(), req.Header.Get(…))`. A
                            // by-ref argument evaluated before the await would hold its reference across it (CS8178).
                            // The spill (12.4): not one the box call hands as a box, which is a value.
                            refLike |= !argument.RefKindKeyword.IsKind(SyntaxKind.None) && handed?[index] is null;
                            Earlier(argument.Expression);
                        }

                        break;
                    case InvocationExpressionSyntax invocation when child is ArgumentListSyntax:
                        if (m_model.GetSymbolInfo(invocation).Symbol is not IMethodSymbol { IsStatic: true, MethodKind: MethodKind.Ordinary or MethodKind.LocalFunction })
                        {
                            ExpressionSyntax receiver = invocation.Expression is MemberAccessExpressionSyntax access ? access.Expression : invocation.Expression;
                            refLike |= ByRefReceiver(receiver);
                            Earlier(receiver);
                        }

                        // The spill's second rule (12.4): the enclosing call moves ahead of its statement, so this call
                        // runs inside `var ᴛ = await <that call>`: nothing outside it (a store through a ref, say) is
                        // evaluated before this await. The walk stops; this call awaits in place there, never moving on.
                        if (m_moving.Contains(invocation))
                        {
                            moved = invocation;
                            Block("inside-moving-call");
                        }

                        break;
                    // Stage (c): crypto/x509's `s.haveSum[sha256.Sum224(…)]`. A struct indexer takes `this` by reference,
                    // so a struct receiver that reaches a ref local, evaluated before the await, would hold the ref
                    // across it (CS9217): the awaited index moves ahead where it can, and stays plain where it cannot.
                    case ElementAccessExpressionSyntax element when child == element.ArgumentList:
                        refLike |= ByRefReceiver(element.Expression);
                        Earlier(element.Expression);
                        Block("element-index");
                        break;
                    // A COMPOUND store through a ref (`c.scanAlloc += f()`, stage (c)) takes the same spill: `x op= y` reads x
                    // once, and the spec leaves that read and the call on the right unordered, as for a plain store.
                    case AssignmentExpressionSyntax assignment when child == assignment.Right &&
                                                                    (assignment.IsKind(SyntaxKind.SimpleAssignmentExpression) || WritesThroughRef(assignment.Left)):
                        // C2 (approved 2026-11-15, 79437adb79): a store into a ref local, or through one or a ref-returning
                        // member (`err = …`, `(t.Trailer, err) = …`), would hold the target's reference over the await
                        // (CS9217 / CS8178). The awaited value moves ahead instead, the live ref locals are derived
                        // again (Rule S), and the store runs after: every store still lands in the box the Go variable
                        // names. Go's two-phase assignment leaves the order between reading a plain variable on the
                        // left and the call on the right unspecified, so reading the left after the call is Go-legal.
                        // A CALL on the left is ordered before the calls on the right, so EarlierInTarget spills it ahead first.
                        // M:N row 19, M8: a deconstruction into new locals (`var (r, errΔ1) = d.CharsetReader(…)`) stores into
                        // fresh locals, as a local declaration does, so it moves as one. A deconstruction that mixes a new
                        // local with an existing target is a tuple on the left and stays blocked by name.
                        if (assignment.Left is DeclarationExpressionSyntax { Designation: ParenthesizedVariableDesignationSyntax })
                            break;

                        if (WritesThroughRef(assignment.Left))
                        {
                            refTarget = true;
                            EarlierInTarget(assignment.Left);
                        }
                        else if (m_model.GetSymbolInfo(assignment.Left).Symbol is not (ILocalSymbol { RefKind: RefKind.None } or IParameterSymbol { RefKind: RefKind.None }))
                            Block("store-left:" + assignment.Left.Kind());

                        break;
                    // M:N row 19, M4: a COMPOUND store into a plain local or parameter (`s += " "u8 + t.String()`) is
                    // `s = s op f()`, and the read of s is unordered against the call: gc reads it after (go1.26.11, every
                    // form, with and without -l). The call moves ahead and the store reads s after it. A field, element
                    // or any other target stays blocked by name.
                    case AssignmentExpressionSyntax compound when child == compound.Right && !compound.IsKind(SyntaxKind.CoalesceAssignmentExpression) &&
                                                                  m_model.GetSymbolInfo(compound.Left).Symbol is ILocalSymbol { RefKind: RefKind.None } or IParameterSymbol { RefKind: RefKind.None }:
                        break;
                    default:
                        foreach (SyntaxNode sibling in parent.ChildNodes())
                        {
                            if (sibling == child)
                                break;

                            if (sibling is ExpressionSyntax expression)
                                Earlier(expression);
                        }

                        Block("in:" + parent.Kind());
                        break;
                }
            }

            movable = inert;

            bool readAfter = !refLike && !refTarget && RefReadAfter(node, moved);
            LastOnlyReadAfter = readAfter;
            LastMoved = moved;
            LastRefBlockWhy = string.Join("+", new[] { refLike ? "ref-like-before" : null, refTarget ? "store-through-ref" : null,
                    readAfter ? "ref-read-after:" + RederivableReads(node, moved) : null }
                .Where(reason => reason is not null)) + "|" + (blocker ?? "movable");

            return refLike || refTarget || readAfter;
        }

        // Whether an invocation is a call Go orders. Every one is, except golib's own methods and unsafe's: the accessors and
        // builtins the converter writes (`Ꮡp.DerefOrNull()`, `.at<T>(i)`, `len(x)`, `unsafe.Pointer.To<T>(p)`). Asked by assembly, as
        // Go's methods live in several classes besides their package's (GoMethodHosts). Of golib's, a receive is one, and so is
        // whatever runs Go code: a func value's type, an interface (`error`), a helper handed a function literal.
        private bool IsGoCall(InvocationExpressionSyntax call)
        {
            if (m_model.GetSymbolInfo(call).Symbol is not IMethodSymbol method || method.ContainingAssembly?.Name is not ("golib" or "go.unsafe"))
                return true;

            return method.MethodKind == MethodKind.DelegateInvoke || method.ContainingType?.TypeKind == TypeKind.Interface ||
                   method.Name.StartsWith("ᐸꟷ", System.StringComparison.Ordinal) ||
                   call.ArgumentList.Arguments.Any(argument => argument.Expression is AnonymousFunctionExpressionSyntax);
        }

        // Stage (c): a receiver passed by reference (a struct value: its instance members take `this` by ref) that reaches
        // a reference -- a ref local, a ref-returning property such as ж<T>.Value (h2_bundle's `Ꮡsc.Value.logf(…)`) or a
        // ref-returning call -- so evaluating it before an await holds that reference across it.
        private bool ByRefReceiver(ExpressionSyntax receiver) =>
            m_model.GetTypeInfo(receiver).Type is { IsValueType: true } && WritesThroughRef(receiver);

        // Row 7, the Go-order move's operand classes (design decision; each probed in src/tools/mnspike2/MnGoOrder against
        // gc): a read of a local, a parameter (a box parameter or receiver included), a ref local or a field; a member
        // chain of such reads, a field of a value or through a pointer or box (a nil one panics after the call, as in gc);
        // a numeric cast of a pure read; a unary operator on one. A call, an indexer, an element access, an object
        // creation (the slice-to-array conversion among them: gc converts BEFORE the call) or anything else is not.
        private bool IsPureRead(ExpressionSyntax expression)
        {
            switch (expression)
            {
                case ParenthesizedExpressionSyntax parenthesized:
                    return IsPureRead(parenthesized.Expression);
                case IdentifierNameSyntax identifier:
                    return m_model.GetSymbolInfo(identifier).Symbol is ILocalSymbol or IParameterSymbol or IFieldSymbol or IPropertySymbol { ReturnsByRef: true } or IPropertySymbol { ReturnsByRefReadonly: true };
                case MemberAccessExpressionSyntax member when member.IsKind(SyntaxKind.SimpleMemberAccessExpression):
                    return m_model.GetSymbolInfo(member).Symbol is IFieldSymbol or IPropertySymbol { ReturnsByRef: true } or IPropertySymbol { ReturnsByRefReadonly: true } &&
                           (IsPureRead(member.Expression) || member.Expression is ThisExpressionSyntax ||
                            m_model.GetSymbolInfo(member.Expression).Symbol is INamedTypeSymbol or INamespaceSymbol);
                case CastExpressionSyntax cast:
                    return IsNumeric(m_model.GetTypeInfo(cast.Type).Type) && IsNumeric(m_model.GetTypeInfo(cast.Expression).Type) && IsPureRead(cast.Expression);
                case PrefixUnaryExpressionSyntax unary when unary.IsKind(SyntaxKind.UnaryMinusExpression) || unary.IsKind(SyntaxKind.UnaryPlusExpression) ||
                                                            unary.IsKind(SyntaxKind.LogicalNotExpression) || unary.IsKind(SyntaxKind.BitwiseNotExpression):
                    return IsPureRead(unary.Operand);
                case ObjectCreationExpressionSyntax creation:
                    return IsAdapterOverPureRead(creation);
                default:
                    return false;
            }

            static bool IsNumeric(ITypeSymbol? type) =>
                type is { SpecialType: >= SpecialType.System_Char and <= SpecialType.System_Double or SpecialType.System_IntPtr or SpecialType.System_UIntPtr } ||
                type is { TypeKind: TypeKind.Enum };
        }

        // M:N row 19, M1 (DESIGN-mn-row19-movability.md): an earlier call spills in Go order. Before a statement is
        // visited, each parking call in it that would spill is judged with the earlier calls that block it planned
        // instead (m_plan); where nothing else blocks, those calls are spilled ahead in text order, which is C#'s
        // evaluation order and Go's call order, and the parking call then moves after them. A pure read between them
        // stays in place and reads after both, as in gc. The walk only reaches positions evaluated unconditionally, and
        // what is evaluated before each planned call is judged by the same walk, so the rule is recursive.
        private void PlanEarlierSpills(SyntaxNode scope)
        {
            foreach (InvocationExpressionSyntax call in scope.DescendantNodesAndSelf(node => node == scope || node is not (StatementSyntax or AnonymousFunctionExpressionSyntax))
                         .OfType<InvocationExpressionSyntax>())
            {
                if (!m_run.Sites.TryGetValue(call, out Site? site) || site.Go != GoKind.None || !m_run.ShouldAwait(site))
                    continue;

                List<InvocationExpressionSyntax> plan = [];
                bool spill, movable;

                m_plan = plan;

                try
                {
                    spill = RefLikeBefore(call, out movable);
                }
                finally
                {
                    m_plan = null;
                }

                if (spill && movable && plan.Count > 0)
                    m_spillEarlier.UnionWith(plan);
            }
        }

        // M:N row 19, M9 (DESIGN-mn-row19-movability.md, owner ruling 3): a logical operator whose right operand holds a
        // parking call that cannot move only because the operator may skip it is lowered to the branch Go means, through a
        // fresh temporary of the operator's own type: `&&` as `T ᴛ = a; if (ᴛ) { ᴛ = f(); }`, `||` with `if (!ᴛ)`, then
        // the statement with ᴛ in place of the operator. The left operand runs once, first; the right operand runs only
        // when Go runs it; a store target is written once, after the right operand, so a right operand reading the target
        // sees its old value (P3, MUST 2). The shapes: `return op;`, a single-variable local declaration, and a store into
        // a plain local or parameter, each a direct member of a statement list (the caller is Statements). A chain lowers
        // from the outside in. A user-defined operator, or a left operand declaring a variable, is not lowered.
        private List<StatementSyntax>? LowerLogical(StatementSyntax statement)
        {
            ExpressionSyntax? expression = statement switch
            {
                ReturnStatementSyntax { Expression: { } value } => value,
                LocalDeclarationStatementSyntax { IsConst: false, Declaration: { Type: not RefTypeSyntax, Variables: [{ Initializer.Value: { } value }] } } => value,
                ExpressionStatementSyntax { Expression: AssignmentExpressionSyntax store } when store.IsKind(SyntaxKind.SimpleAssignmentExpression) &&
                    m_model.GetSymbolInfo(store.Left).Symbol is ILocalSymbol { RefKind: RefKind.None } or IParameterSymbol { RefKind: RefKind.None } => store.Right,
                _ => null
            };

            if (expression is null || Unparenthesized(expression) is not BinaryExpressionSyntax op || !Lowerable(op) ||
                m_model.GetTypeInfo(op).Type is not { TypeKind: not TypeKind.Error } type)
                return null;

            string temp = "ᴛtwin" + ++m_temps;
            List<StatementSyntax> lowered = [];

            Lower(op, temp, type.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat), lowered);

            for (int i = 0; i < lowered.Count; i++)
                lowered[i] = lowered[i].WithLeadingTrivia(i == 0 ? statement.GetLeadingTrivia() : TriviaList(Space));

            lowered.Add(statement.ReplaceNode(expression, IdentifierName(temp).WithTriviaFrom(expression)).WithLeadingTrivia(Space));
            return lowered;
        }

        private static ExpressionSyntax Unparenthesized(ExpressionSyntax expression)
        {
            while (expression is ParenthesizedExpressionSyntax parenthesized)
                expression = parenthesized.Expression;

            return expression;
        }

        // Whether the operator is lowered: the built-in logical operator, a left operand that declares no variable, and a
        // parking call in the right operand that is blocked here and would move (or await in place) in the store the
        // lowering writes for it, its earlier calls spilled by M1, or under an inner operator that is itself lowered.
        private bool Lowerable(BinaryExpressionSyntax op)
        {
            if (!(op.IsKind(SyntaxKind.LogicalAndExpression) || op.IsKind(SyntaxKind.LogicalOrExpression)) ||
                m_model.GetSymbolInfo(op).Symbol is IMethodSymbol { MethodKind: MethodKind.UserDefinedOperator } ||
                op.Left.DescendantNodesAndSelf().Any(node => node is DeclarationExpressionSyntax or DeclarationPatternSyntax or RecursivePatternSyntax or VarPatternSyntax))
                return false;

            foreach (InvocationExpressionSyntax call in op.Right.DescendantNodesAndSelf(node => node is not AnonymousFunctionExpressionSyntax).OfType<InvocationExpressionSyntax>())
            {
                if (!m_run.Sites.TryGetValue(call, out Site? site) || site.Go != GoKind.None || !m_run.ShouldAwait(site) ||
                    !RefLikeBefore(call, out bool movableHere) || movableHere)
                    continue;

                SyntaxNode? outerRoot = m_lowerRoot;
                List<InvocationExpressionSyntax>? outerPlan = m_plan;

                m_lowerRoot = op.Right;
                m_plan = [];

                try
                {
                    if (!RefLikeBefore(call, out bool movableLowered) || movableLowered)
                        return true;

                    m_plan = outerPlan;

                    if (Unparenthesized(op.Right) is BinaryExpressionSyntax inner && Lowerable(inner))
                        return true;
                }
                finally
                {
                    m_lowerRoot = outerRoot;
                    m_plan = outerPlan;
                }
            }

            return false;
        }

        // Writes the lowered operator into the temporary: its declaration (or, for an inner operator of a chain, a store)
        // from the left operand, then the if that stores the right operand, as Statements writes a statement: each moved
        // call on its own line followed by the live refs derived again, and the live refs again after an await in place.
        private void Lower(BinaryExpressionSyntax op, string temp, string? type, List<StatementSyntax> output)
        {
            List<StatementSyntax> outerSpills = m_spills;

            m_spills = [];
            ExpressionSyntax left = (ExpressionSyntax)Visit(op.Left)!;
            Flush(output);
            m_spills = outerSpills;

            output.Add(ParseStatement((type is null ? "" : type + " ") + temp + " = " + left.WithoutTrivia().ToFullString() + ";"));

            SyntaxNode? outerRoot = m_lowerRoot;
            List<StatementSyntax> body = [];

            m_lowerRoot = op.Right;

            if (Unparenthesized(op.Right) is BinaryExpressionSyntax inner && Lowerable(inner))
            {
                Lower(inner, temp, null, body);
            }
            else
            {
                PlanEarlierSpills(op.Right);

                int before = m_awaits;

                m_spills = [];
                ExpressionSyntax right = (ExpressionSyntax)Visit(op.Right)!;
                Flush(body);
                m_spills = outerSpills;

                body.Add(ParseStatement(temp + " = " + right.WithoutTrivia().ToFullString() + ";"));

                if (m_awaits != before)
                    body.AddRange(Live(TriviaList(Space)));
            }

            m_lowerRoot = outerRoot;

            output.Add(ParseStatement("if (" + (op.IsKind(SyntaxKind.LogicalOrExpression) ? "!" : "") + temp + ") { " +
                                      string.Join(" ", body.Select(statement => statement.WithoutTrivia().ToFullString())) + " }"));

            void Flush(List<StatementSyntax> into)
            {
                foreach (StatementSyntax spill in m_spills)
                {
                    into.Add(spill);
                    into.AddRange(Live(TriviaList(Space)));
                }
            }
        }

        // M1's by-value test (P3, MUST 1 and SHOULD 4a): a spill copies the call's result into a temporary, so the call
        // must not return by ref (`ref` or `ref readonly`) nor be passed by ref (a `ref`, `in` or `out` argument); its
        // result must not be ref-like (a ref struct cannot live across the await, CS4007); and it must declare no variable
        // (an `out var` or a pattern designation would move to the spill's scope). A by-value struct result that is the
        // receiver of a member is a fresh value either way: C# copies such a receiver into a hidden temporary, and a
        // `this ref` extension cannot take it at all (net's `netip.AddrFrom16(sa.Addr).WithZone(zoneCache.name(…))`).
        private bool SpillableEarlier(InvocationExpressionSyntax call)
        {
            if (m_model.GetSymbolInfo(call).Symbol is not IMethodSymbol { ReturnsVoid: false, ReturnsByRef: false, ReturnsByRefReadonly: false } method ||
                method.ReturnType.IsRefLikeType)
                return false;

            SyntaxNode? parent = call.Parent;

            while (parent is ParenthesizedExpressionSyntax or CastExpressionSyntax)
                parent = parent.Parent;

            if (parent is ArgumentSyntax argument && !argument.RefKindKeyword.IsKind(SyntaxKind.None))
                return false;

            return !call.DescendantNodes().Any(node => node is DeclarationExpressionSyntax or DeclarationPatternSyntax or RecursivePatternSyntax or VarPatternSyntax or StackAllocArrayCreationExpressionSyntax);
        }

        // M1: a planned call that does not park, spilled ahead into its own temporary.
        private SyntaxNode SpillEarlier(InvocationExpressionSyntax node)
        {
            ExpressionSyntax visited = (ExpressionSyntax)base.VisitInvocationExpression(node)!;
            string temp = "ᴛtwin" + ++m_temps;

            m_spilled.Add(node);
            m_spills.Add(ParseStatement("var " + temp + " = " + visited.WithoutTrivia().ToFullString() + ";"));
            Spills++;

            return IdentifierName(temp).WithLeadingTrivia(node.GetLeadingTrivia()).WithTrailingTrivia(node.GetTrailingTrivia());
        }

        // M:N row 19, M2 (DESIGN-mn-row19-movability.md): the converter's form of a Go interface conversion of a variable,
        // `io.Writer(&buf)`, is a generated adapter over it (`new bytes_BufferжWriter(Ꮡbuf)`, `new fmt_StateᴠWriter(s)`),
        // whose constructor only stores its operand. gc converts after a later call in the same statement (go1.26.11: a
        // pointer, an interface variable and a value read the call's write when the call is not inlined, and a parking
        // call never is), so an adapter over a pure read is a pure read. An adapter is recognized against go2cs-gen's own
        // output: one emitted in another assembly implements golib's IGoAdapter; one emitted beside this code is not yet
        // in the compilation the rewriter reads, so it is named by a GoImplement record of this assembly whose source type
        // is the operand's (through ж<T> for a pointer record) and whose interface ends the adapter's name.
        private bool IsAdapterOverPureRead(ObjectCreationExpressionSyntax creation)
        {
            if (creation.ArgumentList is not { Arguments: [{ RefKindKeyword.RawKind: (int)SyntaxKind.None } argument] } || creation.Initializer is not null ||
                !IsPureRead(argument.Expression))
                return false;

            ITypeSymbol? created = m_model.GetTypeInfo(creation).Type;

            if (created is null)
                return false;

            if (created.TypeKind != TypeKind.Error)
                return created.AllInterfaces.Any(contract => contract is { Name: "IGoAdapter", ContainingNamespace: { Name: "go", ContainingNamespace.IsGlobalNamespace: true } });

            if (m_model.GetTypeInfo(argument.Expression).Type is not { } operand)
                return false;

            foreach (AttributeData record in m_model.Compilation.Assembly.GetAttributes())
            {
                if (record.AttributeClass is not { Name: "GoImplementAttribute", TypeArguments: [{ } source, { } contract] })
                    continue;

                bool pointer = record.NamedArguments.Any(named => named is { Key: "Pointer", Value.Value: true });

                ITypeSymbol? wrapped = pointer
                    ? operand is INamedTypeSymbol { Name: "ж", TypeArguments: [{ } element] } ? element : null
                    : operand;

                if (wrapped is not null && SymbolEqualityComparer.Default.Equals(wrapped, source) && created.Name.EndsWith(contract.Name, System.StringComparison.Ordinal))
                    return true;
            }

            return false;
        }

        // M:N row 19, M7 (DESIGN-mn-row19-movability.md): a converted Go constant is a constant. The converter emits a typed
        // Go constant as a static expression-bodied property over a literal (go/types' `VarKind LocalVar => 2`), for which
        // Roslyn reports no constant value; reading it runs no code a call could observe. A `default` literal is the
        // zero value and runs no code either. A Go string constant is a ref readonly property over a static readonly field
        // (`nodeTVˢ => ref nodeTVˢᵇ`, and time's `RFC3339` across assemblies): IsPureRead admits that as a read.
        private bool IsConvertedConstant(ExpressionSyntax expression)
        {
            if (expression.IsKind(SyntaxKind.DefaultLiteralExpression) || expression is DefaultExpressionSyntax)
                return true;

            if (expression is not (IdentifierNameSyntax or MemberAccessExpressionSyntax) ||
                m_model.GetSymbolInfo(expression).Symbol is not IPropertySymbol { IsStatic: true, SetMethod: null, ReturnsByRef: false, ReturnsByRefReadonly: false } property)
                return false;

            foreach (SyntaxReference reference in property.DeclaringSyntaxReferences)
            {
                if (reference.GetSyntax() is PropertyDeclarationSyntax { ExpressionBody.Expression: { } body } && IsLiteral(body))
                    return true;
            }

            return false;

            static bool IsLiteral(ExpressionSyntax body) => body switch
            {
                LiteralExpressionSyntax => true,
                ParenthesizedExpressionSyntax parenthesized => IsLiteral(parenthesized.Expression),
                CastExpressionSyntax cast => IsLiteral(cast.Expression),
                PrefixUnaryExpressionSyntax unary => IsLiteral(unary.Operand),
                _ => false
            };
        }

        // Stage (c): whether a ref local is read LATER in the call's statement than the call (math/big's
        // `@new<Float>().SetPrec(n).SetMode(x.mode)`, crypto/rsa's `encryptOAEP(opts.Hash.New(), opts.Hash.New(), …)`).
        // Awaited in place, the ref would be read after the await, before Rule R derives it again at the next statement
        // (CS9217); spilled, the call runs first as it did, and the rest of the statement reads the ref derived again.
        // Inside a call that moves ahead of its statement (the spill's second rule, 12.4), only that call's own text runs
        // before the ref is derived again, so only it is scanned.
        private bool RefReadAfter(InvocationExpressionSyntax node, SyntaxNode? moved = null) => RefReadsAfter(node, moved).Any();

        // The reads RefReadAfter counts, in text order (the ref-blocked census names them).
        private IEnumerable<IdentifierNameSyntax> RefReadsAfter(InvocationExpressionSyntax node, SyntaxNode? moved = null)
        {
            if (m_current is null || !m_current.Span.Contains(node.Span))
                yield break;

            foreach (IdentifierNameSyntax name in m_current.DescendantNodes().OfType<IdentifierNameSyntax>())
            {
                if (moved is not null && !moved.Span.Contains(name.Span))
                    continue;

                // Only a read evaluated with the statement's own expression: one in a NESTED statement (a switch case,
                // an if body: MnMixedStorm's worker) comes after Rule R has derived the ref again.
                if (name.SpanStart >= node.Span.End && EvaluatedWith(name.Ancestors().OfType<StatementSyntax>().FirstOrDefault(), name, node) &&
                    IsRefLocal(m_model.GetSymbolInfo(name).Symbol))
                {
                    yield return name;
                }
            }
        }

        // Row 7, inline re-derivation: each read RefReadAfter counts, with its re-derivation source (the text after
        // ` = ref ` in its live re-derivation), or null when any of them has none.
        private List<(IdentifierNameSyntax read, string source)>? InlineSources(InvocationExpressionSyntax node, SyntaxNode? moved)
        {
            string[] live = [.. m_scopes.SelectMany(scope => scope)];
            List<(IdentifierNameSyntax, string)> sources = [];

            foreach (IdentifierNameSyntax read in RefReadsAfter(node, moved))
            {
                string prefix = read.Identifier.Text + " = ref ";
                string? rederive = live.LastOrDefault(entry => entry.StartsWith(prefix, System.StringComparison.Ordinal));

                if (rederive is null)
                    return null;

                sources.Add((read, rederive.Substring(prefix.Length).TrimEnd().TrimEnd(';')));
            }

            return sources.Count > 0 ? sources : null;
        }

        // The ref-blocked census: whether every ref local read after the call is one Rule S can derive again (it has a
        // live re-derivation), the precondition of deriving it again inline instead.
        private string RederivableReads(InvocationExpressionSyntax node, SyntaxNode? moved)
        {
            string[] names = RefReadsAfter(node, moved).Select(name => name.Identifier.Text).Distinct().ToArray();
            string[] live = [.. m_scopes.SelectMany(scope => scope)];
            string[] missing = names.Where(name => !live.Any(rederive => rederive.StartsWith(name + " = ref ", System.StringComparison.Ordinal))).ToArray();

            return missing.Length == 0 ? "rederivable" : "unrederivable(" + string.Join(",", missing) + ")";
        }

        // Whether a read owned by `owner` is evaluated with the awaited call, before any statement derives the refs again:
        // the statement in hand itself, or (row 7 piece 6, DATA-mn-row7-r5.md) an `else if` of its chain whose CONDITION
        // holds both the call and the read (archive/zip's checksumReader.Read, go/types' conversion). An else-if is a nested
        // IfStatement, so the read was not counted and the call was awaited in place: CS9217. Its body and any later
        // else-if are entered with the refs derived again (Rule H), so only its own condition counts.
        private bool EvaluatedWith(StatementSyntax? owner, SyntaxNode read, SyntaxNode call)
        {
            // The closure cure: a label is not a statement of its own (crypto/x509's `candidateLoop: foreach (…)`, whose
            // header reads `opts` after an await): the statement being visited is the one the labels wrap.
            StatementSyntax? visited = m_current;

            while (visited is LabeledStatementSyntax labeled)
                visited = labeled.Statement;

            if (ReferenceEquals(owner, m_current) || ReferenceEquals(owner, visited))
                return true;

            if (owner is not IfStatementSyntax nested || !nested.Condition.Span.Contains(read.Span) || !nested.Condition.Span.Contains(call.Span))
                return false;

            for (SyntaxNode current = nested; current.Parent is ElseClauseSyntax { Parent: IfStatementSyntax outer }; current = outer)
            {
                if (ReferenceEquals(outer, m_current) || ReferenceEquals(outer, visited))
                    return true;
            }

            return false;
        }

        // A ref local of the twin. N2: in a box twin the receiver is one too (the prologue's `ref var t = ref
        // Ꮡt.DerefOrNull()`), though the plain method's model binds it as the `this ref` parameter (closure arm N's
        // CS9217 in runtime's gcWork.putObjBatch).
        private bool IsRefLocal(ISymbol? symbol) =>
            symbol is ILocalSymbol { RefKind: not RefKind.None } ||
            Promoted is { } promotedLocals && symbol is ILocalSymbol { RefKind: RefKind.None } promotedLocal && promotedLocals.ContainsKey(promotedLocal.Name) &&
            SymbolEqualityComparer.Default.Equals(promotedLocal.ContainingSymbol, m_method) ||
            BoxReceiver is { } receiver && symbol is IParameterSymbol { Ordinal: 0, RefKind: RefKind.Ref, ContainingSymbol: IMethodSymbol { IsExtensionMethod: true } } parameter &&
            parameter.Name == receiver ||
            BoxParams is { } boxed && symbol is IParameterSymbol { RefKind: RefKind.Ref } boxedParameter &&
            SymbolEqualityComparer.Default.Equals(boxedParameter.ContainingSymbol, m_method) && boxed.Contains(boxedParameter.Name);

        // Whether an assignment's left side writes through a reference: a ref local, a member or element reached from
        // one, or a ref-returning property or call (the field-access generator's `GoFieldAccess.get_F(ж<T>)`); a
        // tuple's elements each count.
        private bool WritesThroughRef(ExpressionSyntax left)
        {
            if (left is TupleExpressionSyntax tuple)
                return tuple.Arguments.Any(argument => WritesThroughRef(argument.Expression));

            foreach (SyntaxNode node in left.DescendantNodesAndSelf())
            {
                if (node is not ExpressionSyntax expression)
                    continue;

                ISymbol? symbol = m_model.GetSymbolInfo(expression).Symbol;

                if (IsRefLocal(symbol))
                    return true;

                switch (symbol)
                {
                    case IPropertySymbol { ReturnsByRef: true }:
                    case IMethodSymbol { ReturnsByRef: true }:
                        return true;
                }
            }

            return false;
        }

        private static IdentifierNameSyntax Launcher(InvocationExpressionSyntax node) =>
            IdentifierName(Identifier("goǃtwin")).WithTriviaFrom(node.Expression);

        // goǃ(X, a, b) becomes goǃtwin(X, Xꞏtwin, a, b).
        private SyntaxNode GoGroup(InvocationExpressionSyntax node)
        {
            InvocationExpressionSyntax visited = (InvocationExpressionSyntax)base.VisitInvocationExpression(node)!;
            SeparatedSyntaxList<ArgumentSyntax> arguments = visited.ArgumentList.Arguments;
            List<SyntaxNodeOrToken> list = [arguments[0].WithoutTrailingTrivia(), Token(SyntaxKind.CommaToken).WithTrailingTrivia(Space), Argument(Rename(arguments[0].Expression.WithoutTrivia()))];

            for (int i = 1; i < arguments.Count; i++)
            {
                list.Add(arguments.GetSeparator(i - 1));
                list.Add(arguments[i]);
            }

            GoTwinned++;

            return visited.WithExpression(Launcher(node)).WithArgumentList(visited.ArgumentList.WithArguments(SeparatedList<ArgumentSyntax>(list)));
        }

        // goǃ(() => {...}) becomes goǃtwin(() => {...}, async () => {...}): the literal as it stands, then its
        // twin under a #line directive that puts it on the literal's own lines.
        private SyntaxNode GoLiteral(InvocationExpressionSyntax node)
        {
            ParenthesizedLambdaExpressionSyntax lambda = (ParenthesizedLambdaExpressionSyntax)node.ArgumentList.Arguments[0].Expression;
            ExpressionSyntax original = (ExpressionSyntax)Visit(lambda)!;

            // `go func(...) T { ... }(...)`: a goroutine drops its results, and goǃtwin takes no value-returning delegate, so
            // both halves return nothing, each return evaluating its value and discarding it (DiscardResults).
            // The result type is the literal's own symbol: the goǃ call around it does not bind (no value-returning rung), so
            // the call's symbol has nothing. A literal whose returns give inference nothing either (`return default;` alone,
            // no spelled type) reads void here or an error type: void leaves the literal as it was, and the build keeps the
            // missing-rung error it had before this rewrite; an error type is passed over the same way.
            ITypeSymbol? result = m_model.GetSymbolInfo(lambda).Symbol is IMethodSymbol { ReturnsVoid: false, ReturnType.TypeKind: not TypeKind.Error } literal ? literal.ReturnType : null;

            if (result is not null && original is ParenthesizedLambdaExpressionSyntax visited)
                original = DiscardResults(visited.WithReturnType(null), result);

            List<List<string>> scopes = m_scopes;
            int awaits = m_awaits;
            List<int> sites = m_sites, calls = m_calls;
            m_scopes = [];
            m_sites = [];
            m_calls = [];

            CSharpSyntaxNode body = (CSharpSyntaxNode)Visit(lambda.Body)!;
            List<int> literalSites = m_sites, literalCalls = m_calls;

            m_scopes = scopes;
            m_awaits = awaits;
            m_sites = sites;
            m_calls = calls;

            LinePosition start = lambda.SyntaxTree.GetLineSpan(lambda.Span).StartLinePosition;
            string directive = "\r\n#line " + (start.Line + 1) + " \"" + lambda.SyntaxTree.FilePath + "\"\r\n" + new string(' ', start.Character);

            ParenthesizedLambdaExpressionSyntax twinLambda = lambda.WithBody(body).WithoutTrivia();

            if (result is not null)
                twinLambda = DiscardResults(twinLambda.WithReturnType(null), result);

            ExpressionSyntax twin = StampLiteral(twinLambda
                    .WithModifiers(lambda.Modifiers.Add(Token(SyntaxKind.AsyncKeyword).WithTrailingTrivia(Space))), literalSites, literalCalls)
                .WithLeadingTrivia(ParseLeadingTrivia(directive));

            GoTwinned++;
            Literals++;

            // A literal with arguments (`go func(i int) { ... }(v)`): they follow the twin, as goǃtwin's ladder takes them.
            SeparatedSyntaxList<ArgumentSyntax> arguments = node.ArgumentList.Arguments;
            List<SyntaxNodeOrToken> list = [Argument(original.WithoutTrailingTrivia()), Token(SyntaxKind.CommaToken), Argument(twin)];

            for (int i = 1; i < arguments.Count; i++)
            {
                list.Add(arguments.GetSeparator(i - 1));
                list.Add((ArgumentSyntax)Visit(arguments[i])!);
            }

            return node.WithExpression(Launcher(node)).WithArgumentList(node.ArgumentList.WithArguments(SeparatedList<ArgumentSyntax>(list)));
        }

        // A value-returning go literal's half, made to return nothing: `return e;` becomes `{ T ᴛdrop = e; return; }` and an
        // expression body `e` becomes `{ T ᴛdrop = e; }`, on the line the value was on, so the value is still evaluated (its
        // calls run, its awaits park) and only the result is dropped. The declared T converts e as the return did and gives
        // a target-typed value (`default`, `null`, a tuple literal) its type. Not `_ = e`: the converter writes a blank Go
        // parameter as a real one named `_` (`(nint _) => ...`), and in its scope `_ =` assigns to it (CS0029). Each local
        // sits in its own block. Returns of nested lambdas and local functions are their own.
        private static ParenthesizedLambdaExpressionSyntax DiscardResults(ParenthesizedLambdaExpressionSyntax lambda, ITypeSymbol result)
        {
            string type = result.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);

            if (lambda.ExpressionBody is { } expression)
                return lambda.WithExpressionBody(null).WithBlock((BlockSyntax)ParseStatement("{ " + Discard(expression, type) + " }").WithTriviaFrom(expression));

            return lambda.Block is { } block ? lambda.WithBlock((BlockSyntax)new ResultDiscarder(type).Visit(block)!) : lambda;
        }

        // The value's own text, so a value written over several lines keeps them.
        private static string Discard(ExpressionSyntax value, string type) => type + " ᴛdrop = " + value.ToString() + ";";

        private sealed class ResultDiscarder(string type) : CSharpSyntaxRewriter
        {
            public override SyntaxNode? VisitReturnStatement(ReturnStatementSyntax node) =>
                node.Expression is { } value
                    ? ParseStatement("{ " + Discard((ExpressionSyntax)Visit(value)!, type) + " return; }").WithTriviaFrom(node)
                    : node;

            public override SyntaxNode? VisitParenthesizedLambdaExpression(ParenthesizedLambdaExpressionSyntax node) => node;

            public override SyntaxNode? VisitSimpleLambdaExpression(SimpleLambdaExpressionSyntax node) => node;

            public override SyntaxNode? VisitAnonymousMethodExpression(AnonymousMethodExpressionSyntax node) => node;

            public override SyntaxNode? VisitLocalFunctionStatement(LocalFunctionStatementSyntax node) => node;
        }

        // An interceptor is keyed on the call it was written for and does not reach a copy of that call, so a
        // string literal passed as an object is given its Go type here.
        public override SyntaxNode? VisitLiteralExpression(LiteralExpressionSyntax node)
        {
            if (!node.IsKind(SyntaxKind.StringLiteralExpression))
                return node;

            TypeInfo info = m_model.GetTypeInfo(node);

            if (info.Type?.SpecialType != SpecialType.System_String || info.ConvertedType?.SpecialType != SpecialType.System_Object)
                return node;

            return ParenthesizedExpression(CastExpression(ParseTypeName("global::go.@string"), node.WithoutTrivia())).WithTriviaFrom(node);
        }

        public override SyntaxNode? VisitParenthesizedLambdaExpression(ParenthesizedLambdaExpressionSyntax node)
        {
            if (PairLiteral(node) is { } pair)
                return pair;

            m_passive++;
            SyntaxNode? visited = base.VisitParenthesizedLambdaExpression(node);
            m_passive--;
            return visited;
        }

        public override SyntaxNode? VisitSimpleLambdaExpression(SimpleLambdaExpressionSyntax node)
        {
            if (PairLiteral(node) is { } pair)
                return pair;

            m_passive++;
            SyntaxNode? visited = base.VisitSimpleLambdaExpression(node);
            m_passive--;
            return visited;
        }

        // PB-5 (12.5): the one variable of a promoted stack local's declaration, or null.
        private string? PromotedName(StatementSyntax statement) =>
            m_passive == 0 && Promoted is { } promoted &&
            statement is LocalDeclarationStatementSyntax { Declaration: { Type: not RefTypeSyntax, Variables: [var variable] } } &&
            promoted.ContainsKey(variable.Identifier.ValueText) && m_model.GetDeclaredSymbol(variable) is ILocalSymbol
                ? variable.Identifier.ValueText
                : null;

        public override SyntaxNode? VisitLocalDeclarationStatement(LocalDeclarationStatementSyntax node)
        {
            if (PromotedName(node) is not { } name)
                return base.VisitLocalDeclarationStatement(node);

            LocalDeclarationStatementSyntax visited = (LocalDeclarationStatementSyntax)base.VisitLocalDeclarationStatement(node)!;
            ExpressionSyntax? init = visited.Declaration.Variables[0].Initializer?.Value;
            string type = Promoted![name].ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);
            string heap = "global::go.builtin.heap<" + type + ">(" + (init is null ? "" : init.WithoutTrivia().ToFullString() + ", ") + "out var Ꮡ" + name + ")";

            return ParseStatement("ref var " + Run.Local(name) + " = ref " + heap + ";").WithTriviaFrom(node);
        }

        public override SyntaxNode? VisitExpressionStatement(ExpressionStatementSyntax node)
        {
            if (m_passive == 0 && node.Expression is InvocationExpressionSyntax launch && m_run.Sites.TryGetValue(launch, out Site? goSite) &&
                goSite is { Active: true, Go: GoKind.Other } && GoPairLaunch(launch) is { } launched)
            {
                return ParseStatement(launched).WithTriviaFrom(node);
            }

            if (m_passive == 0 && node.Expression is InvocationExpressionSyntax call && m_run.Sites.TryGetValue(call, out Site? site) &&
                site is { Active: true, Delegate: true, Go: GoKind.None } && PairShape(call) is { } shape)
            {
                (string test, string twin, string plain, string? read) = BuildPairCall(call, shape);
                NotePairSite(call);
                string pairIf = "if (" + test + ") await " + twin + "; else " + plain + ";";

                // A field or element callee is read once, into a temp the test and the call share (the func-value fix).
                return ParseStatement(read is null ? pairIf : "{ " + read + " " + pairIf + " }").WithTriviaFrom(node);
            }

            return base.VisitExpressionStatement(node);
        }

        // Fix 6 of 9.3: `go f(args)` on a func value held by a local or parameter, in a twin: when f is pair-bound the
        // goroutine launches the pair's twin through goǃtwin (golib's unwrap names it by f's plain body), anything else
        // launches as before. A value-returning f and a ref argument keep today's launch. `defer f()` is untouched: a
        // deferred call runs in the frame's synchronous unwind.
        private string? GoPairLaunch(InvocationExpressionSyntax node)
        {
            SeparatedSyntaxList<ArgumentSyntax> arguments = node.ArgumentList.Arguments;

            if (!m_run.Pairs || node.Expression is not IdentifierNameSyntax { Identifier.Text: "goǃ" } ||
                arguments.Count is < 1 or > MaxGoArguments + 1 || arguments.Any(argument => !argument.RefKindKeyword.IsKind(SyntaxKind.None) || argument.NameColon is not null) ||
                arguments[0].Expression is not IdentifierNameSyntax callee ||
                m_model.GetTypeInfo(callee).Type is not INamedTypeSymbol { TypeKind: TypeKind.Delegate, DelegateInvokeMethod: { ReturnsVoid: true } invoke } type ||
                invoke.Parameters.Length != arguments.Count - 1 || Run.TwinDelegateType(type) is not { } twinType)
            {
                return null;
            }

            string name = callee.Identifier.Text;
            string rest = string.Concat(arguments.Skip(1).Select(argument => ", " + ((ExpressionSyntax)Visit(argument.Expression)!).WithoutTrivia().ToFullString()));
            string pairName = "ᴘpair" + ++m_temps;

            GoTwinned++;

            return "if (" + name + "?.Target is global::go.golib.GoFuncPair " + pairName + ") goǃtwin(" + name + ".Invoke, ((" + twinType + ")" +
                   pairName + ".Twin)" + rest + "); else goǃ(" + name + rest + ");";
        }

        // Whether a call through a func value takes the pair test, and its twin delegate type; no side effects.
        private (string TwinType, bool Void)? PairShape(InvocationExpressionSyntax node)
        {
            if (!m_run.Pairs || !Run.PairableCallee(node.Expression, m_model) ||
                m_model.GetTypeInfo(node.Expression).Type is not INamedTypeSymbol { TypeKind: TypeKind.Delegate } type ||
                Run.TwinDelegateType(type) is not { } twinType || RefLikeBefore(node, out _))
            {
                return null;
            }

            return (twinType, type.DelegateInvokeMethod!.ReturnsVoid);
        }

        // N3's D3 core, the CALL: a call through a func value held by a local or parameter (named once, so reading its
        // target and calling it see one value). Its target is tested for a pair -- once at the twin's entry for a
        // parameter never reassigned (HOISTED), else at the call -- and the twin, typed by the Go signature's canonical
        // twin delegate, is awaited; anything else is called as before. Null where the shape is not covered: the call
        // stays plain, as today.
        // The func-value fix: a FIELD or ELEMENT callee (t.run, fs[i], m[k]) is read once into a temp first (Read, a
        // statement the caller places ahead of the test), so the test and the call see one value and an index expression
        // runs once, in its own order before the arguments, as C# evaluates a delegate call's target first.
        // The VALUE path (renameDesignations) writes the arguments into both arms of ONE statement, `var ᴛtwinN = test ?
        // await twin(ARGS) : plain(ARGS);`, so a variable an argument declares (a pattern designation, `out var`) would be
        // declared twice in it (CS0128, CS0165 behind it). The twin arm's copy names each such variable `<name>ꞏd<N>`,
        // there and wherever the argument list reads it; the plain arm keeps the arguments as written. The void path's
        // arms are two statements, each its own scope, so it renames nothing.
        private (string Test, string Twin, string Plain, string? Read) BuildPairCall(InvocationExpressionSyntax node, (string TwinType, bool Void) shape,
            bool renameDesignations = false)
        {
            string twinType = shape.TwinType;
            string? read = null;
            string name;

            if (node.Expression is IdentifierNameSyntax identifier)
            {
                name = identifier.Identifier.Text;
            }
            else
            {
                name = "ᴛfv" + ++m_temps;
                read = "var " + name + " = " + ((ExpressionSyntax)Visit(node.Expression)!).WithoutTrivia().ToFullString() + ";";
            }

            List<SyntaxNode>? outer = m_noting;
            List<SyntaxNode> noted = m_noting = [];
            ArgumentListSyntax visited = ((ArgumentListSyntax)Visit(node.ArgumentList)!).WithoutTrivia();
            m_noting = outer;
            outer?.AddRange(noted);
            m_argSites = InPlaceSites(node, noted);
            string arguments = visited.ToFullString();
            string twinArguments = renameDesignations ? RenameDesignations(visited) : arguments;
            bool hoisted =read is null && m_blockBody && m_model.GetSymbolInfo(node.Expression).Symbol is IParameterSymbol parameter &&
                           SymbolEqualityComparer.Default.Equals(parameter.ContainingSymbol, m_method) && !m_aliases.Assigned(name);

            string pairName;
            string test;

            if (hoisted)
            {
                pairName = name + "ꞏpair";
                test = pairName + " is not null";

                if (!HoistedPairs.Contains(name))
                    HoistedPairs.Add(name);
            }
            else
            {
                pairName = "ᴘpair" + ++m_temps;
                test = name + "?.Target is global::go.golib.GoFuncPair " + pairName;
            }

            m_awaits++;
            m_pairAwaits++;
            Awaits++;
            m_run.PairTests++;

            return (test, "((" + twinType + ")" + pairName + ".Twin)" + twinArguments, name + arguments, read);
        }

        // [GoTwinOf] stamp (7d): the arguments are written into BOTH arms, so an await left in place in them (an awaited
        // call in an argument) is in the IL twice, numbered by the compiler in the twin arm, then the pair's own await,
        // then the plain arm. Its site was noted once, while the argument list was visited, before the pair's own;
        // NotePairSite notes the pair's await and then those sites again, in the order first noted. An await spilled
        // ahead of the statement (in m_spilled, or inside a call that is) is written once, and one in a lambda belongs to
        // that literal's own stamp; neither is copied.
        private List<SyntaxNode> m_argSites = [];

        private List<SyntaxNode> InPlaceSites(InvocationExpressionSyntax node, List<SyntaxNode> noted) =>
        [
            .. noted.Where(site => !site.AncestorsAndSelf().TakeWhile(ancestor => ancestor != node.ArgumentList).Any(ancestor =>
                ancestor is LambdaExpressionSyntax or AnonymousMethodExpressionSyntax or LocalFunctionStatementSyntax || m_spilled.Contains(ancestor)))
        ];

        private void NotePairSite(InvocationExpressionSyntax node)
        {
            List<SyntaxNode> copies = m_argSites;
            m_argSites = [];
            NoteSite(node);

            foreach (SyntaxNode site in copies)
                NoteSite(site);
        }

        // The twin arm's copy of a value call's arguments, each variable they declare renamed (BuildPairCall).
        private string RenameDesignations(ArgumentListSyntax arguments)
        {
            Dictionary<string, string> names = [];

            foreach (SingleVariableDesignationSyntax designation in arguments.DescendantNodes().OfType<SingleVariableDesignationSyntax>())
            {
                if (!names.ContainsKey(designation.Identifier.ValueText))
                    names[designation.Identifier.ValueText] = designation.Identifier.ValueText + "ꞏd" + ++m_temps;
            }

            return names.Count == 0 ? arguments.ToFullString() : new DesignationRenamer(names).Visit(arguments)!.ToFullString();
        }

        // A value call whose argument declares a variable pairs only if that variable's NAME appears nowhere else in the
        // enclosing block. The spill is a local declaration, so what it declares is in scope for the rest of the block: a
        // later read of the name would be unassigned on the twin path (the twin arm declares the renamed variable), and
        // a sibling statement declaring the same name would now collide with it. Such a call stays plain, as
        // SpillableEarlier leaves a call that declares. By name, not symbol: conservative, and never unsafe.
        private static bool PairDesignationsMovable(InvocationExpressionSyntax node)
        {
            HashSet<string> names = [.. node.ArgumentList.DescendantNodes().OfType<SingleVariableDesignationSyntax>().Select(designation => designation.Identifier.ValueText)];

            if (names.Count == 0)
                return true;

            SyntaxNode scope = node.Ancestors().OfType<BlockSyntax>().FirstOrDefault() ?? node.Ancestors().Last();
            TextSpan own = node.ArgumentList.Span;

            return !scope.DescendantTokens().Any(token => token.IsKind(SyntaxKind.IdentifierToken) && names.Contains(token.ValueText) && !own.Contains(token.Span));
        }

        // Renames the declared variables of one argument list and their uses in it. A member name (`x.v`, `?.v`) and a
        // named argument's label (`v: …`) are not uses.
        private sealed class DesignationRenamer(Dictionary<string, string> names) : CSharpSyntaxRewriter
        {
            public override SyntaxNode? VisitSingleVariableDesignation(SingleVariableDesignationSyntax node) =>
                names.TryGetValue(node.Identifier.ValueText, out string? name) ? node.WithIdentifier(Identifier(name).WithTriviaFrom(node.Identifier)) : node;

            public override SyntaxNode? VisitIdentifierName(IdentifierNameSyntax node) =>
                !names.TryGetValue(node.Identifier.ValueText, out string? name) ||
                node.Parent is MemberAccessExpressionSyntax access && access.Name == node ||
                node.Parent is MemberBindingExpressionSyntax or NameColonSyntax
                    ? node
                    : node.WithIdentifier(Identifier(name).WithTriviaFrom(node.Identifier));
        }

        // N3's D3 core, the PAIR: a literal in this twin body whose body can park -- awaits from pair tests do not count,
        // since a literal is never paired for calling a func value (the caller rule's question) -- becomes its plain and
        // twin lambdas in one expression (so C# gives them one closure), handed out as its own delegate type bound to the
        // pair's Invoke. An expression body pairs too: it is how the converter spells a bound method value (fix 2 of 9.3),
        // the receiver snapshotted once into a local both halves capture. A goǃ literal is the go statement's (GoLiteral);
        // a signature that cannot carry a twin stays plain.
        private ExpressionSyntax? PairLiteral(LambdaExpressionSyntax node)
        {
            if (!m_run.Pairs || m_passive > 0 || node.Modifiers.Any(SyntaxKind.AsyncKeyword) ||
                node.Parent is ArgumentSyntax { Parent: ArgumentListSyntax { Parent: InvocationExpressionSyntax { Expression: IdentifierNameSyntax { Identifier.Text: "goǃ" } } } } ||
                m_model.GetTypeInfo(node).ConvertedType is not INamedTypeSymbol { TypeKind: TypeKind.Delegate } type ||
                Run.TwinDelegateType(type) is not { } twinType)
            {
                return null;
            }

            List<List<string>> scopes = m_scopes;
            int awaits = m_awaits, pairAwaits = m_pairAwaits, weakAwaits = m_weakAwaits, totalAwaits = Awaits, temps = m_temps, tests = m_run.PairTests;
            List<string> hoisted = [.. HoistedPairs];
            List<int> sites = m_sites, calls = m_calls;
            int refBlocked = RefBlocked, refBlockedRows = RefBlockedRows.Count, guardPlainRows = PairGuardPlainRows.Count;
            m_scopes = [];
            m_awaits = 0;
            m_pairAwaits = 0;
            m_weakAwaits = 0;
            m_sites = [];
            m_calls = [];

            CSharpSyntaxNode body = (CSharpSyntaxNode)Visit(node.Body)!;
            bool parks = m_awaits - m_pairAwaits - m_weakAwaits > 0;
            List<int> literalSites = m_sites, literalCalls = m_calls;

            m_scopes = scopes;
            m_awaits = awaits;
            m_pairAwaits = pairAwaits;
            m_weakAwaits = weakAwaits;
            m_sites = sites;
            m_calls = calls;

            if (!parks)
            {
                // Not can-park: undo what the twin visit counted, and leave the literal plain. The ref-blocked rows go
                // back too: a call the discarded visit found ref-blocked is a plain call in a plain literal, not a block
                // (row 19: crypto/tls's five `() => recv.New()` literals read as ref-blocked after ruling 2 left them plain).
                Awaits = totalAwaits;
                RefBlocked = refBlocked;
                RefBlockedRows.RemoveRange(refBlockedRows, RefBlockedRows.Count - refBlockedRows);
                PairGuardPlainRows.RemoveRange(guardPlainRows, PairGuardPlainRows.Count - guardPlainRows);
                m_temps = temps;
                m_run.PairTests = tests;
                HoistedPairs.Clear();
                HoistedPairs.AddRange(hoisted);
                return null;
            }

            m_passive++;
            ExpressionSyntax plain = (ExpressionSyntax)(node is ParenthesizedLambdaExpressionSyntax parenthesized
                ? base.VisitParenthesizedLambdaExpression(parenthesized)!
                : base.VisitSimpleLambdaExpression((SimpleLambdaExpressionSyntax)node)!);
            m_passive--;

            LinePosition start = node.SyntaxTree.GetLineSpan(node.Span).StartLinePosition;
            string directive = "\r\n#line " + (start.Line + 1) + " \"" + node.SyntaxTree.FilePath + "\"\r\n" + new string(' ', start.Character);

            ExpressionSyntax twin = StampLiteral(node.WithBody(body).WithoutTrivia()
                    .WithModifiers(node.Modifiers.Add(Token(SyntaxKind.AsyncKeyword).WithTrailingTrivia(Space))), literalSites, literalCalls)
                .WithLeadingTrivia(ParseLeadingTrivia(directive));

            // C3 (approved 2026-11-15, 79437adb79): a literal with an EXPLICIT return type (`(uint32, error) () => {…}`)
            // keeps it on the plain half; the twin half returns the task of it, as its twin delegate does (CS8934).
            if (twin is ParenthesizedLambdaExpressionSyntax { ReturnType: { } declared } typed)
            {
                IMethodSymbol invoke = type.DelegateInvokeMethod!;
                string task = invoke.ReturnsVoid
                    ? "global::go.golib.GoTask"
                    : "global::go.golib.GoTask<" + invoke.ReturnType.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat) + ">";

                twin = typed.WithReturnType(ParseTypeName(task).WithTriviaFrom(declared));
            }

            string plainType = type.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);
            string pairClass = m_run.PairClass(type, twinType);

            m_run.PairsMade++;
            Literals++;

            string pairInvoke = "new " + pairClass + "(" + plain.WithoutTrivia().ToFullString() + ", " + twin.ToFullString() + ").Invoke";

            // Fix 5: the sole argument of the converter's `new D(literal)` binds that creation to the pair itself, never a
            // delegate over a delegate (whose target would hide the pair from the call test).
            if (node.Parent is ArgumentSyntax { Parent: ArgumentListSyntax { Arguments.Count: 1, Parent: ObjectCreationExpressionSyntax creation } } &&
                SymbolEqualityComparer.Default.Equals(m_model.GetTypeInfo(creation).Type, type))
            {
                return ParseExpression(pairInvoke).WithTriviaFrom(node);
            }

            return ParseExpression("new " + plainType + "(" + pairInvoke + ")").WithTriviaFrom(node);
        }

        public override SyntaxNode? VisitObjectCreationExpression(ObjectCreationExpressionSyntax node) =>
            PairGroup(node) ?? base.VisitObjectCreationExpression(node);

        // Fix 5: the converter's `new D(F)` over a STATIC function that can park becomes a pair of F and its twin, in this
        // twin body. A bound or generic method group, or a signature that cannot carry a twin, stays as it is.
        private ExpressionSyntax? PairGroup(ObjectCreationExpressionSyntax node)
        {
            if (!m_run.Pairs || m_passive > 0 || node.Initializer is not null || node.ArgumentList is not { Arguments.Count: 1 } list ||
                m_model.GetTypeInfo(node).Type is not INamedTypeSymbol { TypeKind: TypeKind.Delegate } type ||
                Run.TwinDelegateType(type) is not { } twinType)
            {
                return null;
            }

            ExpressionSyntax argument = list.Arguments[0].Expression;

            if (argument is not (IdentifierNameSyntax or MemberAccessExpressionSyntax) ||
                m_model.GetSymbolInfo(argument).Symbol is not IMethodSymbol { IsStatic: true, MethodKind: MethodKind.Ordinary, ReducedFrom: null, IsGenericMethod: false } method ||
                !m_run.CanPark(Run.Normalize(method)))
            {
                return null;
            }

            return StaticPair(argument, node, method, type, twinType);
        }

        public override SyntaxNode? VisitIdentifierName(IdentifierNameSyntax node) =>
            m_inline.TryGetValue(node, out string? source)
                ? ParenthesizedExpression(ParseExpression(source)).WithTriviaFrom(node)
                : PairImplicitGroup(node) ?? base.VisitIdentifierName(node);

        public override SyntaxNode? VisitMemberAccessExpression(MemberAccessExpressionSyntax node) =>
            PairImplicitGroup(node) ?? base.VisitMemberAccessExpression(node);

        // The func-value fix: a method group the converter hands to a delegate-typed slot WITHOUT `new D(F)` (a struct
        // literal's field, `new("receive", rowReceive)`; a slice literal's element, `[rowReceive, rowWait]`; an argument)
        // is the same func value as fix 5's `new D(F)`, so it becomes the same pair. Without it, a table-driven main (MnTableMain)
        // was twinned by the caller rule and still held its carrier: the stored delegates were plain, so the pair test
        // found none and called them plain (MnTableMain: steps=1 parks=0 thread-blocks=2).
        private ExpressionSyntax? PairImplicitGroup(ExpressionSyntax node)
        {
            // A call's own target, the name half of a member access (the whole access is visited instead), and nameof are
            // not implicit conversions to pair here.
            if (!m_run.Pairs || m_passive > 0 || node.SyntaxTree != m_model.SyntaxTree ||
                node.Parent is InvocationExpressionSyntax invocation && invocation.Expression == node ||
                node.Parent is MemberAccessExpressionSyntax access && access.Name == node ||
                node.Parent is ArgumentSyntax { Parent: ArgumentListSyntax { Parent: InvocationExpressionSyntax { Expression: IdentifierNameSyntax { Identifier.ValueText: "nameof" } } } })
            {
                return null;
            }

            if (m_model.GetSymbolInfo(node).Symbol is not IMethodSymbol { IsStatic: true, MethodKind: MethodKind.Ordinary, ReducedFrom: null, IsGenericMethod: false } method ||
                m_model.GetTypeInfo(node).ConvertedType is not INamedTypeSymbol { TypeKind: TypeKind.Delegate } type ||
                Run.TwinDelegateType(type) is not { } twinType ||
                !m_run.CanPark(Run.Normalize(method)))
            {
                return null;
            }

            // Fix 5's own `new D(F)` (the creation IS the delegate: PairGroup's) is not paired twice. Any other one-argument
            // creation is a struct literal (Go `job{run: work}` -> `new job(work)`), whose argument is an implicit group like
            // any other: decided by the creation's type, as the literal path decides it, never by the argument count.
            if (node.Parent is ArgumentSyntax { Parent: ArgumentListSyntax { Arguments.Count: 1, Parent: ObjectCreationExpressionSyntax creation } } &&
                SymbolEqualityComparer.Default.Equals(m_model.GetTypeInfo(creation).Type, type))
            {
                return null;
            }

            // A func value handed to a golib builtin (`goǃ(F, …)`, a defer) is that builtin's own twin machinery's to
            // place; the pair is for a value the program stores and calls itself.
            if (node.Parent is ArgumentSyntax { Parent: ArgumentListSyntax { Parent: InvocationExpressionSyntax call } } &&
                m_model.GetSymbolInfo(call).Symbol is IMethodSymbol { ContainingType: { Name: "builtin", ContainingNamespace.Name: "go" } })
            {
                return null;
            }

            return StaticPair(node, node, method, type, twinType);
        }

        // The pair of static function `method` (named by `argument`) and its twin, as a `type` delegate bound to the pair's
        // Invoke, in place of `replaced`: fix 5's `new D(F)` and the fix's implicit group alike.
        private ExpressionSyntax StaticPair(ExpressionSyntax argument, SyntaxNode replaced, IMethodSymbol method, INamedTypeSymbol type, string twinType)
        {
            ExpressionSyntax node = (ExpressionSyntax)replaced;
            string plainType = type.ToDisplayString(SymbolDisplayFormat.FullyQualifiedFormat);
            string group = argument.WithoutTrivia().ToFullString();
            string pair = "new " + plainType + "(new " + m_run.PairClass(type, twinType) + "(" + group + ", " + Rename(argument.WithoutTrivia()).ToFullString() + ").Invoke)";

            // Made ONCE per function and delegate type: a field of this twin's own class, filled on first use (a race only
            // makes a second, equal pair). Where the class cannot hold a field, the pair is made per conversion.
            if (m_method?.ContainingType is { TypeKind: TypeKind.Class or TypeKind.Struct } owner)
            {
                (string cache, bool isNew) = m_run.StaticPairCache(owner, method, type);

                if (isNew)
                {
                    m_run.PairsMade++;
                    CacheFields.Add("private static " + plainType + "? " + cache + ";");
                }

                return ParseExpression("(" + cache + " ??= " + pair + ")").WithTriviaFrom(node);
            }

            m_run.PairsMade++;
            return ParseExpression(pair).WithTriviaFrom(node);
        }

        public override SyntaxNode? VisitAnonymousMethodExpression(AnonymousMethodExpressionSyntax node)
        {
            m_passive++;
            SyntaxNode? visited = base.VisitAnonymousMethodExpression(node);
            m_passive--;
            return visited;
        }

        public override SyntaxNode? VisitLocalFunctionStatement(LocalFunctionStatementSyntax node)
        {
            m_passive++;
            SyntaxNode? visited = base.VisitLocalFunctionStatement(node);
            m_passive--;
            return visited;
        }

        // ---- ref locals ----

        private void Register(StatementSyntax statement)
        {
            if (PromotedName(statement) is { } promoted)
            {
                m_scopes[m_scopes.Count - 1].Add(Run.Local(promoted) + " = ref Ꮡ" + promoted + ".ValueSlot;");
                return;
            }

            string? rederive = m_aliases.Rederive(statement, out string? name);

            if (name is null)
                return;

            if (rederive is null)
                Unrederivable++;
            else
                m_scopes[m_scopes.Count - 1].Add(rederive);
        }

        private List<StatementSyntax> Live(SyntaxTriviaList leading)
        {
            List<StatementSyntax> live = [];

            foreach (string rederive in m_scopes.SelectMany(scope => scope))
                live.Add(ParseStatement(rederive).WithLeadingTrivia(live.Count == 0 ? leading : TriviaList(Space)));

            return live;
        }

        private static bool IsJump(StatementSyntax statement) =>
            statement is ReturnStatementSyntax or BreakStatementSyntax or ContinueStatementSyntax or GotoStatementSyntax or ThrowStatementSyntax or YieldStatementSyntax;

        // Rule R: a statement that awaited is followed, on its own line, by every live ref local derived again.
        private SyntaxList<StatementSyntax> Statements(SyntaxList<StatementSyntax> statements)
        {
            m_scopes.Add([]);

            // N2: the box twin's receiver is a ref local over the box, declared by the prologue before the body.
            if (BoxReceiver is { } receiver && !m_boxSeeded)
            {
                m_boxSeeded = true;
                m_scopes[^1].Add(Run.Local(receiver) + " = ref " + (m_run.BoxCopy ? "ᴛcopy" + receiver : "Ꮡ" + receiver + ".DerefOrNull()") + ";");
            }

            // byref-param: each boxed parameter likewise.
            if (BoxParams is { } boxedParams && !m_paramsSeeded)
            {
                m_paramsSeeded = true;

                foreach (string name in boxedParams)
                    m_scopes[^1].Add(Run.Local(name) + " = ref " + (m_run.BoxCopy ? "ᴛcopy" + name : "Ꮡ" + name + ".DerefOrNull()") + ";");
            }
            List<StatementSyntax> result = [];

            foreach (StatementSyntax statement in statements)
            {
                int before = m_awaits;
                StatementSyntax? outer = m_current;
                List<StatementSyntax> outerSpills = m_spills;

                m_current = statement;
                m_spills = [];

                PlanEarlierSpills(statement);

                List<StatementSyntax>? lowered = LowerLogical(statement);
                StatementSyntax visited = lowered is null ? (StatementSyntax)Visit(statement)! : lowered[^1];
                List<StatementSyntax> spills = m_spills;

                m_current = outer;
                m_spills = outerSpills;

                // Rule S: a call that moved ahead of its statement stands before it on the statement's own line,
                // and the live ref locals are derived again after EACH moved call (stage (c): crypto/rsa's
                // `encryptOAEP(opts.Hash.New(), opts.Hash.New(), …)` moves two, and the second reads `opts`).
                if (spills.Count > 0)
                {
                    SyntaxTriviaList leading = visited.GetLeadingTrivia();

                    // A LABELED statement's labels move onto its first moved call, so a
                    // `goto L` runs the moved calls again, as it ran them in the statement (`retry: for u.init(); …` with
                    // a parking init: `retry: await …initꞏtwin(…); … for (; …)`, never `await …; retry: for (; …)`).
                    List<LabeledStatementSyntax> labels = [];

                    while (visited is LabeledStatementSyntax labeled)
                    {
                        labels.Add(labeled);
                        visited = labeled.Statement;
                    }

                    spills[0] = spills[0].WithLeadingTrivia(labels.Count > 0 ? visited.GetLeadingTrivia() : leading);

                    for (int i = labels.Count - 1; i >= 0; i--)
                        spills[0] = labels[i].WithStatement(spills[0]);

                    spills[0] = spills[0].WithLeadingTrivia(leading);

                    for (int i = 1; i < spills.Count; i++)
                        spills[i] = spills[i].WithLeadingTrivia(Space);

                    foreach (StatementSyntax spill in spills)
                    {
                        result.Add(spill);
                        result.AddRange(Live(TriviaList(Space)));
                    }

                    visited = visited.WithLeadingTrivia(Space);
                }

                // M9: the lowered operator's temporary and its if stand before the statement that reads the temporary.
                if (lowered is not null)
                    result.AddRange(lowered.Take(lowered.Count - 1));

                Register(statement);

                List<StatementSyntax> live = m_awaits != before && !IsJump(statement) ? Live(TriviaList(Space)) : [];

                if (live.Count == 0)
                {
                    result.Add(visited);
                    continue;
                }

                result.Add(visited.WithoutTrailingTrivia());
                live[live.Count - 1] = live[live.Count - 1].WithTrailingTrivia(visited.GetTrailingTrivia());
                result.AddRange(live);
            }

            m_scopes.RemoveAt(m_scopes.Count - 1);

            return List(result);
        }

        public override SyntaxNode? VisitBlock(BlockSyntax node)
        {
            if (m_passive > 0)
                return base.VisitBlock(node);

            return node.WithStatements(Statements(node.Statements));
        }

        // Rule H: a body entered after its header awaited starts with the live ref locals derived again.
        private StatementSyntax Enter(StatementSyntax body)
        {
            if (body is BlockSyntax block)
            {
                if (block.Statements.Count == 0)
                    return body;

                List<StatementSyntax> entry = Live(block.Statements[0].GetLeadingTrivia());

                if (entry.Count == 0)
                    return body;

                entry.Add(block.Statements[0].WithLeadingTrivia(Space));
                entry.AddRange(block.Statements.Skip(1));

                return block.WithStatements(List(entry));
            }

            List<StatementSyntax> wrapped = Live(TriviaList(Space));

            if (wrapped.Count == 0)
                return body;

            wrapped.Add(body.WithoutTrivia().WithLeadingTrivia(Space));

            return Block(Token(SyntaxKind.OpenBraceToken).WithLeadingTrivia(body.GetLeadingTrivia()), List(wrapped),
                Token(SyntaxKind.CloseBraceToken).WithLeadingTrivia(Space).WithTrailingTrivia(body.GetTrailingTrivia()));
        }

        // How many awaits the header expressions of the statement in hand raised.
        private int HeaderAwaits;

        private TNode? Head<TNode>(TNode? node) where TNode : SyntaxNode
        {
            int before = m_awaits;
            TNode? visited = (TNode?)Visit(node);
            HeaderAwaits += m_awaits - before;
            return visited;
        }

        public override SyntaxNode? VisitIfStatement(IfStatementSyntax node)
        {
            if (m_passive > 0)
                return base.VisitIfStatement(node);

            HeaderAwaits = 0;
            ExpressionSyntax condition = Head(node.Condition)!;
            bool stale = HeaderAwaits > 0;
            StatementSyntax statement = (StatementSyntax)Visit(node.Statement)!;
            ElseClauseSyntax? otherwise = (ElseClauseSyntax?)Visit(node.Else);

            if (stale)
            {
                statement = Enter(statement);
                otherwise = otherwise?.WithStatement(Enter(otherwise.Statement));
            }

            return node.WithCondition(condition).WithStatement(statement).WithElse(otherwise);
        }

        public override SyntaxNode? VisitWhileStatement(WhileStatementSyntax node)
        {
            if (m_passive > 0)
                return base.VisitWhileStatement(node);

            HeaderAwaits = 0;
            ExpressionSyntax condition = Head(node.Condition)!;
            bool stale = HeaderAwaits > 0;
            StatementSyntax statement = (StatementSyntax)Visit(node.Statement)!;

            return node.WithCondition(condition).WithStatement(stale ? Enter(statement) : statement);
        }

        public override SyntaxNode? VisitDoStatement(DoStatementSyntax node)
        {
            if (m_passive > 0)
                return base.VisitDoStatement(node);

            StatementSyntax statement = (StatementSyntax)Visit(node.Statement)!;
            HeaderAwaits = 0;
            ExpressionSyntax condition = Head(node.Condition)!;

            return node.WithCondition(condition).WithStatement(HeaderAwaits > 0 ? Enter(statement) : statement);
        }

        public override SyntaxNode? VisitForStatement(ForStatementSyntax node)
        {
            if (m_passive > 0)
                return base.VisitForStatement(node);

            HeaderAwaits = 0;
            VariableDeclarationSyntax? declaration = Head(node.Declaration);
            // The closure cure: an awaited initializer cannot stay in the header (C# parses `for (await f(), …` as a declaration
            // of a type named `await`), so when one awaits, EVERY initializer moves, in order, into the statement prelude
            // (Rule S's spills): they run once, before the loop, as the header ran them, and the live ref locals are
            // derived again after each. runtime's unwinder loops, `for (Ꮡu.initAt(…); u.valid(); Ꮡu.next())`. A DECLARING
            // initializer (go/internal/gcimporter's `for ((nint i, nint n) = (0, r.Len()); …)`) stays in the header: its
            // await is nested, so it parses, and moved before the loop its variables would leave the loop's scope (CS0136).
            // The converter writes at most ONE initializer (Go's for has one init statement); the list form is C#'s. Under a
            // label, the statement list moves the labels onto the first moved initializer, so a goto re-runs it.
            int initialAwaits = m_awaits;
            List<ExpressionSyntax> started = [.. node.Initializers.Select(item => Head(item)!)];
            SeparatedSyntaxList<ExpressionSyntax> initializers = SeparatedList(started, node.Initializers.GetSeparators());
            bool declaring = node.Initializers.Any(item => item.DescendantNodesAndSelf().OfType<DeclarationExpressionSyntax>().Any());

            if (m_awaits > initialAwaits && !declaring)
            {
                m_spills.AddRange(started.Select(item => (StatementSyntax)ExpressionStatement(item.WithoutTrivia())));
                initializers = default;
            }

            ExpressionSyntax? condition = Head(node.Condition);

            // Row 7 piece 6 (DATA-mn-row7-r5.md): an iterator that awaited is followed, IN the iterator list, by the live
            // ref locals derived again (`await Ꮡp.nextꞏtwin(), p = ref Ꮡp.DerefOrNull()`), so the condition reads them
            // fresh. The iterator stays the loop's own, so a `continue` and a labeled `goto continue_x` still run it.
            List<ExpressionSyntax> stepped = [];

            foreach (ExpressionSyntax item in node.Incrementors)
            {
                int before = m_awaits;
                stepped.Add(Head(item)!);

                if (m_awaits > before)
                {
                    foreach (string rederive in m_scopes.SelectMany(scope => scope))
                        stepped.Add(ParseExpression(rederive.TrimEnd().TrimEnd(';')).WithLeadingTrivia(Space));
                }
            }

            SeparatedSyntaxList<ExpressionSyntax> incrementors = stepped.Count == node.Incrementors.Count
                ? SeparatedList(stepped, node.Incrementors.GetSeparators())
                : SeparatedList(stepped);
            bool stale = HeaderAwaits > 0;
            StatementSyntax statement = (StatementSyntax)Visit(node.Statement)!;

            return node.WithDeclaration(declaration).WithInitializers(initializers).WithCondition(condition).WithIncrementors(incrementors)
                .WithStatement(stale ? Enter(statement) : statement);
        }

        // Row 7 piece 6: Go's two-variable range is a DECONSTRUCTING foreach (`foreach (var (k, v) in range(…))`), which
        // Roslyn parses as ForEachVariableStatementSyntax, not ForEachStatementSyntax. Rule H applies to it alike: a body
        // entered after its header awaited starts with the live ref locals derived again (net/http's send, internal/diff,
        // archive/zip and text/template read a stale ref there, CS9217, when the whole standard library was twinned).
        public override SyntaxNode? VisitForEachVariableStatement(ForEachVariableStatementSyntax node)
        {
            if (m_passive > 0)
                return base.VisitForEachVariableStatement(node);

            HeaderAwaits = 0;
            ExpressionSyntax expression = Head(node.Expression)!;
            bool stale = HeaderAwaits > 0;
            StatementSyntax statement = (StatementSyntax)Visit(node.Statement)!;

            return node.WithExpression(expression).WithStatement(stale ? Enter(statement) : statement);
        }

        public override SyntaxNode? VisitForEachStatement(ForEachStatementSyntax node)
        {
            if (m_passive > 0)
                return base.VisitForEachStatement(node);

            HeaderAwaits = 0;
            ExpressionSyntax expression = Head(node.Expression)!;
            bool stale = HeaderAwaits > 0;
            StatementSyntax statement = (StatementSyntax)Visit(node.Statement)!;

            return node.WithExpression(expression).WithStatement(stale ? Enter(statement) : statement);
        }

        public override SyntaxNode? VisitUsingStatement(UsingStatementSyntax node)
        {
            if (m_passive > 0)
                return base.VisitUsingStatement(node);

            HeaderAwaits = 0;
            VariableDeclarationSyntax? declaration = Head(node.Declaration);
            ExpressionSyntax? expression = Head(node.Expression);
            bool stale = HeaderAwaits > 0;
            StatementSyntax statement = (StatementSyntax)Visit(node.Statement)!;

            return node.WithDeclaration(declaration).WithExpression(expression).WithStatement(stale ? Enter(statement) : statement);
        }

        public override SyntaxNode? VisitSwitchStatement(SwitchStatementSyntax node)
        {
            if (m_passive > 0)
                return base.VisitSwitchStatement(node);

            HeaderAwaits = 0;
            ExpressionSyntax expression = Head(node.Expression)!;
            bool stale = HeaderAwaits > 0;
            List<SwitchSectionSyntax> sections = [];

            // Stage (c): an await in a CASE GUARD (net/http's `case {} when isCommonNetReadError(err)`) runs before the
            // sections' bodies, as the switch expression's does, so it too makes every section derive the refs again
            // on entry. The labels are visited first, all of them, to know.
            int labelAwaits = m_awaits;
            List<SyntaxList<SwitchLabelSyntax>> visitedLabels = [.. node.Sections.Select(section => List(section.Labels.Select(label => (SwitchLabelSyntax)Visit(label)!)))];
            stale |= m_awaits != labelAwaits;

            for (int index = 0; index < node.Sections.Count; index++)
            {
                SwitchSectionSyntax section = node.Sections[index];
                SyntaxList<SwitchLabelSyntax> labels = visitedLabels[index];
                SyntaxList<StatementSyntax> statements = Statements(section.Statements);

                if (stale && statements.Count > 0)
                {
                    if (statements[0] is BlockSyntax { Statements.Count: > 0 } block)
                    {
                        statements = statements.Replace(statements[0], Enter(block));
                    }
                    else
                    {
                        List<StatementSyntax> entry = Live(statements[0].GetLeadingTrivia());

                        if (entry.Count > 0)
                        {
                            entry.Add(statements[0].WithLeadingTrivia(Space));
                            entry.AddRange(statements.Skip(1));
                            statements = List(entry);
                        }
                    }
                }

                sections.Add(section.WithLabels(labels).WithStatements(statements));
            }

            return node.WithExpression(expression).WithSections(List(sections));
        }

        public override SyntaxNode? VisitTryStatement(TryStatementSyntax node)
        {
            if (m_passive > 0)
                return base.VisitTryStatement(node);

            int before = m_awaits;
            BlockSyntax block = (BlockSyntax)Visit(node.Block)!;
            bool stale = m_awaits != before;
            SyntaxList<CatchClauseSyntax> catches = List(node.Catches.Select(clause =>
            {
                CatchClauseSyntax visited = (CatchClauseSyntax)Visit(clause)!;
                return stale ? visited.WithBlock((BlockSyntax)Enter(visited.Block)) : visited;
            }));
            FinallyClauseSyntax? last = (FinallyClauseSyntax?)Visit(node.Finally);

            if (stale && last is not null)
                last = last.WithBlock((BlockSyntax)Enter(last.Block));

            return node.WithBlock(block).WithCatches(catches).WithFinally(last);
        }
    }
}
