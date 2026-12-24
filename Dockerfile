FROM gcr.io/distroless/static-debian12:nonroot
COPY --chown=65532:65532 function /function
EXPOSE 9443
USER 65532:65532
ENTRYPOINT ["/function"]
