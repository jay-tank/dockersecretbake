function loadSecret() {
  return process.env.ENCRYPTION_KEY;
}

function loadRegion() {
  return process.env["AWS_REGION"];
}
