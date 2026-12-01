ARG BASE_IMAGE
FROM ${BASE_IMAGE} AS payload
ARG TARGETARCH
ARG TARGETVARIANT
COPY cores/ /cores/
RUN case "${TARGETARCH}/${TARGETVARIANT}" in \
      386/*) core_arch=386 ;; \
      amd64/*) core_arch=amd64 ;; \
      arm64/*) core_arch=arm64 ;; \
      arm/v7) core_arch=armv7 ;; \
      *) exit 1 ;; \
    esac \
    && mkdir /selected \
    && cp /cores/${core_arch}/* /selected/

FROM ${BASE_IMAGE}
ARG CORE_VERSION
ARG MAINTENANCE_COMMIT
ARG UPSTREAM_COMMIT
ARG PATCH_MANIFEST

LABEL org.opencontainers.image.source="https://github.com/qoli/mihomo-smart-maintenance" \
      org.opencontainers.image.revision="${MAINTENANCE_COMMIT}" \
      org.opencontainers.image.version="${CORE_VERSION}" \
      org.opencontainers.image.licenses="GPL-3.0-or-later" \
      cc.ronniewong.mihomo.upstream="${UPSTREAM_COMMIT}" \
      cc.ronniewong.mihomo.patch-manifest="${PATCH_MANIFEST}"

# Preserve the original Alpha runtime packages, data, volume and entrypoint.
RUN apk add --no-cache ca-certificates tzdata iptables
COPY config/ /root/.config/mihomo/
COPY --from=payload /selected/mihomo /mihomo
COPY --from=payload /selected/sha256.txt /tmp/core-sha256.txt
COPY --from=payload /selected/asset-name.txt /root/.config/mihomo/test
COPY smoke.json /tmp/smart-smoke.json

RUN sha256sum -c /tmp/core-sha256.txt \
    && /mihomo -v > /tmp/core-version.txt \
    && grep -F "${CORE_VERSION}" /tmp/core-version.txt \
    && grep -F with_gvisor /tmp/core-version.txt \
    && /mihomo -d /tmp/smart-smoke -f /tmp/smart-smoke.json -t \
    && apk info -v > /root/.config/mihomo/image-packages.txt \
    && rm -rf /tmp/smart-smoke /tmp/smart-smoke.json /tmp/core-sha256.txt /tmp/core-version.txt

VOLUME ["/root/.config/mihomo/"]
ENTRYPOINT ["/mihomo"]
