FROM python:3.12-slim

# AUTH_MODE is a mode selector, not a credential value.
ENV AUTH_MODE=oauth
ENV AUTHOR_NAME=jane
ENV API_KEY_HEADER_NAME=X-Api-Key

# Placeholder / reference-shaped values are intentionally not flagged.
ENV SECRET_TOKEN=changeme
ARG UPSTREAM_TOKEN=${CI_TOKEN}

CMD ["python", "app.py"]
