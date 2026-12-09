FROM gcr.io/distroless/static:nonroot
ARG TARGETPLATFORM
COPY --chmod=755 --chown=65532:65532 $TARGETPLATFORM/atolla-stats /atolla-stats
USER 65532:65532
WORKDIR /data
ENV ATOLLA_STATS_DB_PATH=/data/atolla-stats.db
ENTRYPOINT ["/atolla-stats"]
