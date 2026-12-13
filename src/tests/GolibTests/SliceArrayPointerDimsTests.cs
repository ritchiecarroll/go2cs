using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using reflect = go.reflect_package;

namespace GolibTests;

/// <summary>
/// P2-DIMS-FOLLOWON, the c type level: a slice whose element is a POINTER that reaches an unnamed array records the
/// pointee's lengths where it is made, because a nil element has nothing to measure. The converter spells
/// <c>[]*[4]int{nil}</c> as <c>GoReflect.WithElemDims(slice&lt;ж&lt;array&lt;nint&gt;&gt;&gt;([default]), 4)</c>, and
/// <c>reflect.Value.Index</c> passes the slice's lengths to the element it hands out.
/// </summary>
/// <remarks>
/// The three PINNED arms are the shapes KnownIssues discloses as still refused ("Reflection refuses the length of an
/// unnamed array type built without a value"); each reads the converter's own spelling, so a cure flips its pin.
/// </remarks>
[TestClass]
public class SliceArrayPointerDimsTests
{
    private static string? RefusalOf(System.Func<object> read)
    {
        try
        {
            _ = read();
        }
        catch (System.Exception ex)
        {
            return ex.Message;
        }

        return null;
    }

    /// <summary>
    /// <c>[]*[4]int{nil}</c>: the recorded slice answers the pointee's length through its type and through the nil
    /// element <c>Index</c> hands out. The same slice unrecorded is the control: it refuses, as golib did before.
    /// </summary>
    [TestMethod]
    public void ARecordedSliceOfNilArrayPointersKeepsThePointeeLength()
    {
        slice<ж<array<nint>>> recorded = GoReflect.WithElemDims(builtin.slice<ж<array<nint>>>([default]), 4);

        Assert.AreEqual((nint)4, reflect.TypeOf(recorded).Elem().Elem().Len(), "the type must read the recorded length");
        Assert.AreEqual((nint)4, reflect.ValueOf(recorded).Index(0).Type().Elem().Len(),
            "the nil element Index hands out must keep the slice's length");

        slice<ж<array<nint>>> unrecorded = builtin.slice<ж<array<nint>>>([default]);
        Assert.IsNotNull(RefusalOf(() => reflect.TypeOf(unrecorded).Elem().Elem().Len()),
            "the control: an unrecorded slice has nothing to measure");
    }

    /// <summary>
    /// PINNED, E2's limit: a NIL slice of array pointers, <c>var sp []*[4]int</c>, has no backing to record on. E2 carries
    /// the length where the converter writes the conversion into an interface (ReflectNilSliceDims line c4); built and
    /// boxed in C# as here, with no such conversion, <c>reflect.TypeOf(sp).Elem().Elem().Len()</c> still refuses by name
    /// where Go reads 4, as a nil reaching an interface through a type parameter does.
    /// </summary>
    [TestMethod]
    public void PinnedANilSliceOfArrayPointersRefusesThePointeeLengthByName()
    {
        slice<ж<array<nint>>> sp = default;
        string? refusal = RefusalOf(() => reflect.TypeOf(sp).Elem().Elem().Len());

        Assert.IsNotNull(refusal, "the shape is disclosed as refused; an answer means the pin is stale");
        StringAssert.Contains(refusal, "is not known", "the refusal must name the missing length");
    }

    /// <summary>
    /// PINNED, out of scope (GoReflect.TypeLayout.cs's recorded boundary): <c>append([]*[4]int{}, nil)</c> grows into
    /// a fresh backing that carries no record, so the pointee's length refuses by name where Go reads 4. An append
    /// within capacity keeps the record; that is the control.
    /// </summary>
    [TestMethod]
    public void PinnedAGrowingAppendOfArrayPointersRefusesThePointeeLengthByName()
    {
        slice<ж<array<nint>>> grown = builtin.append(GoReflect.WithElemDims(builtin.slice<ж<array<nint>>>([]), 4), (ж<array<nint>>)(null));
        string? refusal = RefusalOf(() => reflect.TypeOf(grown).Elem().Elem().Len());

        Assert.IsNotNull(refusal, "the shape is disclosed as refused; an answer means the pin is stale");
        StringAssert.Contains(refusal, "is not known", "the refusal must name the missing length");

        slice<ж<array<nint>>> within = builtin.append(GoReflect.WithElemDims(new slice<ж<array<nint>>>(0, 4), 4), (ж<array<nint>>)(null));
        Assert.AreEqual((nint)4, reflect.TypeOf(within).Elem().Elem().Len(), "the control: an append within capacity keeps the record");
    }

    /// <summary>
    /// PINNED, out of scope: an array of array pointers with no live element, <c>[2]*[4]int{}</c>, measures only its
    /// own length (there is nothing behind a nil pointer to measure, and nothing records it), so the pointee's length
    /// refuses by name where Go reads 4, through the type and through <c>Index</c>. A live first element is the control.
    /// </summary>
    [TestMethod]
    public void PinnedAnArrayOfNilArrayPointersRefusesThePointeeLengthByName()
    {
        array<ж<array<nint>>> arr = new ж<array<nint>>[] { }.array(2);

        Assert.AreEqual((nint)2, reflect.TypeOf(arr).Len(), "the array measures its own length");

        string? refusal = RefusalOf(() => reflect.TypeOf(arr).Elem().Elem().Len());
        Assert.IsNotNull(refusal, "the shape is disclosed as refused; an answer means the pin is stale");
        StringAssert.Contains(refusal, "is not known", "the refusal must name the missing length");

        string? indexRefusal = RefusalOf(() => reflect.ValueOf(arr.Clone()).Index(0).Type().Elem().Len());
        Assert.IsNotNull(indexRefusal, "the shape is disclosed as refused through Index too");

        array<ж<array<nint>>> live = new ж<array<nint>>[] { builtin.Ꮡ(new array<nint>(4)) }.array(2);
        Assert.AreEqual((nint)4, reflect.TypeOf(live).Elem().Elem().Len(), "the control: a live first element measures it");
    }
}
