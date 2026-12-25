package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type T struct{ name string }

var trace = regexp.MustCompile(`(?s)\s*Error Trace:.*?\n(\s*Error:)`)

func (t *T) Errorf(format string, args ...any) {
	s := trace.ReplaceAllString(fmt.Sprintf(format, args...), "\n$1")
	if i := strings.Index(s, "Panic stack:"); i >= 0 {
		s = s[:i]
	}
	fmt.Println("FAIL", t.name, strings.ReplaceAll(s, "\t", "  "))
}
func (t *T) FailNow() { panic("FailNow " + t.name) }
func (t *T) Logf(format string, args ...any) {
	fmt.Printf("log "+strings.Split(format, "\n")[0]+"\n", len(args))
}
func (t *T) Helper() {}

type Object struct {
	Value string
	N     int
	in    []int
}

type MyMockedObject struct{ mock.Mock }

func (m *MyMockedObject) DoSomething(number int) (bool, error) {
	args := m.Called(number)
	return args.Bool(0), args.Error(1)
}

func main() {
	t := &T{"equal"}
	fmt.Println(assert.Equal(t, 123, 123, "they should be equal"), assert.NotEqual(t, 123, 456), assert.Nil(t, nil))
	assert.Equal(t, 123, 124, "message %d", 7)
	assert.Equal(t, Object{"a", 1, []int{1, 2}}, Object{"b", 1, []int{1, 3}})
	assert.Equal(t, "one\ntwo\nthree", "one\n2\nthree")
	assert.Equal(t, int64(1), 1)
	assert.EqualValues(t, int64(1), 1)
	assert.Nil(t, &Object{})
	assert.Contains(t, []string{"a"}, "b")
	assert.Contains(t, map[string]int{"k": 1}, "k")
	assert.ElementsMatch(t, []int{1, 2, 2}, []int{2, 1, 3})
	assert.Len(t, "abc", 2)
	assert.InDelta(t, 1.0, 1.2, 0.1)
	assert.JSONEq(t, `{"a":1,"b":[1]}`, `{"b":[1],"a":1}`)
	assert.JSONEq(t, `{"a":1}`, `{"a":2}`)
	base := errors.New("base")
	assert.ErrorIs(t, fmt.Errorf("w: %w", base), base)
	assert.ErrorIs(t, errors.New("other"), base)
	assert.EqualError(t, base, "bass")
	assert.Panics(t, func() { panic("x") })
	assert.Panics(t, func() {})
	assert.PanicsWithValue(t, "a", func() { panic("b") })
	assert.Regexp(t, "^a+$", "aab")
	assert.WithinDuration(t, time.Unix(0, 0).UTC(), time.Unix(10, 0).UTC(), time.Second)
	assert.Greater(t, 1, 2)
	assert.Subset(t, []int{1, 2}, []int{2, 3})
	assert.Implements(t, (*error)(nil), Object{})
	assert.IsType(t, Object{}, &Object{})
	assert.Zero(t, Object{N: 1})
	assert.Eventually(t, func() bool { return true }, time.Second, time.Millisecond)
	fmt.Println(assert.ObjectsAreEqual([]byte("a"), []byte("a")))
	func() {
		defer func() { fmt.Println("recovered", recover()) }()
		require.NoError(&T{"require"}, base)
	}()
	m := new(MyMockedObject)
	m.On("DoSomething", 123).Return(true, nil).Once()
	m.On("DoSomething", mock.MatchedBy(func(n int) bool { return n < 0 })).Return(false, base)
	fmt.Println(m.DoSomething(123))
	fmt.Println(m.DoSomething(-1))
	fmt.Println(m.AssertExpectations(&T{"mock"}), m.AssertNumberOfCalls(&T{"calls"}, "DoSomething", 3), m.AssertCalled(&T{"called"}, "DoSomething", 123))
	func() {
		defer func() {
			fmt.Println("panicked:", strings.Contains(fmt.Sprint(recover()), "mock: The method has been called over 1 times"))
		}()
		m.DoSomething(123)
	}()
	require.New(t).True(true)
	assert.New(t).False(true, "why")
}
