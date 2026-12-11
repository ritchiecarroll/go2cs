module go2cs/PackageNameDirShadow

go 1.23

require (
	pkgdirshadow/unet v0.0.0
	pkgdirshadow/ustrings v0.0.0
)

replace pkgdirshadow/unet => ./unet

replace pkgdirshadow/ustrings => ./ustrings
