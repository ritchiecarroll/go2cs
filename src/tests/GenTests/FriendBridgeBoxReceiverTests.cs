// FriendBridgeBoxReceiverTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// A `-tests` white-box friend bridge declares pointer-receiver methods on a PRODUCTION struct whose
/// declaration is metadata-only in the test compilation (sync's export_test.go on `*poolDequeue`).
/// Those direct-ж primaries bind the BOX, so the pointer-interface adapter must forward
/// <c>m_box.M(…)</c>, not <c>m_box.Value.M(…)</c> — and finding them cannot depend on one fixed
/// spelling of the receiver's type, because the bridge qualifies it however its own file needs.
/// The simple name only PREFILTERS: a receiver that resolves to a DIFFERENT type of the same name
/// (the consuming package's own struct, msgp's Reader beside *fwd.Reader) is not the bridge.
/// </summary>
[TestClass]
public class FriendBridgeBoxReceiverTests
{
    // The box type and the production package classes the bridges below name, so every receiver
    // resolves and the symbol check, not the unresolved fallback, decides.
    private const string Declarations =
        """
        namespace go
        {
            public class ж<T> { }
            public class slice<T> { }
            public static partial class sync_package { public partial struct poolChain { } public partial struct poolDequeue { } }
            public static partial class strings_package { public partial struct Replacer { } public partial struct Builder { } }
        }
        namespace go.crypto
        {
            public static partial class tls_package { public partial struct SessionState { } public partial struct ticketKey { } }
        }
        namespace go
        {
            public static partial class ring_package { public partial struct Ring { } }
            public static partial class main_package { public partial struct Ring { } }
        }
        """;

    private static Compilation Compile(string source) =>
        CSharpCompilation.Create("bridge", [CSharpSyntaxTree.ParseText(Declarations), CSharpSyntaxTree.ParseText(source)]);

    private static ITypeSymbol Struct(Compilation compilation, string metadataName) =>
        compilation.GetTypeByMetadataName(metadataName) ?? throw new AssertFailedException($"{metadataName} is not declared");

    [TestMethod]
    public void QualifiedBoxParameterStillMatchesTheProductionReceiver()
    {
        // The shape sync emits once `internal/testenv` pulls `go/build` into the closure and the
        // root namespace is shadowed: the bridge spells the receiver fully qualified.
        Compilation compilation = Compile(
            """
            partial class sync_internal_test_package
            {
                internal static bool PushHead(this ж<global::go.sync_package.poolChain> Ꮡc, object val) => true;
                internal static bool Unrelated(this ж<global::go.sync_package.poolDequeue> Ꮡd) => true;
            }
            """);

        HashSet<string> found = StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(Struct(compilation, "go.sync_package+poolChain"), compilation);

        Assert.IsTrue(found.Contains("PushHead"), "the qualified ж parameter names poolChain");
        Assert.IsFalse(found.Contains("Unrelated"), "a different receiver type must not match");
    }

    [TestMethod]
    public void AliasedAndBareBoxParametersMatchToo()
    {
        // strings' bridge spells its box through the imported alias; a same-assembly bridge spells
        // it bare. Both are the same receiver.
        Compilation compilation = Compile(
            """
            using Replacer = go.strings_package.Replacer;

            namespace go
            {
                partial class strings_internal_test_package
                {
                    internal static void Reset(this ж<Replacer> Ꮡr) { }
                }

                partial class strings_package
                {
                    internal static void Bare(this ж<Builder> Ꮡb) { }
                }
            }
            """);

        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(Struct(compilation, "go.strings_package+Replacer"), compilation).Contains("Reset"));
        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(Struct(compilation, "go.strings_package+Builder"), compilation).Contains("Bare"));
    }

    [TestMethod]
    public void ValueAndRefReceiversAreNotBoxReceivers()
    {
        // A `[GoRecv] this ref T` primary has a RecvGenerator ж-twin and forwards through the
        // box's ref-returning `.Value`; only the direct-ж form binds the box itself.
        Compilation compilation = Compile(
            """
            partial class sync_internal_test_package
            {
                internal static bool PopHead(this ref global::go.sync_package.poolChain c) => true;
                internal static bool Copy(this global::go.sync_package.poolChain c) => true;
            }
            """);

        HashSet<string> found = StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(Struct(compilation, "go.sync_package+poolChain"), compilation);

        Assert.AreEqual(0, found.Count, "neither a ref nor a value receiver is a direct-ж primary");
    }

    [TestMethod]
    public void RefReceiverScanFindsTheGoRecvForm()
    {
        // crypto/tls's shape: the bridge declares `[GoRecv] unmarshal(this ref SessionState, …)`
        // for a production type whose declaration is metadata-only, and the sealing-marker
        // classification needs that as local-implementation EVIDENCE (the forward binds through
        // the RecvGenerator ж-twin). Box and value receivers belong to the other scans.
        Compilation compilation = Compile(
            """
            partial class tls_internal_test_package
            {
                internal static bool unmarshal(this ref global::go.crypto.tls_package.SessionState s, slice<byte> b) => true;
                internal static void marshal(this ж<global::go.crypto.tls_package.SessionState> Ꮡs) { }
                internal static void copy(this global::go.crypto.tls_package.SessionState s) { }
                internal static bool other(this ref global::go.crypto.tls_package.ticketKey k) => true;
            }
            """);

        HashSet<string> found = StructDeclarationSyntaxExtensions.GetRefReceiverMethodNamesBySimpleName(Struct(compilation, "go.crypto.tls_package+SessionState"), compilation);

        Assert.IsTrue(found.Contains("unmarshal"), "the qualified ref parameter names SessionState");
        Assert.IsFalse(found.Contains("marshal"), "a direct-ж receiver is the box scan's, not the ref scan's");
        Assert.IsFalse(found.Contains("copy"), "a value receiver is not a ref receiver");
        Assert.IsFalse(found.Contains("other"), "a different receiver type must not match");
    }

    [TestMethod]
    public void ALocalTypeOfTheSameSimpleNameIsNotTheForeignReceiver()
    {
        // fiber's shape: msgp casts the FOREIGN *fwd.Reader to io.Reader while declaring its OWN
        // Reader with a pointer Read. Counting the local Read as the foreign struct's bridge left the
        // adapter forwarding a bare m_box.Read(p), which binds only the local extension (CS1929).
        Compilation compilation = Compile(
            """
            namespace go
            {
                partial class main_package
                {
                    internal static int Len(this ж<Ring> Ꮡr) => 0;
                    internal static int Cap(this ref Ring r) => 0;
                }
            }
            """);

        ITypeSymbol foreign = Struct(compilation, "go.ring_package+Ring");
        ITypeSymbol local = Struct(compilation, "go.main_package+Ring");

        Assert.AreEqual(0, StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(foreign, compilation).Count, "the local Ring's box method is not ring.Ring's");
        Assert.AreEqual(0, StructDeclarationSyntaxExtensions.GetRefReceiverMethodNamesBySimpleName(foreign, compilation).Count, "the local Ring's ref method is not ring.Ring's");
        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetBoxReceiverMethodNamesBySimpleName(local, compilation).Contains("Len"), "control: the same scan finds it for the local Ring");
        Assert.IsTrue(StructDeclarationSyntaxExtensions.GetRefReceiverMethodNamesBySimpleName(local, compilation).Contains("Cap"), "control: the same scan finds it for the local Ring");
    }
}
