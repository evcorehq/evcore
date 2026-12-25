# An Enterprise Linux host with systemd, to test the .rpm.
ARG BASE=rockylinux/rockylinux:9
FROM ${BASE}
RUN dnf install -y curl-minimal hostname procps-ng systemd util-linux
CMD ["/sbin/init"]
