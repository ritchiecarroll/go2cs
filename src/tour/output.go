package main

import (
	"io"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

// The Tour of Go tags every write it renders with the stream that produced it and
// colors the result: standard error is red, and the Tour's own notices (a program
// exit, a kill, a timeout) are muted. Tour of go2cs reproduces that tagging so the
// .NET pane reads exactly like the Go pane beside it.
const (
	outputStdout = "stdout"
	outputStderr = "stderr"
	outputSystem = "system"
)

// outputSegment is one run of stage output, tagged with its stream.
type outputSegment struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// outputStream collects a command's streams in the order they arrive, merging
// consecutive writes from the same stream so the transcript stays as close to
// what a terminal would have shown as separate pipes allow.
type outputStream struct {
	mu       sync.Mutex
	segments []outputSegment
	// live, when set, is handed each piece as it arrives. A write can end inside a character; its first bytes then
	// wait in split for the rest, because JSON cannot carry half a character.
	live  func(outputSegment)
	split map[string]string
}

func (s *outputStream) writer(kind string) io.Writer {
	return streamWriter{stream: s, kind: kind}
}

func (s *outputStream) collect() []outputSegment {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]outputSegment(nil), s.segments...)
}

func (s *outputStream) append(kind, text string) {
	if text == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.live != nil {
		whole, rest := splitCharacter(s.split[kind] + text)
		if s.split == nil {
			s.split = make(map[string]string)
		}
		s.split[kind] = rest
		if whole != "" {
			s.live(outputSegment{Kind: kind, Text: whole})
		}
	}
	if last := len(s.segments) - 1; last >= 0 && s.segments[last].Kind == kind {
		s.segments[last].Text += text
		return
	}
	s.segments = append(s.segments, outputSegment{Kind: kind, Text: text})
}

// liveDelay is how long a program's output waits for more of it, once some has just been sent. A program that prints
// without end writes thousands of times a second, and the page could not keep up with a message for each.
const liveDelay = 50 * time.Millisecond

// liveOutput sends the first piece of a program's output at once, and what follows closely in one message.
type liveOutput struct {
	mu      sync.Mutex
	send    func(outputSegment)
	waiting []outputSegment
	timer   *time.Timer
	ended   bool
}

func (o *liveOutput) add(piece outputSegment) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if last := len(o.waiting) - 1; last >= 0 && o.waiting[last].Kind == piece.Kind {
		o.waiting[last].Text += piece.Text
	} else {
		o.waiting = append(o.waiting, piece)
	}
	if o.timer == nil {
		o.flush()
		o.timer = time.AfterFunc(liveDelay, o.next)
	}
}

// next sends what came during the delay. With nothing to send, the next piece goes at once again.
func (o *liveOutput) next() {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.ended || len(o.waiting) == 0 {
		o.timer = nil
		return
	}
	o.flush()
	o.timer.Reset(liveDelay)
}

func (o *liveOutput) flush() {
	for _, piece := range o.waiting {
		o.send(piece)
	}
	o.waiting = nil
}

// end sends the rest. Nothing is sent after it returns.
func (o *liveOutput) end() {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.flush()
	o.ended = true
}

// endLive hands on the bytes that never became a character. The command has ended.
func (s *outputStream) endLive() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, kind := range []string{outputStdout, outputStderr} {
		if rest := s.split[kind]; rest != "" {
			s.live(outputSegment{Kind: kind, Text: rest})
		}
	}
	s.split = nil
}

// splitCharacter separates a character whose last bytes are missing from the text before it.
func splitCharacter(text string) (whole, rest string) {
	for back := 1; back < utf8.UTFMax && back <= len(text); back++ {
		if at := len(text) - back; utf8.RuneStart(text[at]) {
			if !utf8.FullRuneInString(text[at:]) {
				return text[:at], text[at:]
			}
			break
		}
	}
	return text, ""
}

type streamWriter struct {
	stream *outputStream
	kind   string
}

func (w streamWriter) Write(p []byte) (int, error) {
	w.stream.append(w.kind, string(p))
	return len(p), nil
}

// appendSystemSegment follows a stage's own output with one of the host's
// notices, spaced exactly as the Tour spaces its own: a single newline, and no
// trimming of what came before. So the blank line ahead of the notice appears
// precisely when the program's last line ended with one -- a program whose
// output stops mid-line keeps the notice on the very next line.
func appendSystemSegment(segments []outputSegment, line string) []outputSegment {
	if len(segments) == 0 {
		return []outputSegment{{Kind: outputSystem, Text: line}}
	}
	return append(segments, outputSegment{Kind: outputSystem, Text: "\n" + line})
}

// trimSegments trims the transcript exactly as strings.TrimSpace trims the joined
// text, so a tagged transcript and a plain one still read identically.
func trimSegments(segments []outputSegment) []outputSegment {
	for len(segments) > 0 {
		segments[0].Text = strings.TrimLeftFunc(segments[0].Text, unicode.IsSpace)
		if segments[0].Text != "" {
			break
		}
		segments = segments[1:]
	}
	for len(segments) > 0 {
		last := len(segments) - 1
		segments[last].Text = strings.TrimRightFunc(segments[last].Text, unicode.IsSpace)
		if segments[last].Text != "" {
			break
		}
		segments = segments[:last]
	}
	return segments
}

func joinSegments(segments []outputSegment) string {
	var text strings.Builder
	for _, segment := range segments {
		text.WriteString(segment.Text)
	}
	return text.String()
}
