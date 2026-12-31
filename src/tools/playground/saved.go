// saved.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

//go:build linux

package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// record is what a program's prepare and run answered. Played back with its times it looks as it did live, and
// costs nothing. Go's playground does the same with its saved results.
type record struct {
	Prepare []event `json:"prepare"`
	Run     []event `json:"run"`
}

const maxSaved = 500 // on a host whose disk is memory this is about 10 MB, and 200 MB at worst

func (p program) key() string {
	id := fmt.Sprintf("%x", sha256.Sum256([]byte(p.source)))[:32]
	if p.twins {
		id += "-twins"
	}
	return id
}

func (s *server) saved(p program) (record, bool) {
	var r record
	data, err := os.ReadFile(filepath.Join(s.work, "saved", p.key()+".json"))
	return r, err == nil && json.Unmarshal(data, &r) == nil
}

func (s *server) save(p program, r record) {
	data, err := json.Marshal(r)
	if err != nil {
		return
	}
	dir := filepath.Join(s.work, "saved")
	path := filepath.Join(dir, p.key()+".json")
	if os.WriteFile(path+".new", data, 0o644) != nil || os.Rename(path+".new", path) != nil {
		return
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) <= maxSaved {
		return
	}
	age := func(e os.DirEntry) time.Time {
		if info, err := e.Info(); err == nil {
			return info.ModTime()
		}
		return time.Time{}
	}
	slices.SortFunc(entries, func(a, b os.DirEntry) int { return age(a).Compare(age(b)) })
	for _, e := range entries[:len(entries)-maxSaved] {
		os.Remove(filepath.Join(dir, e.Name()))
	}
}

// exampleFile is <image>/examples/<name>.json: all the page needs to show and play an example without this server.
// <name>-twins.json is the same example with async twins.
type exampleFile struct {
	Name   string `json:"name"`
	Title  string `json:"title"`
	Source string `json:"source"`
	record
}

var (
	titleLine = regexp.MustCompile(`^// Title: (.*)\n`)
	varies    = regexp.MustCompile(`(?m)^// Varies: .*\n`)   // an example whose output differs from run to run, in Go too
	chance    = regexp.MustCompile(`[0-9]+(\.[0-9]+)?|[* ]`) // what may differ in one that says so
)

// record runs every example and writes its record into the image. It fails if a program does not end by
// itself or if C# prints something else than Go.
func (s *server) record(folder string) error {
	files, err := filepath.Glob(filepath.Join(folder, "*.txt"))
	if err != nil || len(files) == 0 {
		return fmt.Errorf("no examples in %s", folder)
	}
	target := filepath.Join(s.image, "examples")
	if err := errors.Join(os.RemoveAll(target), os.MkdirAll(target, 0o755)); err != nil {
		return err
	}
	s.runTime = 30 * time.Second // the page's limit is for visitors; an example is run once
	type entry struct {
		Name  string `json:"name"`
		Title string `json:"title"`
	}
	var index []entry
	var failed error
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		title := titleLine.FindStringSubmatch(text)
		if title == nil {
			return fmt.Errorf("%s has no // Title: line", file)
		}
		text = text[len(title[0]):]
		mayDiffer := varies.MatchString(text)
		text = varies.ReplaceAllString(text, "")
		_, name, _ := strings.Cut(strings.TrimSuffix(filepath.Base(file), ".txt"), "-")
		complete := true
		for _, twins := range []bool{false, true} {
			recorded, err := s.recordOne(name, program{text, twins}, mayDiffer)
			if err != nil {
				failed, complete = errors.Join(failed, err), false
				continue
			}
			data, err = json.Marshal(exampleFile{name, title[1], text, recorded})
			if strings.Contains(string(data), s.work) { // the page is public, and this machine's folders are not
				return fmt.Errorf("the record of %s has a path of this machine in it", name)
			}
			if twins {
				name += "-twins"
			}
			if err = errors.Join(err, os.WriteFile(filepath.Join(target, name+".json"), data, 0o644)); err != nil {
				return err
			}
		}
		name = strings.TrimSuffix(name, "-twins")
		if !complete {
			continue
		}
		index = append(index, entry{name, title[1]})
	}
	list, err := json.Marshal(index)
	return errors.Join(failed, err, os.WriteFile(filepath.Join(target, "index.json"), list, 0o644))
}

func (s *server) recordOne(name string, p program, mayDiffer bool) (record, error) {
	if p.twins {
		name += " with twins"
	}
	out := &stream{}
	job := s.prepare(context.Background(), p, out.send)
	if job == nil {
		return record{}, fmt.Errorf("%s: %+v", name, out.sent[len(out.sent)-1])
	}
	defer s.done(job)
	prepared := len(out.sent)
	complete := s.runPrograms(context.Background(), job, "", out)
	run := out.sent[prepared:]
	goText, csText := outcome(run, "go"), outcome(run, "cs")
	if mayDiffer {
		goText, csText = chance.ReplaceAllString(goText, "0"), chance.ReplaceAllString(csText, "0")
	}
	fmt.Printf("%-22s same=%v complete=%v, %v\n", name, goText == csText, complete, ends(run))
	if !complete || goText != csText {
		return record{}, fmt.Errorf("%s: complete %v\nGo: %.600s\nC#: %.600s", name, complete, goText, csText)
	}
	return record{out.sent[:prepared], run}, nil
}

func outcome(run []event, side string) string {
	streams := map[string]string{}
	code := 0
	for _, e := range run {
		if e.Side == side {
			streams[e.Kind] += e.Text
			code += e.Code
		}
	}
	return fmt.Sprintf("%s\n--- stderr\n%s\n--- code %d", streams["stdout"], streams["stderr"], code)
}

func ends(run []event) (all []string) {
	for _, e := range run {
		if e.Type == "exit" {
			all = append(all, fmt.Sprintf("%s %d ms %d MB%s", e.Side, e.At, e.PeakMB, e.Note))
		}
	}
	return all
}
