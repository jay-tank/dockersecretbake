const app = require('express')();

app.get('/users/:id', (req, res) => {
  tracer.startSpan('get_user');
  res.json({ id: req.params.id });
});
