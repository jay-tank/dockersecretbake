import express from "express";

const app = express();

// Matches ignore-spec.yaml.
app.get("/users", (req, res) => res.json([]));

// Undocumented internal debug route — intentionally excluded from AS002 via
// `--ignore-path "/internal/*"` since it's a known-intentional undocumented
// route (not meant for external API consumers).
app.get("/internal/debug", (req, res) => res.json({ debug: true }));

export default app;
