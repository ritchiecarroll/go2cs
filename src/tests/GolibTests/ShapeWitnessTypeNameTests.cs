using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.ShapeNames;

namespace go.ShapeNames
{
    // The shapes go2cs emits for the pointer-method constraint idiom (the behavioral PointerMethodConstraint project):
    // `type Tagged[T any, PT interface{ *T; Set(string) }] struct{ v T }` keeps only T, since PT is erased to ж<T>; and
    // `type Box[T any, PT Setter[T]] struct{ items []T }` keeps PT as a shape-witness struct argument. Nested in a
    // `<pkg>_package` class, as converted types are, so their Go names derive as the converter's do. Both carry the
    // converter's [GoTypeArgs] stamp, which lists Go's type arguments where the C# type parameters differ from them.
    public static class pmc_package
    {
        public struct Label { public @string L; }

        public interface SetterΔshape<TΔself, T> { static abstract void Set(TΔself self, @string p0); }

        public readonly struct LabelжSetterΔshape : SetterΔshape<ж<Label>, Label>
        {
            public static void Set(ж<Label> self, @string p0) { }
        }

        [GoTypeArgs("T", "*T")] public struct Tagged<T> { public T v; }

        [GoTypeArgs("T", "*T")] public struct Box<T, PTΔSetter> where PTΔSetter : struct, SetterΔshape<ж<T>, T> { public slice<T> items; }

        // The control: the same shape without the stamp names its C# type arguments, the witness struct included.
        public struct Unstamped<T, PTΔSetter> where PTΔSetter : struct, SetterΔshape<ж<T>, T> { public slice<T> items; }
    }
}

namespace GolibTests
{
    // The reflect and %T name of a type instantiated through the pointer-method idiom is Go's: `Tagged[Label, *Label]`
    // is `pmc.Tagged[pmc.Label,*pmc.Label]` though its C# type drops PT, and `Box[Label, *Label]` is
    // `pmc.Box[pmc.Label,*pmc.Label]` though its C# type holds the witness struct there. golib reads both from the
    // [GoTypeArgs] stamp; until 2026-12-16 these assertions held the C# arguments' text (the retired Known issues
    // entry #pointer-method-type-name), and the unstamped control still does.
    [TestClass]
    public class ShapeWitnessTypeNameTests
    {
        [TestMethod]
        public void AnErasedPointerMethodArgumentIsNamedAsGoNamesIt()
        {
            Assert.AreEqual("pmc.Tagged[ShapeNames/pmc.Label,*ShapeNames/pmc.Label]", GoReflect.GoTypeName(typeof(pmc_package.Tagged<pmc_package.Label>)));
        }

        [TestMethod]
        public void AWitnessArgumentIsNamedAsGoNamesIt()
        {
            Assert.AreEqual("pmc.Box[ShapeNames/pmc.Label,*ShapeNames/pmc.Label]", GoReflect.GoTypeName(typeof(pmc_package.Box<pmc_package.Label, pmc_package.LabelжSetterΔshape>)));
        }

        [TestMethod]
        public void AnUnstampedTypeNamesItsCSharpArguments()
        {
            Assert.AreEqual("pmc.Unstamped[ShapeNames/pmc.Label,ShapeNames/pmc.LabelжSetterΔshape]", GoReflect.GoTypeName(typeof(pmc_package.Unstamped<pmc_package.Label, pmc_package.LabelжSetterΔshape>)));
        }
    }
}
