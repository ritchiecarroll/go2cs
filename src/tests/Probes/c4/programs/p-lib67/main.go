package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"text/template"
	"time"
)

func main() {
	var _ io.Reader = &bytes.Buffer{}
	var _ fs.FileInfo
	var _ net.Conn
	var _ http.Handler
	_ = httptest.NewRecorder
	var _ url.URL
	var _ exec.Cmd
	var _ sync.Mutex
	var _ template.Template
	var _ time.Time
	sort.Ints(nil)
	fmt.Println(strings.ToUpper("ok"), errors.New("x"), context.Background())
}
