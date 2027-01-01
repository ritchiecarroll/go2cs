// Program.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

// apicmp: what the public surface of the assemblies in one folder has and that of the same assemblies in another has not:
// types, base types, interfaces, members, constants' values. It reads metadata and loads nothing, so a missing dependency
// cannot make it read less. An assembly that is absent or reads empty is an error and never a clean answer.
//
// Usage: apicmp <old dir> <new dir> [<part of an assembly's name>]
// Exit code: 0 nothing is gone, 1 something is, 2 the reading proves nothing.

using System.Collections.Immutable;
using System.Reflection;
using System.Reflection.Metadata;
using System.Reflection.PortableExecutable;

string[] files(string dir) => Directory.GetFiles(dir, "*.dll", SearchOption.AllDirectories)
    .Where(f => !f.Contains($"{Path.DirectorySeparatorChar}ref{Path.DirectorySeparatorChar}") && !f.EndsWith(".resources.dll")).ToArray();

if (args.Length < 2) { Console.Error.WriteLine("apicmp <old dir> <new dir> [<name filter>]"); return 2; }

var newer = files(args[1]).GroupBy(Path.GetFileName).ToDictionary(g => g.Key!, g => g.OrderByDescending(File.GetLastWriteTimeUtc).First());
int compared = 0, gone = 0, bad = 0, lines = 0, added = 0;

foreach (string file in files(args[0]).OrderBy(f => f, StringComparer.Ordinal))
{
    string name = Path.GetFileName(file);
    if (args.Length > 2 && !name.Contains(args[2])) continue;
    if (!newer.TryGetValue(name, out string? other)) { Console.WriteLine($"NOT COMPARED {name}: no such assembly in the new folder"); bad++; continue; }
    HashSet<string> a = Surface.Read(file), b = Surface.Read(other);
    if (a.Count == 0 || b.Count == 0)
    {
        // An assembly with no public type at all reads empty on both sides: it says so and is no proof.
        Console.WriteLine($"EMPTY READ {name}: {a.Count} against {b.Count}");
        if (a.Count != 0) { bad++; }
        continue;
    }
    compared++; lines += a.Count; added += b.Count(x => !a.Contains(x));
    foreach (string line in a.Where(x => !b.Contains(x)).OrderBy(x => x, StringComparer.Ordinal)) { Console.WriteLine($"GONE {name}: {line}"); gone++; }
}

Console.WriteLine($"{compared} assemblies, {lines} public facts compared, {added} added, {gone} gone, {bad} not compared");
return bad > 0 || compared == 0 ? 2 : gone > 0 ? 1 : 0;

static class Surface
{
    public static HashSet<string> Read(string path)
    {
        HashSet<string> set = [];
        using var pe = new PEReader(File.OpenRead(path));
        if (!pe.HasMetadata) return set;
        MetadataReader r = pe.GetMetadataReader();
        var names = new Names();

        foreach (TypeDefinitionHandle h in r.TypeDefinitions)
        {
            if (!Visible(r, h)) continue;
            TypeDefinition t = r.GetTypeDefinition(h);
            string n = names.GetTypeFromDefinition(r, h, 0);
            bool sealedType = (t.Attributes & TypeAttributes.Sealed) != 0, iface = (t.Attributes & TypeAttributes.Interface) != 0;
            set.Add($"T {n}{Generics(r, t.GetGenericParameters(), names)}");
            if (!t.BaseType.IsNil) set.Add($"B {n} : {names.Any(r, t.BaseType)}");
            foreach (InterfaceImplementationHandle i in t.GetInterfaceImplementations()) set.Add($"I {n} : {names.Any(r, r.GetInterfaceImplementation(i).Interface)}");

            foreach (MethodDefinitionHandle mh in t.GetMethods())
            {
                MethodDefinition m = r.GetMethodDefinition(mh);
                if (!Open((int)(m.Attributes & MethodAttributes.MemberAccessMask), sealedType)) continue;
                MethodSignature<string> s = m.DecodeSignature(names, null);
                string kind = (m.Attributes & MethodAttributes.Static) != 0 ? "static " : "";
                set.Add($"M {n} {kind}{s.ReturnType} {r.GetString(m.Name)}{Generics(r, m.GetGenericParameters(), names)}({string.Join(", ", s.ParameterTypes)})");
                // A new abstract member of a public interface breaks whoever implements it.
                if (iface && (m.Attributes & MethodAttributes.Abstract) == 0) set.Add($"D {n}.{r.GetString(m.Name)} has a body");
            }

            foreach (FieldDefinitionHandle fh in t.GetFields())
            {
                FieldDefinition f = r.GetFieldDefinition(fh);
                if (!Open((int)(f.Attributes & FieldAttributes.FieldAccessMask), sealedType)) continue;
                string kind = (f.Attributes & FieldAttributes.Literal) != 0 ? $"const = {Constant(r, f)} " : (f.Attributes & FieldAttributes.Static) != 0 ? "static " : "";
                set.Add($"F {n} {kind}{((f.Attributes & FieldAttributes.InitOnly) != 0 ? "readonly " : "")}{f.DecodeSignature(names, null)} {r.GetString(f.Name)}");
            }
        }
        return set;
    }

    // Accessibility's values are the same for methods and fields: 6 public, 4 family, 5 family or assembly.
    static bool Open(int access, bool sealedType) => access == 6 || !sealedType && access is 4 or 5;

    static bool Visible(MetadataReader r, TypeDefinitionHandle h)
    {
        for (;;)
        {
            TypeDefinition t = r.GetTypeDefinition(h);
            TypeAttributes v = t.Attributes & TypeAttributes.VisibilityMask;
            if (v == TypeAttributes.Public) return true;
            if (v is not (TypeAttributes.NestedPublic or TypeAttributes.NestedFamily or TypeAttributes.NestedFamORAssem)) return false;
            h = t.GetDeclaringType();
        }
    }

    static string Constant(MetadataReader r, FieldDefinition f)
    {
        ConstantHandle c = f.GetDefaultValue();
        return c.IsNil ? "?" : Convert.ToHexString(r.GetBlobBytes(r.GetConstant(c).Value));
    }

    static string Generics(MetadataReader r, GenericParameterHandleCollection ps, Names names) => ps.Count == 0 ? "" : "<" + string.Join(", ", ps.Select(p =>
    {
        GenericParameter g = r.GetGenericParameter(p);
        string k = string.Join("&", g.GetConstraints().Select(c => names.Any(r, r.GetGenericParameterConstraint(c).Type)).OrderBy(x => x, StringComparer.Ordinal));
        return $"{(int)(g.Attributes & GenericParameterAttributes.SpecialConstraintMask)}:{k}";
    })) + ">";
}

sealed class Names : ISignatureTypeProvider<string, object?>
{
    public string Any(MetadataReader r, EntityHandle h) => h.Kind switch
    {
        HandleKind.TypeDefinition => GetTypeFromDefinition(r, (TypeDefinitionHandle)h, 0),
        HandleKind.TypeReference => GetTypeFromReference(r, (TypeReferenceHandle)h, 0),
        HandleKind.TypeSpecification => r.GetTypeSpecification((TypeSpecificationHandle)h).DecodeSignature(this, null),
        _ => h.Kind.ToString()
    };
    static string Join(string ns, string n) => ns.Length == 0 ? n : ns + "." + n;
    public string GetTypeFromDefinition(MetadataReader r, TypeDefinitionHandle h, byte k)
    {
        TypeDefinition t = r.GetTypeDefinition(h);
        return t.GetDeclaringType().IsNil ? Join(r.GetString(t.Namespace), r.GetString(t.Name)) : GetTypeFromDefinition(r, t.GetDeclaringType(), 0) + "+" + r.GetString(t.Name);
    }
    public string GetTypeFromReference(MetadataReader r, TypeReferenceHandle h, byte k)
    {
        TypeReference t = r.GetTypeReference(h);
        return t.ResolutionScope.Kind == HandleKind.TypeReference ? GetTypeFromReference(r, (TypeReferenceHandle)t.ResolutionScope, 0) + "+" + r.GetString(t.Name) : Join(r.GetString(t.Namespace), r.GetString(t.Name));
    }
    public string GetTypeFromSpecification(MetadataReader r, object? c, TypeSpecificationHandle h, byte k) => r.GetTypeSpecification(h).DecodeSignature(this, c);
    public string GetPrimitiveType(PrimitiveTypeCode t) => t.ToString();
    public string GetSZArrayType(string e) => e + "[]";
    public string GetArrayType(string e, ArrayShape s) => $"{e}[rank {s.Rank}]";
    public string GetByReferenceType(string e) => e + "&";
    public string GetPointerType(string e) => e + "*";
    public string GetPinnedType(string e) => e;
    public string GetFunctionPointerType(MethodSignature<string> s) => $"delegate*<{string.Join(", ", s.ParameterTypes)}, {s.ReturnType}>";
    public string GetGenericInstantiation(string g, ImmutableArray<string> a) => $"{g}<{string.Join(", ", a)}>";
    public string GetGenericTypeParameter(object? c, int i) => "!" + i;
    public string GetGenericMethodParameter(object? c, int i) => "!!" + i;
    public string GetModifiedType(string m, string u, bool required) => required ? $"{u} mod {m}" : u;
}
