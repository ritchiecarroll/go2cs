package lib

type hidden struct{ N int }
type Hid [2]hidden

func Raw() [2]hidden { return [2]hidden{{1}, {2}} }
func Make() Hid      { return Raw() }

type base [2]int
type Pub base

func Plain() [2]int { return [2]int{1, 2} }
func MkPub() Pub    { return Pub{1, 2} }
