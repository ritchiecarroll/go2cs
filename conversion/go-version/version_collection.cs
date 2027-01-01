// Copyright IBM Corp. 2014, 2025
// SPDX-License-Identifier: MPL-2.0

namespace go.github.com.hashicorp.go_version;

partial class version_package {

partial struct Collection /*[]ж<Version>*/;

internal static nint Len⁔(/*this*/ Collection v) {
    return len(v);
}

internal static bool Less⁔(/*this*/ Collection v, nint i, nint j) {
    return v[i].LessThan(v[j]);
}

internal static void Swap⁔(/*this*/ Collection v, nint i, nint j) {
    (v[i], v[j]) = (v[j], v[i]);
}

} // end version_package
