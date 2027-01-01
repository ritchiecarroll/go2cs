// CrossPackagePromotedForwarderTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.CodeAnalysis.Emit;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// Go promotes an embedded struct's exported methods whatever package declares the embed, and the
/// run-time method set is read off emitted extension methods — so a struct embedding another
/// package's struct had NONE of its methods at run time (<c>struct{ time.Time }</c>: NumMethod 0).
/// The TypeGenerator now mints those promotions into a public SIBLING class,
/// <c>{pkg}ᴛ{Struct}ᴛxpkg</c>, and leaves the package class byte for byte what it was.
/// </summary>
/// <remarks>
/// These tests run the REAL TypeGenerator over a chain of assemblies: a stub golib, package
/// <c>xa</c>, package <c>xb</c> (which embeds xa's types and carries, hand-written, the sibling class
/// its own generator run would have minted), and the consumer under test. Every run asserts the
/// generator neither threw nor reported a diagnostic, except the one arm that asks for GO2CS0001.
/// </remarks>
[TestClass]
public class CrossPackagePromotedForwarderTests
{
    private const string GolibSource =
        """
        namespace go
        {
            public class ж<T> { public ж(T value) { } public T Value = default!; }

            public class GoTypeAttribute : System.Attribute
            {
                public GoTypeAttribute() { }
                public GoTypeAttribute(string definition) { }
            }

            public class GoPackageAttribute : System.Attribute
            {
                public GoPackageAttribute(string name) { }
            }

            public class GoRecvAttribute : System.Attribute { }

            public class GoEmbeddedAttribute : System.Attribute { }

            // What MemberRecordGenerator writes on a struct for each `/*embed*/` field, read back from METADATA.
            public enum GoMemberFact : byte { Embedded = 1 }

            [System.AttributeUsage(System.AttributeTargets.Struct, AllowMultiple = true)]
            public sealed class GoMemberRecordAttribute : System.Attribute
            {
                public GoMemberRecordAttribute(string member, GoMemberFact fact) { }
            }

            [System.AttributeUsage(System.AttributeTargets.Struct, AllowMultiple = true)]
            public class GoAmbiguousPromotionAttribute(string name, int depth) : System.Attribute { }
            public class GoPromotedAttribute : System.Attribute
            {
                public int Depth { get; init; }
            }

            public class GoPromotedHostAttribute : System.Attribute
            {
                public GoPromotedHostAttribute(System.Type @struct) { }
            }
        }
        """;

    // Package xa: the embedded types. Inner carries one method of every receiver shape the
    // generator distinguishes, plus the three a cross-package promotion must refuse.
    private const string PackageA =
        """
        namespace go
        {
            [GoPackage("xa")]
            public static partial class xa_package
            {
                public partial struct Inner { public int N; }

                public partial struct Foreign { }

                public partial struct Box<T> { public T Val; public int Tag; }

                internal partial struct hidden { }

                public interface ReadCloser
                {
                    int Read();
                    void Close();
                }

                // A value-receiver method.
                public static string Name(this Inner i) => "";

                // A method that reports its caller, and its box form (RecvForwarderNoInliningTests).
                [System.Runtime.CompilerServices.MethodImpl(System.Runtime.CompilerServices.MethodImplOptions.NoInlining)]
                public static void Report(this Inner i) { }

                // A pointer-receiver method as the converter emits it, with RecvGenerator's twin.
                [GoRecv] public static void Set(this ref Inner i, int n) { }

                [global::System.CodeDom.Compiler.GeneratedCode("go2cs-gen", "1.0")]
                public static void Set(this ж<Inner> Ꮡi, int n) => Ꮡi.Value.Set(n);

                // A pointer-receiver method emitted in the direct-ж (box) form: no value form at all.
                public static void Reset(this ж<Inner> Ꮡi) { }

                // Inner also "implements" ReadCloser's names, for the composite-interface arm.
                public static int Read(this Inner i) => 0;

                public static void Close(this Inner i) { }

                // A method and a package-level FUNCTION sharing one name (time's Unix/Date/After).
                public static long Unix(this Inner i) => 0;

                public static Inner Unix(long sec, long nsec) => default;

                // Refused across packages: an unexported Go name (public in C# or not), and an
                // exported one whose signature names a type that is not public.
                public static void lower(this Inner i) { }

                internal static void secret(this Inner i) { }

                internal static hidden Leak(this Inner i) => default;

                public static int M(this Foreign f) => 0;

                public static int Get<T>(this Box<T> b) => 0;

                // Box's methods as its method holder declares them: over the type's own parameter, and
                // one hand-owned extension on ONE instantiation, which is no method of another.
                public static T Peek<T>(this Box<T> b, T fallback) => fallback;

                public static int OnlyString(this Box<string> b) => 0;

                // `type Wrap struct{ Foreign }`: Wrap promotes Foreign's M, one level below it.
                public partial struct Wrap { }

                // Far promotes M from three levels below it. BoxWrap promotes a box primary from one: its forwarder is
                // the box shim alone.
                public partial struct Far { }

                public partial struct BoxWrap { }

                // `type Entry Wrap`, a type defined over a struct: its M is an entry, one level below it, and the
                // RecvGenerator's box form beside the entry says no depth.
                public partial struct Entry { }

                [GoPromoted(Depth = 1)] public static int M(this Entry e) => 0;

                public static int M(this ж<Entry> Ꮡe) => 0;

                // Two embeds of Tie hold M, so Tie has none. An interface behind an unexported embed gives Masked its M.
                [GoAmbiguousPromotion("M", 1)] public partial struct Tie { }

                public partial struct Masked { [GoEmbedded] internal IM im; public int M() => im.M(); }

                internal interface IM { int M(); }

                // A struct with a FIELD named like Inner's method.
                public partial struct HasName { public int Name; }

                // A field M, and DeepM holding it one level further down (the inline embed marker): two levels below a
                // struct that embeds DeepM.
                public partial struct HasM { public int M; }

                public partial struct DeepM { public HasM ʗHasM; }

                // `type OverM HasM`, as its wrapper is generated: the field M is the type's own, shown as an accessor.
                public partial struct OverM
                {
                    private HasM m_value;
                    private static int s_m;
                    public ref int M => ref s_m;
                    public HasM Value => m_value;
                }

                // Veiled shows M as an accessor property only: the field lies below a backing field no member record
                // marks as an embed, at a depth no consumer can read. The converter never emits this; a hand-written
                // package, or one built before member records, can.
                internal partial struct veil { public int M; }

                public partial struct Veiled
                {
                    internal veil veil;
                    private static int s_m;
                    public ref int M => ref s_m;
                }

                // `type Shrouded struct{ shroud }`, shroud unexported and holding `M int` and `m int`, as the converter
                // emits it: the embed is an internal field its member record marks, shroud is internal, and the
                // accessor for M is public. The walk reads M at its depth, one level below the embed.
                internal partial struct shroud
                {
                    public int M;
                    internal int m;
                }

                [GoMemberRecord("shroud", GoMemberFact.Embedded)]
                public partial struct Shrouded
                {
                    internal shroud shroud;

                    [System.Diagnostics.CodeAnalysis.UnscopedRef] public ref int M => ref shroud.M;
                }
            }

            // Wrap's promoted-method class, as xa's own generator writes it: the forwarder says how deep Go reaches M.
            [GoPromotedHost(typeof(xa_package.Wrap))]
            public static class xaᴛWrapᴛpromoted
            {
                [GoPromoted(Depth = 1)] public static int M(this xa_package.Wrap w) => 0;

                // A forwarder is public whatever the Go name says, so another package's build sees this one.
                [GoPromoted(Depth = 1)] public static int seal(this xa_package.Wrap w) => 0;

                // The unmarked box shim beside the forwarder: a promotion too, never a method Wrap declares.
                public static int M(this ж<xa_package.Wrap> Ꮡw) => 0;
            }

            [GoPromotedHost(typeof(xa_package.Far))]
            public static class xaᴛFarᴛpromoted
            {
                [GoPromoted(Depth = 3)] public static int M(this xa_package.Far f) => 0;
                public static int M(this ж<xa_package.Far> Ꮡf) => 0;
            }

            [GoPromotedHost(typeof(xa_package.BoxWrap))]
            public static class xaᴛBoxWrapᴛpromoted
            {
                [GoPromoted(Depth = 1)] public static int M(this ж<xa_package.BoxWrap> Ꮡw) => 0;
            }
        }
        """;

    // Package xb: Mid embeds xa.Inner. Its sibling class is what xb's own generator run mints for
    // Mid, spelled as EmitCrossPackage emits it; its `ʗInner` field is the inline embed marker
    // the TypeGenerator gives every embedding struct. Both are part of the metadata a consumer of
    // xb reads, and neither can come from running the generator here (its output is never
    // compiled into this fixture).
    private const string PackageB =
        """
        namespace go
        {
            [GoPackage("xb")]
            public static partial class xb_package
            {
                public partial struct Mid
                {
                    public global::go.xa_package.Inner ʗInner;
                }

                public partial struct MidForeign
                {
                    public global::go.xa_package.Foreign ʗForeign;
                }
            }

            [global::System.CodeDom.Compiler.GeneratedCode("go2cs-gen", "1.0")]
            public static class xbᴛMidᴛxpkg
            {
                public static string Name(this global::go.xb_package.Mid target) => "";
                public static string Name(this ж<global::go.xb_package.Mid> Ꮡtarget) => "";
                [global::go.GoRecv] public static void Set(this ref global::go.xb_package.Mid target, int n) { }
                public static void Set(this ж<global::go.xb_package.Mid> Ꮡtarget, int n) { }
            }

            [global::System.CodeDom.Compiler.GeneratedCode("go2cs-gen", "1.0")]
            public static class xbᴛMidForeignᴛxpkg
            {
                [global::go.GoPromoted(Depth = 1)] public static int M(this global::go.xb_package.MidForeign target) => 0;
                public static int M(this ж<global::go.xb_package.MidForeign> Ꮡtarget) => 0;
            }
        }
        """;

    internal const string Consumer =
        """
        using go;

        namespace go
        {
            [GoPackage("main")]
            public static partial class main_package
            {
                [GoType] partial struct Direct
                {
                    public partial ref xa_package.Inner Inner { get; }
                }

                [GoType] partial struct PtrDirect
                {
                    public partial ref ж<xa_package.Inner> Inner { get; }
                }

                // The transitive shape: main -> xb -> xa.
                [GoType] partial struct Outer
                {
                    public partial ref xb_package.Mid Mid { get; }
                }

                // The mixed path: a same-package hop, then a cross-package one, beside a package
                // var named like a promoted method.
                [GoType] partial struct localMid
                {
                    public partial ref xa_package.Inner Inner { get; }
                }

                [GoType] partial struct Mixed
                {
                    internal partial ref localMid localMid { get; }
                }

                public static int Name = 0;

                // A field one level up shadows the promoted method of its name.
                [GoType] partial struct Shadow
                {
                    public partial ref xa_package.Inner Inner { get; }
                    public int Name;
                }

                // A composite: a struct embed beside an INTERFACE embed providing two of its names.
                [GoType] partial struct Composite
                {
                    public partial ref xa_package.Inner Inner { get; }
                    [GoEmbedded] public xa_package.ReadCloser ReadCloser;
                }

                // The same composite as the converter writes it since face lift F: the embed marked by
                // the `/*embed*/` comment, which is read from the declaration, not from an attribute.
                [GoType] partial struct CompositeMarked
                {
                    public partial ref xa_package.Inner Inner { get; }
                    /*embed*/ public xa_package.ReadCloser ReadCloser;
                }

                // The same fields with the interface as a NAMED field: no marker, no provider.
                [GoType] partial struct NamedIface
                {
                    public partial ref xa_package.Inner Inner { get; }
                    public xa_package.ReadCloser rc;
                }

                // The three shapes whose answer stays master's (a same-package method of the same
                // name somewhere in the tree).
                [GoType] partial struct local
                {
                }

                internal static int M(this local l) => 1;

                [GoType] partial struct deep
                {
                }

                internal static int M(this deep d) => 2;

                [GoType] partial struct localDeep
                {
                    internal partial ref deep deep { get; }
                }

                [GoType] partial struct S1
                {
                    public partial ref xa_package.Foreign Foreign { get; }
                    internal partial ref local local { get; }
                }

                [GoType] partial struct S3
                {
                    public partial ref xa_package.Foreign Foreign { get; }
                    internal partial ref localDeep localDeep { get; }
                }

                [GoType] partial struct S4
                {
                    public partial ref xb_package.MidForeign MidForeign { get; }
                    internal partial ref localDeep localDeep { get; }
                }

                // xa.Wrap promotes M from depth 2 of these structs. Tied: deep's M is at depth 2 as well. Wins:
                // deep's M is at depth 3, below localDeeper.
                [GoType] partial struct localDeeper
                {
                    internal partial ref localDeep localDeep { get; }
                }

                [GoType] partial struct WrapTied
                {
                    public partial ref xa_package.Wrap Wrap { get; }
                    internal partial ref localDeep localDeep { get; }
                }

                [GoType] partial struct WrapWins
                {
                    public partial ref xa_package.Wrap Wrap { get; }
                    internal partial ref localDeeper localDeeper { get; }
                }

                // Tie's embeds hold M two levels below this struct, and so does localForeign.
                [GoType] partial struct TieHides
                {
                    public partial ref xa_package.Tie Tie { get; }
                    internal partial ref localForeign localForeign { get; }
                }

                [GoType] partial struct TieHidesLocal
                {
                    public partial ref xa_package.Tie Tie { get; }
                    internal partial ref localDeeper localDeeper { get; }
                }

                // Foreign's M is shallower than the tie; its struct hides neither.
                [GoType] partial struct TieLoses
                {
                    public partial ref xa_package.Tie Tie { get; }
                    public partial ref xa_package.Foreign Foreign { get; }
                }

                // Masked's M is two levels down or more, localForeign's two.
                [GoType] partial struct MaskedRival
                {
                    public partial ref xa_package.Masked Masked { get; }
                    internal partial ref localForeign localForeign { get; }
                }

                // MidForeign promotes xa.Foreign's M: two levels below this struct, where deep's is three.
                [GoType] partial struct MidWins
                {
                    public partial ref xb_package.MidForeign MidForeign { get; }
                    internal partial ref localDeeper localDeeper { get; }
                }

                // Another package's struct below one of this package: Foreign's M is two levels below a struct that
                // embeds localForeign, and three below one that embeds the generic genForeign through it.
                [GoType] partial struct localForeign
                {
                    public partial ref xa_package.Foreign Foreign { get; }
                }

                [GoType] partial struct genForeign<T>
                {
                    public partial ref xa_package.Foreign Foreign { get; }
                    public T v;
                }

                // Far's M is four levels down, Foreign's two.
                [GoType] partial struct NestedWins
                {
                    public partial ref xa_package.Far Far { get; }
                    internal partial ref localForeign localForeign { get; }
                }

                // Both embeds hold Foreign's M two levels down.
                [GoType] partial struct NestedTied
                {
                    internal partial ref localForeign localForeign { get; }
                    internal partial ref genForeign<int> genForeign { get; }
                }

                [GoType] partial struct NestedGeneric
                {
                    public partial ref xa_package.Far Far { get; }
                    internal partial ref genForeign<int> genForeign { get; }
                }

                // BoxWrap's M is two levels down, deep's three.
                [GoType] partial struct BoxWins
                {
                    public partial ref xa_package.BoxWrap BoxWrap { get; }
                    internal partial ref localDeeper localDeeper { get; }
                }

                // xa's seal, which Wrap promotes, and this package's own, one level further down: two methods in Go.
                [GoType] partial struct sealing
                {
                }

                internal static int seal(this sealing s) => 1;

                [GoType] partial struct localSealing
                {
                    internal partial ref sealing sealing { get; }
                }

                [GoType] partial struct localSealingDeep
                {
                    internal partial ref localSealing localSealing { get; }
                }

                [GoType] partial struct SealBoth
                {
                    internal partial ref localSealingDeep localSealingDeep { get; }
                    public partial ref xa_package.Wrap Wrap { get; }
                }

                // OverM's field M and Foreign's method M, both one level down: Go selects neither.
                [GoType] partial struct OverFieldTie
                {
                    public partial ref xa_package.OverM OverM { get; }
                    public partial ref xa_package.Foreign Foreign { get; }
                }

                // Entry's M and Wrap's, both two levels down: Go selects neither.
                [GoType] partial struct EntryTie
                {
                    public partial ref xa_package.Entry Entry { get; }
                    public partial ref xa_package.Wrap Wrap { get; }
                }

                // A type of this package defined over a struct whose embeds tie for M, as the converter marks it.
                [GoAmbiguousPromotion("M", 1)] partial struct definedTie { }

                [GoType] partial struct SourceTie
                {
                    internal partial ref definedTie definedTie { get; }
                    public partial ref xa_package.Wrap Wrap { get; }
                }

                // Inner's Name method and HasName's Name field, both one level down: Go selects neither.
                [GoType] partial struct FieldTie
                {
                    public partial ref xa_package.Inner Inner { get; }
                    public partial ref xa_package.HasName HasName { get; }
                }

                // A field of the struct's own hides the M its embed promotes.
                [GoType] partial struct OwnField
                {
                    internal partial ref local local { get; }
                    public int M;
                }

                // deep's M, two levels down: the forwarder says so.
                [GoType] partial struct DeepOnly
                {
                    internal partial ref localDeep localDeep { get; }
                }

                // Fields below the first level. hasM2 holds the field M two levels below a struct that embeds it,
                // hasM3 three; localDeep holds deep's M two levels down, localDeeper three.
                [GoType] partial struct hasM
                {
                    public int M;
                }

                [GoType] partial struct hasM2
                {
                    internal partial ref hasM hasM { get; }
                }

                [GoType] partial struct hasM3
                {
                    internal partial ref hasM2 hasM2 { get; }
                }

                // The method and the field both two levels down: Go promotes neither.
                [GoType] partial struct FieldTie2
                {
                    internal partial ref localDeep localDeep { get; }
                    internal partial ref hasM2 hasM2 { get; }
                }

                // The field two levels down hides the method three down.
                [GoType] partial struct FieldHides2
                {
                    internal partial ref localDeeper localDeeper { get; }
                    internal partial ref hasM2 hasM2 { get; }
                }

                // The control: the method two levels down is promoted past the field three down.
                [GoType] partial struct MethodWins2
                {
                    internal partial ref localDeep localDeep { get; }
                    internal partial ref hasM3 hasM3 { get; }
                }

                // Another package's field two levels down ties deep's M.
                [GoType] partial struct ForeignFieldTie2
                {
                    internal partial ref localDeep localDeep { get; }
                    public partial ref xa_package.DeepM DeepM { get; }
                }

                // xa.Wrap's M, two levels down by its forwarder's mark, ties the field two down.
                [GoType] partial struct WrapFieldTie2
                {
                    public partial ref xa_package.Wrap Wrap { get; }
                    internal partial ref hasM2 hasM2 { get; }
                }

                // Generic enclosing structs: over a plain embed, over a generic one at the struct's own parameter, and one
                // level up, where the parameters come in the other order.
                [GoType] partial struct Holder<T>
                {
                    public partial ref xa_package.Inner Inner { get; }
                }

                // Inner's methods three levels down through Mixed and two through localMid.
                [GoType] partial struct Ranked
                {
                    internal partial ref Mixed Mixed { get; }
                    internal partial ref localMid localMid { get; }
                }

                // Inner's methods one level down and, through localMid, two, whichever embed is written first.
                [GoType] partial struct Repeated
                {
                    public partial ref xa_package.Inner Inner { get; }
                    internal partial ref localMid localMid { get; }
                }

                [GoType] partial struct RepeatedLast<T>
                {
                    internal partial ref localMid localMid { get; }
                    public partial ref xa_package.Inner Inner { get; }
                }

                [GoType] partial struct KeyedBox<K, V> where K : notnull
                {
                    public partial ref xa_package.Box<V> Box { get; }
                }

                [GoType] partial struct Nested<K, V> where V : notnull
                {
                    public partial ref KeyedBox<V, K> KeyedBox { get; }
                }

                [GoType] partial struct Closed
                {
                    public partial ref KeyedBox<string, int> KeyedBox { get; }
                }

                [GoType] partial struct HasBox
                {
                    public partial ref xa_package.Box<int> Box { get; }
                }

                public partial struct Item { }

                // Box at a POINTER to a type of this package (client-go's ResourceIndexer[*v1.Pod]).
                [GoType] partial struct HasPtrBox
                {
                    public partial ref xa_package.Box<ж<Item>> Box { get; }
                }

                // Box embedded by POINTER (`struct{ *xa.Box[int] }`).
                [GoType] partial struct HasBoxPtr
                {
                    public partial ref ж<xa_package.Box<int>> Box { get; }
                }
            }
        }
        """;

    // Veiled's M sits at least two levels below a struct that embeds it, at a depth no consumer can read.
    // VeiledBelow: local's M, one level down, is shallower than any field Veiled can hold, so Go calls it.
    // VeiledDeep: deep's M, two levels down, may tie Veiled's field or lose to it; the struct is refused.
    // VeiledWrap: xa.Wrap's M, two levels down by its forwarder's mark, is refused the same way.
    private const string VeiledConsumer =
        """
        using go;

        namespace go
        {
            [GoPackage("main")]
            public static partial class main_package
            {
                [GoType] partial struct local
                {
                }

                internal static int M(this local l) => 1;

                [GoType] partial struct deep
                {
                }

                internal static int M(this deep d) => 2;

                [GoType] partial struct localDeep
                {
                    internal partial ref deep deep { get; }
                }

                [GoType] partial struct VeiledBelow
                {
                    internal partial ref local local { get; }
                    public partial ref xa_package.Veiled Veiled { get; }
                }

                [GoType] partial struct VeiledDeep
                {
                    internal partial ref localDeep localDeep { get; }
                    public partial ref xa_package.Veiled Veiled { get; }
                }

                [GoType] partial struct VeiledWrap
                {
                    public partial ref xa_package.Wrap Wrap { get; }
                    public partial ref xa_package.Veiled Veiled { get; }
                }
            }
        }
        """;

    // Shrouded's M is two levels below a struct that embeds it, behind lib's unexported embed (the account-A reviewer's
    // MUST-FIX 1 on fold 3). ShroudedBelow: local's M, one level down, wins. ShroudedDeep: deep's M, two levels down,
    // ties the field, and Go promotes neither. ShroudedWrap: xa.Wrap's M, two levels down by its mark, ties it too.
    // ShroudedDeeper: deeper's M, three levels down, is hidden by it. shroud's own m is xa's name: deep's m, two
    // levels down, is promoted past it.
    private const string ShroudedConsumer =
        """
        using go;

        namespace go
        {
            [GoPackage("main")]
            public static partial class main_package
            {
                [GoType] partial struct local
                {
                }

                internal static int M(this local l) => 1;

                [GoType] partial struct deep
                {
                }

                internal static int M(this deep d) => 2;

                internal static int m(this deep d) => 2;

                [GoType] partial struct localDeep
                {
                    internal partial ref deep deep { get; }
                }

                [GoType] partial struct localDeeper
                {
                    internal partial ref localDeep localDeep { get; }
                }

                [GoType] partial struct ShroudedBelow
                {
                    internal partial ref local local { get; }
                    public partial ref xa_package.Shrouded Shrouded { get; }
                }

                [GoType] partial struct ShroudedDeep
                {
                    internal partial ref localDeep localDeep { get; }
                    public partial ref xa_package.Shrouded Shrouded { get; }
                }

                [GoType] partial struct ShroudedWrap
                {
                    public partial ref xa_package.Wrap Wrap { get; }
                    public partial ref xa_package.Shrouded Shrouded { get; }
                }

                [GoType] partial struct ShroudedDeeper
                {
                    internal partial ref localDeeper localDeeper { get; }
                    public partial ref xa_package.Shrouded Shrouded { get; }
                }
            }
        }
        """;

    // The -tests seam: a struct of xa's own Go package, compiled in another assembly. shroud's unexported m is this Go
    // package's name here, so it ties deep's m two levels down and Go promotes neither.
    private const string ShroudedSeamConsumer =
        """
        using go;

        namespace go
        {
            [GoPackage("xa")]
            public static partial class xa_seam_package
            {
                [GoType] partial struct deep
                {
                }

                internal static int m(this deep d) => 2;

                [GoType] partial struct localDeep
                {
                    internal partial ref deep deep { get; }
                }

                [GoType] partial struct SeamDeep
                {
                    internal partial ref localDeep localDeep { get; }
                    public partial ref xa_package.Shrouded Shrouded { get; }
                }
            }
        }
        """;

    // A consumer whose package-class stem holds the lifted-name marker.
    private const string MarkedStemConsumer =
        """
        using go;

        namespace go
        {
            [GoPackage("aᴛb")]
            public static partial class aᴛb_package
            {
                [GoType] partial struct Direct
                {
                    public partial ref xa_package.Inner Inner { get; }
                }
            }
        }
        """;

    // A consumer whose embed the zero-size layout arc overlays with its neighbour: declared readonly, under an explicit
    // layout, as `struct{ internaloption.EmbeddableAdapter; useJSON bool }` is (google.golang.org/api).
    private const string OverlaidConsumer =
        """
        using System.Runtime.InteropServices;
        using go;

        namespace go
        {
            [GoPackage("main")]
            public static partial class main_package
            {
                [GoType] [StructLayout(LayoutKind.Explicit, Size = 8)] public partial struct Overlaid
                {
                    [FieldOffset(0)] /*embed*/ public readonly xa_package.Inner Inner;
                    [FieldOffset(0)] internal ulong value;
                }
            }
        }
        """;

    internal sealed record Run(Dictionary<string, string> Sources, IReadOnlyList<Diagnostic> Diagnostics);

    private static IEnumerable<MetadataReference> CoreReferences()
    {
        string coreDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        yield return MetadataReference.CreateFromFile(typeof(object).Assembly.Location);
        yield return MetadataReference.CreateFromFile(Path.Combine(coreDir, "System.Runtime.dll"));
    }

    // Compiles golib, xa and xb in turn, then runs the TypeGenerator over the consumer. With
    // compilationReferences the consumer sees xa and xb as COMPILATIONS (an IDE's project-to-project
    // view) rather than as emitted images (an MSBuild build's).
    internal static Run Generate(string consumerSource, bool compilationReferences = false)
    {
        CSharpParseOptions parseOptions = new(LanguageVersion.Latest);
        CSharpCompilationOptions libraryOptions = new(OutputKind.DynamicallyLinkedLibrary);
        List<MetadataReference> references = [.. CoreReferences()];

        foreach ((string name, string source) in new[] { ("xp-golib", GolibSource), ("xp-xa", PackageA), ("xp-xb", PackageB) })
        {
            CSharpCompilation upstream = CSharpCompilation.Create(name, [CSharpSyntaxTree.ParseText(source, parseOptions)], references, libraryOptions);

            using MemoryStream image = new();
            EmitResult emitted = upstream.Emit(image);
            Assert.IsTrue(emitted.Success, $"{name} must emit clean: {string.Join("; ", emitted.Diagnostics.Where(d => d.Severity == DiagnosticSeverity.Error))}");

            references.Add(compilationReferences && name != "xp-golib" ? upstream.ToMetadataReference() : MetadataReference.CreateFromImage(image.ToArray()));
        }

        CSharpCompilation consumer = CSharpCompilation.Create("xp-main", [CSharpSyntaxTree.ParseText(consumerSource, parseOptions)], references, libraryOptions);

        GeneratorDriver driver = CSharpGeneratorDriver.Create(new TypeGenerator());
        GeneratorDriverRunResult result = driver.RunGenerators(consumer).GetRunResult();

        foreach (GeneratorRunResult each in result.Results)
            Assert.IsNull(each.Exception, $"the generator must not throw: {each.Exception}");

        return new Run(
            result.Results.SelectMany(generator => generator.GeneratedSources).ToDictionary(source => source.HintName, source => source.SourceText.ToString()),
            [.. result.Diagnostics]);
    }

    internal static Run GenerateClean(string consumerSource, bool compilationReferences = false)
    {
        Run run = Generate(consumerSource, compilationReferences);
        Assert.AreEqual(0, run.Diagnostics.Count, $"the generator must report no diagnostics: {string.Join("; ", run.Diagnostics)}");
        return run;
    }

    private static string GeneratedFor(Run run, string structName)
    {
        string? key = run.Sources.Keys.FirstOrDefault(hint => hint.Contains($"_package.{structName}.g.cs"));
        Assert.IsNotNull(key, $"the TypeGenerator must generate for {structName}; got: {string.Join(", ", run.Sources.Keys)}");
        return run.Sources[key!];
    }

    // The generated text splits at the sibling class's declaration: what precedes it is the
    // struct and its package-class members, what follows is the sibling class's body.
    private static (string package, string sibling) Split(string generated, string siblingClass)
    {
        int at = generated.IndexOf($"public static class {siblingClass}", System.StringComparison.Ordinal);
        return at < 0 ? (generated, "") : (generated[..at], generated[at..]);
    }

    private const string DirectType = "global::go.main_package.Direct";

    [TestMethod]
    public void ValueEmbedMintsExportedMethodsIntoTheSiblingClass()
    {
        (string package, string sibling) = Split(GeneratedFor(GenerateClean(Consumer), "Direct"), "mainᴛDirectᴛxpkg");

        // A value-receiver method: the value form by value, and its pointer twin. The value form is marked promoted,
        // which golib's reflect binder reads (a nil *T is the nil-pointer fault there, not panicwrap).
        StringAssert.Contains(sibling, $"[global::go.GoPromoted(Depth = 1)] public static string Name(this {DirectType} target) => target.Inner.Name();");
        StringAssert.Contains(sibling, $"public static string Name(this ж<{DirectType}> Ꮡtarget)");

        // A pointer-receiver method through a VALUE hop is in the pointer set alone: the value
        // form mirrors its source's `this ref` and carries [GoRecv], which keeps it out of the
        // run-time value set and off the copy-binding path.
        StringAssert.Contains(sibling, $"[global::go.GoPromoted(Depth = 1)] [global::go.GoRecv] public static void Set(this ref {DirectType} target, int n) => target.Inner.Set(n);");
        StringAssert.Contains(sibling, $"public static void Set(this ж<{DirectType}> Ꮡtarget, int n)");

        // A direct-ж (box) primary through a direct value embed: the pointer shim alone.
        StringAssert.Contains(sibling, $"public static void Reset(this ж<{DirectType}> Ꮡtarget) => Ꮡtarget.of({DirectType}.ᏑInner).Reset();");
        Assert.IsFalse(sibling.Contains($"Reset(this {DirectType} target"), "a box primary through a value hop has no value form");

        // The package-function guard is same-package only: xa's `Unix` FUNCTION lives in xa's
        // class, not in the sibling class, so the METHOD of that name still promotes.
        StringAssert.Contains(sibling, $"public static long Unix(this {DirectType} target) => target.Inner.Unix();");

        // Refused: an unexported Go name (public in C# or not), and an exported one that is not public.
        foreach (string refused in new[] { "lower", "secret", "Leak" })
            Assert.IsFalse(sibling.Contains($" {refused}("), $"'{refused}' must not promote across packages");

        // Containment: the package class gains nothing, so same-package output stays what it was.
        foreach (string name in new[] { "Name(", "Set(", "Reset(", "Unix(", "Read(", "Close(", "lower(", "secret(", "Leak(" })
            Assert.IsFalse(package.Contains($" {name}"), $"'{name}' must be minted into the sibling class only, never into the package class");
    }

    // `struct{ *log.Logger }`: the forwarder of a promoted method that reports its caller, and its box form, carry the marks that
    // keep .NET from inlining the Go function that calls them (J542). Name's, beside them, does not.
    [TestMethod]
    public void TheForwarderOfAPromotedCallerReportingMethodIsMarked()
    {
        (_, string sibling) = Split(GeneratedFor(GenerateClean(Consumer), "Direct"), "mainᴛDirectᴛxpkg");
        string[] lines = sibling.Split('\n');

        foreach (string line in lines.Where(line => line.Contains(" Report(this ")))
            StringAssert.Contains(line, "MethodImplOptions.NoInlining), global::System.Security.DynamicSecurityMethod] ");

        Assert.AreEqual(2, lines.Count(line => line.Contains(" Report(this ")), sibling);
        Assert.IsFalse(lines.Any(line => line.Contains(" Name(this ") && line.Contains("NoInlining")), sibling);
    }

    [TestMethod]
    public void TheFullTrimKeepNamesTheSiblingClassThatHoldsTheForwarder()
    {
        // golib's GoMethodText prints a struct through its run-time method set, so a method promoted from another
        // package is printed through its forwarder in the SIBLING class. MethodSetKeep must keep it there: a
        // dependency on the package class resolves no member under a full trim (ILC IL2037).
        string generated = GeneratedFor(GenerateClean(Consumer), "Direct");
        string[] keeps = [.. generated.Split('\n').Where(line => line.Contains("DynamicDependency(\"Name\"")).Select(line => line.Trim())];

        Assert.AreEqual(1, keeps.Length, "one keep for the promoted Name: " + string.Join(" | ", keeps));
        StringAssert.Contains(keeps[0], "ᴛDirectᴛxpkg)", "the keep names the sibling class");
        Assert.IsTrue(generated.IndexOf(keeps[0], StringComparison.Ordinal) < generated.IndexOf("public override string ToString()", StringComparison.Ordinal),
            "the keep sits on the struct's generated ToString");
    }

    [TestMethod]
    public void EverySiblingClassHoldsOnlyQualifiedReceiversOfItsOwnStruct()
    {
        Run run = GenerateClean(Consumer);
        int siblings = 0;

        foreach (string structName in new[] { "Direct", "PtrDirect", "Outer", "Mixed", "localMid", "Shadow", "Composite", "NamedIface" })
        {
            (_, string sibling) = Split(GeneratedFor(run, structName), $"mainᴛ{structName}ᴛxpkg");
            Assert.AreNotEqual("", sibling, $"{structName} must have a sibling class");
            siblings++;

            foreach (string line in sibling.Split('\n').Where(line => line.Contains(" static ") && line.Contains("(this ")))
            {
                string receiver = line[(line.IndexOf("(this ", System.StringComparison.Ordinal) + "(this ".Length)..];

                Assert.IsTrue(
                    receiver.StartsWith($"global::go.main_package.{structName} target", System.StringComparison.Ordinal) ||
                    receiver.StartsWith($"ref global::go.main_package.{structName} target", System.StringComparison.Ordinal) ||
                    receiver.StartsWith($"ж<global::go.main_package.{structName}> Ꮡtarget", System.StringComparison.Ordinal),
                    $"a forwarder in {structName}'s sibling class must take its own struct, qualified: {line.Trim()}");

                // No by-ref receiver without [GoRecv]: that shape reads as a VALUE-set method.
                if (receiver.StartsWith("ref ", System.StringComparison.Ordinal))
                    StringAssert.Contains(line, "[global::go.GoRecv] ", $"a by-ref forwarder must carry [GoRecv]: {line.Trim()}");
            }
        }

        Assert.AreEqual(8, siblings);
    }

    [TestMethod]
    public void AReadOnlyZeroSizeEmbedLendsItsAccessorAsTheReceiver()
    {
        (_, string sibling) = Split(GeneratedFor(GenerateClean(OverlaidConsumer), "Overlaid"), "mainᴛOverlaidᴛxpkg");
        const string Accessor = "global::go.main_package.Overlaid.ᏑInner(ref target)";

        // A `this ref` method cannot take its receiver from the readonly field (CS0192), in the value form or in its
        // pointer twin. A value-receiver method reads the field as it is.
        StringAssert.Contains(sibling, $"Set(this ref global::go.main_package.Overlaid target, int n) => {Accessor}.Set(n);");
        StringAssert.Contains(sibling, $"        {Accessor}.Set(n);\r\n");
        Assert.IsFalse(sibling.Contains("target.Inner.Set("), "no by-ref call on the readonly field");
        StringAssert.Contains(sibling, "Name(this global::go.main_package.Overlaid target) => target.Inner.Name();");
    }

    [TestMethod]
    public void PointerHopForwardsAPointerReceiverMethodByValue()
    {
        (_, string sibling) = Split(GeneratedFor(GenerateClean(Consumer), "PtrDirect"), "mainᴛPtrDirectᴛxpkg");

        // Through an embedded POINTER the method is in Go's VALUE set (net/http's breakableConn
        // shape: `struct{ *sync.Mutex }` has Lock/Unlock by value). The forwarder takes its
        // receiver by value — the call goes through the pointer a copy shares — and carries no
        // [GoRecv].
        StringAssert.Contains(sibling, "public static void Set(this global::go.main_package.PtrDirect target, int n) => target.Inner.DerefOrNull().Set(n);");
        StringAssert.Contains(sibling, "public static void Reset(this global::go.main_package.PtrDirect target) => target.Inner.Reset();");
        Assert.IsFalse(sibling.Contains("this ref "), "no forwarder through a pointer hop is by-ref");
        Assert.IsFalse(sibling.Contains("GoRecv"), "no forwarder through a pointer hop is pointer-set-only");
    }

    [TestMethod]
    public void PromotionCrossesTwoPackagesThroughTheEmbedsOwnSiblingClass()
    {
        (_, string sibling) = Split(GeneratedFor(GenerateClean(Consumer), "Outer"), "mainᴛOuterᴛxpkg");

        // Outer{xb.Mid{xa.Inner}}: xa's methods reach Outer through the forwarders xb minted for
        // Mid, and a forwarder's own [GoRecv] says its method is a pointer-receiver one.
        StringAssert.Contains(sibling, "public static string Name(this global::go.main_package.Outer target) => target.Mid.Name();");
        StringAssert.Contains(sibling, "[global::go.GoRecv] public static void Set(this ref global::go.main_package.Outer target, int n) => target.Mid.Set(n);");
    }

    [TestMethod]
    public void MixedPathGoesToTheSiblingClassBesideAClashingPackageVar()
    {
        (string package, string sibling) = Split(GeneratedFor(GenerateClean(Consumer), "Mixed"), "mainᴛMixedᴛxpkg");

        // Mixed{localMid{xa.Inner}} beside `var Name`: a forwarder named Name in main_package
        // would be CS0102 against the var. Any crossing hop sends the forwarder to the sibling class.
        StringAssert.Contains(sibling, "public static string Name(this global::go.main_package.Mixed target) => target.localMid.Name();");
        StringAssert.Contains(sibling, "[global::go.GoRecv] public static void Set(this ref global::go.main_package.Mixed target, int n) => target.localMid.Set(n);");
        Assert.IsFalse(package.Contains(" Name("), "the package class must not gain a method named like the package var");

        // A direct-ж primary two value hops down: Go has (*Mixed).Reset, in the pointer set alone. The shim goes through
        // the direct embed's box field and binds localMid's own shim, as on the same-package path (TS readiness C29).
        StringAssert.Contains(sibling, " Reset(this ж<global::go.main_package.Mixed> Ꮡtarget) => Ꮡtarget.of(global::go.main_package.Mixed.ᏑlocalMid).Reset();");
        Assert.IsFalse(sibling.Contains(" Reset(this global::go.main_package.Mixed "), "a value of Mixed has no Reset in Go");
    }

    /// <summary>
    /// A name at two depths goes to the embed Go selects, the shallower. Before, neither had a forwarder and the method
    /// was missing at run time.
    /// </summary>
    [TestMethod]
    public void ANameAtTwoDepthsIsPromotedFromTheShallower()
    {
        (_, string sibling) = Split(GeneratedFor(GenerateClean(Consumer), "Ranked"), "mainᴛRankedᴛxpkg");

        StringAssert.Contains(sibling, "Name(this global::go.main_package.Ranked target) => target.localMid.Name();");
        Assert.IsFalse(sibling.Contains("target.Mixed."), "Mixed holds Inner's methods one level deeper");
    }

    // One struct of another package embedded directly and again below another embed. The count of the tree walked it once
    // where the direct embed came first, so each of its methods was the only one of its name, and both were minted (CS0111).
    [TestMethod]
    public void AStructReachedAtTwoDepthsIsPromotedFromTheShallowerAlone()
    {
        Run run = GenerateClean(Consumer);

        foreach ((string name, string sibling) in (ReadOnlySpan<(string, string)>)[("Repeated", "mainᴛRepeatedᴛxpkg"), ("RepeatedLast<T>", "mainᴛRepeatedLastᴛxpkg")])
        {
            string generated = GeneratedFor(run, name.Replace('<', '_').Replace('>', '_'));
            (_, string minted) = Split(generated, sibling);

            StringAssert.Contains(minted, $"(this global::go.main_package.{name} target) => target.Inner.Name();", generated);
            StringAssert.Contains(minted, " Reset", generated);
            Assert.IsFalse(minted.Contains("localMid"), $"localMid holds Inner's methods one level deeper\n{generated}");
            Assert.IsFalse(minted.Contains("Depth = 2"), $"nothing is promoted from depth 2\n{generated}");
        }
    }

    [TestMethod]
    public void ANameThatIsNotUniqueAcrossTheTreeIsNotMinted()
    {
        Run run = GenerateClean(Consumer);

        // A field one level up shadows the promoted method of its name (Go's depth rule).
        (_, string shadow) = Split(GeneratedFor(run, "Shadow"), "mainᴛShadowᴛxpkg");
        Assert.IsFalse(shadow.Contains(" Name("), "a field named Name shadows the embed's Name method");
        StringAssert.Contains(shadow, " Unix(this global::go.main_package.Shadow target)", "the other methods still promote");

        // An embedded INTERFACE provides its methods at depth 1: the struct embed's methods of
        // those names are ambiguous in Go (`struct{ bytes.Buffer; io.ReadWriteCloser }`).
        (_, string composite) = Split(GeneratedFor(run, "Composite"), "mainᴛCompositeᴛxpkg");
        Assert.IsFalse(composite.Contains(" Read("), "Read is provided twice at depth 1: ambiguous, not promoted");
        Assert.IsFalse(composite.Contains(" Close("), "Close is provided twice at depth 1: ambiguous, not promoted");
        StringAssert.Contains(composite, " Name(this global::go.main_package.Composite target)", "a name the interface does not provide still promotes");

        // The comment-marked twin reads the same: the `/*embed*/` comment makes the interface a provider.
        (_, string marked) = Split(GeneratedFor(run, "CompositeMarked"), "mainᴛCompositeMarkedᴛxpkg");
        Assert.IsFalse(marked.Contains(" Read("), "the comment-marked embed provides Read too: ambiguous, not promoted");
        Assert.IsFalse(marked.Contains(" Close("), "the comment-marked embed provides Close too: ambiguous, not promoted");
        StringAssert.Contains(marked, " Name(this global::go.main_package.CompositeMarked target)");

        // The control: the same interface as a NAMED field is no provider, and it is the
        // converter's [GoEmbedded] marker that tells the two apart.
        (_, string named) = Split(GeneratedFor(run, "NamedIface"), "mainᴛNamedIfaceᴛxpkg");
        StringAssert.Contains(named, " Read(this global::go.main_package.NamedIface target)");
        StringAssert.Contains(named, " Close(this global::go.main_package.NamedIface target)");
    }

    [TestMethod]
    public void AMethodAsShallowAsASamePackageOneIsPromotedFromNeither()
    {
        Run run = GenerateClean(Consumer);

        // S4 {xb.MidForeign; localDeep}: MidForeign promotes its M from a third package, one level below it, and deep's
        // is as deep, so Go promotes neither. The forwarders of a cross-package class were not ranked, and deep's M was
        // promoted.
        string s4 = GeneratedFor(run, "S4");

        Assert.IsFalse(s4.Contains("ᴛxpkg"), $"S4 must mint no cross-package forwarder\n{s4}");
        Assert.IsFalse(s4.Contains("target.localDeep.M()"), $"S4 writes no forwarder to deep's M\n{s4}");
        StringAssert.Contains(s4, "'localDeep.M' promotion is AMBIGUOUS with an embed of another package", $"S4 says why\n{s4}");

        // S1 {xa.Foreign; local}: both declare M, at depth 1. Go promotes it from neither, and neither is promoted.
        // local's forwarder was (the account-A reviewer's NOTE 5: an assertion to the interface Go rejects succeeded).
        string s1 = GeneratedFor(run, "S1");

        Assert.IsFalse(s1.Contains("ᴛxpkg"), $"S1 must mint no cross-package forwarder\n{s1}");
        Assert.IsFalse(s1.Contains("target.local.M()"), $"S1 writes no forwarder to local's M\n{s1}");
        StringAssert.Contains(s1, "'local.M' promotion is AMBIGUOUS with an embed of another package", $"S1 says why\n{s1}");
    }

    // Another package's struct that PROMOTES the method says how deep in its forwarder's mark ([GoPromoted(Depth = 1)]
    // on xa.Wrap's M), and is ranked there: one level below Wrap. WrapTied {xa.Wrap; localDeep}: deep's M is at depth 2
    // too, so Go promotes neither (it promoted deep's, read as the only one). WrapWins {xa.Wrap; localDeeper}: deep's is
    // at depth 3, so Go calls Wrap's (it called deep's: the reviewer's NOTE 4).
    [TestMethod]
    public void AMethodAForeignEmbedPromotesIsRankedAtTheDepthItsForwarderSays()
    {
        Run run = GenerateClean(Consumer);

        string tied = GeneratedFor(run, "WrapTied");
        Assert.IsFalse(tied.Contains("ᴛxpkg"), $"WrapTied must mint no cross-package forwarder\n{tied}");
        Assert.IsFalse(tied.Contains("target.localDeep.M()"), $"WrapTied writes no forwarder to deep's M\n{tied}");
        StringAssert.Contains(tied, "'localDeep.M' promotion is AMBIGUOUS with an embed of another package", $"WrapTied says why\n{tied}");

        string wins = GeneratedFor(run, "WrapWins");
        (string package, string sibling) = Split(wins, "mainᴛWrapWinsᴛxpkg");
        StringAssert.Contains(sibling, " M(this global::go.main_package.WrapWins target) => target.Wrap.M();", $"WrapWins forwards M to Wrap's\n{wins}");
        StringAssert.Contains(sibling, "[global::go.GoPromoted(Depth = 2)] ", $"WrapWins' forwarder is marked at depth 2\n{wins}");
        Assert.IsFalse(wins.Contains("target.localDeeper.M()"), $"WrapWins writes no forwarder to deep's M\n{wins}");
        StringAssert.Contains(package, "'localDeeper.M' is SHADOWED by 'Wrap.M'", $"WrapWins says why\n{wins}");
    }

    // MidWins {xb.MidForeign; localDeeper}: MidForeign has M from a third package, in its cross-package class. Go calls
    // it, two levels down, where deep's is three (deep's was called).
    [TestMethod]
    public void AMethodAForeignEmbedPromotesFromAThirdPackageIsRanked()
    {
        string generated = GeneratedFor(GenerateClean(Consumer), "MidWins");
        (_, string sibling) = Split(generated, "mainᴛMidWinsᴛxpkg");

        StringAssert.Contains(sibling, "[global::go.GoPromoted(Depth = 2)] public static int M(this global::go.main_package.MidWins target) => target.MidForeign.M();", generated);
        Assert.IsFalse(generated.Contains("target.localDeeper.M()"), $"MidWins writes no forwarder to deep's M\n{generated}");
    }

    // NestedWins {xa.Far; localForeign{xa.Foreign}}: Far's M is four levels down and Foreign's two, through a struct of
    // this package. Only the direct embeds of another package were ranked, so Far's was called, with no error.
    [TestMethod]
    public void AForeignMethodBelowASamePackageEmbedIsRankedAgainstADirectForeignEmbed()
    {
        Run run = GenerateClean(Consumer);
        string wins = GeneratedFor(run, "NestedWins");
        (_, string sibling) = Split(wins, "mainᴛNestedWinsᴛxpkg");

        StringAssert.Contains(sibling, "[global::go.GoPromoted(Depth = 2)] ", wins);
        StringAssert.Contains(sibling, " M(this global::go.main_package.NestedWins target) => target.localForeign.M();", wins);
        Assert.IsFalse(wins.Contains("target.Far.M()"), $"NestedWins writes no forwarder to Far's M\n{wins}");

        string tied = GeneratedFor(run, "NestedTied");
        Assert.IsFalse(tied.Contains(" M("), $"NestedTied promotes no M\n{tied}");
    }

    // A type defined over a struct is in the ranking as that struct is: its entry's box form is as deep as the entry, not
    // declared by the type, and a tie the converter marks on a type of this package ties as another package's does.
    [TestMethod]
    [DataRow("EntryTie")]
    [DataRow("SourceTie")]
    public void ADefinedTypesPromotionsTieWithAnotherEmbeds(string name)
    {
        string generated = GeneratedFor(GenerateClean(Consumer), name);

        Assert.IsFalse(generated.Contains(" M("), $"{name} promotes no M\n{generated}");
        StringAssert.Contains(generated, "[global::go.GoAmbiguousPromotion(\"M\", 2)]", $"{name} says so to the packages that embed it\n{generated}");
    }

    // The fields of a type defined over a struct are at the struct's depth. The wrapper shows them as accessors, which were
    // read as fields at least one level further down, so Foreign's M was promoted over the field it ties.
    [TestMethod]
    public void AFieldOfAForeignDefinedTypeIsAsDeepAsItsStructs()
    {
        string generated = GeneratedFor(GenerateClean(Consumer), "OverFieldTie");

        Assert.IsFalse(generated.Contains("target.Foreign.M()"), $"OverFieldTie promotes no M\n{generated}");
    }

    // An unexported method is its package's own: xa's seal, shallower, hides none of this package's of the same spelling.
    [TestMethod]
    public void AnotherPackagesUnexportedMethodHidesNone()
    {
        string generated = GeneratedFor(GenerateClean(Consumer), "SealBoth");

        StringAssert.Contains(generated, " seal(this global::go.main_package.SealBoth target) => target.localSealingDeep.seal();", generated);
    }

    // Tie's embeds tie for M, so Tie has none, and its mark says so: the tie hides an M as deep or deeper, another
    // package's or this one's, and none shallower. Nothing said it, and the deeper M was promoted.
    [TestMethod]
    public void ATieInsideAForeignEmbedHidesADeeperMethod()
    {
        Run run = GenerateClean(Consumer);

        foreach (string name in (string[])["TieHides", "TieHidesLocal"])
        {
            string hidden = GeneratedFor(run, name);
            Assert.IsFalse(hidden.Contains(" M("), $"{name} promotes no M\n{hidden}");
            StringAssert.Contains(hidden, "[global::go.GoAmbiguousPromotion(\"M\", 2)]", $"{name} says so to the packages that embed it\n{hidden}");
        }

        string loses = GeneratedFor(run, "TieLoses");
        StringAssert.Contains(loses, " M(this global::go.main_package.TieLoses target) => target.Foreign.M();", loses);
        Assert.IsFalse(loses.Contains("GoAmbiguousPromotion"), loses);
    }

    // MaskedRival {xa.Masked; localForeign}: Masked has M from an interface behind an unexported embed, at a depth
    // its assembly does not say, two levels down or more. localForeign's, two down, may tie or win: it is not promoted.
    [TestMethod]
    public void AMethodOfAHiddenInterfaceKeepsARivalUnranked()
    {
        string generated = GeneratedFor(GenerateClean(Consumer), "MaskedRival");
        Assert.IsFalse(generated.Contains(" M("), generated);
    }

    // A generic struct of this package has its own forwarder for Foreign's M, one level down, and a struct that embeds it
    // calls that one, marked two levels down: one depth, whether the generic struct is read by its declaration or by its
    // forwarders. (Without the first, `target.genForeign.M()` was CS1929.)
    [TestMethod]
    public void AForwarderGoesThroughAGenericEmbedsOwn()
    {
        Run run = GenerateClean(Consumer);

        string generic = GeneratedFor(run, "genForeign_T_");
        (_, string genericSibling) = Split(generic, "mainᴛgenForeignᴛxpkg");
        StringAssert.Contains(genericSibling, "[global::go.GoPromoted(Depth = 1)] ", generic);
        StringAssert.Contains(genericSibling, " M<T>(this global::go.main_package.genForeign<T> target) => target.Foreign.M();", generic);

        string generated = GeneratedFor(run, "NestedGeneric");
        (_, string sibling) = Split(generated, "mainᴛNestedGenericᴛxpkg");
        StringAssert.Contains(sibling, "[global::go.GoPromoted(Depth = 2)] ", generated);
        StringAssert.Contains(sibling, " M(this global::go.main_package.NestedGeneric target) => target.genForeign.M();", generated);
    }

    // BoxWins {xa.BoxWrap; localDeeper}: BoxWrap's M is a box primary, forwarded by the box shim alone. The shim said no
    // depth, so BoxWrap's M was not ranked and deep's, a level further down, was called.
    [TestMethod]
    public void ABoxShimSaysHowDeepAndIsRanked()
    {
        string generated = GeneratedFor(GenerateClean(Consumer), "BoxWins");
        (_, string sibling) = Split(generated, "mainᴛBoxWinsᴛxpkg");

        StringAssert.Contains(sibling, "[global::go.GoPromoted(Depth = 2)] public static int M(this ж<global::go.main_package.BoxWins> Ꮡ", generated);
        Assert.IsFalse(generated.Contains("target.localDeeper.M()"), $"BoxWins writes no forwarder to deep's M\n{generated}");
    }

    // A field of another package's embed, as shallow as that of another's method, ties with it: Go promotes neither.
    [TestMethod]
    public void AFieldOfAnotherPackagesEmbedTiesWithItsMethod()
    {
        (_, string sibling) = Split(GeneratedFor(GenerateClean(Consumer), "FieldTie"), "mainᴛFieldTieᴛxpkg");

        Assert.IsFalse(sibling.Contains(" Name("), $"FieldTie promotes no Name\n{sibling}");
        StringAssert.Contains(sibling, " Unix(this global::go.main_package.FieldTie target)", "the other methods still promote");
    }

    // A field of the name hides every method of that name below it (the reviewer's NOTE 5, `struct{ X; Decode int }`).
    [TestMethod]
    public void AFieldOfTheNameHidesAPromotedMethod()
    {
        string generated = GeneratedFor(GenerateClean(Consumer), "OwnField");

        Assert.IsFalse(generated.Contains("target.local.M()"), $"OwnField writes no forwarder to local's M\n{generated}");
        StringAssert.Contains(generated, "'local.M' is HIDDEN by a field 'M' at depth 0", $"OwnField says why\n{generated}");
    }

    // A promoted forwarder says how far below the struct Go reaches the method, so another package's struct that embeds
    // this one ranks it there.
    [TestMethod]
    public void APromotedForwarderSaysHowDeepGoReachesIt()
    {
        string generated = GeneratedFor(GenerateClean(Consumer), "DeepOnly");

        StringAssert.Contains(generated, "[global::go.GoPromoted(Depth = 2)] public static int M(this global::go.main_package.DeepOnly target) => target.localDeep.M();",
            $"DeepOnly's forwarder to deep's M is marked at depth 2\n{generated}");
    }

    // S3 {xa.Foreign; localDeep{deep}}: Foreign DECLARES M, so Go reaches it at depth 1 exactly, and deep's at depth 2.
    // Go calls Foreign's. The cross-package M was minted only when its name occurred once in the tree, so deep's
    // forwarder was the struct's M and every call and adapter called deep's (silent; the account-A reviewer's FOUND 3).
    [TestMethod]
    public void AMethodAForeignEmbedDeclaresOutranksADeeperSamePackageOne()
    {
        string generated = GeneratedFor(GenerateClean(Consumer), "S3");
        (string package, string sibling) = Split(generated, "mainᴛS3ᴛxpkg");

        StringAssert.Contains(sibling, " M(this global::go.main_package.S3 target) => target.Foreign.M();", $"S3 forwards M to Foreign's\n{generated}");
        Assert.IsFalse(generated.Contains("target.localDeep.M()"), $"S3 writes no forwarder to deep's M\n{generated}");
        StringAssert.Contains(package, "'localDeep.M' is SHADOWED by 'Foreign.M'", $"S3 says why deep's M is not promoted\n{generated}");
    }

    [TestMethod]
    public void AGenericEmbedPromotesItsFieldsAtTheInstantiation()
    {
        Run run = GenerateClean(Consumer);

        // Box<T>'s fields are declared over T in metadata; the struct embeds Box<int>, so the promoted accessor
        // names `int`, and through the pointer embed it descends the box.
        (string box, _) = Split(GeneratedFor(run, "HasBox"), "mainᴛHasBoxᴛxpkg");
        StringAssert.Contains(box, "public ref int Val => ref Box.Val;");
        StringAssert.Contains(box, "public ref int Tag => ref Box.Tag;");

        (string ptrBox, _) = Split(GeneratedFor(run, "HasPtrBox"), "mainᴛHasPtrBoxᴛxpkg");
        StringAssert.Contains(ptrBox, "public ref global::go.ж<global::go.main_package.Item> Val => ref Box.Val;");

        (string boxPtr, _) = Split(GeneratedFor(run, "HasBoxPtr"), "mainᴛHasBoxPtrᴛxpkg");
        StringAssert.Contains(boxPtr, "public ref int Val => ref Box.Value.Val;");
        StringAssert.Contains(boxPtr, "public ref int Tag => ref Box.Value.Tag;");
    }

    /// <summary>
    /// A GENERIC enclosing struct's forwarders declare its type parameters and their constraints. Before, it had none, so
    /// a <c>cache[K, V]</c> over <c>sync.RWMutex</c> was no <c>sync.Locker</c> at run time, with no diagnostic.
    /// </summary>
    [TestMethod]
    public void AGenericStructsForwardersDeclareItsTypeParameters()
    {
        Run run = GenerateClean(Consumer);

        (_, string holder) = Split(GeneratedFor(run, "Holder_T_"), "mainᴛHolderᴛxpkg");
        StringAssert.Contains(holder, "<T>(this global::go.main_package.Holder<T> target");
        StringAssert.Contains(holder, "<T>(this ж<global::go.main_package.Holder<T>> Ꮡtarget");

        (_, string keyed) = Split(GeneratedFor(run, "KeyedBox_K, V_"), "mainᴛKeyedBoxᴛxpkg");
        StringAssert.Contains(keyed, "public static V Peek<K, V>(this global::go.main_package.KeyedBox<K, V> target, V fallback) where K : notnull => target.Box.Peek(fallback);");

        // KeyedBox<V, K> in Nested<K, V>: the Box is a Box<K>.
        (_, string nested) = Split(GeneratedFor(run, "Nested_K, V_"), "mainᴛNestedᴛxpkg");
        StringAssert.Contains(nested, "public static K Peek<K, V>(this global::go.main_package.Nested<K, V> target, K fallback) where V : notnull => target.KeyedBox.Peek(fallback);");

        (_, string closed) = Split(GeneratedFor(run, "Closed"), "mainᴛClosedᴛxpkg");
        StringAssert.Contains(closed, "public static int Peek(this global::go.main_package.Closed target, int fallback) => target.KeyedBox.Peek(fallback);");
    }

    [TestMethod]
    public void AGenericEmbedIsBoundAndABoxedEmbedIsNotMistakenForOne()
    {
        Run run = GenerateClean(Consumer);

        // A generic EMBED of a non-generic struct is served (client-go's `struct{ listers.ResourceIndexer[*v1.Pod] }`):
        // each method is bound to the instantiation's arguments, so the forwarder names `int` where Box declared `T`.
        (_, string boxSibling) = Split(GeneratedFor(run, "HasBox"), "mainᴛHasBoxᴛxpkg");
        StringAssert.Contains(boxSibling, "[global::go.GoPromoted(Depth = 1)] public static int Get(this global::go.main_package.HasBox target) => target.Box.Get();");
        StringAssert.Contains(boxSibling, "public static int Get(this ж<global::go.main_package.HasBox> Ꮡtarget)");
        StringAssert.Contains(boxSibling, "[global::go.GoPromoted(Depth = 1)] public static int Peek(this global::go.main_package.HasBox target, int fallback) => target.Box.Peek(fallback);");
        Assert.IsFalse(boxSibling.Contains(" OnlyString("), "an extension on Box<string> is no method of Box<int>");
        Assert.IsFalse(boxSibling.Contains("<T>"), "a bound forwarder declares no type parameter");

        (_, string ptrBoxSibling) = Split(GeneratedFor(run, "HasPtrBox"), "mainᴛHasPtrBoxᴛxpkg");
        StringAssert.Contains(ptrBoxSibling, "public static global::go.ж<global::go.main_package.Item> Peek(this global::go.main_package.HasPtrBox target, global::go.ж<global::go.main_package.Item> fallback) => target.Box.Peek(fallback);");

        // The test is on the SYMBOL: `ж<xa.Inner>` is a pointer embed, not a generic one.
        StringAssert.Contains(GeneratedFor(run, "PtrDirect"), "public static class mainᴛPtrDirectᴛxpkg");
    }

    [TestMethod]
    public void CompilationReferenceViewMintsNoSiblingClass()
    {
        Run run = GenerateClean(Consumer, compilationReferences: true);

        // NAMED RESIDUAL, pinned. When the embed's package is referenced as a COMPILATION (an
        // IDE's project-to-project view) its struct is found as SYNTAX and takes the same-package
        // path, exactly as before this class existed. Run-time method sets come from an MSBuild
        // build, where every cross-package embed is metadata.
        // HasPtrBox is the exception, and it takes the metadata view's form: its embed is spelled
        // `global::go.xa_package.Box<global::go.ж<global::go.main_package.Item>>`, the syntax lookup across a
        // CompilationReference splits that name on EVERY dot, its type argument's included, and finds no package
        // `main_package` declaring `Item>>`, so the embed is read from its symbol as a build reads it.
        foreach ((string name, string source) in run.Sources.Where(source => !source.Key.Contains("HasPtrBox")))
            Assert.IsFalse(source.Contains("ᴛxpkg"), $"the CompilationReference view moved ({name}): re-measure it against the metadata view");

        StringAssert.Contains(GeneratedFor(run, "HasPtrBox"), "public static class mainᴛHasPtrBoxᴛxpkg");

        //
        // The forwarder itself is public: Name is an exported method, and its return type is public whatever it
        // is called (PromotedForwarderScopeTests). It was internal here for the lowercase spelling of `string`.
        StringAssert.Contains(GeneratedFor(run, "Direct"), "[global::go.GoPromoted(Depth = 1)] public static string Name(this global::go.main_package.Direct target) => target.Inner.Name();");

        // The control: Leak is exported too, and returns a type that is not public.
        StringAssert.Contains(GeneratedFor(run, "Direct"), "[global::go.GoPromoted(Depth = 1)] internal static global::go.xa_package.hidden Leak(this global::go.main_package.Direct target) => target.Inner.Leak();");
    }

    // A field below the first level ranks against a promoted method like one above it (the account-A reviewer's OPEN 1
    // on fold 2): only the struct's own fields and its direct embeds' were ranked, so a field two levels down hid
    // nothing, and FieldTie2, FieldHides2, ForeignFieldTie2 and WrapFieldTie2 promoted the M Go promotes from none.
    [TestMethod]
    [DataRow("FieldTie2", "'localDeep.M' is HIDDEN by a field 'M' at depth 2", "target.localDeep.M()")]
    [DataRow("FieldHides2", "'localDeeper.M' is HIDDEN by a field 'M' at depth 2", "target.localDeeper.M()")]
    [DataRow("ForeignFieldTie2", "'localDeep.M' is HIDDEN by a field 'M' at depth 2", "target.localDeep.M()")]
    public void AFieldBelowTheFirstLevelHidesOrTiesAPromotedMethod(string structName, string says, string forwarder)
    {
        string generated = GeneratedFor(GenerateClean(Consumer), structName);

        Assert.IsFalse(generated.Contains(forwarder), $"{structName} writes no forwarder to {forwarder}\n{generated}");
        StringAssert.Contains(generated, says, $"{structName} says why\n{generated}");
    }

    // Another package's method ties a field of this package's at the depth its forwarder's mark says.
    [TestMethod]
    public void AFieldBelowTheFirstLevelTiesAMethodAForeignEmbedPromotes()
    {
        string generated = GeneratedFor(GenerateClean(Consumer), "WrapFieldTie2");

        Assert.IsFalse(generated.Contains("ᴛxpkg"), $"WrapFieldTie2 must mint no cross-package forwarder\n{generated}");
        Assert.IsFalse(generated.Contains("target.Wrap.M()"), $"WrapFieldTie2 writes no forwarder to Wrap's M\n{generated}");
    }

    // The control: a field deeper than the method hides nothing.
    [TestMethod]
    public void AFieldDeeperThanThePromotedMethodHidesNothing()
    {
        string generated = GeneratedFor(GenerateClean(Consumer), "MethodWins2");

        StringAssert.Contains(generated, "[global::go.GoPromoted(Depth = 2)] public static int M(this global::go.main_package.MethodWins2 target) => target.localDeep.M();",
            $"MethodWins2 forwards M to deep's\n{generated}");
    }

    // Another package's struct that shows a field only as an accessor holds it at a depth no consumer can read. A method
    // shallower than any depth that field can have is promoted; one that may tie it or lose to it is refused, by name.
    [TestMethod]
    public void AFieldWhoseDepthCannotBeReadIsRefusedWhereItCouldDecide()
    {
        Run run = Generate(VeiledConsumer);

        Assert.AreEqual(2, run.Diagnostics.Count, string.Join("; ", run.Diagnostics));
        Assert.IsTrue(run.Diagnostics.All(each => each.Id == "GO2CS0003" && each.GetMessage().Contains("the method 'M'")), string.Join("; ", run.Diagnostics));
        Assert.IsTrue(run.Diagnostics.Any(each => each.GetMessage().Contains("'VeiledDeep'")), string.Join("; ", run.Diagnostics));
        Assert.IsTrue(run.Diagnostics.Any(each => each.GetMessage().Contains("'VeiledWrap'")), string.Join("; ", run.Diagnostics));

        string wrap = GeneratedFor(run, "VeiledWrap");
        Assert.IsFalse(wrap.Contains("target.Wrap.M()"), $"VeiledWrap writes no forwarder to Wrap's M\n{wrap}");

        string deep = GeneratedFor(run, "VeiledDeep");
        Assert.IsFalse(deep.Contains("target.localDeep.M()"), $"VeiledDeep writes no forwarder to deep's M\n{deep}");
        StringAssert.Contains(deep, "may be HIDDEN by a field of another package's struct", $"VeiledDeep says why\n{deep}");

        StringAssert.Contains(GeneratedFor(run, "VeiledBelow"), "[global::go.GoPromoted(Depth = 1)] public static int M(this global::go.main_package.VeiledBelow target) => target.local.M();",
            "VeiledBelow forwards M to local's");
    }

    // Another package's field promoted through its UNEXPORTED embed ranks at its depth (the account-A reviewer's
    // MUST-FIX 1 on fold 3). The walk reached it, but its struct is internal, so the field was not accessible here,
    // was not ranked, and, being found, was not floored either: ShroudedDeep, ShroudedWrap and ShroudedDeeper promoted
    // the M Go promotes from none. Its depth is readable, so nothing is refused.
    [TestMethod]
    [DataRow("ShroudedDeep", "'localDeep.M' is HIDDEN by a field 'M' at depth 2", "target.localDeep.M()")]
    [DataRow("ShroudedDeeper", "'localDeeper.M' is HIDDEN by a field 'M' at depth 2", "target.localDeeper.M()")]
    [DataRow("ShroudedWrap", null, "target.Wrap.M()")]
    public void AFieldBehindAnUnexportedForeignEmbedRanksAtItsDepth(string structName, string? says, string forwarder)
    {
        string generated = GeneratedFor(GenerateClean(ShroudedConsumer), structName);

        Assert.IsFalse(generated.Contains(forwarder), $"{structName} writes no forwarder to {forwarder}\n{generated}");

        if (says is not null)
            StringAssert.Contains(generated, says, $"{structName} says why\n{generated}");
    }

    // The controls: a shallower method wins over the field, and the unexported field m is xa's own name, which hides
    // nothing of this package's m.
    [TestMethod]
    public void AFieldBehindAnUnexportedForeignEmbedHidesNoShallowerMethodAndNoUnexportedName()
    {
        Run run = GenerateClean(ShroudedConsumer);

        StringAssert.Contains(GeneratedFor(run, "ShroudedBelow"), "[global::go.GoPromoted(Depth = 1)] public static int M(this global::go.main_package.ShroudedBelow target) => target.local.M();",
            "ShroudedBelow forwards M to local's");
        StringAssert.Contains(GeneratedFor(run, "ShroudedDeep"), "=> target.localDeep.m();", "ShroudedDeep forwards m to deep's");
    }

    // Across the -tests seam the unexported field is this Go package's own name, and it ranks.
    [TestMethod]
    public void AnUnexportedFieldRanksWithinItsOwnGoPackageAcrossTheTestsSeam()
    {
        string generated = GeneratedFor(GenerateClean(ShroudedSeamConsumer), "SeamDeep");

        Assert.IsFalse(generated.Contains("target.localDeep.m()"), $"SeamDeep writes no forwarder to deep's m\n{generated}");
        StringAssert.Contains(generated, "'localDeep.m' is HIDDEN by a field 'm' at depth 2", $"SeamDeep says why\n{generated}");
    }

    [TestMethod]
    public void PackageStemHoldingTheLiftedNameMarkerIsReported()
    {
        Run run = Generate(MarkedStemConsumer);

        // The sibling class's name is unique because a package stem never holds `ᴛ`. One that
        // does is reported where the class comes into being, once per struct.
        Assert.AreEqual(1, run.Diagnostics.Count, string.Join("; ", run.Diagnostics));
        Assert.AreEqual("GO2CS0001", run.Diagnostics[0].Id);
        StringAssert.Contains(run.Diagnostics[0].GetMessage(), "aᴛbᴛDirectᴛxpkg");
        StringAssert.Contains(GeneratedFor(run, "Direct"), "public static class aᴛbᴛDirectᴛxpkg");
    }
}
