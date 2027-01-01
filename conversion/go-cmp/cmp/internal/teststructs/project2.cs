// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp.cmp.@internal;

using time = time_package;
using pb = go.github.com.google.go_cmp.cmp.@internal.testprotos_package;
using testprotos = go.github.com.google.go_cmp.cmp.@internal.testprotos_package;

partial class teststructs_package {

partial struct GermBatch {
    public map<int32, slice<ж<pb.Germ>>> DirtyGerms, CleanGerms;
    public map<int32, ж<pb.Germ>> GermMap;
    public map<int32, ж<Dish>> DishMap;
    public bool HasPreviousResult;
    public int32 DirtyID, CleanID;
    public int32 GermStrain;
    public nint TotalDirtyGerms;
    public time.Time InfectedAt;
}

partial struct Dish {
    internal ж<pb.Dish> pb;
    internal error err;
}

public static ж<Dish> CreateDish(ж<pb.Dish> m, error err) {
    return Ꮡ(new Dish(pb: m, err: err));
}

internal static (ж<pb.Dish>, error) Proto⁔(/*this*/ ref Dish d) {
    if (d.err != nil) {
        return (default, d.err);
    }
    return (d.pb, default);
}

} // end teststructs_package
