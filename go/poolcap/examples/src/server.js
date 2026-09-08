const { Pool } = require('pg');

const pool = new Pool({
  host: 'localhost',
  max: 20,
  maxLifetimeSeconds: 1800,
});
