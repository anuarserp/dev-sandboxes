FROM amazonlinux:2023

# System deps
RUN dnf update -y && \
    dnf install -y \
    git \
    jq \
    curl \
    vim \
    tar \
    gzip \
    unzip \
    which \
    findutils \
    procps-ng \
    shadow-utils \
    sudo \
    && dnf clean all

# Node.js 20 via NodeSource
RUN curl -fsSL https://rpm.nodesource.com/setup_20.x | bash - && \
    dnf install -y nodejs && \
    dnf clean all

# GitHub CLI
RUN dnf install -y 'dnf-command(config-manager)' && \
    dnf config-manager --add-repo https://cli.github.com/packages/rpm/gh-cli.repo && \
    dnf install -y gh && \
    dnf clean all

# AWS CLI v2 (aarch64)
RUN curl -fsSL "https://awscli.amazonaws.com/awscli-exe-linux-aarch64.zip" -o /tmp/awscliv2.zip && \
    unzip -q /tmp/awscliv2.zip -d /tmp && \
    /tmp/aws/install && \
    rm -rf /tmp/aws /tmp/awscliv2.zip

# Claude Code
RUN npm install -g @anthropic-ai/claude-code

# Workspace
RUN mkdir -p /workspace
WORKDIR /workspace

# Keep container running
CMD ["sleep", "infinity"]
