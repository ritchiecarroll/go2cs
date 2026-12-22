// SystemDelegateMemberNamesTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Reflection;
using System.Text.RegularExpressions;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace go2cs.Tests;

/// <summary>
/// Pins the converter's <c>delegateMemberNames</c> set (src/go2cs/identifierNaming.go) to its derivation. A Go func
/// type is a C# delegate and its methods are extension methods, so a method named like a public member of every
/// delegate is never reached by method syntax: C# calls the member. The converter renames exactly the names in that
/// set, and the names <see cref="object"/> declares through its <c>reserved</c> set. A .NET hop that adds a member to
/// <see cref="Delegate"/> or <see cref="MulticastDelegate"/> fails here instead of silently calling it.
/// </summary>
[TestClass]
public class SystemDelegateMemberNamesTests
{
    [TestMethod]
    public void TheConverterSetIsEveryPublicMemberOfADelegate()
    {
        string converter = File.ReadAllText(ConverterSource());
        SortedSet<string> fromObject = PublicMemberNames(typeof(object));
        SortedSet<string> derived = PublicMemberNames(typeof(Action));

        derived.ExceptWith(fromObject);

        // Non-vacuity: the member the compiler writes, one of Delegate's, one of MulticastDelegate's bases, a property.
        foreach (string anchor in new[] { "Invoke", "DynamicInvoke", "Combine", "Target", "HasSingleTarget" })
            Assert.IsTrue(derived.Contains(anchor), $"the derivation did not find {anchor}");

        CollectionAssert.AreEqual(derived.ToArray(), ListedNames(converter, "delegateMemberNames").ToArray(),
            $"delegateMemberNames (src/go2cs/identifierNaming.go) differs from a delegate's public members on .NET {Environment.Version}: {string.Join(", ", derived)}");

        // go2cs-gen forwards an interface's member to the renamed method by the same list.
        foreach (string name in derived)
            Assert.IsTrue(Common.IsDelegateMemberName(name), $"s_delegateMemberNames (src/gen/go2cs-gen/Common.cs) lacks {name}");

        foreach (string name in fromObject.Append("String"))
            Assert.IsFalse(Common.IsDelegateMemberName(name), $"s_delegateMemberNames (src/gen/go2cs-gen/Common.cs) has {name}");

        string[] unreserved = fromObject.Except(ListedNames(converter, "reserved"), StringComparer.Ordinal).ToArray();

        Assert.AreEqual(0, unreserved.Length, $"public members of object the converter's reserved set lacks: {string.Join(", ", unreserved)}");
    }

    // The names C# code can call or read as a member: operators and property accessors have no such name.
    // Each type of the chain is asked for its own: over the whole chain, reflection drops Delegate.HasSingleTarget, which
    // an internal property of MulticastDelegate hides, and C# still finds the public one.
    private static SortedSet<string> PublicMemberNames(Type type)
    {
        const BindingFlags Flags = BindingFlags.Public | BindingFlags.Instance | BindingFlags.Static | BindingFlags.DeclaredOnly;

        SortedSet<string> names = new(StringComparer.Ordinal);

        for (Type? declaring = type; declaring is not null; declaring = declaring.BaseType)
        {
            names.UnionWith(declaring.GetMethods(Flags).Where(method => !method.IsSpecialName).Select(method => method.Name));
            names.UnionWith(declaring.GetProperties(Flags).Select(property => property.Name));
        }

        return names;
    }

    private static SortedSet<string> ListedNames(string converter, string set)
    {
        Match declaration = Regex.Match(converter, $@"var {set} = hashset\.NewHashSet\(\[\]string\{{(?<names>[^}}]*)\}}\)");

        Assert.IsTrue(declaration.Success, $"src/go2cs/identifierNaming.go has no {set} set");

        return new SortedSet<string>(Regex.Matches(declaration.Groups["names"].Value, @"""(?<name>\w+)""").Select(match => match.Groups["name"].Value), StringComparer.Ordinal);
    }

    private static string ConverterSource()
    {
        for (DirectoryInfo? directory = new(AppContext.BaseDirectory); directory is not null; directory = directory.Parent)
        {
            string candidate = Path.Combine(directory.FullName, "src", "go2cs", "identifierNaming.go");

            if (File.Exists(candidate))
                return candidate;
        }

        throw new FileNotFoundException("src/go2cs/identifierNaming.go not found above " + AppContext.BaseDirectory);
    }
}
