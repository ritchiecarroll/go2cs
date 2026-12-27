// lineCommentPositions.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// A `//line` or `/*line*/` comment gives the source after it another file and line, and Go reports those. A position map
// (positionMapOperations.go) has one file and tells places apart by their line, so a comment that names a file or goes back
// would make two places one. The map of such a file has the lines of the Go file as it stands on disk, plus one for each
// comment before the place, so that two places on one line of the file with a comment between them differ too. The record
// says beside it what each comment gave, and the runtime turns a line of the map into the one Go reports.

// lineCommentSpan is the source from one line comment to the next.
type lineCommentSpan struct {
	start    token.Pos // where the span starts
	diskLine int       // the line of start in the file as it stands on disk
	mapLine  int       // the line of start in the position map
	named    bool      // a comment named the file, else Go reports the converted one
	file     string    // the name as the comment has it, which is how Go reports it
	line     int       // the line Go reports for start
}

// lineCommentSpans answers the file's spans, or nil for a file whose map needs none: one without line comments, or with
// comments that name no file and never go back.
func (v *Visitor) lineCommentSpans() []lineCommentSpan {
	if v.lineCommentsRead || v.astFile == nil {
		return v.lineComments
	}

	v.lineCommentsRead = true
	file := v.fset.File(v.astFile.FileStart)

	if file == nil {
		return nil
	}

	spans := []lineCommentSpan{{start: v.astFile.FileStart, diskLine: 1, mapLine: 1, line: 1}}
	needed := false
	comments, isCgo := cgoRouteLineComments[v.astFile]

	for _, group := range v.astFile.Comments {
		comments = append(comments, group.List...)
	}

	for _, comment := range comments {
		at := file.PositionFor(comment.Pos(), false)
		text, isBlock := strings.CutPrefix(comment.Text, "/*line ")
		start := comment.End()

		if isBlock {
			text = strings.TrimSuffix(text, "*/")
		} else {
			var isLine bool

			// Go reads a `//line` comment only at the start of a line, and it speaks of the next one.
			if text, isLine = strings.CutPrefix(comment.Text, "//line "); !isLine || at.Column != 1 || at.Line >= file.LineCount() {
				continue
			}

			start = file.LineStart(at.Line + 1)
		}

		name, line, sameFile, ok := parseLineComment(text)

		if !ok {
			continue
		}

		last := spans[len(spans)-1]
		disk := file.PositionFor(start, false).Line
		span := lineCommentSpan{start: start, diskLine: disk, mapLine: disk + len(spans), named: true, file: name, line: line}

		if sameFile {
			span.named, span.file = last.named, last.file
		} else if isCgo && filepath.Clean(v.fset.Position(start).Filename) == filepath.Clean(v.sourceFilePath) {
			// cmd/cgo puts each piece it rewrites back into the source that it read.
			span.named = false
		}

		// Above the first comment of a file cmd/cgo wrote stands only its own header.
		isBack := line < last.line+disk-last.diskLine && !(isCgo && len(spans) == 1)

		needed = needed || span.named || isBack
		spans = append(spans, span)
	}

	if needed {
		v.lineComments = spans
	}

	return v.lineComments
}

// parseLineComment reads the text of a line comment, `file:line` or `file:line:column`, as cmd/compile does (syntax's
// updateBase). sameFile is the form `:line:column`, which stays in the file it is in; `:line` names an empty file.
func parseLineComment(text string) (file string, line int, sameFile bool, ok bool) {
	file, number, found := cutLastColon(text)

	if !found {
		return "", 0, false, false
	}

	hasColumn := false

	if before, earlier, found := cutLastColon(file); found {
		file, number, hasColumn = before, earlier, true
	}

	return file, number, hasColumn && file == "", number > 0
}

// cutLastColon cuts text before a last colon that a number follows.
func cutLastColon(text string) (before string, number int, found bool) {
	colon := strings.LastIndexByte(text, ':')

	if colon < 0 {
		return text, 0, false
	}

	value, err := strconv.ParseUint(text[colon+1:], 10, 31)

	return text[:colon], int(value), err == nil
}

// positionMapLine answers the line that the position map has for a place in the Go source: the one Go reports, or the
// map's own in a file that needs its line comments beside the map (lineCommentSpans).
func (v *Visitor) positionMapLine(pos token.Pos) int {
	spans := v.lineCommentSpans()

	if len(spans) == 0 || pos < v.astFile.FileStart || pos > v.astFile.FileEnd {
		return v.fset.Position(pos).Line
	}

	next, _ := slices.BinarySearchFunc(spans, pos+1, func(span lineCommentSpan, end token.Pos) int { return int(span.start - end) })
	span := spans[next-1]

	return span.mapLine + v.fset.PositionFor(pos, false).Line - span.diskLine
}

// encodeLineComments renders the LINE-COMMENT half of a record, "" for a file whose map has the lines Go reports. Its first
// line has one `<map line>=<file>:<line>` for each span, comma-joined: from that line of the map on, Go reports the file,
// 0 for the record's own, and the lines from the given one up. The lines after it are the names of the files 1, 2, ….
func (v *Visitor) encodeLineComments() string {
	spans := v.lineCommentSpans()

	if len(spans) == 0 {
		return ""
	}

	var files, entries []string

	for _, span := range spans {
		file := 0

		if span.named {
			if file = slices.Index(files, span.file) + 1; file == 0 {
				files = append(files, span.file)
				file = len(files)
			}
		}

		entries = append(entries, strconv.Itoa(span.mapLine)+"="+strconv.Itoa(file)+":"+strconv.Itoa(span.line))
	}

	return strings.Join(append([]string{strings.Join(entries, ",")}, files...), "\n")
}
