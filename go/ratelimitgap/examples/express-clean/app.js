const express = require('express');
const rateLimit = require('express-rate-limit');
const app = express();

const loginLimiter = rateLimit({
  windowMs: 15 * 60 * 1000,
  max: 5,
});

// express-rate-limit applied inline as route-specific middleware: clean.
app.post('/login', loginLimiter, (req, res) => {
  const { username, password } = req.body;
  // ... authenticate ...
  res.send('logged in');
});

module.exports = app;
