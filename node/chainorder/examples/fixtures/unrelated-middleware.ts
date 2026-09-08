import express from "express";
import helmet from "helmet";
import cors from "cors";
import rateLimit from "express-rate-limit";
import morgan from "morgan";
import compression from "compression";
import { authenticate } from "./auth.js";

const app = express();

app.use(helmet());
app.use(cors());
app.use(rateLimit({ windowMs: 15 * 60 * 1000, max: 100 }));
app.use(authenticate);

// A route registered before these unrelated (non-security) middlewares must
// NOT trigger any finding — logging/compression aren't security-relevant.
app.get("/admin", (req, res) => {
  res.send("admin panel");
});

app.use(morgan("combined"));
app.use(compression());

app.get("/health", (req, res) => {
  res.send("ok");
});

export default app;
