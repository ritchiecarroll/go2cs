// WidenResultTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Linq;
using System.Linq.Expressions;
using System.Reflection;
using go;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

/// <summary>
/// builtin.widenResult and widenVariadicResult: a Go func passed to a generic function that takes <c>func(…) T</c>, its
/// result put into the adapter that implements T's constraint. The converted forms are the behavioral row
/// FuncResultShapes; this checks every number of parameters.
/// </summary>
[TestClass]
public class WidenResultTests
{
    private static MethodInfo[] Overloads(string name, int typeParameters) => typeof(builtin)
        .GetMethods(BindingFlags.Public | BindingFlags.Static)
        .Where(m => m.Name == name && m.GetGenericArguments().Length >= typeParameters)
        .OrderBy(m => m.GetGenericArguments().Length)
        .ToArray();

    private static string Digits(object[] args) => string.Concat(args);

    // A func of the given Func type, of int parameters, that returns their digits in order.
    private static Delegate Source(Type type)
    {
        ParameterExpression[] arguments = [.. type.GetMethod("Invoke")!.GetParameters().Select(p => Expression.Parameter(p.ParameterType))];
        NewArrayExpression values = Expression.NewArrayInit(typeof(object), arguments.Select(a => Expression.Convert(a, typeof(object))));

        return Expression.Lambda(type, Expression.Call(((Func<object[], string>)Digits).Method, values), arguments).Compile();
    }

    [TestMethod]
    public void WidenResultPassesEveryParameterInOrder()
    {
        // widenResult<T, TWide>(Func<(T, error)>, …) is the older form with two type parameters.
        MethodInfo[] overloads = Overloads("widenResult", 3);
        Assert.AreEqual(16, overloads.Length, "one for each number of parameters a Func has, 1 to 16");

        for (int count = 1; count <= 16; count++)
        {
            Type[] types = [.. Enumerable.Repeat(typeof(int), count), typeof(string), typeof(object)];
            MethodInfo method = overloads[count - 1].MakeGenericMethod(types);
            Func<string, object> conv = text => $"<{text}>";
            Type sourceType = method.GetParameters()[0].ParameterType;

            Delegate widened = (Delegate)method.Invoke(null, [Source(sourceType), conv])!;
            object[] values = [.. Enumerable.Range(1, count).Select(i => (object)(i % 10))];

            Assert.AreEqual($"<{Digits(values)}>", widened.DynamicInvoke(values), $"{count} parameters");
            Assert.IsNull(method.Invoke(null, [null, conv]), $"a nil func of {count} parameters stays nil");
        }
    }

    [TestMethod]
    public void WidenVariadicResultPassesTheVariadicArguments()
    {
        static string text(variadic<int> rest) => string.Concat(rest.slice().ToArray());
        static object conv(string s) => $"<{s}>";

        Assert.AreEqual(9, Overloads("widenVariadicResult", 3).Length, "0 to 8 parameters before the variadic one");

        Assert.AreEqual("<12>", builtin.widenVariadicResult<int, string, object>((params variadic<int> r) => text(r), conv)(1, 2));
        Assert.AreEqual("<>", builtin.widenVariadicResult<int, string, object>((params variadic<int> r) => text(r), conv)());
        Assert.AreEqual("<a12>", builtin.widenVariadicResult<string, int, string, object>((a, r) => a + text(r), conv)("a", 1, 2));
        Assert.AreEqual("<ab12>", builtin.widenVariadicResult<string, string, int, string, object>((a, b, r) => a + b + text(r), conv)("a", "b", 1, 2));
        Assert.AreEqual("<abcdefgh12>", builtin.widenVariadicResult<string, string, string, string, string, string, string, string, int, string, object>(
            (a, b, c, d, e, f, g, h, r) => a + b + c + d + e + f + g + h + text(r), conv)("a", "b", "c", "d", "e", "f", "g", "h", 1, 2));

        Assert.IsNull(builtin.widenVariadicResult<int, string, object>(null!, conv), "a nil func stays nil");
        Assert.IsNull(builtin.widenVariadicResult<string, int, string, object>(null!, conv), "a nil func stays nil");
    }
}
