package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

type Config struct {
	Port  int
	Name  string `mapstructure:"title"`
	Hobby []string
	Cloth struct{ Jacket, Trousers string } `mapstructure:"clothing"`
	Wait  time.Duration
}

func main() {
	v := viper.New()
	v.SetDefault("ContentDir", "content")
	v.SetDefault("Taxonomies", map[string]string{"tag": "tags", "category": "categories"})
	v.SetConfigType("yaml")
	err := v.ReadConfig(bytes.NewBuffer([]byte("Hacker: true\nname: steve\ntitle: T\nport: 8080\nwait: 90s\nhobbies: [a, b]\nhobby:\n- skateboarding\n- snowboarding\nclothing:\n  jacket: leather\n  trousers: denim\nage: 35\neyes : brown\nbeard: true\nnested:\n  a:\n    b: 5\n  list:\n  - x: 1\n  - x: 2\n")))
	fmt.Println(err, v.Get("name"), v.GetBool("hacker"), v.GetStringSlice("hobbies"), v.GetString("clothing.jacket"), v.GetInt("nested.a.b"), v.Get("nested.list.1.x"), v.GetString("contentdir"), v.GetStringMapString("taxonomies"))
	v.Set("verbose", true)
	v.RegisterAlias("loud", "Verbose")
	fmt.Println(v.GetBool("loud"), v.IsSet("nope"), v.InConfig("age"), v.GetDuration("wait"))
	os.Setenv("SPF_ID", "13")
	os.Setenv("SPF_NESTED_A_B", "77")
	v.SetEnvPrefix("spf")
	v.BindEnv("id")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	fmt.Println(v.Get("id"), v.GetInt("nested.a.b"))
	fs := pflag.NewFlagSet("t", pflag.ContinueOnError)
	fs.Int("port", 1234, "help")
	fs.StringSlice("tags", nil, "tags")
	fs.Parse([]string{"--port", "99", "--tags=a,b"})
	fmt.Println(v.BindPFlags(fs), v.GetInt("port"), v.GetStringSlice("tags"))
	var c Config
	fmt.Printf("%v %+v\n", v.Unmarshal(&c), c)
	keys := v.AllKeys()
	sort.Strings(keys)
	fmt.Println(keys)
	sub := v.Sub("clothing")
	fmt.Println(sub.GetString("trousers"), v.Sub("none") == nil)
	dir, _ := os.MkdirTemp("", "viper")
	defer os.RemoveAll(dir)
	w := viper.New()
	w.Set("a.b", 1)
	w.Set("list", []string{"x", "y"})
	w.Set("s", "text")
	for _, ext := range []string{"yaml", "json", "toml", "env"} {
		p := filepath.Join(dir, "config."+ext)
		if err := w.WriteConfigAs(p); err != nil {
			fmt.Println(ext, err)
			continue
		}
		b, _ := os.ReadFile(p)
		fmt.Printf("%s %q\n", ext, b)
		r := viper.New()
		r.SetConfigFile(p)
		fmt.Println(r.ReadInConfig(), r.Get("a.b"), r.GetStringSlice("list"), r.Get("s"))
	}
	n := viper.New()
	n.SetConfigName("missing")
	n.AddConfigPath(dir)
	err = n.ReadInConfig()
	var nf viper.ConfigFileNotFoundError
	fmt.Println(errors.As(err, &nf), strings.ReplaceAll(err.Error(), dir, "DIR"))
	n.SetConfigType("json")
	fmt.Println(n.ReadConfig(strings.NewReader("{bad")))
}
