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

    // A GENERIC struct's twin names the unbound generic, since C# refuses a type parameter in an attribute argument
    // (CS0416); golib closes it through the Go-named property beside the storage (O2b).
    private struct GenericTwinHolder<T>
    {
        [GoTwinField(typeof(slice<>), "List")] internal GoSliceCell ᵂList;

        public slice<T> List
        {
            readonly get => GoTwin.Slice<T>(ref Unsafe.AsRef(in ᵂList));
            set => GoTwin.Slice<T>(ref ᵂList) = value;
        }
    }

    // A named slice type whose own value is stored as a twin (go2cs-gen's InheritedTypeTemplate under [GoTwinValue]): its
    // one field is the cell, and m_value is a private ref property only the wrapper's own code names.
    [GoType("[]int")]
    private struct TwinInts
    {
        [GoTwinField(typeof(slice<int>), "m_value")] private GoSliceCell ᵂm_value;

        [System.Diagnostics.CodeAnalysis.UnscopedRef] private readonly ref slice<int> m_value => ref GoTwin.Slice<int>(ref Unsafe.AsRef(in ᵂm_value));

        public TwinInts(slice<int> value) => m_value = value;

        public readonly nint Length => m_value.Length;
    }

    // The same, generic: the twin names slice<>, closed through the ref property's type.
    [GoType("[]T")]
    private struct TwinList<T>
    {
        [GoTwinField(typeof(slice<>), "m_value")] private GoSliceCell ᵂm_value;

        [System.Diagnostics.CodeAnalysis.UnscopedRef] private readonly ref slice<T> m_value => ref GoTwin.Slice<T>(ref Unsafe.AsRef(in ᵂm_value));

        public TwinList(slice<T> value) => m_value = value;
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

    // A generic struct's twin is read as its CLOSED generic struct: the unbound slice<> its attribute names, closed
    // through the Go-named property of the instantiation the field belongs to.
    [TestMethod]
    public void AGenericOwnersTwinIsItsClosedGoType()
    {
        System.Reflection.FieldInfo storage = typeof(GenericTwinHolder<@string>).GetField("ᵂList", System.Reflection.BindingFlags.Instance | System.Reflection.BindingFlags.NonPublic)!;

        Assert.AreEqual(typeof(slice<@string>), GoReflect.GoFieldTypeOf(storage));

        GenericTwinHolder<@string> holder = new() { List = new slice<@string>(new @string[] { "a", "b" }) };
        object? read = GoReflect.GetGoFieldValue(storage, holder);
        Assert.IsInstanceOfType(read, typeof(slice<@string>));
        Assert.AreEqual((@string)"b", ((slice<@string>)read!)[1]);

        GoReflect.GoFieldInfo[] fields = GoReflect.GoFields(typeof(GenericTwinHolder<@string>));
        Assert.AreEqual(typeof(slice<@string>), fields[0].Type);
        Assert.AreEqual("List", fields[0].Name);
    }

    // A named slice whose own value is a twin unwraps to that value: the slice it stores, reboxed, never the cell. Every
    // golib reader that finds a wrapper's m_value goes through this door (GoFieldNamed), generic or not.
    [TestMethod]
    public void ATwinWrapperUnwrapsToTheSliceItStores()
    {
        TwinInts ints = new(new slice<int>(new[] { 4, 5, 6 }));
        Assert.AreEqual((nint)3, ints.Length);

        Assert.IsTrue(GoReflect.TryUnwrapWrapperValue(ints, out object? underlying));
        Assert.IsInstanceOfType(underlying, typeof(slice<int>));
        Assert.AreEqual(6, ((slice<int>)underlying!)[2]);

        System.Reflection.FieldInfo? valueField = GoReflect.GoFieldNamed(typeof(TwinInts), "m_value");
        Assert.IsNotNull(valueField, "the cell is found under the wrapper's value name");
        Assert.AreEqual(typeof(slice<int>), GoReflect.GoFieldTypeOf(valueField));

        TwinList<@string> list = new(new slice<@string>(new @string[] { "x" }));
        Assert.IsTrue(GoReflect.TryUnwrapWrapperValue(list, out object? generic));
        Assert.IsInstanceOfType(generic, typeof(slice<@string>));
        Assert.AreEqual(typeof(slice<@string>), GoReflect.GoFieldTypeOf(GoReflect.GoFieldNamed(typeof(TwinList<@string>), "m_value")!));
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
