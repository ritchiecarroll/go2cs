// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp.cmp.@internal;

using time = time_package;
using pb = go.github.com.google.go_cmp.cmp.@internal.testprotos_package;
using testprotos = go.github.com.google.go_cmp.cmp.@internal.testprotos_package;

partial class teststructs_package {

partial struct Cartel {
    /*embed*/ public Headquarter Headquarter;
    internal @string source;
    internal time.Time creationDate;
    internal @string boss;
    internal time.Time lastCrimeDate;
    internal slice<ж<Poison>> poisons;
}

internal static @string Source⁔(/*this*/ Cartel p) { return p.source; }
internal static time.Time CreationDate⁔(/*this*/ Cartel p) { return p.creationDate; }
internal static @string Boss⁔(/*this*/ Cartel p) { return p.boss; }
internal static time.Time LastCrimeDate⁔(/*this*/ Cartel p) { return p.lastCrimeDate; }
internal static slice<ж<Poison>> Poisons⁔(/*this*/ Cartel p) { return p.poisons; }

internal static void SetSource⁔(/*this*/ ref Cartel p, @string x) { p.source = x; }
internal static void SetCreationDate⁔(/*this*/ ref Cartel p, time.Time x) { p.creationDate = x; }
internal static void SetBoss⁔(/*this*/ ref Cartel p, @string x) { p.boss = x; }
internal static void SetLastCrimeDate⁔(/*this*/ ref Cartel p, time.Time x) { p.lastCrimeDate = x; }
internal static void SetPoisons⁔(/*this*/ ref Cartel p, slice<ж<Poison>> x) { p.poisons = x; }

partial struct Headquarter {
    internal uint64 id;
    internal @string location;
    internal slice<@string> subDivisions;
    internal time.Time incorporatedDate;
    internal ж<pb.MetaData> metaData;
    internal slice<byte> privateMessage;
    internal slice<byte> publicMessage;
    internal @string horseBack;
    internal @string rattle;
    internal bool convulsion;
    internal uint64 expansion;
    internal pb.HoneyStatus status;
    internal pb.Restrictions restrictions;
    internal time.Time creationTime;
}

internal static uint64 ID⁔(/*this*/ Headquarter hq) { return hq.id; }
internal static @string Location⁔(/*this*/ Headquarter hq) { return hq.location; }
internal static slice<@string> SubDivisions⁔(/*this*/ Headquarter hq) { return hq.subDivisions; }
internal static time.Time IncorporatedDate⁔(/*this*/ Headquarter hq) { return hq.incorporatedDate; }
internal static ж<pb.MetaData> MetaData⁔(/*this*/ Headquarter hq) { return hq.metaData; }
internal static slice<byte> PrivateMessage⁔(/*this*/ Headquarter hq) { return hq.privateMessage; }
internal static slice<byte> PublicMessage⁔(/*this*/ Headquarter hq) { return hq.publicMessage; }
internal static @string HorseBack⁔(/*this*/ Headquarter hq) { return hq.horseBack; }
internal static @string Rattle⁔(/*this*/ Headquarter hq) { return hq.rattle; }
internal static bool Convulsion⁔(/*this*/ Headquarter hq) { return hq.convulsion; }
internal static uint64 Expansion⁔(/*this*/ Headquarter hq) { return hq.expansion; }
internal static pb.HoneyStatus Status⁔(/*this*/ Headquarter hq) { return hq.status; }
internal static pb.Restrictions Restrictions⁔(/*this*/ Headquarter hq) { return hq.restrictions; }
internal static time.Time CreationTime⁔(/*this*/ Headquarter hq) { return hq.creationTime; }

internal static void SetID⁔(/*this*/ ref Headquarter hq, uint64 x) { hq.id = x; }
internal static void SetLocation⁔(/*this*/ ref Headquarter hq, @string x) { hq.location = x; }
internal static void SetSubDivisions⁔(/*this*/ ref Headquarter hq, slice<@string> x) { hq.subDivisions = x; }
internal static void SetIncorporatedDate⁔(/*this*/ ref Headquarter hq, time.Time x) { hq.incorporatedDate = x; }
internal static void SetMetaData⁔(/*this*/ ref Headquarter hq, ж<pb.MetaData> x) { hq.metaData = x; }
internal static void SetPrivateMessage⁔(/*this*/ ref Headquarter hq, slice<byte> x) { hq.privateMessage = x; }
internal static void SetPublicMessage⁔(/*this*/ ref Headquarter hq, slice<byte> x) { hq.publicMessage = x; }
internal static void SetHorseBack⁔(/*this*/ ref Headquarter hq, @string x) { hq.horseBack = x; }
internal static void SetRattle⁔(/*this*/ ref Headquarter hq, @string x) { hq.rattle = x; }
internal static void SetConvulsion⁔(/*this*/ ref Headquarter hq, bool x) { hq.convulsion = x; }
internal static void SetExpansion⁔(/*this*/ ref Headquarter hq, uint64 x) { hq.expansion = x; }
internal static void SetStatus⁔(/*this*/ ref Headquarter hq, pb.HoneyStatus x) { hq.status = x; }
internal static void SetRestrictions⁔(/*this*/ ref Headquarter hq, pb.Restrictions x) { hq.restrictions = x; }
internal static void SetCreationTime⁔(/*this*/ ref Headquarter hq, time.Time x) { hq.creationTime = x; }

partial struct Poison {
    internal pb.PoisonType poisonType;
    internal time.Time expiration;
    internal @string manufacturer;
    internal nint potency;
}

internal static pb.PoisonType PoisonType⁔(/*this*/ Poison p) { return p.poisonType; }
internal static time.Time Expiration⁔(/*this*/ Poison p) { return p.expiration; }
internal static @string Manufacturer⁔(/*this*/ Poison p) { return p.manufacturer; }
internal static nint Potency⁔(/*this*/ Poison p) { return p.potency; }

internal static void SetPoisonType⁔(/*this*/ ref Poison p, pb.PoisonType x) { p.poisonType = x; }
internal static void SetExpiration⁔(/*this*/ ref Poison p, time.Time x) { p.expiration = x; }
internal static void SetManufacturer⁔(/*this*/ ref Poison p, @string x) { p.manufacturer = x; }
internal static void SetPotency⁔(/*this*/ ref Poison p, nint x) { p.potency = x; }

} // end teststructs_package
