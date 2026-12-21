// SystemCollidingTypeNamesTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Reflection;
using System.Reflection.Metadata;
using System.Reflection.PortableExecutable;
using System.Text.RegularExpressions;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// Pins the converter's <c>systemCollidingTypeNames</c> set (src/go2cs/visitImportSpec.go) to its derivation. Every
/// converted project imports some framework namespaces as GLOBAL usings (the <c>&lt;Using Include="…" /&gt;</c> items
/// of csproj-template.xml and test-csproj-template.xml that carry no alias and are not static). A package type whose
/// name matches a top-level type of one of those namespaces is ambiguous in the file-scope assembly records (CS0104)
/// unless the converter roots it, and the converter roots exactly the names in that set. So the set must equal the
/// namespaces' whole public top-level surface: a .NET hop that adds a type, or a template that adds a using, fails
/// here instead of failing later in the first module that declares a type of the new name.
/// </summary>
/// <remarks>
/// The names are read from the shared framework the tests run on (every assembly beside
/// <c>System.Private.CoreLib</c>) and from golib, which every converted project references. The shared framework
/// defines every type the reference pack exposes, plus a few implementation-only public types, so its surface is a
/// superset of what a converted project compiles against; rooting a name that cannot collide is harmless. A generic
/// type contributes its name without arity.
/// </remarks>
[TestClass]
public class SystemCollidingTypeNamesTests
{
    private const string SetDeclaration = "var systemCollidingTypeNames = hashset.NewHashSet([]string{";

    [TestMethod]
    public void TheConverterSetIsTheGlobalUsingNamespacesWholeSurface()
    {
        string src = SourceRoot();
        string[] namespaces = GlobalUsingNamespaces(src);

        // The derivation starts from the templates, so pin what it found: if this changes, the set below changes with it.
        CollectionAssert.AreEquivalent(new[] { "System", "System.Numerics" }, namespaces, "the templates' global namespace usings changed");

        SortedSet<string> derived = FrameworkTypeNames(namespaces);
        SortedSet<string> listed = ListedNames(File.ReadAllText(Path.Combine(src, "go2cs", "visitImportSpec.go")));

        // Non-vacuity: a derivation that read nothing would make the comparison below fail, but name the cause.
        foreach (string anchor in new[] { "String", "HashCode", "DayOfWeek", "Vector", "Complex" })
            Assert.IsTrue(derived.Contains(anchor), $"the framework derivation did not find {anchor}");

        string[] missing = derived.Except(listed, StringComparer.Ordinal).ToArray();
        string[] extra = listed.Except(derived, StringComparer.Ordinal).ToArray();

        Assert.IsTrue(missing.Length == 0 && extra.Length == 0,
            $"systemCollidingTypeNames (src/go2cs/visitImportSpec.go) differs from the public top-level types of {string.Join(", ", namespaces)} " +
            $"on .NET {Environment.Version}. Missing ({missing.Length}): {string.Join(", ", missing)}. Not in the framework ({extra.Length}): {string.Join(", ", extra)}.");
    }

    private static string SourceRoot()
    {
        for (DirectoryInfo? directory = new(AppContext.BaseDirectory); directory is not null; directory = directory.Parent)
        {
            string candidate = Path.Combine(directory.FullName, "src", "go2cs", "visitImportSpec.go");

            if (File.Exists(candidate))
                return Path.Combine(directory.FullName, "src");
        }

        throw new FileNotFoundException("src/go2cs/visitImportSpec.go not found above " + AppContext.BaseDirectory);
    }

    // The namespaces both project templates import as plain global usings (no alias, not static).
    private static string[] GlobalUsingNamespaces(string src)
    {
        Regex usingItem = new(@"<Using\s+Include=""(?<name>[^""]+)""(?<rest>[^>]*)/>");
        HashSet<string>? common = null;

        foreach (string template in new[] { "csproj-template.xml", "test-csproj-template.xml" })
        {
            HashSet<string> found = new(StringComparer.Ordinal);

            foreach (Match match in usingItem.Matches(File.ReadAllText(Path.Combine(src, "go2cs", template))))
            {
                string rest = match.Groups["rest"].Value;

                if (!rest.Contains("Alias=") && !rest.Contains("Static="))
                    found.Add(match.Groups["name"].Value);
            }

            Assert.IsTrue(found.Count > 0, $"no global using found in {template}");

            if (common is null)
                common = found;
            else
                Assert.IsTrue(common.SetEquals(found), "csproj-template.xml and test-csproj-template.xml import different global namespaces");
        }

        return common!.OrderBy(name => name, StringComparer.Ordinal).ToArray();
    }

    private static SortedSet<string> FrameworkTypeNames(string[] namespaces)
    {
        HashSet<string> wanted = new(namespaces, StringComparer.Ordinal);
        SortedSet<string> names = new(StringComparer.Ordinal);

        string frameworkDir = Path.GetDirectoryName(typeof(object).Assembly.Location)!;
        List<string> assemblies = Directory.GetFiles(frameworkDir, "*.dll").ToList();
        assemblies.Add(Path.Combine(AppContext.BaseDirectory, "golib.dll"));

        foreach (string path in assemblies)
        {
            using FileStream stream = File.OpenRead(path);
            using PEReader pe = new(stream);

            if (!pe.HasMetadata)
                continue;

            MetadataReader metadata = pe.GetMetadataReader();

            if (!metadata.IsAssembly)
                continue;

            foreach (TypeDefinitionHandle handle in metadata.TypeDefinitions)
            {
                TypeDefinition type = metadata.GetTypeDefinition(handle);

                if (type.IsNested || (type.Attributes & TypeAttributes.VisibilityMask) != TypeAttributes.Public)
                    continue;

                if (!wanted.Contains(metadata.GetString(type.Namespace)))
                    continue;

                string name = metadata.GetString(type.Name);
                int arity = name.IndexOf('`');
                names.Add(arity < 0 ? name : name[..arity]);
            }
        }

        return names;
    }

    // The quoted names inside the set's literal.
    private static SortedSet<string> ListedNames(string source)
    {
        int start = source.IndexOf(SetDeclaration, StringComparison.Ordinal);
        Assert.IsTrue(start >= 0, "systemCollidingTypeNames declaration not found in visitImportSpec.go");
        start += SetDeclaration.Length;

        int end = source.IndexOf("\n})", start, StringComparison.Ordinal);
        Assert.IsTrue(end > start, "end of systemCollidingTypeNames literal not found");

        SortedSet<string> names = new(StringComparer.Ordinal);

        foreach (Match match in Regex.Matches(source[start..end], @"""(?<name>[^""]+)"""))
            Assert.IsTrue(names.Add(match.Groups["name"].Value), $"{match.Groups["name"].Value} is listed twice");

        return names;
    }
}
