// MainNameReservation guards C#'s reservation of the name Main for the program entry point: it belongs to a FUNCTION
// named Main only. A constant or variable named Main is spelled as declared wherever it is read, in another package
// (golang.org/x/net/html/atom's Main, read by goquery and x/net) and in package main itself.
package main

import (
	"fmt"

	"go/mnrlib"
	"go/mnrvar"
)

// Main is a constant of package main, beside the entry point C# reserves the name for.
const Main = 5

func main() {
	fmt.Println(mnrlib.Main, mnrlib.Body, mnrlib.Lookup["main"] == mnrlib.Main)

	switch a := mnrlib.Atom(1); a {
	case mnrlib.Main:
		fmt.Println("main atom")
	default:
		fmt.Println("other atom")
	}

	fmt.Println(mnrvar.Main)
	mnrvar.Main = "w"
	fmt.Println(mnrvar.Main)
	mnrvar.Set("x")
	fmt.Println(mnrvar.Main)

	fmt.Println(Main, Main+1)

	t := mnrlib.T{Main: 3}
	fmt.Println(t.Main, mnrlib.U{}.Main())
}
