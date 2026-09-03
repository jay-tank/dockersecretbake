import os

# A legacy fallback path with a typo'd env var name: JWT_SECERT instead of
# JWT_SECRET. Because this is the only place JWT_SECERT is read anywhere in
# the codebase, envvartypogap flags this as EV001 (blocker) against the
# three JWT_SECRET reads in auth.go.
def legacy_fallback_secret():
    return os.environ.get("JWT_SECERT")
