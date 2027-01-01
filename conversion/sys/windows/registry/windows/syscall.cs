// Copyright 2015 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys.windows;

using syscall = syscall_package;
using go.golang.org.x.sys;

partial class registry_package {

internal static UntypedInt _REG_OPTION_NON_VOLATILE => 0;
internal static UntypedInt _REG_CREATED_NEW_KEY => 1;
internal static UntypedInt _REG_OPENED_EXISTING_KEY => 2;
internal static syscall.Errno _ERROR_NO_MORE_ITEMS => 259;

public static error LoadRegLoadMUIString() {
    return procRegLoadMUIStringW.Find();
}

} // end registry_package
