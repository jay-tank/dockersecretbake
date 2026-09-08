const express = require('express');
const rateLimit = require('express-rate-limit');
const app = express();

const loginLimiter = rateLimit({ windowMs: 15 * 60 * 1000, max: 5 });

// RL001: no limiter anywhere near this route.
app.post('/password-reset', (req, res) => {
  res.send('reset');
});

// Clean: limiter passed inline as route-specific middleware.
app.post('/login', loginLimiter, (req, res) => {
  res.send('ok');
});

// RL002: signup with no limiter.
app.post('/signup', (req, res) => {
  res.send('signed up');
});

module.exports = app;
