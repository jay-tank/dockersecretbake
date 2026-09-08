// A realistic Express route with no span creation. Run:
//
//   otelspangap check examples/uninstrumented_route.js
const express = require('express');
const app = express();

app.get('/orders/:id', (req, res) => {
  const order = lookupOrder(req.params.id);
  res.json(order);
});

function lookupOrder(id) {
  return { id, status: 'shipped' };
}

module.exports = app;
