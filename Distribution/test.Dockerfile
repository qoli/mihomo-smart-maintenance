FROM python:3.14-slim-bookworm@sha256:e60ad028afdcdd14772a3d46decf0eaf616720f9102aeb4397a2045ff6718c3d

# Test/packaging tools only. Go, nFPM, UPX and NDK come from tools.lock.json.
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates git gcc libc6-dev libarchive-tools qemu-user \
    && rm -rf /var/lib/apt/lists/*
