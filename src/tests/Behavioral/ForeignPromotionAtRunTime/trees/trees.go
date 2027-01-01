// Package trees: the same rule for an exported and an unexported method, at the same places in 120 embed trees.
package trees

import (
	"fmt"
	"reflect"

	"ForeignPromotionAtRunTime/trees/lib"
)

type S0 struct {
	lib.E0
	*lib.L4
}
type S1 struct{ S0 }
type S2 struct{ lib.E4 }
type S3 struct {
	S1
	lib.L0
}
type S4 struct {
	*lib.L1
	*lib.L2
}
type S5 struct{ S3 }
type S6 struct {
	*lib.E0
	lib.L1
}
type S7 struct {
	*lib.E2
	lib.E5
	*lib.I1
}
type S8 struct {
	*S5
	lib.L7
}
type S9 struct{ lib.L4 }
type S10 struct {
	*lib.E7
	lib.L2
}
type S11 struct{ *S9 }
type S12 struct{ *lib.E4 }
type S13 struct {
	S2
	*lib.E3
}
type S14 struct {
	*S1
	S12
}
type S15 struct{ lib.E7 }
type S16 struct {
	lib.E4
	lib.L0
}
type S17 struct {
	*S7
	*lib.L3
}
type S18 struct{ *lib.E1 }
type S19 struct {
	lib.E6
	lib.E7
}
type S20 struct {
	S0
	lib.L0
	lib.L6
}
type S21 struct{ *lib.L1 }
type S22 struct {
	S2
	S5
	lib.L5
}
type S23 struct {
	S18
	lib.E3
}
type S24 struct {
	S7
	lib.L4
}
type S25 struct {
	lib.I1
	lib.L2
}
type S26 struct {
	S21
	*lib.I1
}
type S27 struct {
	S16
	*lib.L1
}
type S28 struct{ *S18 }
type S29 struct {
	lib.E3
	*lib.L4
	*lib.L6
}
type S30 struct {
	S10
	*lib.E5
}
type S31 struct{ lib.L6 }
type S32 struct {
	S26
	S30
	lib.L7
}
type S33 struct {
	lib.E4
	*lib.L2
}
type S34 struct{ S33 }
type S35 struct{ S32 }
type S36 struct {
	lib.E2
	lib.F0
}
type S37 struct{ S26 }
type S38 struct{ lib.L3 }
type S39 struct {
	*S26
	lib.E3
}
type S40 struct {
	S17
	S30
	lib.L3
}
type S41 struct{ S31 }
type S42 struct {
	S27
	*lib.L0
}
type S43 struct {
	S39
	lib.E3
}
type S44 struct{ S42 }
type S45 struct{ S7 }
type S46 struct {
	S32
	*lib.E6
}
type S47 struct {
	S24
	lib.E4
}
type S48 struct{ lib.E0 }
type S49 struct {
	S18
	S3
}
type S50 struct {
	lib.E1
	lib.F0
}
type S51 struct{ S48 }
type S52 struct{ *S50 }
type S53 struct {
	S37
	*lib.L6
}
type S54 struct {
	S19
	lib.L1
}
type S55 struct {
	S3
	*S35
}
type S56 struct{ lib.L1 }
type S57 struct{ *S6 }
type S58 struct {
	S26
	lib.I1
}
type S59 struct{ S29 }
type S60 struct {
	lib.E2
	*lib.L3
}
type S61 struct{ lib.F0 }
type S62 struct {
	*lib.E4
	lib.L1
}
type S63 struct{ S30 }
type S64 struct{ *lib.L7 }
type S65 struct{ *S32 }
type S66 struct {
	*S11
	lib.E4
}
type S67 struct {
	*S4
	*S61
}
type S68 struct {
	S0
	*S61
	lib.L6
}
type S69 struct {
	S0
	lib.I0
}
type S70 struct {
	*lib.F0
	lib.L5
}
type S71 struct{ *lib.L7 }
type S72 struct{ lib.E7 }
type S73 struct {
	*S43
	lib.L2
}
type S74 struct{ S54 }
type S75 struct{ lib.L4 }
type S76 struct {
	S38
	lib.L3
}
type S77 struct{ lib.E6 }
type S78 struct {
	S53
	*lib.L4
}
type S79 struct {
	lib.I1
	*lib.L6
}
type S80 struct {
	lib.E4
	lib.L5
}
type S81 struct {
	lib.I1
	*lib.L1
}
type S82 struct {
	S49
	*S74
}
type S83 struct{ lib.L6 }
type S84 struct{ *S47 }
type S85 struct{ S24 }
type S86 struct{ lib.E3 }
type S87 struct{ lib.L4 }
type S88 struct {
	S6
	*S70
}
type S89 struct {
	S3
	lib.E3
}
type S90 struct {
	S75
	lib.I1
}
type S91 struct{ S47 }
type S92 struct {
	S22
	*lib.F0
}
type S93 struct {
	S53
	*lib.E7
}
type S94 struct {
	S20
	S40
}
type S95 struct{ lib.E0 }
type S96 struct {
	S21
	*S4
}
type S97 struct {
	S34
	S40
	lib.L5
}
type S98 struct {
	S52
	lib.E4
}
type S99 struct {
	*lib.E6
	lib.L4
}
type S100 struct{ S96 }
type S101 struct{ lib.L0 }
type S102 struct{ lib.L2 }
type S103 struct {
	*S44
	*lib.E7
}
type S104 struct{ S70 }
type S105 struct {
	S20
	S60
}
type S106 struct {
	lib.E7
	lib.L0
}
type S107 struct {
	*S38
	lib.L3
}
type S108 struct {
	lib.E2
	lib.L0
	lib.L4
}
type S109 struct{ S86 }
type S110 struct {
	*S6
	lib.F0
}
type S111 struct {
	S60
	lib.L4
}
type S112 struct {
	S26
	S50
	*S96
}
type S113 struct{ S84 }
type S114 struct {
	S110
	S20
}
type S115 struct {
	S38
	lib.L2
}
type S116 struct {
	S20
	lib.F0
}
type S117 struct{ S99 }
type S118 struct{ lib.L3 }
type S119 struct {
	S117
	*lib.I0
}

var types = []any{S0{}, S1{}, S2{}, S3{}, S4{}, S5{}, S6{}, S7{}, S8{}, S9{}, S10{}, S11{}, S12{}, S13{}, S14{}, S15{}, S16{}, S17{}, S18{}, S19{}, S20{}, S21{}, S22{}, S23{}, S24{}, S25{}, S26{}, S27{}, S28{}, S29{}, S30{}, S31{}, S32{}, S33{}, S34{}, S35{}, S36{}, S37{}, S38{}, S39{}, S40{}, S41{}, S42{}, S43{}, S44{}, S45{}, S46{}, S47{}, S48{}, S49{}, S50{}, S51{}, S52{}, S53{}, S54{}, S55{}, S56{}, S57{}, S58{}, S59{}, S60{}, S61{}, S62{}, S63{}, S64{}, S65{}, S66{}, S67{}, S68{}, S69{}, S70{}, S71{}, S72{}, S73{}, S74{}, S75{}, S76{}, S77{}, S78{}, S79{}, S80{}, S81{}, S82{}, S83{}, S84{}, S85{}, S86{}, S87{}, S88{}, S89{}, S90{}, S91{}, S92{}, S93{}, S94{}, S95{}, S96{}, S97{}, S98{}, S99{}, S100{}, S101{}, S102{}, S103{}, S104{}, S105{}, S106{}, S107{}, S108{}, S109{}, S110{}, S111{}, S112{}, S113{}, S114{}, S115{}, S116{}, S117{}, S118{}, S119{}}

func fill(v reflect.Value, n *int, depth int) {
	for i := range v.NumField() {
		f := v.Field(i)
		switch f.Kind() {
		case reflect.Pointer:
			f.Set(reflect.New(f.Type().Elem()))
			fill(f.Elem(), n, depth+1)
		case reflect.Struct:
			fill(f, n, depth+1)
		case reflect.Int:
			if f.CanSet() {
				*n++
				f.SetInt(int64(*n))
			}
		case reflect.Interface:
			f.Set(reflect.ValueOf(lib.New()))
		}
	}
}

// Run runs it.
func Run() {
	for i, t := range types {
		p := reflect.New(reflect.TypeOf(t))
		n := 0
		fill(p.Elem(), &n, 0)
		a, b, c, d := lib.Small(p.Interface()), lib.Big(p.Interface()), lib.Small(p.Elem().Interface()), lib.Big(p.Elem().Interface())
		fmt.Println(i, a, b, c, d, a == b && c == d, lib.Small(t), lib.Big(t))
	}
}
