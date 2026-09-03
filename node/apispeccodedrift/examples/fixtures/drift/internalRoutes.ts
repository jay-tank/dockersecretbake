import { Router } from "express";

const router = Router();

// Another undocumented route, in a separate file, to demonstrate that
// apispeccodedrift aggregates route registrations across the whole
// source directory rather than scoping to a single file.
router.get("/internal/health", (req, res) => res.json({ ok: true }));

export default router;
