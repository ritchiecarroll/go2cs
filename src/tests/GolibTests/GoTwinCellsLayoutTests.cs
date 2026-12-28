using System;
using System.Linq;
using System.Reflection;
using System.Runtime.CompilerServices;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;

namespace GolibTests;

// The layout twins (GoTwinCells.cs) against the generic structs they stand for. A struct field that closes a cycle
// .NET cannot load is stored as a twin and reinterpreted in place as its generic, so the twin must have the generic's
// fields in the generic's order, with the same sizes: each test reads every field both ways through Unsafe.As with
// distinct values, and checks the field lists themselves, so a field added to, removed from or reordered in a generic
// struct fails here by name, before any converted program reads garbage.
[TestClass]
public class GoTwinCellsLayoutTests
{
    private const BindingFlags Instance = BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic;

    private static FieldInfo[] FieldsOf(Type type) =>
        type.GetFields(Instance).OrderBy(field => field.MetadataToken).ToArray();

    // The twin declares the generic's fields, by name and order, with a reference where the generic has one and the
    // same value type everywhere else.
    private static void AssertSameFields(Type generic, Type twin)
    {
        FieldInfo[] expected = FieldsOf(generic), actual = FieldsOf(twin);

        Assert.AreEqual(string.Join(",", expected.Select(field => field.Name)), string.Join(",", actual.Select(field => field.Name)),
            $"{twin.Name} must declare {generic.Name}'s fields in its order");

        for (int i = 0; i < expected.Length; i++)
        {
            Type want = expected[i].FieldType, got = actual[i].FieldType;

            if (!want.IsValueType)
                Assert.IsFalse(got.IsValueType, $"{twin.Name}.{actual[i].Name} must be a reference, as {generic.Name}'s is");
            else
                Assert.AreEqual(want, got, $"{twin.Name}.{actual[i].Name} must be {want.Name}, as {generic.Name}'s is");
        }
    }

    private static object? Read(object boxed, string field) => boxed.GetType().GetField(field, Instance)!.GetValue(boxed);

    [TestMethod]
    public void SliceTwinIsSliceFieldByField()
    {
        AssertSameFields(typeof(slice<int>), typeof(GoSliceCell));
        Assert.AreEqual(Unsafe.SizeOf<slice<int>>(), Unsafe.SizeOf<GoSliceCell>());

        int[] backing = new int[10];
        slice<int> s = new slice<int>(backing).slice(2, 5, 8);
        ref GoSliceCell cell = ref Unsafe.As<slice<int>, GoSliceCell>(ref s);
        object boxed = s;

        Assert.AreSame(backing, cell.m_array);
        Assert.AreEqual((nint)Read(boxed, "m_low")!, cell.m_low);
        Assert.AreEqual((nint)Read(boxed, "m_length")!, cell.m_length);
        Assert.AreEqual((nint)Read(boxed, "m_capacity")!, cell.m_capacity);
        Assert.AreEqual((nint)3, cell.m_length);

        // The other way, with a value in every field (the native base included) distinct from its neighbours.
        GoSliceCell distinct = new() { m_array = backing, m_low = 1, m_length = 2, m_capacity = 3, m_nativeBase = 4 };
        object back = Unsafe.As<GoSliceCell, slice<int>>(ref distinct);
        Assert.AreSame(backing, Read(back, "m_array"));
        Assert.AreEqual((nint)1, Read(back, "m_low"));
        Assert.AreEqual((nint)2, Read(back, "m_length"));
        Assert.AreEqual((nint)3, Read(back, "m_capacity"));
        Assert.AreEqual((nuint)4, Read(back, "m_nativeBase"));
    }

    [TestMethod]
    public void ArrayTwinIsArrayFieldByField()
    {
        AssertSameFields(typeof(array<int>), typeof(GoArrayCell));
        Assert.AreEqual(Unsafe.SizeOf<array<int>>(), Unsafe.SizeOf<GoArrayCell>());

        int[] backing = new int[8];
        GoArrayCell distinct = new() { m_array = backing, m_low = 2, m_length = 5 };
        object back = Unsafe.As<GoArrayCell, array<int>>(ref distinct);
        Assert.AreSame(backing, Read(back, "m_array"));
        Assert.AreEqual(2, Read(back, "m_low"));
        Assert.AreEqual(5, Read(back, "m_length"));

        array<int> a = new(4);
        ref GoArrayCell cell = ref Unsafe.As<array<int>, GoArrayCell>(ref a);
        Assert.AreEqual(4, cell.m_length);
        Assert.AreSame(Read(a, "m_array"), cell.m_array);
    }

    [TestMethod]
    public void MapTwinIsMapFieldByField()
    {
        AssertSameFields(typeof(map<string, int>), typeof(GoMapCell));
        Assert.AreEqual(Unsafe.SizeOf<map<string, int>>(), Unsafe.SizeOf<GoMapCell>());

        map<string, int> m = new map<string, int>(0);
        m["x"] = 1;
        ref GoMapCell cell = ref Unsafe.As<map<string, int>, GoMapCell>(ref m);
        Assert.AreSame(Read(m, "m_map"), cell.m_map);
        Assert.AreEqual(1, GoTwin.Map<string, int>(ref cell)["x"]);
    }

    [TestMethod]
    public void ChanTwinIsChanFieldByField()
    {
        AssertSameFields(typeof(channel<int>), typeof(GoChanCell));
        Assert.AreEqual(Unsafe.SizeOf<channel<int>>(), Unsafe.SizeOf<GoChanCell>());

        channel<int> c = new(2);
        ref GoChanCell cell = ref Unsafe.As<channel<int>, GoChanCell>(ref c);
        Assert.AreSame(Read(c, "m_core"), cell.m_core);
        Assert.AreSame(Read(c, "m_cargo"), cell.m_cargo);
        Assert.AreEqual((nint)2, GoTwin.Chan<int>(ref cell).Capacity);
    }

    [TestMethod]
    public void ReboxAndUnboxAreInverses()
    {
        slice<int> s = new slice<int>(new[] { 1, 2, 3 });
        object cell = GoTwin.Unbox(s, typeof(GoSliceCell));
        Assert.IsInstanceOfType(cell, typeof(GoSliceCell));

        object back = GoTwin.Rebox(cell, typeof(slice<int>));
        Assert.IsInstanceOfType(back, typeof(slice<int>));
        Assert.AreEqual((nint)3, ((slice<int>)back).Length);
        Assert.AreEqual(2, ((slice<int>)back)[1]);
    }

    // A generic struct as the converter emits one: its type parameter behind references only.
    private struct Holder<T>
    {
        public nint N;
        public slice<T> Items;
        public Func<T, T>? F;
        public byte B;
        public map<string, T> M;
    }

    private struct Item
    {
        public long A, B, C;
        public object? O;
    }

    // A field kept as its generic struct over a stand-in: one layout, writes through the door reach the storage, and a boxed
    // storage reads as the Go type.
    [TestMethod]
    public void ShapeIsTheGenericStructOverAStandIn()
    {
        Assert.AreEqual(Unsafe.SizeOf<Holder<EmptyStruct>>(), Unsafe.SizeOf<Holder<Item>>());

        Holder<EmptyStruct> cell = default;
        ref Holder<Item> value = ref GoTwin.Shape<Holder<EmptyStruct>, Holder<Item>>(ref cell);
        value.N = 7;
        value.B = 9;
        value.Items = new slice<Item>(new[] { new Item { A = 1, C = 3, O = "o" } });
        value.F = item => item with { A = item.A + 1 };

        for (int i = 0; i < 3; i++)
            GC.Collect();

        Holder<EmptyStruct> copy = cell;
        value.N = 8;

        Assert.AreEqual((nint)8, cell.N);
        Assert.AreEqual((nint)7, copy.N);
        Assert.AreEqual((byte)9, cell.B);

        Holder<Item> back = (Holder<Item>)GoTwin.Rebox(cell, typeof(Holder<Item>));
        Assert.AreEqual(3L, back.Items[0].C);
        Assert.AreEqual("o", back.Items[0].O);
        Assert.AreEqual(2L, back.F!(back.Items[0]).A);
        Assert.AreEqual((nint)8, ((Holder<EmptyStruct>)GoTwin.Unbox(back, typeof(Holder<EmptyStruct>))).N);
        Assert.AreEqual((nint)8, GoTwin.ShapeCell<Holder<EmptyStruct>, Holder<Item>>(back).N);
        Assert.ThrowsException<ArgumentException>(() => GoTwin.Rebox(cell, typeof(slice<Item>)));
    }
}
