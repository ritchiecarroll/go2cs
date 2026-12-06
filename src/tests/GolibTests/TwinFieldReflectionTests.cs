using System;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;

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

    // The same Go layout as TwinHolder, its slice a plain field: a struct no cycle needed twinned.
    private struct PlainHolder
    {
        public int Tag;
        public slice<int> List;
    }

    // The field walkers read and write a twin as the Go value it stores, and find it by its Go name.
    [TestMethod]
    public void TwinFieldHelpersReadWriteAndFindTheGoField()
    {
        System.Reflection.FieldInfo storage = typeof(TwinHolder).GetField("ᵂList", System.Reflection.BindingFlags.Instance | System.Reflection.BindingFlags.NonPublic)!;

        Assert.AreEqual(typeof(slice<int>), GoReflect.GoFieldTypeOf(storage));
        Assert.AreEqual("List", GoReflect.GoFieldNameOf(storage));
        Assert.AreSame(storage, GoReflect.GoFieldNamed(typeof(TwinHolder), "List"));
        Assert.AreEqual("Tag", GoReflect.GoFieldNamed(typeof(TwinHolder), "Tag")!.Name);
        Assert.IsNull(GoReflect.GoFieldNamed(typeof(TwinHolder), "ᵂList"), "the storage name is not a Go name");

        object boxed = new TwinHolder();
        GoReflect.SetGoFieldValue(storage, boxed, new slice<int>(new[] { 4, 5 }));
        object? read = GoReflect.GetGoFieldValue(storage, boxed);
        Assert.IsInstanceOfType(read, typeof(slice<int>));
        Assert.AreEqual(5, ((slice<int>)read!)[1]);
        Assert.AreEqual((nint)2, ((TwinHolder)boxed).List.Length);
    }

    // A conversion between two structs of one Go layout copies field by field as the Go types, whichever side stores
    // the field as a twin.
    [TestMethod]
    public void AFieldWiseConversionCopiesATwinAsItsGoValue()
    {
        TwinHolder twin = new() { Tag = 3 };
        twin.List = new slice<int>(new[] { 7, 8, 9 });

        Assert.IsTrue(GoReflect.TryReinterpretValue(twin, typeof(PlainHolder), out object? plain));
        Assert.AreEqual(3, ((PlainHolder)plain!).Tag);
        Assert.AreEqual(9, ((PlainHolder)plain).List[2]);

        Assert.IsTrue(GoReflect.TryReinterpretValue(plain, typeof(TwinHolder), out object? back));
        Assert.AreEqual((nint)3, ((TwinHolder)back!).List.Length);
        Assert.AreEqual(8, ((TwinHolder)back).List[1]);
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
