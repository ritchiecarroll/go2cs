using System;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;

namespace GolibTests;

// golib's readers of a struct field stored as a layout twin (GoTwinCells.cs): the converter declares the field that
// closes a struct cycle .NET cannot load as a non-generic cell under a marked name, with a [GoTwinField] naming the Go
// field and the generic struct it stores. Every reader that walks C# fields must see the Go field instead; one that
// reads the cell answers silently wrong (a struct holding a slice reported comparable). The holder below is the
// converter's emission, by hand.
[TestClass]
public class TwinFieldReflectionTests
{
    private struct TwinHolder
    {
        public int Tag;

        [GoTwinField(typeof(slice<int>), "List")] internal GoSliceCell ᵂList;

        public slice<int> List
        {
            readonly get => GoTwin.Slice<int>(ref Unsafe.AsRef(in ᵂList));
            set => GoTwin.Slice<int>(ref ᵂList) = value;
        }
    }

    private struct TwinMapHolder
    {
        [GoTwinField(typeof(map<@string, int>), "Index")] internal GoMapCell ᵂIndex;
    }

    // A struct holding a slice (or a map) is not comparable in Go, wherever the slice is stored.
    [TestMethod]
    public void AStructHoldingATwinSliceIsNotComparable()
    {
        Assert.IsFalse(GoReflect.IsComparable(typeof(TwinHolder)), "a slice field stored as a twin must keep its struct non-comparable");
        Assert.IsFalse(GoReflect.IsComparable(typeof(TwinMapHolder)), "a map field stored as a twin must keep its struct non-comparable");
    }

    // Reflection sees the Go field: its Go name, the generic struct type, and its value reboxed as that type.
    [TestMethod]
    public void GoFieldsProjectTheTwinAsTheGoField()
    {
        GoReflect.GoFieldInfo[] fields = GoReflect.GoFields(typeof(TwinHolder));

        Assert.AreEqual(2, fields.Length);
        Assert.AreEqual("List", fields[1].Name);
        Assert.AreEqual(typeof(slice<int>), fields[1].Type);
        Assert.IsTrue(fields[1].Exported);

        TwinHolder holder = new() { Tag = 7 };
        holder.List = new slice<int>(new[] { 1, 2, 3 });

        object? read = fields[1].Read(holder);
        Assert.IsInstanceOfType(read, typeof(slice<int>));
        Assert.AreEqual((nint)3, ((slice<int>)read!).Length);
        Assert.AreEqual(7, fields[0].Read(holder));
    }
}
