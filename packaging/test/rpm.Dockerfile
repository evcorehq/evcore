# An Enterprise Linux host with systemd, to test the .rpm.
ARG BASE=rockylinux/rockylinux:9
FROM ${BASE}
RUN dnf install -y curl-minimal hostname iproute procps-ng systemd util-linux
# Enterprise Linux 9 has PostgreSQL 13, and 16 as a module.
RUN if [ "$(rpm -E %rhel)" -eq 9 ]; then dnf module enable -y postgresql:16; fi
CMD ["/sbin/init"]
