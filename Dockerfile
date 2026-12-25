# cci-lint with its pinned tools and a compiler. Built by release.yml from the archives in dist/ (ADR 014).
#
#   docker run --rm -v "$PWD:/src" ghcr.io/harddie/cci-lint cci-lint run
FROM debian:13-slim

# g++: compiler-warnings runs a compiler, and clang-tidy needs the headers of the standard library.
# git: for the diff mode. make: for "compdb wrap". python3: for the MISRA addon of cppcheck.
RUN apt-get update \
  && apt-get install -y --no-install-recommends ca-certificates g++ git make python3 \
  && rm -rf /var/lib/apt/lists/* \
  # The mounted project belongs to another user; git refuses to read it without this.
  && git config --system --add safe.directory '*'

ARG VERSION
ARG TARGETARCH
# The "v" of the tag is not in the names of the archives.
ADD dist/cci-lint-${VERSION#v}-linux-${TARGETARCH}.tar.gz /opt/
RUN mv /opt/cci-lint-* /opt/cci-lint && ln -s /opt/cci-lint/cci-lint /usr/local/bin/cci-lint

# The tools are part of the image, so a run downloads nothing.
ENV CCI_LINT_TOOLS_DIR=/opt/cci-lint/tools
RUN cci-lint doctor --install && chmod -R a+rX /opt/cci-lint/tools

WORKDIR /src
CMD ["cci-lint", "run"]
