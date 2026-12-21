// PointerWrapperForwardsTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Generic;
using System.Linq;
using Microsoft.CodeAnalysis;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go2cs.Tests.NamedSliceArrayClaimedMemberTests;

namespace go2cs.Tests;

/// <summary>
/// A defined pointer type (<c>type PT *int</c>) is go2cs-gen's single-field STRUCT over its box (option A, COORD
/// 2026-12-15). Every default member golib's pointer interfaces declare answers for <c>this</c>, and a struct is a new
/// <c>this</c> each time it is boxed: INilPointer's PointerOrderToken and ReferentObject would name the boxed copy rather
/// than the pointee, so a finalizer set through a PT would key on a copy that dies at once. The template forwards each
/// such member to the box (PointerTypeTemplate). This guard fails when an interface the wrapper implements gains a
/// default member the template does not forward, which would otherwise answer for the boxed copy in silence (P3's
/// design read, hole 2).
/// </summary>
[TestClass]
public class PointerWrapperForwardsTests
{
    // The members the template forwards today: the guard's liveness, so it cannot pass by reading no interface at all.
    private static readonly string[] s_forwarded =
    [
        "PointerOrderToken", "ReferentObject", "StableAddress", "PinnableStorage", "IsPinnedAt", "IsOrderTokenAt",
        "ReadReflectSlot", "WriteReflectSlot"
    ];

    [TestMethod]
    public void EveryDefaultMemberOfThePointerInterfacesIsForwardedByTheWrapper()
    {
        (INamedTypeSymbol type, string[] errors) = Generated("""    [GoType("ж<nint>")] partial struct PT;""", "PT");

        Assert.AreEqual(0, errors.Length, $"the defined pointer wrapper does not compile:\n{string.Join("\n", errors)}");
        Assert.AreEqual(TypeKind.Struct, type.TypeKind, "a defined pointer type is a struct over its box");

        List<string> slots = [], unforwarded = [];

        foreach (INamedTypeSymbol face in type.AllInterfaces)
        {
            foreach (ISymbol member in face.GetMembers())
            {
                // Every instance SLOT an interface declares, abstract or with a body. A static member binds no `this`,
                // an accessor is read through its property, and an interface's explicit override of ANOTHER interface's
                // member (IPointer<T>'s `IGoReflectPointer.ReadReflectSlot`) is a body, not a slot: its slot is read
                // where it is declared.
                if (member.IsStatic || member is IMethodSymbol { AssociatedSymbol: not null } ||
                    member is not (IMethodSymbol or IPropertySymbol) || member.Name.Contains('.'))
                {
                    continue;
                }

                slots.Add(member.Name);

                // The body the CLR binds for this struct: the wrapper's own member, or a body inside an interface, which
                // reads the boxed copy.
                if (type.FindImplementationForInterfaceMember(member) is not { } implementation ||
                    implementation.ContainingType.TypeKind == TypeKind.Interface)
                {
                    unforwarded.Add($"{face.ToDisplayString()}.{member.Name}");
                }
            }
        }

        foreach (string name in s_forwarded)
            Assert.IsTrue(slots.Contains(name), $"the guard did not see the interface member {name}: it read {string.Join(", ", slots)}");

        Assert.AreEqual(0, unforwarded.Count,
            "the defined pointer wrapper inherits an interface default, which answers for the boxed struct rather than the " +
            $"box it holds: forward it to the box in PointerTypeTemplate: {string.Join(", ", unforwarded)}");
    }
}
