using System;
using System.Collections.Generic;
using System.Collections.Immutable;
using System.IO;
using System.Linq;
using System.Reflection;
using System.Reflection.Emit;
using System.Reflection.Metadata;
using System.Reflection.Metadata.Ecma335;
using System.Reflection.PortableExecutable;
using System.Runtime.CompilerServices;
using go;
using go.golib;
using Microsoft.VisualStudio.TestTools.UnitTesting;

namespace GolibTests;

// A method of a generic class is compiled again for every type argument that is a value type. A Native AOT program of some
// size has about 1,600 pointer types, so a helper of ж<T> or FieldRefBox<T> that never uses T is in it about 1,600 times:
// in 1.26.12.2 such helpers were 5 MB of the README's first program. A method that does not need the type parameter belongs
// in a class without one, as in PointerHelpers, FieldRefBox, SliceHelpers and MapHelpers. Those are in namespace go.golib: a
// name added to namespace go is one the converter must qualify (GolibNamespaceNamesTests).
[TestClass]
public class GenericSharedCodeTests
{
    // The methods that name no type parameter and still belong where they are: each reads a static field that has one value per
    // type argument.
    private static readonly Dictionary<string, string> s_perType = new()
    {
        ["ElemRefBox`1.get_ElementBoxes"] = "the maker of a pointer to an element of type T",
        ["InterfaceWordsBox`1.get_Applies"] = "whether TDst is shaped as two words",
        ["Itab`1.Record"] = "the resolvers found for TInterface",
        ["Itab`1.TryGetResolver"] = "the resolvers found for TInterface",
        ["SliceElementViewBox`1.get_IsTarget"] = "whether TDst is a slice of elements that the view serves",
        ["StringHeaderBox`1.get_DataIsNumber"] = "how TDst declares its data word",
        ["StringHeaderBox`1.get_Fields"] = "the fields of TDst",
        ["StringHeaderBox`1.get_FromBoxMethod"] = "how TDst declares its data word",
        ["StringHeaderBox`1.get_LenIsUnsigned"] = "how TDst declares its length",
        ["array`1.get_ElementAssignsInPlace"] = "how an element of type T is assigned",
        ["array`1.get_ElementNeedsDeepCopy"] = "how an element of type T is copied",
        ["ж`1.KnowsVariable"] = "whether T begins with an array",
    };

    [TestMethod]
    public void AMethodOfAGenericClassUsesItsTypeParameter()
    {
        SortedSet<string> found = Find(typeof(ж<>).Assembly.Location);

        string[] added = [.. found.Where(static name => !s_perType.ContainsKey(name))];
        string[] gone = [.. s_perType.Keys.Where(name => !found.Contains(name))];

        Assert.AreEqual(0, added.Length,
            "These methods of golib's generic classes never use the type parameter, so a Native AOT program holds a copy of each " +
            "for every type argument. Move each to a class of namespace go.golib without one (PointerHelpers, FieldRefBox, SliceHelpers, " +
            $"MapHelpers), or add it to s_perType with the reason if it reads a static field that differs by type:\n{string.Join("\n", added)}");

        Assert.AreEqual(0, gone.Length, $"s_perType names methods that are gone, or that use the type parameter now:\n{string.Join("\n", gone)}");
    }

    // What stands in a generic method behind a question that only a run can answer is in a native program for every type
    // argument, used or not. `typeof(T).IsValueType` the compiler answers for a T that is a value type; whether a TDst that is a
    // reference type is an interface it does not, since all of them share one body. So the cast may name InterfaceHeaderBox for
    // its target, asked only where the source is an interface, and never for its source: that was one box for each struct whose
    // pointer is cast to an unsafe.Pointer or to another pointer, 96 in the README's first program and nearly none a header.
    [TestMethod]
    public void TheCastNamesNoHeaderBoxOfItsSource()
    {
        MethodInfo cast = typeof(PointerExtensions).GetMethods(BindingFlags.Public | BindingFlags.Static)
            .Single(static method => method.Name == nameof(PointerExtensions.Reinterpret) && method.GetGenericArguments().Length == 2);

        Type[] boxes = [.. Named(cast).Select(static member => member as Type ?? member.DeclaringType!).Where(static type => type.IsGenericType && type.GetGenericTypeDefinition() == typeof(InterfaceHeaderBox<>)).Distinct()];

        Assert.AreEqual(1, boxes.Length, "the cast names one header box");
        Assert.AreEqual(cast.GetGenericArguments()[1], boxes[0].GetGenericArguments()[0], "and it is the target's");
    }

    // A method of ж<T> that has an answer only for a T with a reference in it asks that before it names anything outside ж<T>.
    // The compiler answers the question for each T, and leaves out what follows. The same question where such a method is called
    // is no replacement: with whole assemblies in the program, not trimmed ones, the method was still compiled for each T.
    [TestMethod]
    [DataRow("LearnArrayField")]
    [DataRow("TryStoreOneWord")]
    public void AMethodForReferencesAsksForOneFirst(string name)
    {
        MethodInfo method = typeof(ж<>).GetMethods(BindingFlags.NonPublic | BindingFlags.Instance | BindingFlags.DeclaredOnly)
            .Single(method => method.Name.EndsWith($".{name}", StringComparison.Ordinal));

        MemberInfo first = Named(method).First(static member => member is not Type && !(member.DeclaringType is { IsGenericType: true } type && type.GetGenericTypeDefinition() == typeof(ж<>)));

        Assert.AreEqual(nameof(RuntimeHelpers.IsReferenceOrContainsReferences), first.Name, $"{first.DeclaringType}.{first.Name} is named first");
    }

    // The types and members that the code of a method names, in their order.
    private static IEnumerable<MemberInfo> Named(MethodInfo method)
    {
        byte[] code = method.GetMethodBody()!.GetILAsByteArray()!;
        Type[] typeArguments = method.DeclaringType!.GetGenericArguments();

        for (int at = 0; at < code.Length;)
        {
            int value = code[at++];

            if (value == 0xFE)
                value = 0xFE00 | code[at++];

            OperandType operand = Finder.Operands[value];

            if (operand is OperandType.InlineMethod or OperandType.InlineField or OperandType.InlineTok or OperandType.InlineType &&
                method.Module.ResolveMember(BitConverter.ToInt32(code, at), typeArguments, method.GetGenericArguments()) is { } member)
                yield return member;

            at += operand switch
            {
                OperandType.InlineNone => 0,
                OperandType.ShortInlineBrTarget or OperandType.ShortInlineI or OperandType.ShortInlineVar => 1,
                OperandType.InlineVar => 2,
                OperandType.InlineI8 or OperandType.InlineR => 8,
                OperandType.InlineSwitch => 4 + 4 * BitConverter.ToInt32(code, at),
                _ => 4
            };
        }
    }

    // The finder itself, over the classes below: what it must name, and what it must not.
    [TestMethod]
    public void TheFinderNamesTheMethodsWithoutTheTypeParameter()
    {
        string[] found = [.. Find(typeof(GenericSharedCodeTests).Assembly.Location).Where(static name => name.StartsWith("SharedCodeSample`1", StringComparison.Ordinal))];

        CollectionAssert.AreEquivalent(new[]
        {
            "SharedCodeSample`1.Plain", "SharedCodeSample`1.CallsPlain", "SharedCodeSample`1.CallsItself", "SharedCodeSample`1.ReadsATable",
            "SharedCodeSample`1.<Lambda>", "SharedCodeSample`1.Lambda", "SharedCodeSample`1.<LocalFunction>", "SharedCodeSample`1.OtherList"
        }, found, string.Join(", ", found));
    }

    // Each method of a generic class of the assembly that has no use of the class's type parameters in its signature, its locals
    // or its code, other than to call another such method or to read a static field whose type names none of them. An instance
    // method uses them by its receiver.
    private static SortedSet<string> Find(string assembly)
    {
        using FileStream file = File.OpenRead(assembly);
        using PEReader image = new(file);

        return new Finder(image).Find();
    }

    private sealed class Finder(PEReader image)
    {
        internal static readonly Dictionary<int, OperandType> Operands = typeof(OpCodes).GetFields(BindingFlags.Public | BindingFlags.Static)
            .Select(static field => (OpCode)field.GetValue(null)!).ToDictionary(static code => (int)(ushort)code.Value, static code => code.OperandType);

        private readonly MetadataReader m_metadata = image.GetMetadataReader();
        private readonly Dictionary<TypeDefinitionHandle, bool> m_plain = [];

        private sealed class Method(TypeDefinitionHandle type, string name)
        {
            public readonly TypeDefinitionHandle Type = type;
            public readonly string Name = name;
            public readonly HashSet<(TypeDefinitionHandle, string)> Calls = [];
            public bool Uses;
        }

        public SortedSet<string> Find()
        {
            List<Method> methods = [];

            foreach (TypeDefinitionHandle handle in m_metadata.TypeDefinitions)
            {
                TypeDefinition type = m_metadata.GetTypeDefinition(handle);

                if (type.GetGenericParameters().Count == 0)
                    continue;

                // The class of the lambdas that capture nothing: its one instance stands for no value of T.
                bool lambdas = NameOf(handle) == "<>c";

                foreach (MethodDefinition definition in type.GetMethods().Select(m_metadata.GetMethodDefinition))
                {
                    string name = m_metadata.GetString(definition.Name);

                    // A constructor belongs to its type.
                    if (definition.RelativeVirtualAddress == 0 || name is ".ctor" or ".cctor")
                        continue;

                    Method method = new(handle, name)
                    {
                        Uses = !definition.Attributes.HasFlag(MethodAttributes.Static) && !lambdas && !IsPlain(handle) || Uses(definition.DecodeSignature(Reader, null))
                    };

                    methods.Add(method);

                    if (!method.Uses)
                        ReadBody(image.GetMethodBody(definition.RelativeVirtualAddress), method);
                }
            }

            // A method that calls one that uses the parameter uses it too.
            HashSet<(TypeDefinitionHandle, string)> uses = [.. methods.Where(static method => method.Uses).Select(static method => (method.Type, method.Name))];

            for (bool more = true; more;)
            {
                more = false;

                foreach (Method method in methods.Where(method => !method.Uses && method.Calls.Overlaps(uses)))
                {
                    method.Uses = more = true;
                    uses.Add((method.Type, method.Name));
                }
            }

            return [.. methods.Where(static method => !method.Uses).Select(method => $"{DeclaringName(method.Type)}.{SourceName(method.Name)}")];
        }

        private string NameOf(TypeDefinitionHandle handle) => m_metadata.GetString(m_metadata.GetTypeDefinition(handle).Name);

        // The class that the source declares: not one the compiler made for lambdas.
        private string DeclaringName(TypeDefinitionHandle handle)
        {
            while (NameOf(handle).StartsWith('<'))
                handle = m_metadata.GetTypeDefinition(handle).GetDeclaringType();

            return NameOf(handle);
        }

        // `<Of>b__3_0` and `<Of>g__local|3_0` as `<Of>`: the numbers change with the source around them.
        private static string SourceName(string name) => name.StartsWith('<') ? name[..(name.LastIndexOf('>') + 1)] : name;

        // A type nested in a generic class repeats its parameters. One that has instance fields, none of a type that names a
        // parameter, is the same for each: a lambda's captured variables, or a small record.
        private bool IsPlain(TypeDefinitionHandle handle)
        {
            if (m_plain.TryGetValue(handle, out bool plain))
                return plain;

            TypeDefinition type = m_metadata.GetTypeDefinition(handle);
            TypeDefinitionHandle outer = type.GetDeclaringType();
            int count = type.GetGenericParameters().Count;

            if (outer.IsNil || count == 0 || m_metadata.GetTypeDefinition(outer).GetGenericParameters().Count != count ||
                type.BaseType is { IsNil: false, Kind: HandleKind.TypeSpecification } && Uses(Decode((TypeSpecificationHandle)type.BaseType)))
            {
                return m_plain[handle] = false;
            }

            m_plain[handle] = true; // while its fields are read, one of which may be of the type itself

            FieldDefinition[] fields = [.. type.GetFields().Select(m_metadata.GetFieldDefinition).Where(static field => !field.Attributes.HasFlag(FieldAttributes.Literal))];

            return m_plain[handle] = fields.Length > 0 && fields.All(field => !field.Attributes.HasFlag(FieldAttributes.Static) && !field.DecodeSignature(Reader, null).Uses);
        }

        private void ReadBody(MethodBodyBlock body, Method method)
        {
            if (!body.LocalSignature.IsNil && m_metadata.GetStandaloneSignature(body.LocalSignature).DecodeLocalSignature(Reader, null).Any(static local => local.Uses))
            {
                method.Uses = true;
                return;
            }

            BlobReader code = body.GetILReader();

            while (code.RemainingBytes > 0 && !method.Uses)
            {
                int value = code.ReadByte();

                if (value == 0xFE)
                    value = 0xFE00 | code.ReadByte();

                switch (Operands[value])
                {
                    case OperandType.InlineNone:
                        break;
                    case OperandType.ShortInlineBrTarget or OperandType.ShortInlineI or OperandType.ShortInlineVar:
                        code.Offset++;
                        break;
                    case OperandType.InlineVar:
                        code.Offset += 2;
                        break;
                    case OperandType.InlineI8 or OperandType.InlineR:
                        code.Offset += 8;
                        break;
                    case OperandType.InlineSwitch:
                        int targets = code.ReadInt32();
                        code.Offset += 4 * targets;
                        break;
                    case OperandType.InlineBrTarget or OperandType.InlineI or OperandType.ShortInlineR or OperandType.InlineString:
                        code.Offset += 4;
                        break;
                    default: // a token: a type, a method, a field or a signature
                        ReadToken(MetadataTokens.EntityHandle(code.ReadInt32()), method);
                        break;
                }
            }
        }

        private void ReadToken(EntityHandle token, Method method)
        {
            if (token.Kind == HandleKind.MethodSpecification)
            {
                MethodSpecification specification = m_metadata.GetMethodSpecification((MethodSpecificationHandle)token);
                method.Uses |= specification.DecodeSignature(Reader, null).Any(static argument => argument.Uses);
                token = specification.Method;
            }

            if (token.Kind == HandleKind.TypeSpecification)
                method.Uses |= Uses(Decode((TypeSpecificationHandle)token));

            if (token.Kind != HandleKind.MemberReference)
                return;

            MemberReference member = m_metadata.GetMemberReference((MemberReferenceHandle)token);

            if (member.Parent.Kind != HandleKind.TypeSpecification)
                return;

            Mention owner = Decode((TypeSpecificationHandle)member.Parent);

            // A member of a type this assembly declares, over the class's own parameters in their order: another method of the class.
            // Over anything else that names a parameter, it is a use.
            if (!owner.OwnParameters)
            {
                method.Uses |= owner.Uses;
                return;
            }

            bool lambdas = NameOf(owner.Type) == "<>c";
            string name = m_metadata.GetString(member.Name);

            if (member.GetKind() == MemberReferenceKind.Method)
            {
                if (name != ".ctor")
                    method.Calls.Add((owner.Type, name));
                else
                    method.Uses |= !lambdas && !IsPlain(owner.Type);

                return;
            }

            // A field of a lambda class or of a plain nested type, or a static field of this class or the one around it.
            if (!lambdas && !IsPlain(owner.Type))
                method.Uses |= owner.Type != method.Type && owner.Type != m_metadata.GetTypeDefinition(method.Type).GetDeclaringType() || member.DecodeFieldSignature(Reader, null).Uses;
        }

        private Mention Decode(TypeSpecificationHandle handle) => m_metadata.GetTypeSpecification(handle).DecodeSignature(Reader, null);

        private static bool Uses(Mention type) => type.Uses;

        private static bool Uses(MethodSignature<Mention> signature) => signature.ReturnType.Uses || signature.ParameterTypes.Any(static type => type.Uses);

        private Mentions Reader => field ??= new Mentions(IsPlain);
    }

    // Whether a type in a signature names a type parameter of the class; the type itself where this assembly declares it, and
    // whether it is that type over the class's own parameters in their order.
    private readonly record struct Mention(bool Uses, int Parameter = -1, TypeDefinitionHandle Type = default, bool OwnParameters = false);

    private sealed class Mentions(Func<TypeDefinitionHandle, bool> isPlain) : ISignatureTypeProvider<Mention, object?>
    {
        public Mention GetGenericTypeParameter(object? context, int index) => new(true, index);

        public Mention GetGenericMethodParameter(object? context, int index) => new(false);

        public Mention GetTypeFromDefinition(MetadataReader reader, TypeDefinitionHandle handle, byte kind) => new(false, Type: handle);

        public Mention GetTypeFromReference(MetadataReader reader, TypeReferenceHandle handle, byte kind) => new(false);

        public Mention GetTypeFromSpecification(MetadataReader reader, object? context, TypeSpecificationHandle handle, byte kind) =>
            reader.GetTypeSpecification(handle).DecodeSignature(this, context);

        public Mention GetPrimitiveType(PrimitiveTypeCode code) => new(false);

        public Mention GetGenericInstantiation(Mention type, ImmutableArray<Mention> arguments)
        {
            bool own = !type.Type.IsNil && arguments.Select(static (argument, index) => argument.Parameter == index).All(static same => same);

            return new Mention(arguments.Any(static argument => argument.Uses) && !(own && isPlain(type.Type)), Type: type.Type, OwnParameters: own);
        }

        public Mention GetFunctionPointerType(MethodSignature<Mention> signature) =>
            new(signature.ReturnType.Uses || signature.ParameterTypes.Any(static type => type.Uses));

        public Mention GetModifiedType(Mention modifier, Mention type, bool isRequired) => type;

        public Mention GetArrayType(Mention element, ArrayShape shape) => new(element.Uses);

        public Mention GetSZArrayType(Mention element) => new(element.Uses);

        public Mention GetByReferenceType(Mention element) => new(element.Uses);

        public Mention GetPointerType(Mention element) => new(element.Uses);

        public Mention GetPinnedType(Mention element) => new(element.Uses);
    }
}

// What the finder is asked about. The compiler keeps every method, called or not.
internal class SharedCodeSample<T>
{
    private static readonly Dictionary<string, int> s_table = [];
    private static readonly Dictionary<string, T> s_values = [];

    private readonly int m_count = 1;

    internal static int Plain(int value) => value + 1;

    internal static int CallsPlain(int value) => Plain(value) * 2;

    internal static int CallsItself(int value) => value <= 0 ? 0 : CallsItself(value - 1);

    // Its table is per T for no reason: the keys name no T.
    internal static int ReadsATable(string key) => s_table.GetValueOrDefault(key);

    internal static int Lambda(int[] values) => values.Count(static value => value > 1);

    internal static T? LocalFunction(T? value)
    {
        return half(4) > 1 ? value : default;

        static int half(int whole) => whole / 2;
    }

    internal static int OtherList(List<int> values) => new SharedCodeSample<int>().Instance() + values.Count;

    // And those that use T, each in one way.
    internal static bool ByCode() => typeof(T).IsValueType;

    internal static bool ByCall() => ByCode();

    internal static void ByArgument(T value) => GC.KeepAlive(null);

    internal static int ByTable(string key) => s_values.Count + key.Length;

    internal static int ByLocal(object value)
    {
        List<T>? list = value as List<T>;
        return list?.Count ?? 0;
    }

    internal static int ByConstruction() => new SharedCodeSample<T>().Instance();

    internal static int ByMethodArgument() => Array.Empty<T>().Length;

    internal int Instance() => m_count;
}
