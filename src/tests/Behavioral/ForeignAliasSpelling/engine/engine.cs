namespace go.ForeignAliasSpelling;

using template = go.ForeignAliasSpelling.html.template_package;
using go.ForeignAliasSpelling.html;

partial class engine_package {

partial struct Engine {
    internal ж<template.Template> templ;
    internal templateꓸFuncMap funcs;
}

internal static void SetTemplate⁔(/*this*/ ref Engine e, ж<template.Template> t) { e.templ = t; }

internal static void SetFuncMap⁔(/*this*/ ref Engine e, templateꓸFuncMap m) {
    e.funcs = m;
    if (e.templ != nil) {
        e.templ.Funcs = m;
    }
}

internal static partial @string Render⁔(/*this*/ ref Engine e, @string name, @string arg) { return e.templ.Render(name, arg); }

internal static nint Len⁔(/*this*/ ref Engine e) { return len(e.funcs); }

} // end engine_package
