// FieldElemMapKeyDimsTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using go.@internal;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using abi = go.@internal.abi_package;

namespace GolibTests;

// P1-FIELD-ELEM-MAPKEY-DIMS's golib half. A slice, array or channel has no key of its own, so its descriptor's key dims
// are the key of the first map its element chain reaches: Elem() hands them down until that map consumes them, and the
// type's NAME renders them where the map is, through an array and a channel as through a slice and a pointer. The
// ReflectFieldElemMapKeyDims behavioral row is the end-to-end proof (a struct field's record carries the dims).
[TestClass]
public class FieldElemMapKeyDimsTests
{
    [TestMethod]
    public void AContainersNameRendersTheKeyDimsOfTheMapItsElementReaches()
    {
        Assert.AreEqual("[]map[[2]int]bool", GoReflect.GoTypeName(typeof(slice<map<array<nint>, bool>>), null, (GoChanDir[]?)null, new nint[] { 2 }));
        Assert.AreEqual("[2]map[[4]int]bool", GoReflect.GoTypeName(typeof(array<map<array<nint>, bool>>), new nint[] { 2 }, (GoChanDir[]?)null, new nint[] { 4 }));
        Assert.AreEqual("chan map[[7]int]bool", GoReflect.GoTypeName(typeof(channel<map<array<nint>, bool>>), null, (GoChanDir[]?)null, new nint[] { 7 }));
        Assert.AreEqual("[][2][3]map[[2][5]int]string",
            GoReflect.GoTypeName(typeof(slice<array<array<map<array<array<nint>>, @string>>>>), new nint[] { 2, 3 }, (GoChanDir[]?)null, new nint[] { 2, 5 }));
    }

    [TestMethod]
    public void ElemHandsAContainersKeyDimsDownToTheMap()
    {
        foreach ((System.Type type, nint[]? dims) in new (System.Type, nint[]?)[]
                 {
                     (typeof(slice<map<array<nint>, bool>>), null),
                     (typeof(array<map<array<nint>, bool>>), new nint[] { 2 }),
                     (typeof(channel<map<array<nint>, bool>>), null),
                     (typeof(slice<slice<map<array<nint>, bool>>>), null)
                 })
        {
            ж<abi.Type> t = abi.synthType(type, dims, null, (GoChanDir[]?)null, new nint[] { 6 });

            while (t.Value.Kind() != abi.Map)
                t = t.Elem();

            Assert.AreEqual((nint)6, t.Key().Len(), type.ToString());
        }
    }

    private static ж<abi.Type> Stamped(System.Type type, nint[]? dims, nint keyLength) =>
        abi.synthType(type, dims, null, (GoChanDir[]?)null, new nint[] { keyLength });

    // The VALUE route names the descriptor the struct field's record names (P3's CHANGES item 1 on d722efebc1): a slice
    // answers off its creation record, an array off its first element's map, a channel off its cargo, a pointer off
    // its pointee. Before, every one named the key-less descriptor and so a different type than the field.
    [TestMethod]
    public void AValueOfAContainerNamesTheDescriptorItsFieldRecordNames()
    {
        slice<map<array<nint>, bool>> empty = GoReflect.WithElemKeyDims(new slice<map<array<nint>, bool>>(new map<array<nint>, bool>[0]), 2);
        Assert.AreSame(Stamped(typeof(slice<map<array<nint>, bool>>), null, 2), abi.TypeOf(empty), "recorded empty slice");

        map<array<nint>, bool> keyed = GoReflect.WithMapKeyDims(new map<array<nint>, bool>(), 4);
        array<map<array<nint>, bool>> held = new(new[] { keyed, keyed });
        Assert.AreSame(Stamped(typeof(array<map<array<nint>, bool>>), new nint[] { 2 }, 4), abi.TypeOf(held), "array observed through element 0");

        // A nil map in front of a made one: the first element that answers, as Go names the type whichever map is nil.
        array<map<array<nint>, bool>> second = new(new[] { default, keyed });
        Assert.AreSame(Stamped(typeof(array<map<array<nint>, bool>>), new nint[] { 2 }, 4), abi.TypeOf(second), "array observed through its first answering element");

        channel<map<array<nint>, bool>> made = new(0, ChanCargo.Of(null, null, new nint[] { 7 }));
        Assert.AreSame(Stamped(typeof(channel<map<array<nint>, bool>>), null, 7), abi.TypeOf(made), "channel cargo");

        slice<map<array<nint>, bool>> six = GoReflect.WithElemKeyDims(new slice<map<array<nint>, bool>>(new map<array<nint>, bool>[0]), 6);
        Assert.AreSame(Stamped(typeof(ж<slice<map<array<nint>, bool>>>), null, 6), abi.TypeOf(builtin.Ꮡ(six)), "pointer to a recorded slice");
    }

    // PIN, known issue "A nil slice of maps, or an array of nil maps, names a different type through reflect than its
    // struct field" (docs/KnownIssues.md): a nil slice, an array whose maps are nil, and a slice append grew or sliced
    // from an array whose maps are nil carry nothing to read the key length from, so the value names the key-less descriptor, not the field's,
    // and its key refuses its length. A cure turns this red.
    [TestMethod]
    public void ANilSliceAndAnArrayOfNilMapsCarryNoKeyDims()
    {
        foreach ((object value, ж<abi.Type> field) in new (object, ж<abi.Type>)[]
                 {
                     (default(slice<map<array<nint>, bool>>), Stamped(typeof(slice<map<array<nint>, bool>>), null, 2)),
                     (new array<map<array<nint>, bool>>(2), Stamped(typeof(array<map<array<nint>, bool>>), new nint[] { 2 }, 4)),
                     // append past capacity moves the elements to new storage the creation record is not on.
                     (builtin.append(GoReflect.WithElemKeyDims(new slice<map<array<nint>, bool>>(new map<array<nint>, bool>[0]), 2), (map<array<nint>, bool>)default!),
                      Stamped(typeof(slice<map<array<nint>, bool>>), null, 2)),
                     // a slice of an array of nil maps (a[:]) shares the array's storage, which no creation record is on.
                     (new array<map<array<nint>, bool>>(2)[..], Stamped(typeof(slice<map<array<nint>, bool>>), null, 2))
                 })
        {
            ж<abi.Type> t = abi.TypeOf(value);
            Assert.AreNotSame(field, t, value.GetType().ToString());

            while (t.Value.Kind() != abi.Map)
                t = t.Elem();

            Assert.ThrowsException<PanicException>(() => t.Key().Len(), value.GetType().ToString());
        }
    }
}
