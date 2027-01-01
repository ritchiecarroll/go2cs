// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.golang.org.x.sys;

partial class unix_package {

internal static ж<mmapper> mapper;
internal static void initᴛmapper() { mapper = Ꮡ(new mmapper(
    active: new map<ж<byte>, slice<byte>>(),
    mmap: mmap,
    munmap: munmap
)); }

} // end unix_package
