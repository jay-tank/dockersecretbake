const { Pool } = require('pg');

// DP001: no maxLifetimeSeconds set anywhere nearby.
const pool = new Pool({
  host: 'localhost',
  max: 20,
});
