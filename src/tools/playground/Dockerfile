# Dockerfile - Gbtc
# Copyright © 2026 The go2cs Authors. All rights reserved.
# SPDX-License-Identifier: AGPL-3.0-only
#
# The playground as a container. Build it in this folder:
#   docker build --build-arg GO2CS=1.26.12.2 -t playground .
# The server listens on $PORT. It checks its sandbox when it starts and ends if the sandbox does not hold.

FROM docker.io/library/golang:1.26.12 AS server
WORKDIR /src
COPY go.mod *.go ./
COPY web web
RUN CGO_ENABLED=0 go build -trimpath -o /playground .

# Microsoft's image with what .NET needs from the system (ICU, OpenSSL, time zones), and no .NET.
FROM mcr.microsoft.com/dotnet/runtime-deps:10.0-noble AS image
ARG GO2CS
RUN apt-get update && apt-get install -y --no-install-recommends curl ca-certificates git
COPY image.sh /src/
RUN bash /src/image.sh /image "$GO2CS" trim
COPY --from=server /playground /
COPY examples /src/examples
# Runs our own examples, without the sandbox, which a container's build may not set up.
RUN /playground -image /image -work /tmp/work -watch -record /src/examples && rm -rf /tmp/work

FROM mcr.microsoft.com/dotnet/runtime-deps:10.0-noble
COPY --from=image /image /image
COPY --from=server /playground /
ENV PORT=8080
ENTRYPOINT ["/playground", "-image", "/image", "-work", "/tmp/playground", "-proxy"]
