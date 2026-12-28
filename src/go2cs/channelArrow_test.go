package main

import "testing"

// TestChannelArrowIsNoBracket holds every reader of a rendered C# type to one rule: the `<` of a channel's arrow, which the
// comment `/*<-*/` carries, opens no type argument list. Read as a bracket, it cut `TypeFor<slice</*<-*/channel<nint>>>` in the
// middle, and the call was written with `slice<` twice.
func TestChannelArrowIsNoBracket(t *testing.T) {
	for _, name := range []string{"slice</*<-*/channel<nint>>", "map<@string, channel/*<-*/<nint>>", "slice<slice</*<-*/channel<nint>>>"} {
		if got := stripTrailingTypeArgs("reflect.TypeFor<" + name + ">"); got != "reflect.TypeFor" {
			t.Errorf("stripTrailingTypeArgs over %s = %q", name, got)
		}

		if got := openGenericTypeName("Pair<"+name+", nint>", 2); got != "Pair<,>" {
			t.Errorf("openGenericTypeName over %s = %q", name, got)
		}

		if s, i, ok := splitImplementRecordTypes("Box<" + name + ">, Stringer"); !ok || s != "Box<"+name+">" || i != "Stringer" {
			t.Errorf("splitImplementRecordTypes over %s = %q, %q, %v", name, s, i, ok)
		}

		if got := topLevelTypeArgs(name + ", nint>(x)"); len(got) != 2 || got[0] != name || got[1] != "nint" {
			t.Errorf("topLevelTypeArgs over %s = %q", name, got)
		}

		if got := caseLabelType("Box<" + name + "> b"); got != "Box<"+name+">" {
			t.Errorf("caseLabelType over %s = %q", name, got)
		}

		if got := typeArgumentCount("Pair<"+name+", nint>", len("Pair")); got != 2 {
			t.Errorf("typeArgumentCount over %s = %d", name, got)
		}

		if got := topLevelCommas(name + ", nint"); got != 1 {
			t.Errorf("topLevelCommas over %s = %d", name, got)
		}
	}
}
