// Copyright 2021 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.go;

using ast = global::go.go.ast_package;
using token = global::go.go.token_package;
using static global::go.@internal.types.errors_package;
using strconv = strconv_package;
using errors = global::go.@internal.types.errors_package;
using global::go.go;

partial class types_package {

// ----------------------------------------------------------------------------
// API

// A Struct represents a struct type.
partial struct Struct {
    internal slice<ж<Var>> fields; // fields != nil indicates the struct is set up (possibly with len(fields) == 0)
    internal slice<@string> tags;  // field tags; nil if there are no tags
}

// NewStruct returns a new struct with the given fields and corresponding field tags.
// If a field with index i has a tag, tags[i] must be that tag, but len(tags) may be
// only as long as required to hold the tag with the largest index i. Consequently,
// if no field has a tag, tags may be nil.
public static ж<Struct> NewStruct(slice<ж<Var>> fields, slice<@string> tags) {
    objset fset = default;
    foreach (var (_, f) in range(fields)) {
        if (f.name != "_"u8 && fset.insert(new VarжObject(f)) != nil) {
            throw panic("multiple fields with the same name");
        }
    }
    if (len(tags) > len(fields)) {
        throw panic("more tags than fields");
    }
    var s = Ꮡ(new Struct(fields: fields, tags: tags));
    s.markComplete();
    return s;
}

// NumFields returns the number of fields in the struct (including blank and embedded fields).
internal static nint NumFields⁔(/*this*/ ref Struct s) { return len(s.fields); }

// Field returns the i'th field for 0 <= i < NumFields().
internal static ж<Var> Field⁔(/*this*/ ref Struct s, nint i) { return s.fields[i]; }

// Tag returns the i'th field tag for 0 <= i < NumFields().
internal static @string Tag⁔(/*this*/ ref Struct s, nint i) {
    if (i < len(s.tags)) {
        return s.tags[i];
    }
    return ""u8;
}

internal static Type Underlying⁔(/*this*/ ж<Struct> Ꮡt) { return new StructжType(Ꮡt); }
internal static @string String⁔(/*this*/ ж<Struct> Ꮡt) { return TypeString(new StructжType(Ꮡt), default); }

// ----------------------------------------------------------------------------
// Implementation
internal static void markComplete⁔(/*this*/ ref Struct s) {
    if (s.fields == nil) {
        s.fields = new slice<ж<Var>>(0);
    }
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string embeddedFieldTypeCannotˢ => ref embeddedFieldTypeCannotˢᵇ;
private static readonly @string embeddedFieldTypeCannotˢᵇ = "embedded field type cannot be unsafe.Pointer"u8;
internal static ref readonly @string embeddedFieldTypeCannotˢ2 => ref embeddedFieldTypeCannotˢ2ᵇ;
private static readonly @string embeddedFieldTypeCannotˢ2ᵇ = "embedded field type cannot be a pointer"u8;
internal static ref readonly @string embeddedFieldTypeCannotˢ3 => ref embeddedFieldTypeCannotˢ3ᵇ;
private static readonly @string embeddedFieldTypeCannotˢ3ᵇ = "embedded field type cannot be a (pointer to a) type parameter"u8;
internal static ref readonly @string embeddedFieldTypeCannotˢ4 => ref embeddedFieldTypeCannotˢ4ᵇ;
private static readonly @string embeddedFieldTypeCannotˢ4ᵇ = "embedded field type cannot be a pointer to an interface"u8;

internal static void structType⁔(/*this*/ ж<Checker> Ꮡcheck, ж<Struct> Ꮡstyp, ж<ast.StructType> Ꮡe) {
    ref var check = ref Ꮡcheck.DerefOrNull();
    ref var styp = ref Ꮡstyp.DerefOrNull();
    ref var e = ref Ꮡe.DerefOrNull();

    var list = e.Fields;
    if (list == nil) {
        styp.markComplete();
        return;
    }

    // struct fields and tags
    ref var fields = ref heap<slice<ж<Var>>>(out var Ꮡfields);
    ref var tags = ref heap<slice<@string>>(out var Ꮡtags);

    // for double-declaration checks
    ref var fset = ref heap<objset>(out var Ꮡfset);

    // current field typ and tag
    ref var typ = ref heap<Type>(out var Ꮡtyp);
    @string tag = default;
    [GoFunc("(*Checker).structType.func1")] void add(ж<ast.Ident> ident, bool embedded) {
        if (tag != ""u8 && Ꮡtags.ValueSlot == nil) {
            Ꮡtags.ValueSlot = new slice<@string>(len(Ꮡfields.ValueSlot));
        }
        if (Ꮡtags.ValueSlot != nil) {
            Ꮡtags.ValueSlot = append(Ꮡtags.ValueSlot, tag);
        }

        token.Pos pos = ident.Pos();
        @string name = ident.Name;
        var fld = NewField(pos, Ꮡcheck.Value.pkg, name, Ꮡtyp.ValueSlot, embedded);
        // spec: "Within a struct, non-blank field names must be unique."
        if (name == "_"u8 || Ꮡcheck.declareInSet(Ꮡfset, pos, new VarжObject(fld))) {
            Ꮡfields.ValueSlot = append(Ꮡfields.ValueSlot, fld);
            Ꮡcheck.Value.recordDef(ident, new VarжObject(fld));
        }
    }

    // addInvalid adds an embedded field of invalid type to the struct for
    // fields with errors; this keeps the number of struct fields in sync
    // with the source as long as the fields are _ or have different names
    // (go.dev/issue/25627).
    var addʗ1 = add;
    [GoFunc("(*Checker).structType.func2")] void addInvalid(ж<ast.Ident> ident) {
        Ꮡtyp.ValueSlot = new BasicжType(Typ[Invalid]);
        tag = ""u8;
        addʗ1(ident, true);
    }

    foreach (var (_, f) in range(list.List)) {
        typ = Ꮡcheck.varType(f.Type);
        tag = Ꮡcheck.tag(f.Tag);
        if (len(f.Names) > 0) {
            // named fields
            foreach (var (_, name) in range(f.Names)) {
                add(name, false);
            }
        } else {
            // embedded field
            // spec: "An embedded type must be specified as a type name T or as a
            // pointer to a non-interface type name *T, and T itself may not be a
            // pointer type."
            token.Pos pos = f.Type.Pos(); // position of type, for errors
            var name = embeddedFieldIdent(f.Type);
            if (name == nil) {
                Ꮡcheck.errorf(ast_Exprᴠpositioner.ᐧFrom(f.Type), InvalidSyntaxTree, "embedded field type %s has no name", f.Type);
                name = ast.NewIdent("_");
                name.NamePos = pos;
                addInvalid(name);
                continue;
            }
            add(name, true); // struct{p.T} field has position of T

            // Because we have a name, typ must be of the form T or *T, where T is the name
            // of a (named or alias) type, and t (= deref(typ)) must be the type of T.
            // We must delay this check to the end because we don't want to instantiate
            // (via t.Underlying()) a possibly incomplete type.

            // for use in the closure below
            var embeddedTyp = typ;
            var embeddedPos = f.Type;

            var embeddedPosʗ1 = embeddedPos;
            var embeddedTypʗ1 = embeddedTyp;
            check.later([GoFunc("(*Checker).structType.func3")] () => {
                var (t, isPtr) = deref(embeddedTypʗ1);
                switch (t.Underlying().type()) {
                case ж<Basic> u: {
                    if (!isValid(t)) {
                        // error was reported before
                        return;
                    }
                    // unsafe.Pointer is treated like a regular pointer
                    if (u.kind == UnsafePointer) {
                        Ꮡcheck.error(ast_Exprᴠpositioner.ᐧFrom(embeddedPosʗ1), InvalidPtrEmbed, embeddedFieldTypeCannotˢ);
                    }
                    break;
                }
                case ж<Pointer> u: {
                    Ꮡcheck.error(ast_Exprᴠpositioner.ᐧFrom(embeddedPosʗ1), InvalidPtrEmbed, embeddedFieldTypeCannotˢ2);
                    break;
                }
                case ж<Interface> u: {
                    if (isTypeParam(t)) {
                        // The error code here is inconsistent with other error codes for
                        // invalid embedding, because this restriction may be relaxed in the
                        // future, and so it did not warrant a new error code.
                        Ꮡcheck.error(ast_Exprᴠpositioner.ᐧFrom(embeddedPosʗ1), MisplacedTypeParam, embeddedFieldTypeCannotˢ3);
                        break;
                    }
                    if (isPtr) {
                        Ꮡcheck.error(ast_Exprᴠpositioner.ᐧFrom(embeddedPosʗ1), InvalidPtrEmbed, embeddedFieldTypeCannotˢ4);
                    }
                    break;
                }}
            }).describef(ast_Exprᴠpositioner.ᐧFrom(embeddedPos), "check embedded type %s", embeddedTyp);
        }
    }

    styp.fields = fields;
    styp.tags = tags;
    styp.markComplete();
}

internal static ж<ast.Ident> embeddedFieldIdent(ast.Expr e) {
    switch (e.type()) {
    case ж<ast.Ident> eΔ1: {
        return eΔ1;
    }
    case ж<ast.StarExpr> eΔ1: {
        // *T is valid, but **T is not
        var (_, ok) = eΔ1.X._<ж<ast.StarExpr>>(ᐧ); if (!ok) {
            return embeddedFieldIdent(eΔ1.X);
        }
        break;
    }
    case ж<ast.SelectorExpr> eΔ1: {
        return eΔ1.Sel;
    }
    case ж<ast.IndexExpr> eΔ1: {
        return embeddedFieldIdent(eΔ1.X);
    }
    case ж<ast.IndexListExpr> eΔ1: {
        return embeddedFieldIdent(eΔ1.X);
    }}
    return default; // invalid embedded field
}

internal static bool declareInSet⁔(/*this*/ ж<Checker> Ꮡcheck, ж<objset> Ꮡoset, token.Pos pos, Object obj) {
    ref var oset = ref Ꮡoset.DerefOrNull();

    var alt = oset.insert(obj); if (alt != nil) {
        var err = Ꮡcheck.newError(DuplicateDecl);
        err.addf((atPos)(nint)pos, "%s redeclared", obj.Name());
        err.addAltDecl(alt);
        err.report();
        return false;
    }
    return true;
}

internal static @string tag⁔(/*this*/ ж<Checker> Ꮡcheck, ж<ast.BasicLit> Ꮡt) {
    ref var t = ref Ꮡt.DerefOrNull();

    if (Ꮡt != nil) {
        if (t.Kind == token.STRING) {
            var (val, err) = strconv.Unquote(t.Value); if (err == nil) {
                return val;
            }
        }
        Ꮡcheck.errorf(new ast_BasicLitжpositioner(Ꮡt), InvalidSyntaxTree, "incorrect tag syntax: %q", t.Value);
    }
    return ""u8;
}

} // end types_package
