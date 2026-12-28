// NonnilEmbedTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using go;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using static go.builtin;

namespace GolibTests;

/// <summary>
/// builtin.nonnilEmbed, the nil check of a method value whose interface another package embeds below a field it does not
/// export (issue 207): Go panics where the value is taken, and the call site can name neither the field nor the interface.
/// </summary>
[TestClass]
public class NonnilEmbedTests
{
    private interface speaker { nint Speak(); }

    private sealed class says : speaker { public nint Speak() => 7; }

    private struct holder { internal speaker? hidden; }

    private struct outer { internal holder holder; }

    private struct pointing { internal ж<holder>? holder; }

    private static bool Panics<T>(T value, params string[] embeds)
    {
        try
        {
            nonnilEmbed(value, embeds);
            return false;
        }
        catch (PanicException ex)
        {
            StringAssert.Contains(ex.Message, "invalid memory address or nil pointer dereference");
            return true;
        }
    }

    [TestMethod]
    public void ANilInterfaceBelowTheEmbedsPanics()
    {
        Assert.IsTrue(Panics(new holder(), "hidden"));
        Assert.IsTrue(Panics(new outer(), "holder", "hidden"));
        Assert.IsTrue(Panics(new pointing(), "holder", "hidden"), "a nil pointer on the way");
        Assert.IsTrue(Panics(new pointing { holder = Ꮡ(new holder()) }, "holder", "hidden"), "past a pointer");
        Assert.IsTrue(Panics(Ꮡ(new holder()), "hidden"), "through a pointer");
    }

    [TestMethod]
    public void ASetInterfaceAnswersTheValue()
    {
        holder set = new() { hidden = new says() };

        Assert.AreEqual(7, nonnilEmbed(set, "hidden").hidden!.Speak());
        Assert.IsFalse(Panics(new outer { holder = set }, "holder", "hidden"));
        Assert.IsFalse(Panics(new pointing { holder = Ꮡ(set) }, "holder", "hidden"));
    }

    [TestMethod]
    public void AFieldThatIsNotThereIsNoPanic()
    {
        // Trimming can take a field that nothing reads by name: the method value then panics when it is called.
        Assert.IsFalse(Panics(new holder(), "gone"));
    }
}
