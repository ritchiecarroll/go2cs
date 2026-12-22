// Package plugin_go lives in a directory of another name and re-exports pb's types as aliases.
package plugin_go

import "ForeignAliasSpelling/forms/pb"

type Response = pb.Response

type Response_File = pb.Response_File
