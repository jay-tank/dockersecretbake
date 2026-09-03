import express from "express";

const app = express();

// Every route below has an exact match in clean-spec.yaml, including the
// OpenAPI {id} <-> Express :id path-param normalization.
app.get("/users", (req, res) => res.json([]));
app.post("/users", (req, res) => res.status(201).json({}));
app.get("/users/:id", (req, res) => res.json({}));

export default app;
