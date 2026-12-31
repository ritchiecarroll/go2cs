// TrimmableMarkTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Diagnostics.CodeAnalysis;
using System.IO;
using System.Linq;
using System.Reflection;
using System.Reflection.Metadata;
using System.Reflection.PortableExecutable;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

/// <summary>
/// Every go.* assembly says that a trimmer may remove what a program does not reach (src/core/Directory.Build.props). One
/// that loses the mark still works, and a program that uses it is published with all of it, with nothing said; so the
/// mark is read here from the built assemblies.
/// </summary>
[TestClass]
public class TrimmableMarkTests
{
    [TestMethod]
    public void EveryGoAssemblyCarriesTheTrimmableMark()
    {
        string[] unmarked = GoAssemblies().Where(static file => !IsTrimmable(file)).Select(Path.GetFileName).ToArray()!;

        Assert.AreEqual(0, unmarked.Length, $"without the IsTrimmable mark: {string.Join(", ", unmarked)}");
    }

    // A trimmer prints every IL2026 of an assembly with the mark, where it collapses all others to one IL2104: 45 of them,
    // about golib, runtime and reflect, on the first publish of a program that uses fmt. Each assembly answers for its own.
    [TestMethod]
    public void EveryGoAssemblyAnswersForItsTrimWarnings()
    {
        string[] silent = GoAssemblies().Where(static file => !AnswersForTrimWarnings(file)).Select(Path.GetFileName).ToArray()!;

        Assert.AreEqual(0, silent.Length, $"without the suppression of IL2026: {string.Join(", ", silent)}");
    }

    [TestMethod]
    public void AnOrdinaryAssemblyDoesNotCarryIt()
    {
        string ordinary = typeof(TrimmableMarkTests).Assembly.Location;

        Assert.IsFalse(IsTrimmable(ordinary), "the test assembly reads as trimmable, so the read proves nothing");
        Assert.IsFalse(AnswersForTrimWarnings(ordinary), "the test assembly reads as one that suppresses IL2026, so the read proves nothing");
    }

    // Every converted package GolibTests references, and what those reference, is beside the test assembly. A test
    // project's assembly (go.<package>.tests) is never published and carries no mark.
    private static string[] GoAssemblies()
    {
        string[] files = Directory.GetFiles(AppContext.BaseDirectory, "*.dll")
            .Where(static file => Path.GetFileNameWithoutExtension(file) is { } name &&
                (name == "golib" || name.StartsWith("go.", StringComparison.Ordinal)) && !name.EndsWith(".tests", StringComparison.Ordinal))
            .ToArray();

        Assert.IsTrue(files.Any(static file => Path.GetFileName(file) == "golib.dll"), "golib.dll is not beside the test assembly");
        Assert.IsTrue(files.Length > 100, $"only {files.Length} go.* assemblies are beside the test assembly");

        return files;
    }

    // A native publish keeps reflection data only for what something names, and a traceback names a twin's frame by the
    // MoveNext of its state machine. The annotation on the builder's Start is what names it; without it the frames of
    // standard-library twins are left out of the traceback, and nothing else fails.
    [TestMethod]
    [DataRow(typeof(GoTaskBuilder))]
    [DataRow(typeof(GoTaskBuilder<>))]
    public void ATwinsStateMachineKeepsWhatATracebackReads(Type builder)
    {
        Type machine = builder.GetMethod("Start")!.GetGenericArguments().Single();
        DynamicallyAccessedMemberTypes kept = machine.GetCustomAttribute<DynamicallyAccessedMembersAttribute>()?.MemberTypes ?? DynamicallyAccessedMemberTypes.None;

        Assert.IsTrue(kept.HasFlag(DynamicallyAccessedMemberTypes.NonPublicMethods), $"{builder.Name}.Start does not keep MoveNext: {kept}");
        Assert.IsTrue(kept.HasFlag(DynamicallyAccessedMemberTypes.PublicFields), $"{builder.Name}.Start does not keep the state field: {kept}");
    }

    private static bool IsTrimmable(string file) => Carries(file, "AssemblyMetadataAttribute", "IsTrimmable", "True");

    private static bool AnswersForTrimWarnings(string file) => Carries(file, "UnconditionalSuppressMessageAttribute", "Trimming", "IL2026");

    // Read from the file and not from a loaded assembly: golib's extension scan visits every assembly the process has
    // loaded, so loading them all here would change what the other tests of this process measure.
    private static bool Carries(string file, string name, string first, string second)
    {
        using PEReader image = new(File.OpenRead(file));
        MetadataReader metadata = image.GetMetadataReader();

        foreach (CustomAttributeHandle handle in metadata.GetAssemblyDefinition().GetCustomAttributes())
        {
            CustomAttribute attribute = metadata.GetCustomAttribute(handle);

            if (attribute.Constructor.Kind != HandleKind.MemberReference)
                continue;

            EntityHandle declaring = metadata.GetMemberReference((MemberReferenceHandle)attribute.Constructor).Parent;

            if (declaring.Kind != HandleKind.TypeReference ||
                metadata.GetString(metadata.GetTypeReference((TypeReferenceHandle)declaring).Name) != name)
                continue;

            // The attribute's value: a two-byte prolog, then the two strings of its constructor.
            BlobReader value = metadata.GetBlobReader(attribute.Value);
            value.ReadUInt16();

            if (value.ReadSerializedString() == first && value.ReadSerializedString() == second)
                return true;
        }

        return false;
    }
}
