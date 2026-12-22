FROM golang:1.24

RUN GOBIN=/usr/local/bin go install \
    github.com/jstemmer/go-junit-report/v2@v2.1.0

ENV GOCACHE=/tmp/go-build
ENV GOMODCACHE=/tmp/go-mod