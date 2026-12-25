package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/rs/zerolog"
)

type user struct {
	Name string
	Age  int
}

func (u *user) MarshalZerologObject(e *zerolog.Event) { e.Str("name", u.Name).Int("age", u.Age) }

type coded struct{ code int }

func (c *coded) Error() string { return fmt.Sprint("code ", c.code) }

func main() {
	zerolog.TimeFieldFormat = time.RFC3339
	log := zerolog.New(os.Stdout).With().Str("app", "z").Logger()
	log.Info().Int("n", 1).Msg("hello")
	log.Error().Err(errors.New("boom")).Msg("failed")
	log.Error().Err(nil).Msg("nil error")
	var none *coded
	log.Error().Err(none).Msg("typed nil")
	log.Error().Err(&coded{4}).AnErr("other", errors.Join(errors.New("a"), errors.New("b"))).Msg("typed")
	log.Error().Errs("errs", []error{errors.New("x"), nil, none, &coded{5}}).Msg("many")
	log.Warn().Object("user", &user{"ann", 30}).EmbedObject(&user{"bob", 2}).Msg("objects")
	log.Info().Interface("any", map[string]int{"a": 1}).Interface("nil", nil).IPAddr("ip", net.IPv4(1, 2, 3, 4)).Msg("any")
	log.Info().Array("arr", zerolog.Arr().Str("s").Int(3).Err(errors.New("in arr")).Err(none).Object(&user{"c", 1})).Msg("array")
	log.Info().Dict("d", zerolog.Dict().Str("k", "v").Err(errors.New("in dict"))).Fields(map[string]any{"e": errors.New("field"), "n": none}).Msg("dict")
	ctx := log.With().Err(errors.New("ctx")).Logger()
	ctx.Info().Stringer("st", net.IPv4(1, 1, 1, 1)).Dur("d", time.Second).Msg("with")
	w := zerolog.ConsoleWriter{Out: os.Stdout, NoColor: true, PartsExclude: []string{"time"}}
	cl := zerolog.New(w).Level(zerolog.WarnLevel)
	cl.Info().Msg("hidden")
	cl.Error().Err(errors.New("console")).Str("k", "v w").Msg("shown")
	start := time.Now()
	quiet := zerolog.New(nil2{})
	e := errors.New("loop")
	for range 200000 {
		quiet.Error().Err(e).Msg("x")
	}
	fmt.Fprintln(os.Stderr, "200000 errors:", time.Since(start))
}

type nil2 struct{}

func (nil2) Write(p []byte) (int, error) { return len(p), nil }
