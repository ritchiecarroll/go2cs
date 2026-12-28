// StatedAssertionTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Linq;
using System.Reflection;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using go.golib;
using static go.builtin;

namespace GolibTests
{
    /// <summary>
    /// Assertions on a value that reflect built over a defined interface type, <c>type Any interface{}</c>: <c>[]Any</c> and
    /// <c>[]any</c> are one C# type, and an assertion states which one it asks for (builtin.StatedAssertions.cs). One that does
    /// not know has to refuse by name, and never to answer false.
    /// </summary>
    [TestClass]
    public class StatedAssertionTests
    {
        private const string Refusal = "does not tell the two apart";

        private static object Built(object value, Type stated)
        {
            GoReflect.StoredTypeOf(stated);
            object built = NamedTypeValue.Of(value, stated);
            Assert.IsInstanceOfType(built, typeof(NamedTypeValue));
            return built;
        }

        private static object Slice => Built(new slice<object>([1]), typeof(slice<stated_package.Anyᴅ>));

        private static object Func => Built((Action<object>)(static _ => { }), typeof(Action<stated_package.Anyᴅ>));

        private static object NilFunc
        {
            get
            {
                GoReflect.StoredTypeOf(typeof(Action<stated_package.Anyᴅ>));
                return GoReflect.CanonicalNilFunc(typeof(Action<stated_package.Anyᴅ>));
            }
        }

        private static void Refuses(Func<object?> assertion) =>
            StringAssert.Contains(Assert.ThrowsException<PanicException>(() => assertion()).Message, Refusal);

        [TestMethod]
        public void AnAssertionThatStatesTheTypeIsAnswered()
        {
            Assert.IsTrue(Slice.AsGoType(typeof(slice<stated_package.Anyᴅ>))._<slice<object>>(true).Item2);
            Assert.AreEqual(1, (int)Slice.AsGoType(typeof(slice<stated_package.Anyᴅ>))._<slice<object>>()[0]);
            Assert.IsFalse(Slice.AsGoType(typeof(slice<stated_package.Otherᴅ>))._<slice<object>>(true).Item2);
            Assert.IsFalse(Slice.AsGoType(typeof(slice<stated_package.Otherᴅ>))._<slice<object>>(out _));
            Assert.IsFalse(Slice.AsGoType(typeof(map<@string, stated_package.Anyᴅ>))._<map<@string, object>>(true).Item2);

            Assert.IsTrue(Func.AsGoType(typeof(Action<stated_package.Anyᴅ>))._ᶠ<Action<object>>(true).Item2);
            Assert.IsFalse(Func.AsGoType(typeof(Action<stated_package.Otherᴅ>))._ᶠ<Action<object>>(true).Item2);
            Assert.IsTrue(NilFunc.AsGoType(typeof(Action<stated_package.Anyᴅ>))._ᶠ<Action<object>>(out Action<object>? nil));
            Assert.IsNull(nil);
            Assert.IsFalse(NilFunc.AsGoType(typeof(Action<stated_package.Otherᴅ>))._ᶠ<Action<object>>(true).Item2);
        }

        [TestMethod]
        public void AnAssertionThatStatesNothingAsksForTheTypeThatCSharpNames()
        {
            Assert.IsFalse(Slice._<slice<object>>(true).Item2);
            Assert.IsFalse(Slice._<slice<object>>(out _));
            Assert.IsFalse(Slice._<int>(true).Item2);
            Assert.IsFalse(Func._ᶠ<Action<object>>(true).Item2);
            Assert.IsFalse(NilFunc._ᶠ<Action<object>>(true).Item2);

            object plain = new slice<object>([1]);
            Assert.IsTrue(plain._<slice<object>>(true).Item2);
            Assert.IsTrue(plain.AsGoType(typeof(slice<stated_package.Anyᴅ>))._<slice<object>>(true).Item2);
        }

        [TestMethod]
        public void AFailedAssertionNamesTheTypeItAskedFor()
        {
            PanicException other = Assert.ThrowsException<PanicException>(() => { _ = Slice.AsGoType(typeof(slice<stated_package.Otherᴅ>))._<slice<object>>(); });
            StringAssert.EndsWith(other.Message, "is []stated.Any, not []stated.Other");

            PanicException plain = Assert.ThrowsException<PanicException>(() => { _ = Slice._<slice<object>>(); });
            StringAssert.EndsWith(plain.Message, "is []stated.Any, not []interface {}");

            PanicException func = Assert.ThrowsException<PanicException>(() => { _ = Func.AsGoType(typeof(Action<stated_package.Otherᴅ>))._ᶠ<Action<object>>(); });
            StringAssert.EndsWith(func.Message, "is func(stated.Any), not func(stated.Other)");
        }

        // `x._<T>(ᐧ, [])`: the type parameter is []Any or []any, and C# has one type for both.
        [TestMethod]
        public void GenericCodeRefuses()
        {
            Refuses(() => Slice._<slice<object>>(true, []));
            Refuses(() => Slice._<slice<object>>([]));
            Refuses(() => Func._ᶠ<Action<object>>(true, ""));
            Refuses(() => NilFunc._ᶠ<Action<object>>(true, ""));
            Assert.IsFalse(Slice._<int>(true, []).Item2);
            Assert.IsFalse(Func._ᶠ<Action<int>>(true, "").Item2);
        }

        // `x.IfGoType(typeof(slice<Tᴺ>))._<slice<T>>(ᐧ, [])`: generic code that is given the name of T. A yes is certain. A no is
        // not, since the name given for []Any is slice<object>.
        [TestMethod]
        public void GenericCodeThatHasTheNameSaysYesOrRefuses()
        {
            Assert.IsTrue(Slice.IfGoType(typeof(slice<stated_package.Anyᴅ>))._<slice<object>>(true, []).Item2);
            Assert.AreEqual(1, (int)Slice.IfGoType(typeof(slice<stated_package.Anyᴅ>))._<slice<object>>([])[0]);
            Assert.IsTrue(Func.IfGoType(typeof(Action<stated_package.Anyᴅ>))._ᶠ<Action<object>>(true, "").Item2);
            Assert.IsTrue(NilFunc.IfGoType(typeof(Action<stated_package.Anyᴅ>))._ᶠ<Action<object>>(out Action<object>? nil, ""));
            Assert.IsNull(nil);

            Refuses(() => Slice.IfGoType(typeof(slice<stated_package.Otherᴅ>))._<slice<object>>(true, []));
            Refuses(() => Slice.IfGoType(typeof(slice<object>))._<slice<object>>(true, []));
            Refuses(() => Slice.IfGoType(typeof(slice<go.nested.stated_package.Anyᴅ>))._<slice<object>>(true, []));
            Refuses(() => NilFunc.IfGoType(typeof(Action<stated_package.Otherᴅ>))._ᶠ<Action<object>>(true, ""));

            Assert.IsFalse(Slice.IfGoType(typeof(slice<int>))._<slice<int>>(true, []).Item2);
            object plain = new slice<object>([1]);
            Assert.AreSame(plain, plain.IfGoType(typeof(slice<stated_package.Anyᴅ>)));
            Assert.IsNull(((object?)null)!.IfGoType(typeof(slice<stated_package.Anyᴅ>)));
        }

        // Two packages may both be `package stated` with a type Any. By their names the two are one, so the answer is not known,
        // and it stays so through the assertion that follows, whose C# type says []any.
        [TestMethod]
        public void TwoTypesOfOneNameAreNotToldApart()
        {
            Refuses(() => Slice.AsGoType(typeof(slice<go.nested.stated_package.Anyᴅ>))._<slice<object>>(true));
            Refuses(() => Slice.AsGoType(typeof(slice<go.nested.stated_package.Anyᴅ>))._<slice<object>>(out _));
            Refuses(() => Slice.AsGoType(typeof(slice<go.nested.stated_package.Anyᴅ>))._<slice<object>>());
            Refuses(() => Func.AsGoType(typeof(Action<go.nested.stated_package.Anyᴅ>))._ᶠ<Action<object>>(true));
            Refuses(() => NilFunc.AsGoType(typeof(Action<go.nested.stated_package.Anyᴅ>))._ᶠ<Action<object>>(true));
        }

        // The overloads a package binds that go2cs 1.26.12.1 or earlier converted and that was compiled then. It writes
        // x._<slice<Any>>(ᐧ) for []Any and for []any. C# binds the new overloads here, so these are called by reflection.
        [TestMethod]
        public void AnAlreadyCompiledPackageRefuses()
        {
            object? Old(string name, Type type, params object?[] arguments)
            {
                MethodInfo method = typeof(builtin).GetMethods().Single(method => method.Name == name && method.GetGenericArguments().Length == 1 &&
                    method.GetParameters() is { } parameters && parameters.Length == arguments.Length && parameters[0].ParameterType == typeof(object) &&
                    (parameters.Length == 1 || (arguments[1] is bool ? parameters[1].ParameterType == typeof(bool) : parameters[1].IsOut)) &&
                    parameters.All(parameter => parameter.ParameterType != typeof(StatedType) && !parameter.ParameterType.IsByRefLike));

                try
                {
                    return method.MakeGenericMethod(type).Invoke(null, arguments);
                }
                catch (TargetInvocationException ex)
                {
                    System.Runtime.ExceptionServices.ExceptionDispatchInfo.Throw(ex.InnerException!);
                    throw;
                }
            }

            foreach (object?[] rest in new object?[][] { [], [true], [null] })
            {
                Refuses(() => Old("_", typeof(slice<object>), [Slice, .. rest]));
                Refuses(() => Old("_ᶠ", typeof(Action<object>), [Func, .. rest]));
                Refuses(() => Old("_ᶠ", typeof(Action<object>), [NilFunc, .. rest]));
            }

            Assert.AreEqual((0, false), Old("_", typeof(int), Slice, true));
            Assert.AreEqual((7, true), Old("_", typeof(int), 7, true));
            Assert.AreEqual(7, Old("_", typeof(int), 7));
            Assert.AreEqual(1, (int)((slice<object>)Old("_", typeof(slice<object>), (object)new slice<object>([1]))!)[0]);
        }
    }
}

namespace go
{
    public static partial class stated_package
    {
        [GoLocalName("Any", Stored = typeof(object))] public interface Anyᴅ;

        [GoLocalName("Other", Stored = typeof(object))] public interface Otherᴅ;
    }
}

namespace go.nested
{
    public static partial class stated_package
    {
        [GoLocalName("Any", Stored = typeof(object))] public interface Anyᴅ;
    }
}
