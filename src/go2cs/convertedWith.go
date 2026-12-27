// convertedWith.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

// GoConvertedWith: the go2cs release that converted a module package, recorded in its project file (J399,
// docs/phase4/DESIGN-converted-by-older-release.md). A -recurse=nuget project restores the newest go.* packages of its Go
// minor, so a project converted before a go.* release that broke compiled code builds against that release: it then fails
// with an error that names no cause, or builds and prints something else than Go. go.lib's GoCheckConvertedWith target
// reads the record and stops the build by name, as GO2CS3005.
//
// It is recorded for the projects that record GoInputDigest and no others (recordsInputDigest), and in the project file
// rather than the output root's Directory.Build.props, because a project can be copied out of its tree.
//
// The projects converted before this record was written have none. The target tells those of 1.26.12.1, the last release
// that wrote none, from the older ones by the generated Directory.Build.targets: unrecordedTargetsTrait is on its Project
// element from 1.26.12.1 on, and in none of the four 1.26 releases before it.
const convertedWithProperty = "GoConvertedWith"

const unrecordedTargetsTrait = `TreatAsLocalProperty="PublishAot"`

// insertConvertedWithProperty records stamp, as converterStamp gives it, beside the project's input digest.
func insertConvertedWithProperty(contents string, stamp string) string {
	return insertRecordedProperty(contents, convertedWithProperty, stamp,
		"The go2cs release that converted this package; go.lib stops a build against go.* packages it is too old for (GO2CS3005)")
}
