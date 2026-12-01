using System;
using System.Collections.Generic;
using System.Linq;
using System.Reflection;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;

namespace GolibTests;

// builtin.GoZero<T>() and @new<T>(), and their struct forms GoZero<S, T1...>() / @new<S, T1...>(): the zero value of a
// type parameter, or of a struct holding one by value, where no array-dims companion carries the length (a method of a
// generic type; the converter's arrayTypeArgZero.go). It is the plain zero for every type argument but array<E>, whose
// Go length is not in its C# type. There it is the UNSIZED zero, array<E>.Unsized: building, copying, storing and
// overwriting it is free, as in Go, where such a zero may never be shown, and every READ of it panics by name, since a
// length-0 array would be a silent wrong value. A struct form puts the unsized zero in each field the parameter types.
// A NAMED array converts to a wrapper that knows its length. golib's own callers whose zero must not panic (a map miss,
// a closed-channel receive, a failed type assertion) read GoZeroUnchecked, which this pins too.
// ArrayTypeArgZeroRefusals runs the converted forms.
[TestClass]
public class GoZeroArrayRefusalTests
{
    private const string Refusal = "go2cs: the zero value of a type parameter whose type argument is an array has no length in C#";

    private struct Cell<T>
    {
        public T V;
    }

    // `struct { V T; W [2]int; Vs [2]T; Inner Cell[T] }`: W only closes to the same array<nint> when T is [2]int, and
    // keeps the length its own declaration gives it.
    private struct Mixed<T>
    {
        public T V;
        public array<nint> W;
        public array<T> Vs;
        public Cell<T> Inner;
    }

    [TestMethod]
    public void ANonArrayTypeArgumentIsThePlainZero()
    {
        Assert.AreEqual((nint)0, builtin.GoZero<nint>(), "an int zero");
        Assert.AreEqual((@string)"", builtin.GoZero<@string>(), "a string zero");
        Assert.IsTrue(builtin.GoZero<slice<nint>>() == builtin.nil, "a slice zero is nil");
        Assert.AreEqual((nint)0, builtin.GoZero<Cell<nint>, nint>().V, "a struct zero holding an int");
        Assert.AreEqual((nint)0, builtin.@new<nint>().Value, "new(int)");
        Assert.AreEqual((nint)0, builtin.@new<Cell<nint>, nint>().Value.V, "new of a struct holding an int");
    }

    [TestMethod]
    public void AnArrayTypeArgumentBuildsTheUnsizedZero()
    {
        Assert.IsTrue(builtin.GoZero<array<nint>>().IsUnsized, "var z T");
        Assert.IsTrue(builtin.GoZero<Cell<array<nint>>, array<nint>>().V.IsUnsized, "a struct holding T");
        Assert.IsTrue(builtin.GoZero<Cell<array<byte>>, nint, array<byte>>().V.IsUnsized, "the second of two parameters");
        Assert.IsTrue(builtin.GoZero<Cell<array<byte>>, nint, nint, array<byte>>().V.IsUnsized, "the third of three parameters");
        Assert.IsTrue(builtin.@new<array<nint>>().Value.IsUnsized, "new(T)");
        Assert.IsTrue(builtin.@new<Cell<array<nint>>, array<nint>>().Value.V.IsUnsized, "new of a struct holding T");
        Assert.IsTrue(builtin.@new<Cell<array<byte>>, nint, array<byte>>().Value.V.IsUnsized, "new, the second of two parameters");
        Assert.IsTrue(builtin.@new<Cell<array<byte>>, nint, nint, array<byte>>().Value.V.IsUnsized, "new, the third of three parameters");
    }

    // The converter passes a parameter only for a struct that holds it by value, so a walk that finds no field the
    // parameter types read no field metadata (a trimmed build): that zero refuses where it is built, never left short.
    [TestMethod]
    public void AStructZeroWithNoFieldToMarkRefusesWhereItIsBuilt()
    {
        PanicException panic = Assert.ThrowsException<PanicException>(() => builtin.GoZero<Cell<nint>, nint, array<byte>>(), "an unmarkable struct zero");
        StringAssert.StartsWith(panic.Message, Refusal, "the refusal's text");
        StringAssert.Contains(panic.Message, "no field", "names what is missing");
    }

    [TestMethod]
    public void AStructZeroMarksOnlyTheFieldsTheParameterTypes()
    {
        Mixed<array<nint>> zero = builtin.GoZero<Mixed<array<nint>>, array<nint>>();

        Assert.IsTrue(zero.V.IsUnsized, "the field typed T");
        Assert.IsTrue(zero.Inner.V.IsUnsized, "the field typed T in a nested struct");
        Assert.IsFalse(zero.W.IsUnsized, "a field declared [2]int that closes to the same array<nint>");
        Assert.IsFalse(zero.Vs.IsUnsized, "an array of T is not itself the parameter");

        Mixed<array<nint>> sized = new() { Vs = new array<array<nint>>(2) };
        Mixed<array<nint>> marked = builtin.GoZero<Mixed<array<nint>>, array<nint>>();
        Assert.IsTrue(marked.V.IsUnsized && !sized.Vs[0].IsUnsized, "the control: a sized element is not the unsized zero");
    }

    // Every member of array<E>, its interfaces' members (their default bodies included), its operators and golib's
    // array entry points, invoked on the unsized zero: each refuses by name. A member added later is in the set without
    // being named here; one that does not read the value is named in NotReads, with the reason.
    [TestMethod]
    public void EveryReadOfTheUnsizedZeroRefuses()
    {
        array<nint> unsized = builtin.GoZero<array<nint>>();
        List<string> failures = [];

        foreach ((string name, Action read) in Reads(unsized))
        {
            string? outcome = Outcome(read);

            if (outcome is not null)
                failures.Add($"{name}: {outcome}");
        }

        Assert.AreEqual(0, failures.Count, "reads of the unsized zero that do not refuse by name:\n" + string.Join("\n", failures));
    }

    // The control for the test above: the same members on a sized array and on the null-backed default never refuse.
    [TestMethod]
    public void NoReadOfASizedArrayRefuses()
    {
        foreach (array<nint> value in new[] { new array<nint>(2), default(array<nint>), new array<nint>(0) })
        {
            foreach ((string name, Action read) in Reads(value))
            {
                try
                {
                    read();
                }
                catch (Exception ex) when (Unwrap(ex) is PanicException panic && panic.Message.StartsWith(Refusal, StringComparison.Ordinal))
                {
                    Assert.Fail($"{name}: a length-{value.Length} array refused");
                }
                catch
                {
                    // an index out of range, a NotSupported list mutation: not this refusal
                }
            }
        }
    }

    [TestMethod]
    public void WritingTheUnsizedZeroIsNotARead()
    {
        array<nint> unsized = builtin.GoZero<array<nint>>();

        array<nint> copied = unsized;
        Assert.IsTrue(copied.IsUnsized, "a copy is the unsized zero still");

        array<nint> dest = unsized;
        dest.Assign(new array<nint>(new nint[] { 1, 2 }));
        Assert.AreEqual("[1 2]", dest.ToString(), "`z = v` overwrites the unsized zero with v");

        array<nint> sized = new(new nint[] { 5, 6 });
        sized.Assign(unsized);
        Assert.AreEqual("[0 0]", sized.ToString(), "`d = z` zeroes d at d's own length");

        array<nint> empty = default;
        empty.Assign(unsized);
        Assert.IsTrue(empty.IsUnsized, "`d = z` into a storage-less array copies the unsized zero, unread");

        array<nint> assigned = ((IGoValueAssign<array<nint>>)unsized).AssignedFrom(new array<nint>(new nint[] { 7 }));
        Assert.AreEqual("[7]", assigned.ToString(), "the in-place assignment takes the source");

        ж<array<nint>> box = builtin.@new<array<nint>>();
        box.Assign(new array<nint>(new nint[] { 3, 4 }));
        Assert.AreEqual("[3 4]", box.Value.ToString(), "`*p = v` through new(T)");
    }

    [TestMethod]
    public void GolibsOwnZeroDoesNotRefuse()
    {
        Assert.AreEqual((nint)0, builtin.GoZeroUnchecked<array<nint>>().Length, "the unchecked zero is the short array");

        map<@string, array<nint>> m = new();
        Assert.AreEqual((nint)0, m["absent"].Length, "a map miss with no factory reads the unchecked zero");

        (array<nint> value, bool ok) = m["absent", builtin.ꟷ];
        Assert.IsFalse(ok, "a comma-ok miss reports not found");
        Assert.AreEqual((nint)0, value.Length, "and reads the unchecked zero");
    }

    // Members that do not read the array's value: type facts, mutations IList refuses for every array, the hook that
    // hands out the unsized zero, the in-place assignment (WritingTheUnsizedZeroIsNotARead) and the marker test itself.
    private static readonly Dictionary<string, string> NotReads = new()
    {
        ["get_IsUnsized"] = "the marker test",
        ["RefuseIfUnsized"] = "the refusal itself",
        ["get_UnsizedZero"] = "hands out the unsized zero",
        ["ReflectFirstArrayLength"] = "answers -1 from the element type before any read when the element is not an array",
        ["AssignedFrom"] = "an overwrite",
        ["get_IsReadOnly"] = "a type fact",
        ["get_ElementHoldsReferences"] = "a type fact",
        ["get_ReflectElementType"] = "a type fact",
        ["Insert"] = "NotSupported for every array",
        ["RemoveAt"] = "NotSupported for every array",
        ["Add"] = "NotSupported for every array",
        ["Clear"] = "NotSupported for every array",
        ["Remove"] = "NotSupported for every array",
        ["GetType"] = "a type fact",
        ["MemberwiseClone"] = "a struct copy",
        ["Finalize"] = "not a value member",
    };

    private static bool IsNotRead(MethodInfo method)
    {
        string name = method.Name;
        int dot = name.LastIndexOf('.');
        return NotReads.ContainsKey(dot < 0 ? name : name[(dot + 1)..]);
    }

    private static IEnumerable<(string Name, Action Read)> Reads(array<nint> value)
    {
        Type type = typeof(array<nint>);
        object boxed = value;

        // the struct's own members: public, internal and explicit interface implementations; private helpers are
        // reached only through these
        foreach (MethodInfo method in type.GetMethods(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic | BindingFlags.DeclaredOnly))
        {
            if ((method.IsPrivate && !method.Name.Contains('.')) || IsNotRead(method) || !Invokable(method))
                continue;

            yield return ($"array<E>.{method.Name}", () => method.Invoke(value, Arguments(method, value)));
        }

        // every interface member, by dispatch, so a default body (IArray.IndexIsValid, IGoReflectSequence's) is called
        foreach (Type face in type.GetInterfaces())
        {
            foreach (MethodInfo method in face.GetMethods())
            {
                if (IsNotRead(method) || !Invokable(method))
                    continue;

                yield return ($"{face.Name}.{method.Name}", () => method.Invoke(boxed, Arguments(method, value)));
            }
        }

        // operators and conversions that take the array
        foreach (MethodInfo method in type.GetMethods(BindingFlags.Static | BindingFlags.Public | BindingFlags.DeclaredOnly))
        {
            if (!method.GetParameters().Any(p => IsArrayParameter(p.ParameterType)) || !Invokable(method))
                continue;

            yield return ($"array<E>.{method.Name}({string.Join(", ", method.GetParameters().Select(p => p.ParameterType.Name))})",
                () => method.Invoke(null, Arguments(method, value)));
        }

        // the members whose Span return reflection cannot box, and golib's entry points that take an array
        yield return ("array<E>.ToSpan", () => value.ToSpan());
        yield return ("array<E>.ꓸꓸꓸ", () => _ = value.ꓸꓸꓸ.Length);
        yield return ("IArray<E>.ToSpan", () => ((IArray<nint>)value).ToSpan());
        yield return ("builtin.len", () => builtin.len(value));
        yield return ("builtin.cap", () => builtin.cap(value));
        yield return ("builtin.range", () => { foreach ((nint, nint) _ in builtin.range(value)) { } });
        yield return ("builtin.Ꮡ", () => builtin.Ꮡ(value, 0));
        yield return ("builtin.Ꮡelem", () => builtin.Ꮡelem(value, 0));
        yield return ("slice(array)", () => _ = new slice<nint>(value));
        yield return ("slice(array, low, high)", () => _ = new slice<nint>(value, 0, 0));
        yield return ("Assign from (into storage-less)", () => { array<nint> dest = default; dest.Assign(value); _ = dest.Length; });
        yield return ("Clone", () => value.Clone());
        yield return ("foreach", () => { foreach (nint _ in value) { } });
        yield return ("fmt-style ToString", () => _ = $"{value}");
    }

    // Reflection invokes a member whose parameters and return box; a Span return or parameter is called by hand above.
    private static bool Invokable(MethodInfo method) =>
        !method.ReturnType.IsByRefLike && !method.ContainsGenericParameters &&
        method.GetParameters().All(p => !(p.ParameterType.IsByRef ? p.ParameterType.GetElementType()! : p.ParameterType).IsByRefLike);

    private static bool IsArrayParameter(Type type)
    {
        Type plain = type.IsByRef ? type.GetElementType()! : type;
        return plain == typeof(array<nint>) || plain == typeof(IArray) || plain == typeof(IArray<nint>);
    }

    private static object?[] Arguments(MethodInfo method, array<nint> value) =>
        method.GetParameters().Select(p => Argument(p.ParameterType, value)).ToArray();

    private static object? Argument(Type type, array<nint> value)
    {
        Type plain = type.IsByRef ? type.GetElementType()! : type;

        if (IsArrayParameter(plain))
            return value;

        // an object comparand is the array itself, so an Equals that tests its type first goes on to read
        if (plain == typeof(object))
            return value;

        if (plain == typeof(Func<object>))
            return (Func<object>)(() => (nint)0);

        if (plain == typeof(nint[]))
            return new nint[4];

        if (plain == typeof(Range))
            return new Range(0, 0);

        return plain.IsValueType ? Activator.CreateInstance(plain) : null;
    }

    // null when the read refused by name; otherwise what happened instead
    private static string? Outcome(Action read)
    {
        try
        {
            read();
            return "no refusal";
        }
        catch (Exception ex)
        {
            Exception inner = Unwrap(ex);

            if (inner is PanicException panic && panic.Message.StartsWith(Refusal, StringComparison.Ordinal))
                return null;

            return $"{inner.GetType().Name}: {inner.Message}";
        }
    }

    private static Exception Unwrap(Exception ex)
    {
        while (ex is TargetInvocationException { InnerException: { } inner })
            ex = inner;

        return ex;
    }
}
