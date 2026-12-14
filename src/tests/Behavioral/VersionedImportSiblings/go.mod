module go2cs/VersionedImportSiblings

go 1.23

require (
	vslib/v2 v2.0.0
	vslib/v3 v3.0.0
	ylib.v2 v0.0.0
	ylib.v3 v0.0.0
)

replace vslib/v2 => ./vslib2

replace vslib/v3 => ./vslib3

replace ylib.v2 => ./ylib2

replace ylib.v3 => ./ylib3
