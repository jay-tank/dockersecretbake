const app = require('express')();

app.get('/users/:id', (req, res) => {
  res.json({ id: req.params.id });
});
