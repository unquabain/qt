FROM golang:1.22.3-alpine as tasker


RUN go install github.com/go-task/task/v3/cmd/task@latest

FROM tasker as builder

ENV GO111MODULE=on
ENV CGO_ENABLED=0
ENV GOOS linux
ENV GOARCH amd64

RUN mkdir -p /build
WORKDIR /build
COPY . /build

RUN task clean
RUN task quartiles


FROM alpine
COPY --from=builder /build/quartiles /quartiles

ENTRYPOINT ["/quartiles"]
CMD ["serve"]
