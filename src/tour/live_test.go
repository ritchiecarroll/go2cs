package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// liveLine is one line of /api/execute's answer: a piece of output, or how the run ended.
type liveLine struct {
	Kind  string
	Text  string
	Stage *stageResult
}

// startPausedProgram builds a lesson, runs it through /api/execute, and reads the first line its program wrote. The
// program then waits, and lines reads what the answer holds after that.
func startPausedProgram(t *testing.T, ctx context.Context, stub *toolchainStub, s *server) (lines *json.Decoder) {
	t.Helper()
	stub.pause(t)
	id := convertForPage(t, s)
	if err := awaitResult(t, buildInBackground(s.pipeline, id)); err != nil {
		t.Fatal(err)
	}

	host := httptest.NewServer(http.HandlerFunc(s.handleExecute))
	t.Cleanup(host.Close)
	request, err := http.NewRequestWithContext(ctx, "POST", host.URL, strings.NewReader(`{"conversionId":"`+id+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { response.Body.Close() })
	if kind := response.Header.Get("Content-Type"); response.StatusCode != http.StatusOK || kind != "application/x-ndjson" {
		t.Fatalf("answer = %d, %q", response.StatusCode, kind)
	}

	lines = json.NewDecoder(response.Body)
	text := ""
	for !strings.HasSuffix(text, "\n") {
		var line liveLine
		if err := lines.Decode(&line); err != nil {
			t.Fatal(err)
		}
		if line.Kind != outputStdout {
			t.Fatalf("line = %+v, want standard output", line)
		}
		text += line.Text
	}
	if text != "before the pause 世\n" {
		t.Fatalf("first line = %q, want it whole, with its character", text)
	}
	if stub.count("program-end") != 0 {
		t.Fatal("the program had ended before its first line arrived")
	}
	return lines
}

// readLive reads an answer to its end.
func readLive(t *testing.T, lines *json.Decoder) (pieces []outputSegment, end stageResult) {
	t.Helper()
	for {
		var line liveLine
		if err := lines.Decode(&line); err == io.EOF {
			return pieces, end
		} else if err != nil {
			t.Fatal(err)
		}
		if line.Stage != nil {
			end = *line.Stage
		} else {
			pieces = append(pieces, outputSegment{Kind: line.Kind, Text: line.Text})
		}
	}
}

func liveContext(t *testing.T) (context.Context, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	return ctx, cancel
}

// What a program writes arrives while it still runs, and the rest and how it ended arrive when it ends.
func TestExecuteSendsOutputWhileTheProgramRuns(t *testing.T) {
	stub := stubToolchain(t)
	s := newStubbedServer(t, pipelineOptions{noWarmup: true})
	ctx, _ := liveContext(t)
	lines := startPausedProgram(t, ctx, stub, s)

	stub.resume(t)
	pieces, end := readLive(t, lines)
	if text := joinSegments(pieces); !strings.Contains(text, "after the pause\n") || !strings.HasSuffix(text, "\nProgram exited.") {
		t.Errorf("the rest = %q", text)
	}
	if last := pieces[len(pieces)-1]; last.Kind != outputSystem {
		t.Errorf("last piece = %+v, want the exit notice", last)
	}
	if end.ID != "run" || end.Status != "passed" || end.DurationMS == 0 || end.Output != "" || end.Segments != nil {
		t.Errorf("end = %+v, want a passed run without the output again", end)
	}
}

// Kill closes the request. That ends the program at once, and makes room for the next run.
func TestClosingTheRequestKillsTheProgram(t *testing.T) {
	stub := stubToolchain(t)
	s := newStubbedServer(t, pipelineOptions{noWarmup: true})
	ctx, kill := liveContext(t)
	startPausedProgram(t, ctx, stub, s)

	kill()
	deadline := time.Now().Add(5 * time.Second)
	for len(s.pipeline.slots) > 0 {
		if time.Now().After(deadline) {
			t.Fatal("the program still runs, five seconds after Kill")
		}
		time.Sleep(10 * time.Millisecond)
	}
	stub.resume(t)
	time.Sleep(100 * time.Millisecond)
	if stub.count("program-end") != 0 {
		t.Fatal("the program went on after Kill")
	}
}

// A program that runs into the time limit keeps what it wrote.
func TestTimeLimitKeepsWhatWasWritten(t *testing.T) {
	stub := stubToolchain(t)
	s := newStubbedServer(t, pipelineOptions{noWarmup: true})
	s.pipeline.programTimeout = 2 * time.Second
	ctx, _ := liveContext(t)
	lines := startPausedProgram(t, ctx, stub, s)

	pieces, end := readLive(t, lines)
	if text := joinSegments(pieces); text != "\nProgram exited: process took too long." {
		t.Errorf("after the first line = %q, want only the notice", text)
	}
	if end.Status != "failed" || !end.TimedOut {
		t.Errorf("end = %+v, want a run that timed out", end)
	}
}

// A program that prints without end must not send a message for every line. The first goes at once, those that follow
// closely go together, and the text and its order stay as they were.
func TestLiveOutputMergesWhatComesClosely(t *testing.T) {
	var mu sync.Mutex
	var sent []outputSegment
	output := &liveOutput{send: func(piece outputSegment) {
		mu.Lock()
		defer mu.Unlock()
		sent = append(sent, piece)
	}}
	count := func() int {
		mu.Lock()
		defer mu.Unlock()
		return len(sent)
	}

	want := "first\n"
	output.add(outputSegment{Kind: outputStdout, Text: want})
	if count() != 1 {
		t.Fatal("the first piece waited")
	}
	for range 1000 {
		want += "more\n"
		output.add(outputSegment{Kind: outputStdout, Text: "more\n"})
	}
	for deadline := time.Now().Add(5 * time.Second); count() < 2 && time.Now().Before(deadline); {
		time.Sleep(5 * time.Millisecond)
	}
	if count() < 2 {
		t.Fatal("what came during the delay is not sent after it")
	}
	output.add(outputSegment{Kind: outputStderr, Text: "problem\n"})
	output.add(outputSegment{Kind: outputStdout, Text: "last\n"})
	output.end()
	if text := joinSegments(sent); text != want+"problem\nlast\n" || len(sent) > 100 {
		t.Fatalf("%d messages with %d characters, want few and the %d characters that were written", len(sent), len(text), len(want)+13)
	}
	if last := sent[len(sent)-2:]; last[0].Kind != outputStderr || last[1].Kind != outputStdout {
		t.Fatalf("last messages = %+v, want the two streams apart and in order", last)
	}
	ended := count()
	time.Sleep(3 * liveDelay)
	if count() != ended {
		t.Fatal("something was sent after the end")
	}
}

// A run that cannot start answers as before, with an error and its code.
func TestExecuteRefusesAnUnknownConversion(t *testing.T) {
	s := newStubbedServer(t, pipelineOptions{noWarmup: true})
	recorder := httptest.NewRecorder()
	s.handleExecute(recorder, httptest.NewRequest("POST", "/api/execute", strings.NewReader(`{"conversionId":"none"}`)))
	if kind := recorder.Header().Get("Content-Type"); recorder.Code != http.StatusNotFound || !strings.HasPrefix(kind, "application/json") {
		t.Fatalf("answer = %d, %q: %s", recorder.Code, kind, recorder.Body)
	}
}
