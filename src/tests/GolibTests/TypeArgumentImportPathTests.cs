using System;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.TypeArgPath;

namespace go.TypeArgPath
{
    // A converted library package, nested in a `<pkg>_package` class as the converter emits it, so its Go name and
    // import path (`TypeArgPath/lib`) derive as a converted program's do.
    public static class lib_package
    {
        public struct Item { public nint N; }

        public struct Pair<A, B> { public A A_; public B B_; }
    }
}

namespace GolibTests
{
    // Go qualifies every defined type inside an instantiation's brackets by IMPORT PATH, not only a named argument:
    // `main.Plain[[]TypeArgPath/lib.Item]`, `main.Plain[map[string]*TypeArgPath/lib.Item]`. An unnamed (composite)
    // argument rendered through the ordinary type-name path and qualified by package NAME (`main.Plain[[]lib.Item]`).
    // The expected strings are go1.26.12's `%T` of the same instantiations; the behavioral TypeArgumentImportPath
    // project prints them against `go run`.
    [TestClass]
    public class TypeArgumentImportPathTests
    {
        // Package main: outside the `go.` namespaces, so its import path is `main`, as Go's is.
        private static class main_package
        {
            public struct Plain<T> { public T V; }

            // A lifted anonymous struct, `struct{ X lib.Item }`, as the converter stamps it.
            [GoType("dyn")] public struct main_type { public lib_package.Item X; }
        }

        [TestMethod]
        public void ANamedArgumentKeepsItsImportPath()
        {
            Assert.AreEqual("main.Plain[TypeArgPath/lib.Item]", GoReflect.GoTypeName(typeof(main_package.Plain<lib_package.Item>)));
        }

        [TestMethod]
        public void ACompositeArgumentQualifiesItsDefinedTypesByImportPath()
        {
            Assert.AreEqual("main.Plain[*TypeArgPath/lib.Item]", GoReflect.GoTypeName(typeof(main_package.Plain<ж<lib_package.Item>>)));
            Assert.AreEqual("main.Plain[[]TypeArgPath/lib.Item]", GoReflect.GoTypeName(typeof(main_package.Plain<slice<lib_package.Item>>)));
            Assert.AreEqual("main.Plain[map[string]*TypeArgPath/lib.Item]", GoReflect.GoTypeName(typeof(main_package.Plain<map<@string, ж<lib_package.Item>>>)));
            Assert.AreEqual("main.Plain[chan TypeArgPath/lib.Item]", GoReflect.GoTypeName(typeof(main_package.Plain<channel<lib_package.Item>>)));
            Assert.AreEqual("main.Plain[func(*TypeArgPath/lib.Item) string]", GoReflect.GoTypeName(typeof(main_package.Plain<Func<ж<lib_package.Item>, @string>>)));
        }

        [TestMethod]
        public void ANestedInstantiationInsideACompositeArgumentQualifiesEveryLevel()
        {
            Assert.AreEqual("main.Plain[[]main.Plain[*TypeArgPath/lib.Item]]", GoReflect.GoTypeName(typeof(main_package.Plain<slice<main_package.Plain<ж<lib_package.Item>>>>)));
            Assert.AreEqual("lib.Pair[[]TypeArgPath/lib.Item,int]", GoReflect.GoTypeName(typeof(lib_package.Pair<slice<lib_package.Item>, nint>)));
            Assert.AreEqual("lib.Pair[TypeArgPath/lib.Item,*TypeArgPath/lib.Item]", GoReflect.GoTypeName(typeof(lib_package.Pair<lib_package.Item, ж<lib_package.Item>>)));
        }

        [TestMethod]
        public void ALiftedAnonymousStructArgumentRendersStructurallyByImportPath()
        {
            // The lift sits in a package class, so it has a package path, and has no Go name: it renders as Go spells
            // the struct, never as the lift's C# name (`main.main_type`).
            Assert.AreEqual("main.Plain[struct { X TypeArgPath/lib.Item }]", GoReflect.GoTypeName(typeof(main_package.Plain<main_package.main_type>)));
            Assert.AreEqual("struct { X lib.Item }", GoReflect.GoTypeName(typeof(main_package.main_type)));
        }

        [TestMethod]
        public void OutsideBracketsADefinedTypeKeepsItsPackageName()
        {
            // The control: the import-path mode is scoped to the argument being rendered and does not leak past it.
            GoReflect.GoTypeName(typeof(main_package.Plain<slice<lib_package.Item>>));

            Assert.AreEqual("[]lib.Item", GoReflect.GoTypeName(typeof(slice<lib_package.Item>)));
            Assert.AreEqual("*lib.Item", GoReflect.GoTypeName(typeof(ж<lib_package.Item>)));
        }
    }
}
