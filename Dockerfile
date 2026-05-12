FROM golang:1.25-bookworm AS builder

WORKDIR /app

RUN go install github.com/a-h/templ/cmd/templ@latest

COPY go.mod go.sum ./
RUN go mod download

COPY tty.go terminal.templ ./
RUN templ generate
RUN CGO_ENABLED=0 GOOS=linux go build -o tty-runner .

RUN go install github.com/sorenisanerd/gotty@latest && \
    cp $(which gotty) /app/gotty

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
        bash \
        ca-certificates \
        curl \
        wget \
        git \
        sudo \
        vim \
        procps \
    && rm -rf /var/lib/apt/lists/*

RUN useradd -m -u 1001 -s /bin/bash claude && \
    mkdir -p /home/claude/.claude && \
    chown -R claude:claude /home/claude/.claude && \
    chmod 700 /home/claude/.claude && \
    echo "claude ALL=(ALL) NOPASSWD:ALL" > /etc/sudoers.d/claude && \
    chmod 440 /etc/sudoers.d/claude

COPY --from=builder /app/tty-runner  /usr/local/bin/tty-runner
COPY --from=builder /app/gotty       /usr/local/bin/gotty

RUN chmod 555 /usr/local/bin/tty-runner /usr/local/bin/gotty && \
    chown root:root /usr/local/bin/tty-runner /usr/local/bin/gotty

USER claude
WORKDIR /workspace

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/tty-runner"]
