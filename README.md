# Native AOT images for the 1.26.12.1 performance table

The 19 programs of `src/tests/Performance`, already converted, for two releases of go2cs:

- `src/go1.26.12.1`: by the go2cs tool 1.26.12.1 from nuget.org, with Go 1.26.12
- `src/go1.26.11.1`: by the go2cs tool 1.26.11.1 from nuget.org, with Go 1.26.11

The program sources are those of go2cs commit a2444c05ce, the record of release 1.26.12.1. Nothing is converted on the
machine that builds the images.

Build, on Windows x64 with the .NET 10 SDK and the C++ build tools, in an empty folder with a short path:

    pwsh -NoProfile -File publish-aot.ps1 -Root C:\perf12612

It builds 42 images one after another: 19 for each release, then PerfRefLower and PerfIface a second time for each,
because the time of those two depends on where the code lands in the image. Stop it and start it again as you like: it
continues with the next image. `drop\manifest.tsv` names every image with its SHA-256, size, ILC, SDK and build time.
A program that fails is named and the run goes on; its message is in `drop\<release>-<program>.txt`.
