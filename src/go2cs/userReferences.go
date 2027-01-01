// userReferences.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// A reference that somebody added to a converted project (dotnet add package, dotnet add reference) stays in it: go2cs writes the
// project anew at each conversion, and the reference was gone, with no word. The record of the outputs (outputsLock.go) tells that
// the project was changed. Each reference in it that is not go2cs's own goes into the project's GoHandOwnReferences group, which
// every later conversion copies as it stands (preserveHandOwnReferences).
//
// go2cs's own are a go.* package at $(GoStdLibVersion), a project below $(go2csPath), a project the record names, and the exact
// version of a package that go2cs.nuget.lock names. One of these that the new project does not hold cannot be told from one
// somebody pinned by hand: it is not carried over, and the changed project is kept beside the new one, and named.

// projectItem is a PackageReference or ProjectReference of a project file, in an ItemGroup of the project itself.
type projectItem struct {
	kind, include, version string
	text                   string // the element as it is written
	condition              string // its ItemGroup's
	handOwned              bool   // in the GoHandOwnReferences group
}

// projectReferencesOf reads the reference items of a project, and the rest of it in a form that two projects are compared by:
// without its layout and references, and without the two values that follow each change of the Go source.
func projectReferencesOf(project []byte) (items []projectItem, rest string, err error) {
	text := bytes.TrimPrefix(project, []byte("\xef\xbb\xbf"))
	decoder := xml.NewDecoder(bytes.NewReader(text))

	var stack []xml.StartElement
	var open strings.Builder // the ItemGroup being read, written only when it holds more than references
	var other strings.Builder

	groupHolds := false
	attribute := func(element xml.StartElement, name string) string {
		for _, attr := range element.Attr {
			if attr.Name.Local == name {
				return attr.Value
			}
		}

		return ""
	}

	for {
		start := decoder.InputOffset()
		token, err := decoder.Token()

		if err == io.EOF {
			return items, other.String(), nil
		}

		if err != nil {
			return nil, "", err
		}

		switch token := token.(type) {
		case xml.StartElement:
			element := token.Copy()
			name := element.Name.Local
			inGroup := len(stack) == 2 && stack[1].Name.Local == "ItemGroup"

			if inGroup && (name == "PackageReference" || name == "ProjectReference") {
				if err := decoder.Skip(); err != nil {
					return nil, "", err
				}

				items = append(items, projectItem{kind: name, include: attribute(element, "Include"), version: attribute(element, "Version"),
					text: string(text[start:decoder.InputOffset()]), condition: attribute(stack[1], "Condition"),
					handOwned: strings.Contains(HandOwnReferencesLabel, `Label="`+attribute(stack[1], "Label")+`"`)})

				continue
			}

			if name == "GoInputDigest" || name == convertedWithProperty {
				if err := decoder.Skip(); err != nil {
					return nil, "", err
				}

				continue
			}

			if len(stack) == 1 {
				open.Reset()
				groupHolds = name != "ItemGroup"
			} else if inGroup {
				groupHolds = true
			}

			fmt.Fprintf(&open, "<%s %q>", name, element.Attr)

			if len(stack) == 0 {
				other.WriteString(open.String())
				open.Reset()
			}

			stack = append(stack, element)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
			open.WriteString("</>")

			if len(stack) == 1 {
				if groupHolds {
					other.WriteString(open.String())
				}

				open.Reset()
			}
		case xml.Comment:
			fmt.Fprintf(&open, "<!--%s-->", strings.Join(strings.Fields(string(token)), " "))

			if len(stack) <= 1 {
				other.WriteString(open.String())
				open.Reset()
			} else if len(stack) == 2 {
				groupHolds = true
			}
		case xml.CharData:
			if value := strings.TrimSpace(string(token)); value != "" {
				open.WriteString(value)
			}
		}
	}
}

// carryUserReferences puts the references somebody added to the project at projectFileName into newContents, its new text.
func carryUserReferences(projectFileName string, newContents []byte) ([]byte, error) {
	if recurseOutputs == nil {
		return newContents, nil
	}

	edited := recurseOutputs.editedAt(projectFileName)

	if edited == nil {
		return newContents, nil
	}

	existing, err := os.ReadFile(projectFileName)

	if err != nil {
		return nil, err
	}

	// A project that does not read as XML is kept whole beside the new one, as any changed file.
	before, _, err := projectReferencesOf(existing)

	if err != nil {
		return newContents, nil
	}

	after, _, err := projectReferencesOf(newContents)

	if err != nil {
		return newContents, nil
	}

	pinned, err := readNuGetLock(recurseOutputs.root)

	if err != nil {
		return nil, err
	}

	key := func(item projectItem) string {
		return item.kind + " " + strings.ToLower(strings.ReplaceAll(item.include, "\\", "/"))
	}

	written := make(map[string]projectItem, len(after))

	for _, item := range after {
		written[key(item)] = item
	}

	edited.accounted = true

	var carried strings.Builder

	for _, item := range before {
		if now, ok := written[key(item)]; ok {
			edited.accounted = edited.accounted && now.version == item.version

			continue
		}

		if item.handOwned || item.version == "$(GoStdLibVersion)" || strings.Contains(item.include, "$(go2csPath)") {
			continue
		}

		if recurseOutputs.mayBeOwn(projectFileName, item, pinned) {
			edited.accounted = false

			continue
		}

		element := item.text

		if item.condition != "" && !strings.Contains(element[:strings.Index(element, ">")], " Condition=") {
			element = strings.Replace(element, "<"+item.kind, "<"+item.kind+` Condition="`+escapeXMLAttributeValue(item.condition)+`"`, 1)
		}

		carried.WriteString("    " + element + "\r\n")
		edited.carried = append(edited.carried, item.include)
	}

	if carried.Len() == 0 {
		return newContents, nil
	}

	contents := string(newContents)

	if group := strings.LastIndex(contents, HandOwnReferencesLabel); group >= 0 {
		end := group + strings.Index(contents[group:], "</ItemGroup>")
		end = strings.LastIndex(contents[:end], "\n") + 1

		return []byte(contents[:end] + carried.String() + contents[end:]), nil
	}

	end := strings.LastIndex(contents, "</Project>")

	if end < 0 {
		return nil, fmt.Errorf("%s has no closing </Project>", projectFileName)
	}

	return []byte(contents[:end] + "  " + HandOwnReferencesLabel + "\r\n" + carried.String() + "  </ItemGroup>\r\n\r\n" + contents[end:]), nil
}

// holdsNoMoreThanReferences reports that the changed project, keptText, differs from the finished new one in the references
// alone, all of which the new one has: then it is no more needed.
func (edited *editedOutput) holdsNoMoreThanReferences(keptText []byte) bool {
	if !edited.accounted {
		return false
	}

	finished, err := os.ReadFile(edited.path)

	if err != nil {
		return false
	}

	_, before, err := projectReferencesOf(keptText)

	if err != nil {
		return false
	}

	_, after, err := projectReferencesOf(finished)

	return err == nil && before == after
}

// mayBeOwn reports a reference that an earlier conversion may have written: a project of this output, or the exact version of a
// package that a module was mapped to.
func (l *outputsLock) mayBeOwn(projectFileName string, item projectItem, pinned map[string]nugetLockEntry) bool {
	if item.kind == "ProjectReference" {
		target := filepath.Join(filepath.Dir(projectFileName), filepath.FromSlash(strings.ReplaceAll(item.include, "\\", "/")))
		folder, inside := l.folder(filepath.Dir(target))

		return inside && (l.hashes[folder+"/"+filepath.Base(target)] != "" || l.before[filepath.Dir(target)][filepath.Base(target)] != "")
	}

	if !strings.HasPrefix(item.version, "[") {
		return false
	}

	for _, entry := range pinned {
		if strings.EqualFold(entry.nugetID, item.include) {
			return true
		}
	}

	return strings.HasPrefix(strings.ToLower(item.include), "nugetgo.")
}
