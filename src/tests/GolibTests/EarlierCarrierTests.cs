// EarlierCarrierTests.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.IO;
using System.Linq;
using System.Reflection;
using Microsoft.CodeAnalysis;
using Microsoft.CodeAnalysis.CSharp;
using Microsoft.VisualStudio.TestTools.UnitTesting;
using go;
using static go.builtin;
using reflect = go.reflect_package;
using Type = System.Type;
using static go.reflect_package;

namespace GolibTests;

/// <summary>
/// A package that go2cs 1.26.12.2 compiled, beside this golib and reflect (GoReflect.EarlierCarriers.cs): its descriptor carriers do not say what
/// stores a value of theirs.
/// </summary>
[TestClass]
public class EarlierCarrierTests
{
    // What the published converter wrote for this package, compiled as it is, without what the generator adds: nothing here asks for that.
    //
    //	type Any interface{}
    //	type hid interface{}
    //	type Own interface{ M() int }
    //	type OwnToo Own
    //	type Gen[T any] interface{ Get() T }
    //	type GenInt Gen[int]
    //	type Holder struct { Items []Any; One Any; Hid hid; Hids []hid; Owns []OwnToo; Gens []GenInt }
    //	func Take(a []Any) int { return len(a) }
    private const string Published = """
        global using Any = object;
        global using hid = object;
        global using OwnToo = go.example.com.earlier.lib_package.Own;
        global using GenInt = go.example.com.earlier.lib_package.Gen<nint>;

        using go;

        [assembly: GoTypeAlias("Any", "object")]
        [assembly: GoTypeAlias("GenInt", "go.example.com.earlier.lib_package.Gen<nint>")]
        [assembly: GoTypeAlias("OwnToo", "go.example.com.earlier.lib_package.Own")]

        namespace go.example.com.earlier
        {
            [GoPackage("lib", ImportPath = "example.com/earlier/lib")]
            public static partial class lib_package
            {
                [GoLocalName("hid")] internal partial interface hidᴅ {}
                [GoLocalName("Any")] public partial interface Anyᴅ {}
                public partial interface Gen<T> {}
                [GoLocalName("GenInt")] public partial interface GenIntᴅ {}
                public partial interface Own {}
                [GoLocalName("OwnToo")] public partial interface OwnTooᴅ {}
                [GoMemberRecord("One", GoMemberFact.Descriptor, typeof(Anyᴅ))] [GoMemberRecord("Hid", GoMemberFact.Descriptor, typeof(hidᴅ))] public partial struct Holder {}

                partial interface Own {
                    nint M();
                }

                partial interface Gen<T> {
                    T Get();
                }

                partial struct Holder {
                    public slice<Any> Items;
                    public Any One;
                    public hid Hid;
                    public slice<hid> Hids;
                    public slice<OwnToo> Owns;
                    public slice<GenInt> Gens;
                }

                public static nint Take(slice<Any> a) { return builtin.len(a); }
            }
        }
        """;

    private static readonly Lazy<Assembly> s_earlier = new(static () =>
    {
        string runtime = Path.GetDirectoryName(typeof(object).Assembly.Location)!;

        CSharpCompilation compilation = CSharpCompilation.Create("example.com.earlier.lib", [CSharpSyntaxTree.ParseText(Published)],
            [MetadataReference.CreateFromFile(typeof(object).Assembly.Location), MetadataReference.CreateFromFile(Path.Combine(runtime, "System.Runtime.dll")),
             MetadataReference.CreateFromFile(typeof(GoTypeAliasAttribute).Assembly.Location)],
            new CSharpCompilationOptions(OutputKind.DynamicallyLinkedLibrary));

        using MemoryStream image = new();
        Assert.IsTrue(compilation.Emit(image) is { Success: true }, string.Join(Environment.NewLine, compilation.GetDiagnostics().Where(static found => found.Severity == DiagnosticSeverity.Error)));

        return Assembly.Load(image.ToArray());
    });

    private static Type Earlier(string name) => s_earlier.Value.GetType("go.example.com.earlier.lib_package+" + name, true)!;

    // reflect.ValueOf(new(lib.Holder)).Elem()
    private static Value Holder() =>
        reflect.ValueOf(Activator.CreateInstance(typeof(StandardBox<>).MakeGenericType(Earlier("Holder")), Activator.CreateInstance(Earlier("Holder")))!).Elem();

    // []lib.Any as this converter names it
    private static Type Slice(string carrier) => typeof(slice<>).MakeGenericType(Earlier(carrier));

    private static slice<object> Items(params object[] items) => new(items);

    [TestMethod]
    public void ACarrierIsStoredAsItsPackageSays()
    {
        Assert.AreEqual(typeof(object), GoReflect.StoredTypeOf(Earlier("Anyᴅ")));
        Assert.AreEqual(typeof(slice<object>), GoReflect.StoredTypeOf(Slice("Anyᴅ")));
        Assert.AreEqual(Earlier("Own"), GoReflect.StoredTypeOf(Earlier("OwnTooᴅ")));
        Assert.AreEqual(Earlier("Gen`1").MakeGenericType(typeof(nint)), GoReflect.StoredTypeOf(Earlier("GenIntᴅ")));
    }

    [TestMethod]
    public void OneThatIsNotExportedIsLearnedFromItsField()
    {
        // Asked before the struct is read, the package says nothing of it.
        _ = GoReflect.StoredTypeOf(Slice("hidᴅ"));

        Value field = Holder().Field(2);
        field.Set(reflect.ValueOf((nint)7));

        Assert.AreEqual((nint)7, field.Interface());
        Assert.AreEqual(typeof(slice<object>), GoReflect.StoredTypeOf(Slice("hidᴅ")));
    }

    [TestMethod]
    public void ReflectWritesIntoItsFields()
    {
        Value holder = Holder(), items = holder.Field(0);

        // With the name, as this converter puts it into an any, and without it, as generic code does.
        items.Set(reflect.ValueOf(go.golib.DeclaredType.Of(Items((nint)1, (nint)2), Slice("Anyᴅ"))));
        items.Index(0).Set(reflect.ValueOf((@string)"z"));
        Assert.AreEqual((@string)"z", items.Index(0).Interface());

        items.Set(reflect.ValueOf(Items((nint)3)));
        items.Index(0).Set(reflect.ValueOf((nint)4));
        holder.Field(1).Set(reflect.ValueOf((nint)5));

        Assert.AreEqual((nint)4, items.Index(0).Interface());
        Assert.AreEqual((nint)5, holder.Field(1).Interface());
    }

    [TestMethod]
    public void AppendCopyAndCallTakeItsContainers()
    {
        Value items = Holder().Field(0), named = reflect.ValueOf(go.golib.DeclaredType.Of(Items((nint)1, (nint)2), Slice("Anyᴅ")));

        items.Set(named);
        items.Set(reflect.Append(items, reflect.ValueOf((nint)3)));
        items.Set(reflect.AppendSlice(items, named));
        Assert.AreEqual((nint)5, items.Len());

        Assert.AreEqual((nint)2, reflect.Copy(items, reflect.ValueOf(Items((nint)8, (nint)9))));
        Assert.AreEqual((nint)9, items.Index(1).Interface());

        Delegate take = Earlier("Holder").DeclaringType!.GetMethod("Take")!.CreateDelegate(typeof(Func<slice<object>, nint>));
        Assert.AreEqual(5L, reflect.ValueOf(take).Call(new slice<Value>([items]))[0].Int());
        Assert.AreEqual(2L, reflect.ValueOf(take).Call(new slice<Value>([named]))[0].Int());

        Value made = reflect.MakeSlice(named.Type(), 1, 1);
        made.Index(0).Set(reflect.ValueOf((nint)6));
        items.Set(made);
        Assert.AreEqual((nint)6, items.Index(0).Interface());
    }
}
