# A Debian or Ubuntu host with systemd, to test the .deb.
ARG BASE=debian:13
FROM ${BASE}
ENV DEBIAN_FRONTEND=noninteractive
RUN apt-get update \
 && apt-get install -y --no-install-recommends curl iproute2 systemd systemd-sysv
CMD ["/sbin/init"]
