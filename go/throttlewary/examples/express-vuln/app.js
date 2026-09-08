const express = require('express');
const app = express();

// No rate limiter anywhere in this file: a genuine RL001 on /login.
app.post('/login', (req, res) => {
  const { username, password } = req.body;
  // ... authenticate ...
  res.send('logged in');
});

module.exports = app;
