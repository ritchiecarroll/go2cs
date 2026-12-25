package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"time"
)

type Duration struct{ time.Duration }

func (d Duration) MarshalJSON() ([]byte, error) { return json.Marshal(d.String()) }
func (d *Duration) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	v, err := time.ParseDuration(s)
	d.Duration = v
	return err
}

type Level uint8

const (
	Debug Level = iota + 1
	Info
	Warn
)

var names = map[Level]string{Debug: "debug", Info: "info", Warn: "warn"}

func (l Level) MarshalText() ([]byte, error) { return []byte(names[l]), nil }
func (l *Level) UnmarshalText(b []byte) error {
	for k, v := range names {
		if v == string(b) {
			*l = k
			return nil
		}
	}
	return fmt.Errorf("bad level %q", b)
}

type Common struct {
	Name string   `json:"name" env:"NAME"`
	Tags []string `json:"tags,omitempty"`
}

type Server struct {
	Common
	Port    int           `json:"port" env:"PORT"`
	Timeout Duration      `json:"timeout"`
	Limits  map[Level]int `json:"limits"`
	TLS     *struct {
		Cert string `json:"cert"`
	} `json:"tls,omitempty"`
	Extra json.RawMessage `json:"extra"`
}

func overlay(v any, env map[string]string) (set []string) {
	defer func() { fmt.Println("set", set) }()
	var walk func(rv reflect.Value)
	walk = func(rv reflect.Value) {
		for i := 0; i < rv.NumField(); i++ {
			f, sf := rv.Field(i), rv.Type().Field(i)
			if sf.Anonymous {
				walk(f)
				continue
			}
			s, ok := env[sf.Tag.Get("env")]
			if !ok {
				continue
			}
			switch f.Kind() {
			case reflect.String:
				f.SetString(s)
			case reflect.Int:
				var n int64
				fmt.Sscan(s, &n)
				f.SetInt(n)
			}
			set = append(set, sf.Name)
		}
	}
	walk(reflect.ValueOf(v).Elem())
	return set
}

func load(path string) (srv *Server, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = cerr
		}
		fmt.Println("loaded", srv != nil, err)
	}()
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	srv = new(Server)
	if err := dec.Decode(srv); err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return srv, nil
}

func main() {
	fs := flag.NewFlagSet("cfg", flag.ContinueOnError)
	fs.SetOutput(os.Stdout)
	verbose := fs.Bool("v", false, "print more")
	var lv Level = Info
	fs.TextVar(&lv, "level", Info, "log `level`")
	fmt.Println(fs.Parse([]string{"-v", "-level=warn", "rest"}), *verbose, names[lv], fs.Args())
	fs.PrintDefaults()
	dir, err := os.MkdirTemp("", "cfg")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	good := filepath.Join(dir, "good.json")
	os.WriteFile(good, []byte(`{"name":"web","port":80,"timeout":"1m30s","limits":{"warn":3,"debug":9},"tls":{"cert":"c.pem"},"extra":{"a":[1,2]}}`), 0o644)
	bad := filepath.Join(dir, "bad.json")
	os.WriteFile(bad, []byte(`{"name":"web","prot":80}`), 0o644)
	s, err := load(good)
	fmt.Println(s.Name, s.Port, s.Timeout, s.Limits[Warn], s.TLS.Cert, string(s.Extra), err)
	overlay(s, map[string]string{"NAME": "api", "PORT": "8080"})
	s.Tags = regexp.MustCompile(`[,;]\s*`).Split("a, b;c", -1)
	out, err := json.MarshalIndent(s, "", "  ")
	fmt.Println(string(out), err)
	_, err = load(bad)
	fmt.Println(err)
	_, err = load(filepath.Join(dir, "none"))
	fmt.Println(os.IsNotExist(err), strings.Contains(err.Error(), "none"))
}
