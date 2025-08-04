FROM alpine:latest
WORKDIR /www
COPY src/ ./src
RUN apk add go && \
    apk add vim
CMD ["sh"]
