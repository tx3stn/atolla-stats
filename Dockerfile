FROM gcr.io/distroless/static:nonroot
COPY --chmod=755 --chown=65532:65532 atolla-stats /atolla-stats
USER 65532:65532
ENTRYPOINT ["/atolla-stats"]
