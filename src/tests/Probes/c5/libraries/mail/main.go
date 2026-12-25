package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/emersion/go-message/mail"
	"github.com/emersion/go-sasl"
	"github.com/emersion/go-smtp"
	"github.com/jhillyerd/enmime"
	"github.com/jordan-wright/email"
	simple "github.com/xhit/go-simple-mail/v2"
	"gopkg.in/gomail.v2"
)

type backend struct{ got chan string }

func (b *backend) NewSession(*smtp.Conn) (smtp.Session, error) { return &session{b: b}, nil }

type session struct {
	b      *backend
	from   string
	to     []string
	authed bool
}

func (s *session) AuthMechanisms() []string { return []string{sasl.Plain} }
func (s *session) Auth(string) (sasl.Server, error) {
	return sasl.NewPlainServer(func(id, u, p string) error {
		if u != "u" || p != "p" {
			return errors.New("bad login")
		}
		s.authed = true
		return nil
	}), nil
}
func (s *session) Mail(from string, o *smtp.MailOptions) error { s.from = from; return nil }
func (s *session) Rcpt(to string, o *smtp.RcptOptions) error {
	if strings.HasPrefix(to, "nobody") {
		return &smtp.SMTPError{Code: 550, EnhancedCode: smtp.EnhancedCode{5, 1, 1}, Message: "no such user"}
	}
	s.to = append(s.to, to)
	return nil
}
func (s *session) Data(r io.Reader) error {
	b, err := io.ReadAll(r)
	s.b.got <- fmt.Sprint(s.from, s.to, s.authed, "\n", string(b))
	return err
}
func (s *session) Reset()        { s.from, s.to = "", nil }
func (s *session) Logout() error { return nil }

var boundary = regexp.MustCompile(`[0-9a-f]{60}`)

func clean(s string) string {
	return boundary.ReplaceAllString(strings.ReplaceAll(s, "\r\n", "\n"), "BOUNDARY")
}

func dump(raw string) {
	mr, err := mail.CreateReader(strings.NewReader(raw))
	if err != nil {
		fmt.Println("reader", err)
		return
	}
	sub, err := mr.Header.Subject()
	from, err2 := mr.Header.AddressList("From")
	fmt.Println(sub, err, from, err2)
	for {
		p, err := mr.NextPart()
		if err != nil {
			fmt.Println(err)
			return
		}
		b, _ := io.ReadAll(p.Body)
		switch h := p.Header.(type) {
		case *mail.InlineHeader:
			t, _, _ := h.ContentType()
			fmt.Printf("inline %s %q\n", t, b)
		case *mail.AttachmentHeader:
			n, err := h.Filename()
			fmt.Printf("attachment %s %v %q\n", n, err, b)
		}
	}
}

func main() {
	be := &backend{make(chan string, 10)}
	srv := smtp.NewServer(be)
	srv.Domain, srv.AllowInsecureAuth, srv.ReadTimeout = "localhost", true, 5*time.Second
	l, err := net.Listen("tcp", "127.0.0.1:0")
	fmt.Println(err)
	go srv.Serve(l)
	port := l.Addr().(*net.TCPAddr).Port

	m := gomail.NewMessage()
	m.SetAddressHeader("From", "a@x.org", "Ünal")
	m.SetHeader("To", "b@x.org", "c@x.org")
	m.SetHeader("Subject", "Grüße, how are you doing today in this rather long subject line that must be folded")
	m.SetDateHeader("Date", time.Unix(0, 0).UTC())
	m.SetBody("text/plain", "Hëllo = there\n.dot line\n"+strings.Repeat("long ", 30))
	m.AddAlternative("text/html", "<b>Hi</b>")
	m.Attach("notes.txt", gomail.SetCopyFunc(func(w io.Writer) error { _, err := io.WriteString(w, "data\x00\xff"); return err }))
	fmt.Println(gomail.NewDialer("localhost", port, "u", "p").DialAndSend(m))
	raw := <-be.got
	head, body, _ := strings.Cut(raw, "\n")
	fmt.Println(head)
	top, rest, _ := strings.Cut(clean(body), "\n\n")
	lines := strings.Split(strings.ReplaceAll(top, "\n ", " "), "\n")
	sort.Strings(lines)
	fmt.Println(strings.Join(lines, "\n") + "\n\n" + rest)
	dump(body)
	m.SetHeader("To", "nobody@x.org")
	fmt.Println(gomail.NewDialer("localhost", port, "u", "p").DialAndSend(m))
	fmt.Println(gomail.NewDialer("localhost", port, "u", "wrong").DialAndSend(m))
	env, err := enmime.ReadEnvelope(strings.NewReader(body))
	fmt.Println(err, env.GetHeader("Subject"), len(env.Text), env.HTML, len(env.Attachments), env.Attachments[0].FileName, env.Errors)

	var buf bytes.Buffer
	var h mail.Header
	h.SetDate(time.Unix(0, 0).UTC())
	h.SetSubject("日本語 subject")
	h.SetAddressList("From", []*mail.Address{{Name: "Mé", Address: "m@x.org"}})
	mw, err := mail.CreateWriter(&buf, h)
	tw, _ := mw.CreateInline()
	var th mail.InlineHeader
	th.SetContentType("text/plain", map[string]string{"charset": "utf-8"})
	w, _ := tw.CreatePart(th)
	io.WriteString(w, "body ünicode")
	w.Close()
	tw.Close()
	var ah mail.AttachmentHeader
	ah.SetFilename("fïle.bin")
	w, _ = mw.CreateAttachment(ah)
	w.Write([]byte{1, 2, 3})
	w.Close()
	fmt.Println(mw.Close(), err)
	fmt.Println(clean(buf.String()))
	dump(buf.String())
	c, err := smtp.Dial(l.Addr().String())
	fmt.Println(err, c.Auth(sasl.NewPlainClient("", "u", "p")), c.SendMail("z@x.org", []string{"q@x.org"}, &buf), c.Quit())
	fmt.Println(strings.SplitN(<-be.got, "\n", 2)[0])

	e := email.NewEmail()
	e.From, e.To, e.Subject, e.Text, e.HTML = "J <j@x.org>", []string{"t@x.org"}, "Séb", []byte("t"), []byte("<i>h</i>")
	e.Attach(strings.NewReader("att"), "a.txt", "text/plain")
	b, err := e.Bytes()
	e2, err2 := email.NewEmailFromReader(bytes.NewReader(b))
	fmt.Println(err, err2, e2.Subject, e2.From, string(e2.Text), string(e2.HTML), len(e2.Attachments), string(e2.Attachments[0].Content))
	s := mailx(port)
	fmt.Println(s)
	fmt.Println(strings.SplitN(<-be.got, "\n", 2)[0], srv.Close())
}

func mailx(port int) error {
	s := simplemail(port)
	c, err := s.Connect()
	if err != nil {
		return err
	}
	msg := simple.NewMSG()
	msg.SetFrom("S <s@x.org>").AddTo("t@x.org").AddCc("cc@x.org").SetSubject("simple").SetBody(simple.TextPlain, "body")
	return msg.Send(c)
}

func simplemail(port int) *simple.SMTPServer {
	s := simple.NewSMTPClient()
	s.Host, s.Port, s.Username, s.Password, s.Encryption = "localhost", port, "u", "p", simple.EncryptionNone
	return s
}
