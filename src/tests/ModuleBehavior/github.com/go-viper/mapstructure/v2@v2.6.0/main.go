package main

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/go-viper/mapstructure/v2"
)

type Common struct {
	Region string
	Tags   []string
}
type Config struct {
	Common  `mapstructure:",squash"`
	Host    string `mapstructure:"host_name"`
	Port    int
	Wait    time.Duration
	Limits  map[string]float64
	Nested  *struct{ Deep [2]int }
	Extra   map[string]any `mapstructure:",remain"`
	Ignored string         `mapstructure:"-"`
}

func main() {
	in := map[string]any{"host_name": "db", "port": "5432", "wait": "1m30s", "region": "eu", "tags": "a,b", "limits": map[string]any{"cpu": 2, "mem": "0.5"}, "nested": map[string]any{"deep": []int{3, 4}}, "other": true}
	var c Config
	var md mapstructure.Metadata
	d, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{Result: &c, WeaklyTypedInput: true, Metadata: &md,
		DecodeHook: mapstructure.ComposeDecodeHookFunc(mapstructure.StringToTimeDurationHookFunc(), mapstructure.StringToSliceHookFunc(","),
			func(from, to reflect.Type, data any) (any, error) {
				if from.Kind() == reflect.String && to.Kind() == reflect.String {
					return strings.ToUpper(data.(string)), nil
				}
				return data, nil
			})})
	fmt.Println(err)
	fmt.Println(d.Decode(in))
	fmt.Println(c.Host, c.Port, c.Wait, c.Region, c.Tags, c.Limits["cpu"]+c.Limits["mem"], *c.Nested, c.Extra, len(md.Keys) > 5)
	err = mapstructure.Decode(map[string]any{"port": "x", "host_name": 5}, &c)
	fmt.Println(err != nil, strings.Count(err.Error(), "expected type"))
	out := map[string]any{}
	fmt.Println(mapstructure.Decode(Common{"us", []string{"t"}}, &out), out)
}
