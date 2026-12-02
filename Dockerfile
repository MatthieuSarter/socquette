# Socquette server only: built with the nogui tag (no Fyne, no CGO), so the binary is static and runs from scratch.
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -tags nogui -ldflags "-s -w" -o /out/socquette . && mkdir /out/config

FROM scratch
COPY --from=build /out/socquette /socquette
# The configuration directory also holds socquette.log and socquette.pid: it must be writable by the image's user.
COPY --from=build --chown=65532:65532 /out/config /config
ENV SOCQUETTE_CONF=/config
USER 65532:65532
VOLUME /config
EXPOSE 1080/tcp 1080/udp 8080/tcp
ENTRYPOINT ["/socquette"]
CMD ["--serve"]
