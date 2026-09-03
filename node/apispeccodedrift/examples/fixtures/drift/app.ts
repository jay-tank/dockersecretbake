import express from "express";

const app = express();

// Matches spec: GET /users
app.get("/users", (req, res) => res.json([]));

// Matches spec: POST /users
app.post("/users", (req, res) => res.status(201).json({}));

// Matches spec: GET /users/{id} <-> GET /users/:id
app.get("/users/:id", (req, res) => res.json({}));

// NOTE: /admin/reports is documented in spec.yaml but has NO matching
// route anywhere in this directory -> AS001.

// Undocumented route: registered here but absent from spec.yaml -> AS002.
app.delete("/users/:id", (req, res) => res.status(204).end());

export default app;
