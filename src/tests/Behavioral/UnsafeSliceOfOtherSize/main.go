package main

import (
	"fmt"
	"unicode"
	"unsafe"
)

// A slice read as a slice of elements of another size, `*(*[]byte)(unsafe.Pointer(&runes))`: the same array, and the
// same len and cap, which then count bytes. fzf keeps a line that is not ASCII this way: one []byte field holds the bytes
// of the line, or its runes, and is cut in place in both cases.

type Line struct {
	slice   []byte // or []rune
	inBytes bool
}

func lineOf(runes []rune) Line {
	return Line{slice: *(*[]byte)(unsafe.Pointer(&runes))}
}

func (l *Line) optionalRunes() []rune {
	if l.inBytes {
		return nil
	}
	return *(*[]rune)(unsafe.Pointer(&l.slice))
}

func (l *Line) Get(i int) rune {
	if runes := l.optionalRunes(); runes != nil {
		return runes[i]
	}
	return rune(l.slice[i])
}

func (l *Line) Length() int { return len(l.slice) }

func (l *Line) String() string {
	if runes := l.optionalRunes(); runes != nil {
		return string(runes)
	}
	return string(l.slice)
}

func (l *Line) TrimTrailingWhitespaces(least int) {
	end := len(l.slice)
	for end > 0 && unicode.IsSpace(l.Get(end-1)) {
		end--
	}
	l.slice = l.slice[0:max(end, least)]
}

func (l *Line) TrimSuffix(suffix []rune) {
	from := len(l.slice) - len(suffix)
	if from < 0 {
		return
	}
	for i, r := range suffix {
		if l.Get(from+i) != r {
			return
		}
	}
	l.slice = l.slice[0:from]
}

func (l *Line) SliceRight(last int) { l.slice = l.slice[:last] }

func (l *Line) Prepend(prefix string) {
	if runes := l.optionalRunes(); runes != nil {
		joined := append([]rune(prefix), runes...)
		l.slice = *(*[]byte)(unsafe.Pointer(&joined))
	} else {
		l.slice = append([]byte(prefix), l.slice...)
	}
}

type Runes []rune
type Bytes []byte
type pixel struct{ R, G, B, A uint8 }

func attempt(name string, f func()) {
	defer func() {
		if recover() != nil {
			fmt.Println(name, "panics")
		}
	}()
	f()
}

func main() {
	line := lineOf([]rune("한글 äöü €uro.txt  \t"))
	fmt.Println(line.Length(), line.String())
	line.TrimTrailingWhitespaces(0)
	fmt.Println(line.Length(), line.String())
	line.TrimSuffix([]rune(".txt"))
	line.TrimSuffix([]rune("nothing"))
	fmt.Println(line.Length(), line.String())
	line.SliceRight(5)
	fmt.Println(line.Length(), line.String(), line.Get(0), string(line.Get(4)))
	line.Prepend("→ ")
	fmt.Println(line.Length(), line.String())

	ascii := Line{slice: []byte("plain  "), inBytes: true}
	ascii.TrimTrailingWhitespaces(0)
	ascii.Prepend("> ")
	fmt.Println(ascii.Length(), ascii.String())

	// The bytes are the array's own.
	runes := append(make([]rune, 0, 8), 'ä', 'b', '€')
	bytes := *(*[]byte)(unsafe.Pointer(&runes))
	fmt.Println(len(bytes), cap(bytes), bytes, bytes[2:], bytes == nil)
	bytes[1] = 1
	fmt.Println(runes[0], (*(*[]byte)(unsafe.Pointer(&runes)))[1])
	bytes = append(bytes, 7)
	fmt.Println(len(bytes), cap(bytes), runes[1], unsafe.Pointer(&bytes[0]) == unsafe.Pointer(&runes[0]))
	cut := bytes[:2]
	back := *(*[]rune)(unsafe.Pointer(&cut))
	fmt.Println(len(back), cap(back), back)
	attempt("past the end", func() { fmt.Println(cut[2]) })

	// Copies, loops, and the ways a []byte is read.
	copied := make([]byte, 5)
	fmt.Println(copy(copied, bytes), copied, append([]byte(nil), bytes...), string(cut) == "\xe4\x01")
	sum := 0
	for i, b := range bytes {
		sum += i * int(b)
	}
	fmt.Println(sum, fmt.Sprintf("%x", bytes))
	copy(bytes, "ABC")
	fmt.Println(bytes, runes[0])
	clear(cut)
	fmt.Println(cut, runes[0])

	// Other elements, a defined slice, nil and empty.
	floats := []float64{1.5, 2}
	words := *(*[]uint32)(unsafe.Pointer(&floats))
	fmt.Println(words, *(*[]float64)(unsafe.Pointer(&words)))
	pixels := []pixel{{1, 2, 3, 4}, {5, 6, 7, 8}}
	fmt.Println(*(*[]byte)(unsafe.Pointer(&pixels)))
	named := Runes("xyz")
	bare := *(*Bytes)(unsafe.Pointer(&named))
	fmt.Println(bare, string(*(*Runes)(unsafe.Pointer(&bare))))
	var none []rune
	empty := []rune{}
	fmt.Println(*(*[]byte)(unsafe.Pointer(&none)) == nil, *(*[]byte)(unsafe.Pointer(&empty)) == nil)

	// A slice that does not start with its array, where the place is a whole element.
	tail := words[2:]
	fmt.Println(len(tail), *(*[]byte)(unsafe.Pointer(&tail)) == nil)
	abc := []rune("abcdefgh")
	middle := abc[1:2:3]
	letter := *(*[]byte)(unsafe.Pointer(&middle))
	letter[0]++
	fmt.Println(len(letter), cap(letter), letter[:2], string(abc))
}
