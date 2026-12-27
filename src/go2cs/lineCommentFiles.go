// lineCommentFiles.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"go/ast"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// lineName is one //line comment of a file: the positions from pos on are in the file with this index
// (Visitor.lineFileIndex).
type lineName struct {
	pos   token.Pos
	index int
}

// lineFileIndex answers which file Go reports for a frame at pos: 0 for the converted file itself, else one more than the
// index in v.lineFileNames of the name the last //line comment before pos gives. Go reports that name as the comment writes
// it, not joined to a directory (measured, go1.26.12): `//line gram.y:123` answers `gram.y:123`, `//line ../up.y:8` answers
// `../up.y:8`.
func (v *Visitor) lineFileIndex(pos token.Pos) int {
	if v.astFile == nil || !pos.IsValid() {
		return 0
	}

	if v.lineNames == nil {
		v.readLineComments()
	}

	index := 0

	for _, name := range v.lineNames {
		if pos < name.pos {
			break
		}

		index = name.index
	}

	return index
}

// readLineComments reads the file's //line comments in order. cmd/cgo writes them into a file it rewrites, naming the
// import "C" source by its path; that is the file the position map already records, so such a name is index 0.
func (v *Visitor) readLineComments() {
	v.lineNames = []lineName{}
	current := 0

	for _, group := range v.astFile.Comments {
		for _, comment := range group.List {
			name, keep, ok := lineCommentName(comment, v.fset.PositionFor(comment.Slash, false).Column)

			if !ok {
				continue
			}

			switch {
			case keep:
			case filepath.IsAbs(name) && filepath.Clean(name) == filepath.Clean(v.sourceFilePath):
				current = 0
			default:
				name = filepath.ToSlash(name)
				at := slices.Index(v.lineFileNames, name)

				if at < 0 {
					at = len(v.lineFileNames)
					v.lineFileNames = append(v.lineFileNames, name)
				}

				current = at + 1
			}

			v.lineNames = append(v.lineNames, lineName{pos: comment.End(), index: current})
		}
	}
}

// lineCommentName reads a `//line name:line`, `//line name:line:column` or `/*line …*/` comment as go/scanner does; ok is
// false for any other comment, and for a // form that does not start its line, which Go ignores. A comment without a name
// keeps the name in force when it gives a column (keep), and otherwise names no file, which Go reports as `??`.
func lineCommentName(comment *ast.Comment, column int) (name string, keep bool, ok bool) {
	text, isLine := strings.CutPrefix(comment.Text, "//line ")

	if isLine {
		if column != 1 {
			return "", false, false
		}
	} else if text, isLine = strings.CutPrefix(comment.Text, "/*line "); isLine {
		text = strings.TrimSuffix(text, "*/")
	} else {
		return "", false, false
	}

	trailingNumber := func(text string) (string, bool) {
		colon := strings.LastIndexByte(text, ':')

		if colon < 0 {
			return text, false
		}

		number, err := strconv.ParseUint(text[colon+1:], 10, 0)

		return text[:colon], err == nil && number > 0
	}

	name, ok = trailingNumber(strings.TrimSuffix(text, "\r"))

	if !ok {
		return "", false, false
	}

	before, hasColumn := trailingNumber(name)

	if hasColumn {
		name = before
	}

	if name == "" {
		return "??", hasColumn, true
	}

	return name, false, true
}

// positionSentinelLine is the line part of a position sentinel, with the index of the file a //line comment names after it.
func (v *Visitor) positionSentinelLine(line int, goPos token.Pos) string {
	if file := v.lineFileIndex(goPos); file > 0 {
		return strconv.Itoa(line) + "|" + strconv.Itoa(file)
	}

	return strconv.Itoa(line)
}

// encodeLineFiles renders the LINE-COMMENT FILES of a record: `<csLine>=<file>` for each mapped line where the file
// changes, comma-joined, then the names after it, each led by a `;`. File 0 is the converted file and file n the nth name.
// "" when no //line comment names a file. A `%` or `;` inside a name is written as `%25` or `%3B`.
func encodeLineFiles(entries []positionEntry, names []string) string {
	if len(names) == 0 {
		return ""
	}

	var runs []string
	file := 0

	for _, entry := range entries {
		if entry.file != file {
			file = entry.file
			runs = append(runs, strconv.Itoa(entry.csLine)+"="+strconv.Itoa(file))
		}
	}

	encoded := strings.Join(runs, ",")

	for _, name := range names {
		encoded += ";" + strings.NewReplacer("%", "%25", ";", "%3B").Replace(name)
	}

	return encoded
}
