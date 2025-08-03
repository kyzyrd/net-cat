FROM alpine:latest
WORKDIR /www
COPY src/ ./src
RUN apk add go && \
    apk add vim && \
    cd src && \
    go build -o ascii-art-server cmd/main.go && \
    mv ascii-art-server ../ && \
    cd ../
CMD ["./ascii-art-server", "src/static"]
