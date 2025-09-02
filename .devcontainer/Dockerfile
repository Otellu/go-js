FROM golang:1.23-bookworm

# Install Node.js 20
RUN curl -fsSL https://deb.nodesource.com/setup_20.x | bash - && \
    apt-get install -y nodejs

# Install additional development tools
RUN apt-get update && apt-get install -y \
    git \
    curl \
    jq \
    postgresql-client \
    build-essential \
    && rm -rf /var/lib/apt/lists/*

# Install Go development tools
# Split into separate RUN commands for better debugging
RUN go install golang.org/x/tools/gopls@v0.16.2
RUN go install github.com/go-delve/delve/cmd/dlv@v1.23.0
RUN go install github.com/air-verse/air@v1.52.3
RUN go install github.com/rakyll/hey@v0.1.4
RUN go install honnef.co/go/tools/cmd/staticcheck@v0.4.7

# Install global npm packages
RUN npm install -g pnpm@latest

# Create a non-root user
RUN useradd -m -s /bin/bash vscode && \
    usermod -aG sudo vscode && \
    echo "vscode ALL=(ALL) NOPASSWD:ALL" >> /etc/sudoers

# Fix Go module cache permissions
RUN mkdir -p /go/pkg/mod && \
    chown -R vscode:vscode /go && \
    chmod -R 755 /go/pkg

# Set environment variables
ENV PATH="/go/bin:${PATH}"
ENV GO111MODULE=on
ENV CGO_ENABLED=1

# Set working directory
WORKDIR /workspace

# Switch to non-root user
USER vscode