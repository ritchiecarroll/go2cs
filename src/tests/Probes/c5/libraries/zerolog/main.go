package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/rs/zerolog/pkgerrors"
)

type User struct {
	Name string
	Age  int
}

func (u User) MarshalZerologObject(e *zerolog.Event) { e.Str("name", u.Name).Int("age", u.Age) }

type Users []User

func (us Users) MarshalZerologArray(a *zerolog.Array) {
	for _, u := range us {
		a.Object(u)
	}
}

type hook struct{}

func (hook) Run(e *zerolog.Event, l zerolog.Level, m string) {
	if l != zerolog.NoLevel {
		e.Str("severity", l.String())
	}
}

func main() {
	at := time.Date(2026, 12, 24, 13, 0, 0, 123456789, time.UTC)
	zerolog.TimestampFunc = func() time.Time { return at }
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	log.Logger = zerolog.New(os.Stdout).With().Timestamp().Logger()
	log.Print("hello world")
	log.Info().Str("Scale", "833 cents").Float64("Interval", 833.09).Msg("Fibonacci is everywhere")
	log.Error().Err(errors.New("seems we have an error here")).Send()
	zerolog.TimeFieldFormat = time.RFC3339Nano
	l := zerolog.New(os.Stdout).Level(zerolog.InfoLevel).Hook(hook{})
	l.Debug().Msg("hidden")
	l.Info().Bool("b", true).Ints("is", []int{1, 2}).Strs("s", []string{"a", "\"q\"\n\x01é"}).Dur("d", 1500*time.Millisecond).Time("t", at).IPAddr("ip", net.IPv4(1, 2, 3, 4)).Bytes("by", []byte("x")).Hex("h", []byte{1, 255}).RawJSON("raw", []byte(`{"a":1}`)).Any("any", map[string]any{"z": 1, "a": []int{1}}).Msgf("m %d", 5)
	l.Warn().Object("user", User{"John", 35}).Array("users", Users{{"a", 1}, {"b", 2}}).Dict("dict", zerolog.Dict().Str("bar", "baz").Int("n", 1)).EmbedObject(User{"emb", 9}).Msg("")
	l.Info().Float32("f32", 0.1).Float64("big", 1e21).Float64("small", 1e-7).Uint64("u", 1<<63).Interface("nil", nil).Stringer("st", at).Fields(map[string]any{"b": 2, "a": "x"}).Msg("nums")
	fmt.Println(l.GetLevel(), l.Info().Enabled(), l.Debug().Enabled())
	w := zerolog.ConsoleWriter{Out: os.Stdout, NoColor: true, TimeFormat: time.RFC3339}
	c := zerolog.New(w).With().Timestamp().Str("svc", "x y").Logger()
	c.Info().Str("k", "v").Int("n", 1).Msg("console")
	c.Error().Err(errors.New("e")).Msg("bad")
	w2 := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.Kitchen}
	w2.FormatLevel = func(i any) string { return strings.ToUpper(fmt.Sprintf("| %-6s|", i)) }
	cl := zerolog.New(w2).With().Timestamp().Logger()
	cl.Warn().Str("foo", "bar").Msg("colored")
	s := zerolog.New(os.Stdout).Sample(&zerolog.BasicSampler{N: 3})
	for i := range 7 {
		s.Info().Int("i", i).Msg("sampled")
	}
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack
	pl := zerolog.New(os.Stdout)
	pl.Error().Stack().Err(errors.New("plain")).Msg("no stack")
	ca := zerolog.New(os.Stdout).With().Caller().Logger()
	ca.Info().Func(func(e *zerolog.Event) { e.Str("f", "g") }).Discard().Msg("x")
	zerolog.CallerMarshalFunc = func(pc uintptr, file string, line int) string {
		return file[strings.LastIndex(file, "/")+1:] + ":" + fmt.Sprint(line)
	}
	ca.Info().Msg("caller")
	func() { defer func() { fmt.Println("panic:", recover()) }(); l.Panic().Msg("pp") }()
	lv, err := zerolog.ParseLevel("loud")
	fmt.Println(lv, err)
	mw := zerolog.MultiLevelWriter(os.Stdout, zerolog.ConsoleWriter{Out: os.Stdout, NoColor: true, PartsExclude: []string{"time"}})
	ml := zerolog.New(mw)
	ml.Info().Int("two", 2).Msg("both")
}
