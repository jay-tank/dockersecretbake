function loadConfig() {
  const secret = process.env.JWT_SECRET;
  const dbHost = process.env["DB_HOST"];
  return { secret, dbHost };
}
