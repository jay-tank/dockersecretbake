import express from "express";
import helmet from "helmet";
import cors from "cors";
import rateLimit from "express-rate-limit";
import { authenticate } from "./auth.js";

const app = express();

// All security-relevant middleware registered before any route: no finding.
app.use(helmet());
app.use(cors());
app.use(rateLimit({ windowMs: 15 * 60 * 1000, max: 100 }));
app.use(authenticate);

app.get("/admin", (req, res) => {
  res.send("admin panel");
});

app.post("/login", (req, res) => {
  res.send("login attempt");
});

app.get("/health", (req, res) => {
  res.send("ok");
});

export default app;
