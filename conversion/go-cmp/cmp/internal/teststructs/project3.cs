// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp.cmp.@internal;

using sync = sync_package;
using pb = go.github.com.google.go_cmp.cmp.@internal.testprotos_package;
using testprotos = go.github.com.google.go_cmp.cmp.@internal.testprotos_package;

partial class teststructs_package {

partial struct FakeMutex {
    /*embed*/ public sync_package.Locker Locker;
    internal EmptyStruct x;
}

partial struct Dirt {
    internal Table table;
    internal Timestamp ts;
    public DiscordState Discord;
    public pb.Dirt Proto;
    internal map<@string, ж<pb.Wizard>> wizard;
    internal map<@string, ж<pb.Sadistic>> sadistic;
    internal int64 lastTime;
    internal FakeMutex mu;
}

partial struct DiscordState /*num:nint*/;

partial struct Timestamp /*num:int64*/;

internal static void SetTable⁔(/*this*/ ref Dirt d, Table t) { d.table = t; }
internal static void SetTimestamp⁔(/*this*/ ref Dirt d, Timestamp t) { d.ts = t; }
internal static void SetWizard⁔(/*this*/ ref Dirt d, map<@string, ж<pb.Wizard>> m) { d.wizard = m; }
internal static void SetSadistic⁔(/*this*/ ref Dirt d, map<@string, ж<pb.Sadistic>> m) { d.sadistic = m; }
internal static void SetLastTime⁔(/*this*/ ref Dirt d, int64 t) { d.lastTime = t; }

partial interface Table {
    error Operation1();
    error Operation2();
    error Operation3();
}

partial struct MockTable {
    internal slice<@string> state;
}

public static ж<MockTable> CreateMockTable(slice<@string> s) { return Ꮡ(new MockTable(s)); }
internal static error Operation1⁔(/*this*/ ref MockTable mt) { return default; }
internal static error Operation2⁔(/*this*/ ref MockTable mt) { return default; }
internal static error Operation3⁔(/*this*/ ref MockTable mt) { return default; }
internal static slice<@string> State⁔(/*this*/ ref MockTable mt) { return mt.state; }

} // end teststructs_package
