// The sample program for github.com/stretchr/testify v1.12.1: assertions that pass and fail on a T of its own, a diff, and a mock.
package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// recorder keeps what an assertion reports, without the trace, which holds the paths of this computer.
type recorder struct{ messages []string }

func (r *recorder) Errorf(format string, args ...any) {
	text := fmt.Sprintf(format, args...)
	r.messages = append(r.messages, strings.TrimSpace(text[strings.Index(text, "Error:"):]))
}

func (r *recorder) Logf(string, ...any) {}

func (r *recorder) FailNow() {}

type store struct{ mock.Mock }

func (s *store) Get(id int) (string, error) {
	args := s.Called(id)
	return args.String(0), args.Error(1)
}

func main() {
	r := &recorder{}
	fmt.Println(assert.Equal(r, []int{1, 2}, []int{1, 2}), assert.ElementsMatch(r, []string{"a", "b"}, []string{"b", "a"}))
	fmt.Println(assert.Equal(r, map[string]int{"a": 1}, map[string]int{"a": 2}), assert.ErrorContains(r, errors.New("no such file"), "such"))
	fmt.Println(assert.JSONEq(r, `{"x":[1,2]}`, `{ "x": [1, 2] }`), assert.YAMLEq(r, "a: [1, 2]", "a:\n- 1\n- 2"), assert.InDelta(r, 1.0, 1.01, 0.001))
	for _, m := range r.messages {
		fmt.Println(m)
	}

	s := &store{}
	s.On("Get", 7).Return("seven", nil).Once()
	s.On("Get", mock.AnythingOfType("int")).Return("", errors.New("unknown"))
	a, err1 := s.Get(7)
	_, err2 := s.Get(8)
	fmt.Println(a, err1, err2, s.AssertExpectations(r), len(s.Calls))
}
