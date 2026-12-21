// EmbedDepthMethodPromotionTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

extern alias golib;

using System;
using System.Collections.Generic;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// Go's selector rule for a promoted method: <c>x.M</c> names the <c>M</c> at the SHALLOWEST embedding depth, and only
/// when exactly one <c>M</c> sits at that depth. The TypeGenerator's promoted receivers applied it in two depth-blind
/// halves and saw a box-receiver primary (<c>this ж&lt;T&gt;</c>) on a value path only when the DIRECT embed declared
/// it. The TypeScript compiler's ast package is the measured case (TS readiness C29, 533 CS1929): NodeDefault embeds
/// Node and redeclares some of its methods, NodeBase embeds NodeDefault, and the concrete nodes embed NodeBase beside
/// sibling embeds. The behavioral project EmbedDepthMethodPromotion runs the same shapes against Go's output; this
/// reads the forwarders themselves.
/// </summary>
[TestClass]
public class EmbedDepthMethodPromotionTests
{
    private const string FilePath = @"C:\go2cs\src\core\dtest\dtest.cs";

    // The converter's own emission for each shape: a `/*embed*/` field named for its type, a ref-receiver method as
    // `this ref T`, and a method that needs its receiver's address as the box primary `this ж<T>`. Each embed sits
    // on a line of its own: the marker is read from the field's LEADING trivia, and a comment that follows `{` on
    // one line is that brace's trailing trivia.
    private const string Source =
        """
        namespace go;

        [GoPackage("dtest")]
        public static partial class dtest_package
        {
            // A: box primaries two and three value embeds down, behind a struct with two embeds.
            partial struct aNode { internal nint k; }
            internal static ж<aNode> Root(this ж<aNode> Ꮡn) => Ꮡn;
            internal static ж<aNode> Self(this ж<aNode> Ꮡn) => Ꮡn;
            partial struct aDefault {
                /*embed*/ internal aNode aNode;
            }
            internal static ж<aNode> Self(this ж<aDefault> Ꮡd) => default!;
            partial struct aBase {
                /*embed*/ internal aDefault aDefault;
            }
            partial struct aSide { internal nint f; }
            internal static nint Flag(this ref aSide s) => s.f;
            partial struct aStmt {
                /*embed*/ internal aBase aBase;
                /*embed*/ internal aSide aSide;
            }
            partial struct aIf {
                /*embed*/ internal aStmt aStmt;
            }

            // B: one name through two direct embeds at different depths, in both field orders.
            partial struct bDeep { }
            internal static @string Name(this ref bDeep d) => "deep";
            partial struct bMid {
                /*embed*/ internal bDeep bDeep;
            }
            partial struct bFlat { }
            internal static @string Name(this ref bFlat f) => "flat";
            partial struct bBoth {
                /*embed*/ internal bMid bMid;
                /*embed*/ internal bFlat bFlat;
            }
            partial struct bFirst {
                /*embed*/ internal bFlat bFlat;
                /*embed*/ internal bMid bMid;
            }
            partial struct bOuter {
                /*embed*/ internal bBoth bBoth;
            }

            // C: a box primary shadows a ref-receiver method one level further down.
            partial struct cNode { internal nint k; }
            internal static nint Visit(this ref cNode n) => n.k;
            partial struct cDefault {
                /*embed*/ internal cNode cNode;
            }
            internal static nint Visit(this ж<cDefault> Ꮡd) => 0;
            partial struct cBase {
                /*embed*/ internal cDefault cDefault;
            }
            partial struct cStmt {
                /*embed*/ internal cBase cBase;
            }

            // D: a name one embed reaches twice at one depth and a sibling embed declares once, shallower.
            partial struct dLeft { }
            internal static @string Tag(this ref dLeft l) => "left";
            partial struct dRight { }
            internal static @string Tag(this ref dRight r) => "right";
            partial struct dPair {
                /*embed*/ internal dLeft dLeft;
                /*embed*/ internal dRight dRight;
            }
            partial struct dTop { }
            internal static @string Tag(this ref dTop t) => "top";
            partial struct dAll {
                /*embed*/ internal dPair dPair;
                /*embed*/ internal dTop dTop;
            }

            // E: inside one embed the closest declaration has another signature than the first one met.
            partial struct eFar { }
            internal static nint Pick(this ref eFar f, nint n) => n;
            partial struct eVia {
                /*embed*/ internal eFar eFar;
            }
            partial struct eNear { }
            internal static @string Pick(this ref eNear n) => "near";
            partial struct eFork {
                /*embed*/ internal eVia eVia;
                /*embed*/ internal eNear eNear;
            }
            partial struct eOuter {
                /*embed*/ internal eFork eFork;
            }

            // F: a three-way tie at the shallowest depth.
            partial struct fOne { }
            internal static @string Tie(this ref fOne o) => "one";
            partial struct fTwo { }
            internal static @string Tie(this ref fTwo t) => "two";
            partial struct fBoth {
                /*embed*/ internal fOne fOne;
                /*embed*/ internal fTwo fTwo;
            }
            partial struct fDeep { }
            internal static @string Tie(this ref fDeep d) => "deep";
            partial struct fWrap {
                /*embed*/ internal fDeep fDeep;
            }
            partial struct fAll {
                /*embed*/ internal fBoth fBoth;
                /*embed*/ internal fWrap fWrap;
            }

            // G: a box primary two embeds down, whose holding field's name a sibling embed also declares.
            partial struct gNode { internal nint k; }
            internal static ж<gNode> Ping(this ж<gNode> Ꮡn) => Ꮡn;
            partial struct gHold {
                /*embed*/ internal gNode gNode;
            }
            partial struct gSide { internal nint gNode; }
            partial struct gOuter {
                /*embed*/ internal gHold gHold;
                /*embed*/ internal gSide gSide;
            }

            // H: a defined type's Go method set entry, as the converter writes it for `type hD hL` where hL embeds hX:
            // Go reaches hX's Hit one embed below hD, and the entry's mark says so.
            partial struct hX { }
            internal static @string Hit(this ref hX x) => "x";
            partial struct hD { }
            [GoPromoted(Depth = 1)] internal static @string Hit(this ref hD d) => "x";
            partial struct hY { }
            internal static @string Hit(this ref hY y) => "y";
            partial struct hYD {
                /*embed*/ internal hY hY;
                /*embed*/ internal hD hD;
            }
            partial struct hY2 {
                /*embed*/ internal hY hY;
            }
            partial struct hY2D {
                /*embed*/ internal hY2 hY2;
                /*embed*/ internal hD hD;
            }
        }
        """;

    private const string TemplateUsings =
        """
        global using static go.builtin;
        global using System;
        global using System.Numerics;
        global using any = System.Object;
        """;

    private static IEnumerable<MetadataReference> References()
    {
        string trusted = (string)AppContext.GetData("TRUSTED_PLATFORM_ASSEMBLIES")!;

        return trusted.Split(System.IO.Path.PathSeparator)
            .Select(path => MetadataReference.CreateFromFile(path))
            .Append(MetadataReference.CreateFromFile(typeof(golib::go.GoTypeAttribute).Assembly.Location));
    }

    private static readonly Lazy<Dictionary<string, string>> s_generated = new(() =>
    {
        CSharpParseOptions options = new(LanguageVersion.Preview);

        CSharpCompilation compilation = CSharpCompilation.Create("dtest",
            [CSharpSyntaxTree.ParseText(Source, options, path: FilePath), CSharpSyntaxTree.ParseText(TemplateUsings, options, path: @"C:\go2cs\src\core\dtest\obj\dtest.GlobalUsings.g.cs")],
            References(),
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary, allowUnsafe: true));

        CSharpGeneratorDriver.Create(new TypeGenerator())
            .WithUpdatedParseOptions(options)
            .RunGeneratorsAndUpdateCompilation(compilation, out Compilation output, out _);

        return output.SyntaxTrees.Except(compilation.SyntaxTrees)
            .GroupBy(tree => System.IO.Path.GetFileName(tree.FilePath), StringComparer.Ordinal)
            .ToDictionary(group => group.Key, group => string.Join("\n", group.Select(tree => tree.ToString())), StringComparer.Ordinal);
    });

    // The generated part of one struct: the file whose name ends `.<structName>.g.cs`.
    private static string GeneratedFor(string structName)
    {
        string[] parts = s_generated.Value.Where(pair => pair.Key.EndsWith($".{structName}.g.cs", StringComparison.Ordinal)).Select(pair => pair.Value).ToArray();

        Assert.AreEqual(1, parts.Length, $"expected one generated part for {structName}; files: {string.Join(", ", s_generated.Value.Keys)}");

        return parts[0];
    }

    [TestMethod]
    public void ABoxPrimaryBelowTheDirectEmbedIsPromotedAtEveryLevel()
    {
        // Root is declared once, three embeds below aStmt; Self twice, and aDefault's shadows aNode's. Each type
        // above takes a shim that takes ONE view, through its own promoted accessor reference for the field that
        // holds the declaring type: aNode for Root, aDefault for Self.
        //
        // RED at the base (0c553534df's generator): aBase, aStmt and aIf have neither method, and the
        // pointer adapter of a type whose chain passes aStmt's two embeds calls them on the outer box (CS1929).
        //
        // RE-CITED for TS perf item 1b (2026-11-21): the shims descended ONE level, into the direct embed's box
        // (`aIf.ᏑaStmt` for both), and recursed through each level's own shim. The PRESENCE this test guards is
        // unchanged; the one-view FORM is APromotedBoxPrimaryTakesOneViewThroughTheDeepAccessor's.
        foreach (string outer in new[] { "aBase", "aStmt", "aIf" })
        {
            string generated = GeneratedFor(outer);

            StringAssert.Contains(generated, $"Root(this ж<global::go.dtest_package.{outer}> Ꮡtarget) => Ꮡtarget.of(global::go.dtest_package.{outer}.ᏑaNode).Root();", $"{outer} must promote Root:\n{generated}");
            StringAssert.Contains(generated, $"Self(this ж<global::go.dtest_package.{outer}> Ꮡtarget) => Ꮡtarget.of(global::go.dtest_package.{outer}.ᏑaDefault).Self();", $"{outer} must promote Self:\n{generated}");
            Assert.IsFalse(generated.Contains($"Self(this ref global::go.dtest_package.{outer} "), $"a box primary has no by-ref forwarder on {outer}");
        }

        // The sibling embed's ref-receiver method promotes as it always did.
        StringAssert.Contains(GeneratedFor("aStmt"), "Flag(this ref global::go.dtest_package.aStmt target) => target.aSide.Flag();");
    }

    [TestMethod]
    public void TheShallowestOfTwoEmbedsForwardsTheNameAlone()
    {
        // Name sits at depth 1 through bFlat and at depth 2 through bMid: Go takes bFlat's.
        //
        // RED at the base: the name counted two embeds, whatever their depths, and neither forwarded it.
        foreach (string outer in new[] { "bBoth", "bFirst" })
        {
            string generated = GeneratedFor(outer);

            StringAssert.Contains(generated, $"Name(this ref global::go.dtest_package.{outer} target) => target.bFlat.Name();", $"{outer} must take bFlat's Name:\n{generated}");
            Assert.IsFalse(generated.Contains("target.bMid.Name()"), $"{outer} must not forward the deeper Name:\n{generated}");
            StringAssert.Contains(generated, "'bMid.Name' is SHADOWED", $"{outer} must say why bMid's Name is not promoted:\n{generated}");
        }

        StringAssert.Contains(GeneratedFor("bOuter"), "Name(this ref global::go.dtest_package.bOuter target) => target.bBoth.Name();");
    }

    [TestMethod]
    public void AShadowingBoxPrimaryIsPromotedInPlaceOfTheMethodItShadows()
    {
        // cDefault.Visit (a box primary) shadows cNode.Visit (by ref). cBase holds the name as a shim, so cStmt
        // must take a shim too.
        //
        // RED at the base: cStmt forwarded cNode's Visit by ref through cBase, which has no such method (CS1929).
        // RE-CITED for TS perf item 1b (2026-11-21): cStmt's shim took `cStmt.ᏑcBase` and recursed through cBase's.
        StringAssert.Contains(GeneratedFor("cBase"), "Visit(this ж<global::go.dtest_package.cBase> Ꮡtarget) => Ꮡtarget.of(global::go.dtest_package.cBase.ᏑcDefault).Visit();");

        string stmt = GeneratedFor("cStmt");

        StringAssert.Contains(stmt, "Visit(this ж<global::go.dtest_package.cStmt> Ꮡtarget) => Ꮡtarget.of(global::go.dtest_package.cStmt.ᏑcDefault).Visit();", "cStmt must promote the shadowing Visit:\n" + stmt);
        Assert.IsFalse(stmt.Contains("Visit(this ref global::go.dtest_package.cStmt "), "the shadowed by-ref Visit must not be promoted:\n" + stmt);
    }

    [TestMethod]
    public void ANameAnEmbedAnnihilatesIsStillPromotedFromAShallowerSibling()
    {
        // dPair reaches Tag twice at one depth and has none. dAll reaches it once at depth 1 (dTop) and twice at
        // depth 2: Go takes dTop's.
        //
        // RED at the base: a name annihilated inside ONE embed was withheld from every embed.
        string pair = GeneratedFor("dPair");

        Assert.IsFalse(pair.Contains(" Tag(this "), "dPair has no Tag:\n" + pair);

        string all = GeneratedFor("dAll");

        StringAssert.Contains(all, "Tag(this ref global::go.dtest_package.dAll target) => target.dTop.Tag();", "dAll must take dTop's Tag:\n" + all);
        StringAssert.Contains(all, "'dPair.Tag' is SHADOWED", "dAll must say why dPair's Tag is not promoted:\n" + all);
    }

    [TestMethod]
    public void TheForwarderTakesTheSignatureOfTheClosestDeclaration()
    {
        // Inside eFork, Pick() sits at depth 1 (eNear) and Pick(nint) at depth 2 (eFar), and the walk meets
        // eFar's first.
        //
        // RED at the base: eOuter's forwarder had eFar's signature and called eFork.Pick(n), which eFork does
        // not have (CS1929).
        string outer = GeneratedFor("eOuter");

        StringAssert.Contains(outer, "Pick(this ref global::go.dtest_package.eOuter target) => target.eFork.Pick();", "eOuter must take eNear's signature:\n" + outer);
        Assert.IsFalse(outer.Contains("nint n"), "eOuter must not take eFar's signature:\n" + outer);
    }

    [TestMethod]
    public void ATieAtTheShallowestDepthPromotesNothing()
    {
        // Tie sits three times at depth 2 of fAll: twice through fBoth, once through fWrap. Nothing is promoted,
        // before the fix and after it: that half is the control.
        //
        // RED at the base in the stated REASON only: fWrap's Tie was reported as ambiguous inside the embed
        // itself, though fWrap reaches it once; the set of names fBoth annihilates was applied to every embed.
        string all = GeneratedFor("fAll");

        Assert.IsFalse(all.Contains(" Tie(this "), "a name that ties at its shallowest depth is not promoted:\n" + all);
        StringAssert.Contains(all, "'fBoth.Tie' is AMBIGUOUS inside the embed itself");
        StringAssert.Contains(all, "'fWrap.Tie' promotion is AMBIGUOUS across embeds");
        StringAssert.Contains(GeneratedFor("fWrap"), "Tie(this ref global::go.dtest_package.fWrap target) => target.fDeep.Tie();");
    }

    [TestMethod]
    public void APromotedBoxPrimaryTakesOneViewThroughTheDeepAccessor()
    {
        // TS PERF ITEM 1b (COORD 2026-11-21 06:58Z). aIf reaches Root three value embeds down. The shim once
        // descended one level and recursed through each level's own shim, one view minted and kept per level:
        // `Ꮡtarget.of(aIf.ᏑaStmt).Root()` → `.of(aStmt.ᏑaBase)` → `.of(aBase.ᏑaDefault)` → `.of(aDefault.ᏑaNode)`.
        // aIf already carries the promoted accessor reference `ᏑaNode` (a ref to `instance.aStmt.aNode`), so the
        // shim takes ONE view of the receiver through it, the same Go pointer (golib resolves its offset by name).
        //
        // RED at the base: `Ꮡtarget.of(global::go.dtest_package.aIf.ᏑaStmt).Root();`.
        string generated = GeneratedFor("aIf");

        StringAssert.Contains(generated, "ᏑaNode(ref aIf instance)", "the accessor the shim names must exist:\n" + generated);
        StringAssert.Contains(generated, "Root(this ж<global::go.dtest_package.aIf> Ꮡtarget) => Ꮡtarget.of(global::go.dtest_package.aIf.ᏑaNode).Root();", "aIf's Root must take one view:\n" + generated);
        Assert.IsFalse(generated.Contains("Ꮡtarget.of(global::go.dtest_package.aIf.ᏑaStmt).Root()"), "aIf's Root must not descend level by level:\n" + generated);
    }

    [TestMethod]
    public void ADefinedTypesEntryRanksAtTheDepthItsMarkGives()
    {
        // In hYD, hY's Hit is at depth 1 and the entry's at depth 2 (hD, then the one embed its mark counts): Go takes
        // hY's. In hY2D both are at depth 2: Go promotes neither.
        //
        // RED at 165c926627 (the entry read as a method hD declares, at depth 1): hYD tied and promoted nothing
        // (CS1929 at every call), and hY2D forwarded to the entry where Go has no Hit.
        string yd = GeneratedFor("hYD");

        StringAssert.Contains(yd, "Hit(this ref global::go.dtest_package.hYD target) => target.hY.Hit();", "hYD must take hY's Hit:\n" + yd);
        StringAssert.Contains(yd, "'hD.Hit' is SHADOWED", "hYD must say why the entry is not promoted:\n" + yd);

        string y2d = GeneratedFor("hY2D");

        Assert.IsFalse(y2d.Contains(" Hit(this "), "a tie at depth 2 promotes nothing:\n" + y2d);
        StringAssert.Contains(y2d, "promotion is AMBIGUOUS across embeds", "hY2D must say why Hit is not promoted:\n" + y2d);
    }

    [TestMethod]
    public void AnAmbiguousHoldingFieldKeepsTheOneLevelDescent()
    {
        // gOuter reaches Ping two embeds down, through gHold's field gNode; gSide declares a field gNode at the
        // same depth, so Go selects neither field and gOuter has no `ᏑgNode` accessor reference to name. The shim
        // keeps the one-level descent through gHold. The control: the same before the change and after it.
        string generated = GeneratedFor("gOuter");

        Assert.IsFalse(generated.Contains("ᏑgNode(ref gOuter instance)"), "an ambiguous promoted field has no accessor reference:\n" + generated);
        StringAssert.Contains(generated, "Ping(this ж<global::go.dtest_package.gOuter> Ꮡtarget) => Ꮡtarget.of(global::go.dtest_package.gOuter.ᏑgHold).Ping();", "gOuter's Ping must keep the one-level descent:\n" + generated);
    }
}
