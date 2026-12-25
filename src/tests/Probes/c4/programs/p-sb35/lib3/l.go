package lib3
import "sb35/lib2"
type Mid struct{ lib2.V1; lib2.T1 }
type MidP struct{ *lib2.P1 }
type S3 struct{ Q int }
func (S3) seal() string { return "s3" }
func (S3) Dec() string { return "S3d" }
type Wrap struct{ S3; lib2.V1 }
func Ask(v any) bool { _, ok := v.(lib2.A); return ok }
