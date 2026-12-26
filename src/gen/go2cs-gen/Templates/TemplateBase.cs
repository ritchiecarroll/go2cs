// TemplateBase.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Generic;
using System.Linq;
using static go2cs.Common;
using static go2cs.Symbols;

namespace go2cs.Templates;

internal abstract class TemplateBase
{
    // Common Template Parameters
    public required string PackageNamespace;
    public required string PackageName;
    public string[]? UsingStatements = null;
    public string? Scope = null;
    public string? PackageFooter = null;

    // The static class the template's members are written into, when it is not the package class: the class that
    // declares the method a forwarder belongs to (a type's method holder, RecvGenerator and StrGenerator). A
    // forwarder sits beside its method, so the two overload in one class and a private method stays reachable.
    public string? HostClassName = null;

    // The classes of this assembly the method's own file reads through `using static`, fully qualified, when the
    // host is a method holder: the holder is not nested in the package class, so a name the template repeats as
    // written (a type another generator declares in the package class is unbound to this one, and printed bare)
    // binds through the same directives as in the method's file. Null in the package class, where nesting reads it.
    public string[]? HostStaticUsings = null;

    private string HostStaticUsingDirectives => HostStaticUsings is not { Length: > 0 } ? "" :
        string.Join("", HostStaticUsings.Select(target => $"using static {target};\r\n")) + "\r\n";

    // A converted Go type the converter no longer marks gets its [GoType] back on the generated part,
    // so reflection reads the type exactly as it did when the converter wrote the attribute.
    public bool EmitGoTypeAttribute;

    // The definition the converter now writes as a comment after the type's name (`/*num:int64*/`),
    // re-emitted as the attribute's argument so GoTypeAttribute.Definition reads as before; empty for a
    // plain Go type.
    public string GoTypeDefinition = "";

    // A directional channel's direction, read from its definition comment as Go spells it (`/*<-chan T*/`,
    // Common.NormalizeChanDefinition): the [GoChanDir(…)] argument re-emitted beside [GoType("chan T")], so
    // reflection's ChanDir() reads the type as it did when the converter wrote both. Empty otherwise.
    public string GoChanDir = "";

    protected string GoTypeAttributePrefix => (!EmitGoTypeAttribute ? "" :
        (string.IsNullOrEmpty(GoTypeDefinition) ? "[GoType] " : $"[GoType(\"{GoTypeDefinition}\")] ") +
        (string.IsNullOrEmpty(GoChanDir) ? "" : $"[GoChanDir({GoChanDir})] ")) + LiftHiddenAttribute;

    // The C# type of an unnamed Go type is public so that a package that imports this one can use it, and its name is
    // go2cs's own (docs/PublicSurface.md): an editor does not offer it.
    private string LiftHiddenAttribute => GoTypeDefinition == "dyn" && Scope == "public" ? $"[{HiddenAttribute}] " : "";

    private readonly HashSet<string> m_usings = new(
    [
        "using System;",
        "using System.CodeDom.Compiler;",
        "using System.Collections;",
        "using System.Collections.Generic;"
    ],
    StringComparer.Ordinal);

    // Adds a using directive to the header from a template's body or footer, which render before it.
    protected void AddUsing(string directive) => m_usings.Add(directive);

    public const string TypeElemIndent = "        ";

    public virtual string Usings => 
        string.Join("\r\n", m_usings.OrderBy(stmt => stmt.TrimEnd(';'), StringComparer.Ordinal));

    public virtual string Generate()
    {
        if (UsingStatements is not null)
        {
            // Add any using statements defined by derived template
            m_usings.UnionWith(UsingStatements);

            // Remove any aliases, i.e., any that contain an equals sign but excluding
            // spread operators, e.g., `using ꓸꓸꓸnint = System.Span<nint>;`
            m_usings.RemoveWhere(item => item.Contains("=") && !item.StartsWith($"using {EllipsisOperator}"));

            // Remove any lines that are not using statements
            m_usings.RemoveWhere(item => !item.StartsWith("using "));

            // Remove any static usings
            m_usings.RemoveWhere(item => item.StartsWith("using static "));
        }

        if (!string.IsNullOrWhiteSpace(PackageNamespace) && !PackageNamespace.Equals("go"))
            m_usings.Add("using go;");

        // Remove any duplicate usings that are prefixed with global::
        HashSet<string> duplicateUsings = [];

        foreach (string usingStmt in m_usings)
        {
            //                        012345678901234
            if (usingStmt.StartsWith("using global::"))
            {
                if (m_usings.Contains($"using {usingStmt[14..]}"))
                    duplicateUsings.Add(usingStmt);
            }
        }

        m_usings.ExceptWith(duplicateUsings);

        // The body and footer are rendered first: they declare the extension hosts the header lists.
        string body = TemplateBody;
        string footer = TemplateFooter;

        return $"{TemplateHeader}{body}{footer}";
    }

    private readonly List<string> m_extensionHosts = [];

    // Declares a top-level class this template's output ADDS to the assembly that can hold extension methods, named
    // within PackageNamespace, and returns the name. The header lists each one for golib's extension-method scan under
    // Native AOT (GeneratedSource.ExtensionHostDeclaration). A converter-declared class the template reopens, such as
    // the package class, needs no declaration: ExtensionHostListGenerator lists every static class the converter's own
    // sources declare. GenTests' ExtensionHostListTests fails on a generated host that neither lists. The declaration
    // names no home beyond this assembly: a template's methods extend the struct or interface it writes, which this
    // assembly declares (GolibTests' ExtensionHostListTests holds every listing's homes to the receivers').
    protected string DeclareExtensionHost(string className)
    {
        if (!m_extensionHosts.Contains(className))
            m_extensionHosts.Add(className);

        return className;
    }

    private string ExtensionHostDeclarations => m_extensionHosts.Count == 0 ? "" :
        "\r\n\r\n" + string.Join("\r\n", m_extensionHosts.Select(name => GeneratedSource.ExtensionHostDeclaration(
            string.IsNullOrWhiteSpace(PackageNamespace) ? $"global::{name}" : $"global::{PackageNamespace}.{name}")));

    public virtual string TemplateHeader =>
        $$"""
        {{AutoGeneratedHeader}}
        
        {{Usings}}{{ExtensionHostDeclarations}}

        #nullable enable annotations
        
        namespace {{PackageNamespace}};

        {{HostStaticUsingDirectives}}{{(HostClassName is null || HostClassName == $"{PackageName}_package" ? $"public static partial class {PackageName}_package" : $"partial class {HostClassName}")}}
        {
        
        """;

    public abstract string TemplateBody { get; }

    public virtual string TemplateFooter =>
        $$"""
        
        }
        {{PackageFooter ?? ""}}
        """;
}
