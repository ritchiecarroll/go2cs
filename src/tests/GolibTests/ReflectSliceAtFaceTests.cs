using System.Collections.Generic;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;
using @unsafe = go.unsafe_package;
using reflect = go.reflect_package;

namespace GolibTests;

// P5-AOT-SLICEAT (2026-12-10). reflect.SliceAt made unsafe.Slice<T> for its element type with
// MakeGenericMethod at run time, which a Native AOT image cannot do: the program exited 2 for every
// element type. It now asks the slice type itself, through golib's IGoReflectSliceAt (carried by
// slice<T>), to hand its T to reflect's IGoSliceAtBuilder. The same cut converts the pointer VALUE
// (unsafe.Pointer.To<T>) in place of a cast through uintptr, which lost the storage of a pointer-element
// array and made unsafe.Slice refuse it under the JIT too ("native pointer array"). The AOT half is
// proven by the behavioral row ReflectSliceAtShapes published with PublishAot; these pin the dispatch
// and the pointer-element shape under the JIT.
[TestClass]
public class ReflectSliceAtFaceTests
{
    private sealed class RecordingBuilder : IGoSliceAtBuilder
    {
        public readonly List<(System.Type Elem, nint Length)> Calls = [];

        public object SliceAt<T>(nint length)
        {
            Calls.Add((typeof(T), length));
            return default(slice<T>);
        }
    }

    [TestMethod]
    public void EachSliceTypeHandsItsOwnElementTypeToTheBuilder()
    {
        RecordingBuilder builder = new();

        // A zero value is what reflect asks, so the face reads nothing of the slice it is called on.
        ((IGoReflectSliceAt)default(slice<nint>)).ReflectSliceAt(builder, 4);
        ((IGoReflectSliceAt)default(slice<@string>)).ReflectSliceAt(builder, 2);
        ((IGoReflectSliceAt)default(slice<ж<nint>>)).ReflectSliceAt(builder, 0);

        CollectionAssert.AreEqual(
            new[] { (typeof(nint), (nint)4), (typeof(@string), (nint)2), (typeof(ж<nint>), (nint)0) },
            builder.Calls,
            "element type and length each slice type passed to IGoSliceAtBuilder.SliceAt<T>");
    }

    [TestMethod]
    public void SliceAtOverAnArrayOfPointersAliasesIt()
    {
        // The row's line 4 with an int pointee: `ptrs := [4]*int{p0, p1, nil, p0}`, then
        // `reflect.SliceAt(TypeOf(p0), unsafe.Pointer(&ptrs[0]), 4)`, spelled as the converter emits it.
        // Before the cut this panicked "native pointer array".
        heap((nint)7, out ж<nint> p0);
        heap((nint)8, out ж<nint> p1);
        ref array<ж<nint>> arr = ref heap(new array<ж<nint>>([p0, p1, default!, p0]), out ж<array<ж<nint>>> ptrs);

        reflect.Value s = reflect.SliceAt(reflect.TypeOf(p0), @unsafe.Pointer.FromBox(ptrs.at<ж<nint>>(0)), 4);

        Assert.AreEqual((nint)4, s.Len(), "Len");
        Assert.AreEqual((long)8, s.Index(1).Elem().Int(), "s.Index(1).Elem().Int()");
        Assert.IsTrue(s.Index(2).IsNil(), "s.Index(2).IsNil()");

        // It aliases the array: a write through the slice lands in ptrs.
        s.Index(2).Set(reflect.ValueOf(p1));
        Assert.AreSame(p1, arr[2], "ptrs[2] after s.Index(2).Set(ValueOf(p1))");
    }
}
