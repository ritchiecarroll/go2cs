// A value whose methods come only by promotion from an embedded interface field asserts to a
// SECOND interface that no declaration names for it, as Go's method set says it should.
package main

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"EmbeddedIfaceSecondAssert/ifacelib"
	"EmbeddedIfaceSecondAssert/shapes"
)

type worker interface {
	name() string
	run() string
}

type namer interface{ name() string }

// lacker asks for a method no value here has: every assertion to it stays false.
type lacker interface {
	name() string
	missing()
}

type Worker interface {
	Name() string
	Run() string
}

type Namer interface{ Name() string }

type impl struct{ id string }

func (i impl) name() string { return "name:" + i.id }
func (i impl) run() string  { return "run:" + i.id }
func (i impl) Name() string { return "Name:" + i.id }
func (i impl) Run() string  { return "Run:" + i.id }

type nv struct{ worker }

// wrap promotes ifacelib's unexported tag(), which is ifacelib's method, not this package's.
type wrap struct{ ifacelib.Hidden }

// localTagger asks for THIS package's tag(): wrap has no such method.
type localTagger interface{ tag() string }

// outer and outerp reach ifacelib's tag() one level further down, through an embed of this package's own
// wrap: the method is still ifacelib's, so ifacelib's tagger holds and localTagger does not.
type outer struct{ wrap }

type outerp struct{ *wrap }

// ownOther declares Other, so partial's Other is ownOther's (depth 1) while its tag is still ifacelib's, reached
// two levels down through wrap's Hidden: only part of Hidden is promoted through that field.
type ownOther struct{}

func (ownOther) Other() string { return "own other" }

type partial struct {
	ownOther
	wrap
}

// pair is this package's interface; mixedPair gets First from firstOwn and Second from pairHolder's pair.
type pair interface {
	First() string
	Second() string
}

type pairImpl struct{}

func (pairImpl) First() string  { return "pair first" }
func (pairImpl) Second() string { return "pair second" }

type pairHolder struct{ pair }

type firstOwn struct{}

func (firstOwn) First() string { return "own first" }

type mixedPair struct {
	firstOwn
	pairHolder
}

// nearPair embeds pair below a struct embed and directly: Second comes from its own field, First is its own. throughNear
// gets both through nearPair, and nearPairOnly has every method from its own field.
type nearPair struct {
	*pairHolder
	pair
	name string
}

func (n *nearPair) First() string { return n.name + " first" }

type throughNear struct{ *nearPair }

type nearPairOnly struct {
	pairHolder
	pair
}

type otherPair struct{}

func (otherPair) First() string  { return "other first" }
func (otherPair) Second() string { return "other second" }

// The interface embedded below these structs is not theirs by its field's name: a field or a method of the struct has the
// name, two deep fields have it, or it is another package's.
type hiddenByField struct {
	pairHolder
	pair string
}

type hiddenByMethod struct{ pairHolder }

func (hiddenByMethod) pair() string { return "a method" }

type libHolder struct{ ifacelib.Pair }

type ownHolder struct{ Pair }

type Pair interface{ Third() string }

type third struct{}

func (third) Third() string { return "third" }

type hiddenByTwo struct {
	libHolder
	ownHolder
}

type hiddenInLib struct{ ifacelib.Failure }

func (h hiddenInLib) Text() string { return "own " + h.Failure.Text() }

// Registry has the name of the interface it embeds below ifacelib's struct.
type Registry struct{ *ifacelib.Option }

// twoDepths reaches ifacelib's interface twice below ifacelib's struct: Go selects the shallower one.
type lowOption struct{ ifacelib.Option }

type twoDepths struct {
	*ifacelib.Option
	lowOption
}

// twoProviders has a second Entry, further down than the interface's.
type lowEntry struct{ ifacelib.Word }

type lowerEntry struct{ lowEntry }

type twoProviders struct {
	ifacelib.Option
	lowerEntry
}

type hiddenByNumber struct {
	Registry int
	*ifacelib.Option
}

// Reader has the name of the interface it embeds, so in Doc the name Reader is the struct, and the interface below it is
// reached by the path alone. Go promotes Read through every one of these.
type Reader struct {
	io.Reader
	N int
}

type Doc struct{ Reader }

type PointerDoc struct {
	*Reader
	Title string
}

type DeepDoc struct{ Doc }

type ReadWriter struct {
	Reader
	io.Writer
}

// figure hides Area of the interface it embeds by another package's alias; the rest is promoted, seal among it.
type figure struct {
	ifacelib.Figure
	Area int
}

type Drawing struct{ figure }

type PointerDrawing struct{ *figure }

type NV struct{ Worker }

// Source is a generic interface; outerG reaches all of Source[int] two levels down, partialG takes Name()
// from nameOwn and only Next() from the Source below its wrapG.
type Source[T any] interface {
	Next() T
	Name() string
}

type sourceImpl struct{}

func (sourceImpl) Next() int    { return 7 }
func (sourceImpl) Name() string { return "source" }

type wrapG struct{ Source[int] }

type outerG struct{ wrapG }

type nameOwn struct{}

func (nameOwn) Name() string { return "own name" }

type partialG struct {
	nameOwn
	wrapG
}

func describe(label string, v any) {
	if n, ok := v.(namer); ok {
		fmt.Printf("%-22s namer   true  %s\n", label, n.name())
	} else {
		fmt.Printf("%-22s namer   false\n", label)
	}

	if w, ok := v.(worker); ok {
		fmt.Printf("%-22s worker  true  %s\n", label, w.run())
	} else {
		fmt.Printf("%-22s worker  false\n", label)
	}

	_, ok := v.(lacker)
	fmt.Printf("%-22s lacker  %v\n", label, ok)

	_, ok = v.(interface{ name() string })
	fmt.Printf("%-22s literal %v\n", label, ok)

	switch x := v.(type) {
	case lacker:
		fmt.Printf("%-22s switch  lacker\n", label)
	case namer:
		fmt.Printf("%-22s switch  namer %s\n", label, x.name())
	default:
		fmt.Printf("%-22s switch  default\n", label)
	}
}

// The declaration alone: a method that comes through ifacelib's hidden type has no forwarder here.
type overOpen struct{ ifacelib.Open }

type overOpenPointer struct{ *ifacelib.Open }

type overShown struct{ ifacelib.Shown }

func main() {
	describe("nv", nv{worker: impl{id: "a"}})
	describe("*nv", &nv{worker: impl{id: "b"}})

	fmt.Println("wrap ifacelib.tagger", ifacelib.Tagged(wrap{Hidden: ifacelib.Impl{ID: "f"}}))
	fmt.Println("*wrap ifacelib.tagger", ifacelib.Tagged(&wrap{Hidden: ifacelib.Impl{ID: "g"}}))
	_, ok := any(wrap{Hidden: ifacelib.Impl{ID: "h"}}).(localTagger)
	fmt.Println("wrap localTagger", ok)

	fmt.Println("outer ifacelib.tagger", ifacelib.Tagged(outer{wrap{Hidden: ifacelib.Impl{ID: "i"}}}))
	fmt.Println("*outer ifacelib.tagger", ifacelib.Tagged(&outer{wrap{Hidden: ifacelib.Impl{ID: "j"}}}))
	fmt.Println("outerp ifacelib.tagger", ifacelib.Tagged(outerp{&wrap{Hidden: ifacelib.Impl{ID: "k"}}}))
	_, ok = any(outer{wrap{Hidden: ifacelib.Impl{ID: "l"}}}).(localTagger)
	fmt.Println("outer localTagger", ok)
	_, ok = any(&outer{wrap{Hidden: ifacelib.Impl{ID: "m"}}}).(localTagger)
	fmt.Println("*outer localTagger", ok)
	_, ok = any(outerp{&wrap{Hidden: ifacelib.Impl{ID: "n"}}}).(localTagger)
	fmt.Println("outerp localTagger", ok)
	_, ok = any(outer{wrap{Hidden: ifacelib.Impl{ID: "o"}}}).(interface{ Other() string })
	fmt.Println("outer Other", ok)
	_, ok = any(&outer{wrap{Hidden: ifacelib.Impl{ID: "p"}}}).(interface{ Other() string })
	fmt.Println("*outer Other", ok)
	_, ok = any(outerp{&wrap{Hidden: ifacelib.Impl{ID: "q"}}}).(interface{ Other() string })
	fmt.Println("outerp Other", ok)

	// A direct call of a method promoted from two levels down, and the interface assertion Go answers from it.
	fmt.Println("outer.Other()", outer{wrap{Hidden: ifacelib.Impl{ID: "r"}}}.Other())
	fmt.Println("outerp.Other()", outerp{&wrap{Hidden: ifacelib.Impl{ID: "s"}}}.Other())
	_, ok = any(outer{wrap{Hidden: ifacelib.Impl{ID: "t"}}}).(ifacelib.Hidden)
	fmt.Println("outer ifacelib.Hidden", ok)

	// Part of an interface promoted two levels down, the rest supplied by a shallower embed.
	fmt.Println("partial ifacelib.tagger", ifacelib.Tagged(partial{wrap: wrap{Hidden: ifacelib.Impl{ID: "u"}}}))
	_, ok = any(partial{wrap: wrap{Hidden: ifacelib.Impl{ID: "v"}}}).(localTagger)
	fmt.Println("partial localTagger", ok)
	if h, ok := any(&partial{wrap: wrap{Hidden: ifacelib.Impl{ID: "w"}}}).(ifacelib.Hidden); ok {
		fmt.Println("*partial ifacelib.Hidden true ", h.Other())
	} else {
		fmt.Println("*partial ifacelib.Hidden false")
	}
	if s, ok := any(mixedPair{pairHolder: pairHolder{pairImpl{}}}).(interface{ Second() string }); ok {
		fmt.Println("mixedPair Second true ", s.Second())
	} else {
		fmt.Println("mixedPair Second false")
	}
	if p, ok := any(mixedPair{pairHolder: pairHolder{pairImpl{}}}).(pair); ok {
		fmt.Println("mixedPair pair true ", p.First(), "/", p.Second())
	} else {
		fmt.Println("mixedPair pair false")
	}
	fmt.Println("mixedPair.Second()", mixedPair{pairHolder: pairHolder{pairImpl{}}}.Second())

	near := &nearPair{&pairHolder{pairImpl{}}, otherPair{}, "near"}
	for _, each := range []pair{near, throughNear{near}, &throughNear{near}, nearPairOnly{pairHolder{pairImpl{}}, otherPair{}}} {
		fmt.Println("pair beside a deeper pair", each.First(), "/", each.Second())
	}
	_, isPair := any(*near).(pair)
	fmt.Println("nearPair pair", isPair, near.Second(), throughNear{near}.Second())

	byField, byMethod := hiddenByField{pairHolder{pairImpl{}}, "a field"}, hiddenByMethod{pairHolder{pairImpl{}}}
	byTwo := hiddenByTwo{libHolder{ifacelib.Impl{ID: "lib"}}, ownHolder{third{}}}
	fmt.Println("hidden by", byField.pair, byField.First(), "/", byMethod.pair(), byMethod.Second())
	fmt.Println("hidden by two", byTwo.Other(), "/", byTwo.Third())
	inLib := hiddenInLib{ifacelib.NewFailure(errors.New("an error"))}
	fmt.Println("hidden in lib", inLib.Text(), "/", inLib.Error())
	for _, v := range []any{byField, &byMethod, byTwo} {
		_, isPair := v.(pair)
		_, isLibPair := v.(ifacelib.Pair)
		_, isOwnPair := v.(Pair)
		fmt.Println("hidden is", isPair, isLibPair, isOwnPair)
	}

	doc := Doc{Reader{strings.NewReader("abcdefghijklmno"), 1}}
	pointerDoc := PointerDoc{&doc.Reader, "title"}
	read := doc.Read
	var reader io.Reader = DeepDoc{doc}
	for _, next := range []func([]byte) (int, error){doc.Read, pointerDoc.Read, DeepDoc{doc}.Read, read, reader.Read} {
		buffer := make([]byte, 2)
		n, err := next(buffer)
		fmt.Println("doc read", n, err, string(buffer))
	}
	for _, v := range []any{doc, &pointerDoc, DeepDoc{doc}} {
		if r, ok := v.(io.Reader); ok {
			buffer := make([]byte, 1)
			n, err := r.Read(buffer)
			fmt.Println("doc any", n, err, string(buffer))
		}
	}
	var written strings.Builder
	both := ReadWriter{doc.Reader, &written}
	copied, err := io.Copy(both, both)
	fmt.Println("doc copy", copied, err, written.String())

	high, low := ifacelib.Option{Registry: ifacelib.Word("high")}, ifacelib.Option{Registry: ifacelib.Word("low")}
	type local struct {
		pairHolder
		firstOwn
	}
	var registry ifacelib.Registry = Registry{&high}
	depths, providers := twoDepths{&high, lowOption{low}}, twoProviders{high, lowerEntry{lowEntry{"lower"}}}
	fmt.Println("registry", registry.Entry(), Registry{&low}.Entry(), depths.Entry(), providers.Entry())
	for _, v := range []any{Registry{&high}, &Registry{&low}, depths, &depths, providers} {
		if r, ok := v.(ifacelib.Registry); ok {
			fmt.Println("registry", r.Entry())
		}
	}
	byNumber := hiddenByNumber{5, &high}
	registry = byNumber
	fmt.Println("hidden by number", byNumber.Registry, byNumber.Entry(), registry.Entry())
	square := figure{shapes.Square{Side: 3}, 5}
	fmt.Println("figure", Drawing{square}.Name(), Drawing{square}.Area, PointerDrawing{&square}.Name(), square.Figure.Area())
	_, isShape := any(Drawing{square}).(shapes.Shape)
	_, hasName := any(PointerDrawing{&square}).(Namer)
	fmt.Println("figure is", isShape, hasName)
	inFunction := local{pairHolder: pairHolder{pairImpl{}}}
	fmt.Println("local", inFunction.First(), "/", inFunction.Second())

	if s, ok := any(outerG{wrapG{sourceImpl{}}}).(Source[int]); ok {
		fmt.Println("outerG Source[int] true ", s.Next(), s.Name())
	} else {
		fmt.Println("outerG Source[int] false")
	}
	fmt.Println("outerG.Next()", outerG{wrapG{sourceImpl{}}}.Next(), "partialG.Next()", partialG{wrapG: wrapG{sourceImpl{}}}.Next(), partialG{}.Name())

	var e any = NV{Worker: impl{id: "e"}}
	n, ok := e.(Namer)
	fmt.Println("NV Namer", ok, func() string {
		if ok {
			return n.Name()
		}
		return ""
	}())
	_, ok = e.(interface{ Missing() })
	fmt.Println("NV Missing", ok)

	open, shown := ifacelib.NewCauses(errors.New("a cause"))
	fmt.Printf("%T %T %s\n", overOpen{open}, overOpenPointer{&open}, overShown{shown}.Error())
}
