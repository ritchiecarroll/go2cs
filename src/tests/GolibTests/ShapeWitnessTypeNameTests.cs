using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.ShapeNames;

namespace go.ShapeNames
{
    // The shapes go2cs emits for the pointer-method constraint idiom (the behavioral PointerMethodConstraint project):
    // `type Tagged[T any, PT interface{ *T; Set(string) }] struct{ v T }` keeps only T, since PT is erased to ж<T>; and
    // `type Box[T any, PT Setter[T]] struct{ items []T }` keeps PT as a shape-witness struct argument. Nested in a
    // `<pkg>_package` class, as converted types are, so their Go names derive as the converter's do.
    public static class pmc_package
    {
        public struct Label { public @string L; }

        public interface SetterΔshape<TΔself, T> { static abstract void Set(TΔself self, @string p0); }

        public readonly struct LabelжSetterΔshape : SetterΔshape<ж<Label>, Label>
        {
            public static void Set(ж<Label> self, @string p0) { }
        }

        public struct Tagged<T> { public T v; }

        public struct Box<T, PTΔSetter> where PTΔSetter : struct, SetterΔshape<ж<T>, T> { public slice<T> items; }
    }
}

namespace GolibTests
{
    // docs/KnownIssues.md#pointer-method-type-name: the reflect and %T name of a type instantiated through the
    // pointer-method idiom is not Go's. Go names `Tagged[Label, *Label]` as `pmc.Tagged[pmc.Label,*pmc.Label]` and
    // `Box[Label, *Label]` as `pmc.Box[pmc.Label,*pmc.Label]`; go2cs drops the erased argument from the first and
    // names the witness struct in the second. These assertions hold today's text, so a cure that prints `*T` at the
    // erased position and in place of the witness fails them on purpose: then update them to Go's text and retire the
    // Known issues entry.
    [TestClass]
    public class ShapeWitnessTypeNameTests
    {
        [TestMethod]
        public void AnErasedPointerMethodArgumentIsMissingFromTheName()
        {
            Assert.AreEqual("pmc.Tagged[ShapeNames/pmc.Label]", GoReflect.GoTypeName(typeof(pmc_package.Tagged<pmc_package.Label>)));
        }

        [TestMethod]
        public void AWitnessArgumentIsNamedAsTheWitnessStruct()
        {
            Assert.AreEqual("pmc.Box[ShapeNames/pmc.Label,ShapeNames/pmc.LabelжSetterΔshape]", GoReflect.GoTypeName(typeof(pmc_package.Box<pmc_package.Label, pmc_package.LabelжSetterΔshape>)));
        }
    }
}
