FROM golang:1.12.1-alpine

RUN apk update && apk add git

ENV GOPATH /go
ENV PATH $GOPATH/bin:/usr/local/go/bin:$PATH

RUN apk add --update tzdata
RUN mkdir -p "$GOPATH/src" "$GOPATH/bin" && chmod -R 777 "$GOPATH"
WORKDIR $GOPATH/src/payment-service

COPY . .

ENTRYPOINT ["./app-service"]

EXPOSE 3000
