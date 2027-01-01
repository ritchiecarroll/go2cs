// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp.cmp.@internal;

using time = time_package;
using pb = go.github.com.google.go_cmp.cmp.@internal.testprotos_package;
using testprotos = go.github.com.google.go_cmp.cmp.@internal.testprotos_package;

partial class teststructs_package {

partial struct Eagle {
    public @string Name;
    public slice<@string> Hounds;
    public @string Desc;
    public @string DescLong;
    public slice<Dreamer> Dreamers;
    public int64 Prong;
    public slice<Slap> Slaps;
    public @string StateGoverner;
    public @string PrankRating;
    public @string FunnyPrank;
    public ж<EagleImmutable> Immutable;
}

partial struct EagleImmutable {
    public @string ID;
    public ж<pb.Eagle_States> State;
    public ж<pb.Eagle_MissingCalls> MissingCall;
    public time.Time Birthday;
    public time.Time Death;
    public time.Time Started;
    public time.Time LastUpdate;
    public @string Creator;
    internal bool empty;
}

partial struct Dreamer {
    public @string Name;
    public @string Desc;
    public @string DescLong;
    public slice<Slap> PreSlaps;
    public slice<Slap> ContSlaps;
    public int32 ContSlapsInterval;
    public slice<any> Animal;
    public bool Ornamental;
    public int64 Amoeba;
    public int32 Heroes;
    public int32 FloppyDisk;
    public bool MightiestDuck;
    public @string FunnyPrank;
    public ж<DreamerImmutable> Immutable;
}

partial struct DreamerImmutable {
    public @string ID;
    public ж<pb.Dreamer_States> State;
    public ж<pb.Dreamer_MissingCalls> MissingCall;
    public int32 Calls;
    public time.Time Started;
    public time.Time Stopped;
    public time.Time LastUpdate;
    internal bool empty;
}

partial struct Slap {
    public @string Name;
    public @string Desc;
    public @string DescLong;
    public pb.Message Args;
    public int32 Tense;
    public int32 Interval;
    public uint32 Homeland;
    public @string FunnyPrank;
    public ж<SlapImmutable> Immutable;
}

partial struct SlapImmutable {
    public @string ID;
    public pb.Message Out;
    public bool MildSlap;
    public @string PrettyPrint;
    public ж<pb.Slap_States> State;
    public time.Time Started;
    public time.Time Stopped;
    public time.Time LastUpdate;
    public ж<LoveRadius> LoveRadius;
    internal bool empty;
}

partial struct Goat {
    public @string Target;
    public slice<Slap> Slaps;
    public @string FunnyPrank;
    public ж<GoatImmutable> Immutable;
}

partial struct GoatImmutable {
    public @string ID;
    public ж<pb.Goat_States> State;
    public time.Time Started;
    public time.Time Stopped;
    public time.Time LastUpdate;
    internal bool empty;
}
partial struct Donkey {
    public bool Pause;
    public int32 Sleep;
    public @string FunnyPrank;
    public ж<DonkeyImmutable> Immutable;
}

partial struct DonkeyImmutable {
    public @string ID;
    public ж<pb.Donkey_States> State;
    public time.Time Started;
    public time.Time Stopped;
    public time.Time LastUpdate;
    internal bool empty;
}

partial struct LoveRadius {
    public ж<SummerLove> Summer;
    internal bool empty;
}

partial struct SummerLove {
    public ж<SummerLoveSummary> Summary;
    internal bool empty;
}

partial struct SummerLoveSummary {
    public slice<@string> Devices;
    public slice<pb.SummerType> ChangeType;
    internal bool empty;
}

internal static ж<pb.Eagle> Proto⁔(/*this*/ EagleImmutable _) { return default; }
internal static ж<pb.Dreamer> Proto⁔(/*this*/ DreamerImmutable _) { return default; }
internal static ж<pb.Slap> Proto⁔(/*this*/ SlapImmutable _) { return default; }
internal static ж<pb.Goat> Proto⁔(/*this*/ GoatImmutable _) { return default; }
internal static ж<pb.Donkey> Proto⁔(/*this*/ DonkeyImmutable _) { return default; }

} // end teststructs_package
