// Copyright 2013-2023 The Cobra Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Converted from Go source: "shell_completions.go" in module github.com/spf13/cobra@v1.10.2.
// Modified from the original by conversion to C# with go2cs 1.26.12.1.

namespace go.github.com.spf13;

using pflag = go.github.com.spf13.pflag_package;
using go.github.com.spf13;
using ꓸꓸꓸstring = variadic<@string>;

partial class cobra_package {

internal static error MarkFlagRequired⁔(/*this*/ ref Command c, @string name) {
    return MarkFlagRequired(c.Flags(), name);
}

internal static error MarkPersistentFlagRequired⁔(/*this*/ ref Command c, @string name) {
    return MarkFlagRequired(c.PersistentFlags(), name);
}

public static error MarkFlagRequired(ж<pflag.FlagSet> flags, @string name) {
    return flags.SetAnnotation(name, BashCompOneRequiredFlag, ["true"]);
}

internal static error MarkFlagFilename⁔(/*this*/ ref Command c, @string name, params ꓸꓸꓸstring extensionsʗp) {
    var extensions = extensionsʗp;

    return MarkFlagFilename(c.Flags(), name, extensions.ꓸꓸꓸ);
}

internal static error MarkFlagCustom⁔(/*this*/ ref Command c, @string name, @string f) {
    return MarkFlagCustom(c.Flags(), name, f);
}

internal static error MarkPersistentFlagFilename⁔(/*this*/ ref Command c, @string name, params ꓸꓸꓸstring extensionsʗp) {
    var extensions = extensionsʗp;

    return MarkFlagFilename(c.PersistentFlags(), name, extensions.ꓸꓸꓸ);
}

public static error MarkFlagFilename(ж<pflag.FlagSet> flags, @string name, params ꓸꓸꓸstring extensionsʗp) {
    var extensions = extensionsʗp.slice();

    return flags.SetAnnotation(name, BashCompFilenameExt, extensions);
}

public static error MarkFlagCustom(ж<pflag.FlagSet> flags, @string name, @string f) {
    return flags.SetAnnotation(name, BashCompCustom, [f]);
}

internal static error MarkFlagDirname⁔(/*this*/ ref Command c, @string name) {
    return MarkFlagDirname(c.Flags(), name);
}

internal static error MarkPersistentFlagDirname⁔(/*this*/ ref Command c, @string name) {
    return MarkFlagDirname(c.PersistentFlags(), name);
}

public static error MarkFlagDirname(ж<pflag.FlagSet> flags, @string name) {
    return flags.SetAnnotation(name, BashCompSubdirsInDir, []);
}

} // end cobra_package
