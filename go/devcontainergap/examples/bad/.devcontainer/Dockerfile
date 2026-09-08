FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y curl
# No USER instruction: this image runs as root, and devcontainer.json below
# has no "remoteUser" set either.
