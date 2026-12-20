FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY main.go ./
COPY internal ./internal
RUN CGO_ENABLED=0 go build -o /lasergraph-dsp-mock .

FROM scratch
COPY --from=build /lasergraph-dsp-mock /lasergraph-dsp-mock
ENV TCP_PORT=8210 TCP_COUNT=3
CMD ["/lasergraph-dsp-mock"]
