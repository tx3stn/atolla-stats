FROM gcr.io/distroless/static:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
ARG TARGETPLATFORM
COPY --chmod=755 --chown=65532:65532 $TARGETPLATFORM/atolla-stats /atolla-stats
USER 65532:65532
WORKDIR /data
ENV ATOLLA_STATS_DB_PATH=/data/atolla-stats.db
ENTRYPOINT ["/atolla-stats"]
