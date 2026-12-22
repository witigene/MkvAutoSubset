FROM alpine:3.21

ARG TARGETARCH

COPY mkvtool-linux-${TARGETARCH} /usr/local/bin/mkvtool

RUN chmod +x /usr/local/bin/mkvtool && \
    apk add --no-cache ffmpeg mkvtoolnix tzdata && \
    mkdir -p /fonts /work /root/.mkvtool/caches

ENV MKVTOOL_CACHE_DIR=/root/.mkvtool/caches

WORKDIR /work

CMD ["sh", "-c", "ls /root/.mkvtool/caches/*.cache >/dev/null 2>&1 || mkvtool cache /fonts; exec sh"]
