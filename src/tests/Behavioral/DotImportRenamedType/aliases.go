package main

import (
	"fmt"

	. "DotImportRenamedType/renamedlib"
)

// A dot-imported type ALIAS in the two positions that name the type from the source text: the target of a type
// assertion or a type switch case, and the type of a composite literal. The alias has no declaration that a bare name
// could bind, so `case Speaker:` wrote a name nothing declares (CS0246). It is named by the type it stands for.
func kind(x any) string {
	switch v := x.(type) {
	case Speaker:
		return "speaker " + v.String()
	case Names:
		return fmt.Sprint("names ", len(v))
	case Transform:
		return fmt.Sprint("transform ", v(4))
	case PlainRef:
		return "ref " + v.Note
	case PlainAlias:
		return "plain " + v.Note
	case MarkerAlias:
		return "marker " + v.Marker()
	}

	return "other"
}

func aliases() {
	p := PlainAlias{Note: "kappa"}
	m := MarkerAlias{Name: "lambda", Size: 15}
	n := Names{"mu", "nu"}

	for _, x := range []any{Voice("xi"), n, Transform(func(i int) int { return i * i }), &p, p, m, 17} {
		fmt.Println("alias:", kind(x))
	}

	if s, ok := Voice("omicron").(Speaker); ok {
		fmt.Println("alias-assert-ok:", s)
	}

	_, notSpeaker := any(19).(Speaker)
	fmt.Println("alias-assert-miss:", notSpeaker)
	fmt.Println("alias-assert-one:", any(p).(PlainAlias).Note, any(n).(Names)[1], Voice("pi").(Speaker).String())
}
