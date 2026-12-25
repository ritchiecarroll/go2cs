package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image/png"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/hotp"
	"github.com/pquerna/otp/totp"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	psnet "github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
	"github.com/skip2/go-qrcode"
	"gopkg.in/ini.v1"
)

func main() {
	q, err := qrcode.New("https://example.org/é?x=1", qrcode.Medium)
	fmt.Println(err, q.VersionNumber)
	fmt.Print(q.ToSmallString(false))
	for _, l := range []qrcode.RecoveryLevel{qrcode.Low, qrcode.High, qrcode.Highest} {
		b, err := qrcode.Encode(strings.Repeat("Hello 123 ", 20), l, 256)
		im, err2 := png.Decode(bytes.NewReader(b))
		h := sha256.New()
		for y := range 256 {
			for x := range 256 {
				r, _, _, _ := im.At(x, y).RGBA()
				h.Write([]byte{byte(r)})
			}
		}
		fmt.Printf("%v %v %v %x\n", err, err2, im.Bounds(), h.Sum(nil)[:8])
	}
	_, err = qrcode.New(strings.Repeat("x", 5000), qrcode.Highest)
	fmt.Println(err)

	key, err := otp.NewKeyFromURL("otpauth://totp/Ex:a@b.c?secret=JBSWY3DPEHPK3PXP&issuer=Ex&algorithm=SHA1&digits=6&period=30")
	fmt.Println(key.Issuer(), key.AccountName(), key.Secret(), key.Period(), key.Digits(), err)
	at := time.Unix(1700000000, 0)
	code, err := totp.GenerateCode(key.Secret(), at)
	fmt.Println(code, err)
	ok, err := totp.ValidateCustom(code, key.Secret(), at.Add(25*time.Second), totp.ValidateOpts{Period: 30, Skew: 1, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1})
	fmt.Println(ok, err)
	for c := range uint64(3) {
		s, _ := hotp.GenerateCodeCustom("GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", c, hotp.ValidateOpts{Digits: otp.DigitsEight, Algorithm: otp.AlgorithmSHA256})
		fmt.Print(s, " ")
	}
	_, err = totp.GenerateCode("not base32!", at)
	fmt.Println(err)
	g, err := totp.Generate(totp.GenerateOpts{Issuer: "I s", AccountName: "me", Secret: []byte("12345678901234567890")})
	fmt.Println(g, err)
	im, err := g.Image(200, 200)
	fmt.Println(im.Bounds(), err)

	n, err := cpu.Counts(true)
	fmt.Println(n == runtime.NumCPU(), err)
	t, err := cpu.Times(false)
	fmt.Println(len(t), t[0].CPU, t[0].User > 0, err)
	vm, err := mem.VirtualMemory()
	fmt.Println(vm.Total > 1<<30, vm.Available <= vm.Total, err)
	p, err := process.NewProcess(int32(os.Getpid()))
	name, err2 := p.Name()
	mi, err3 := p.MemoryInfo()
	pp, _ := p.Ppid()
	fmt.Println(err, name != "", err2, mi.RSS > 0, err3, int(pp) == os.Getppid())
	pids, err := process.Pids()
	fmt.Println(len(pids) > 1, err)
	du, err := disk.Usage("/")
	fmt.Println(du.Path, du.Total > 0, err)
	hi, err := host.Info()
	fmt.Println(hi.OS, hi.KernelArch, hi.Uptime > 0, err)
	la, err := load.Avg()
	fmt.Println(la.Load1 >= 0, err)
	io, err := psnet.IOCounters(false)
	fmt.Println(len(io), io[0].Name, err)
	ifs, err := psnet.Interfaces()
	fmt.Println(len(ifs) > 0, err)

	f, err := ini.Load([]byte("; top\napp_mode = dev\n[paths]\ndata = /home\n; port\n[server]\nprotocol = http\nhttp_port = 9999\nenforce = true\nurl = %(protocol)s://x:%(http_port)s\nlist = 1, 2,3\n[server.child]\nd = 1h30m\nmulti = \"\"\"a\nb\"\"\""))
	fmt.Println(err, f.Section("").Key("app_mode"), f.Section("server").Key("url"), f.Section("server").Key("http_port").MustInt(1), f.Section("server").Key("protocol").In("x", []string{"http", "https"}), f.Section("server").Key("list").Ints(","), f.Section("server.child").Key("d").MustDuration(), f.Section("server.child").Key("http_port"))
	type S struct {
		Protocol string
		Port     int  `ini:"http_port"`
		Enforce  bool `ini:"enforce"`
		List     []int
		Child    struct{ D time.Duration } `ini:"server.child"`
	}
	var s S
	fmt.Println(f.Section("server").MapTo(&s), s, f.SectionStrings())
	f.Section("new").NewKey("k", "v;w")
	f.Section("paths").Key("data").Comment = "# where"
	var b bytes.Buffer
	f.WriteTo(&b)
	fmt.Println(b.String())
	e := ini.Empty()
	fmt.Println(ini.ReflectFrom(e, &s))
	b.Reset()
	e.WriteToIndent(&b, "  ")
	fmt.Println(b.String())
	_, err = ini.Load([]byte("[unclosed"))
	fmt.Println(err)
}
