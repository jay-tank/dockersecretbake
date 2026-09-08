import express from "express";
import helmet from "helmet";
import cors from "cors";
import rateLimit from "express-rate-limit";
import { authenticate } from "./auth.js";

const app = express();

app.use(helmet());
app.use(cors());
app.use(authenticate);

// WARNING: this route is registered before the rate limiter below, so it
// is not rate-limited (helmet/cors/auth are all fine here).
app.post("/login", (req, res) => {
  res.send("login attempt");
});

app.use(rateLimit({ windowMs: 15 * 60 * 1000, max: 100 }));

app.get("/health", (req, res) => {
  res.send("ok");
});

export default app;
