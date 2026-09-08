import express from "express";
import helmet from "helmet";
import cors from "cors";
import { authenticate } from "./auth.js";

const app = express();

app.use(cors());
app.use(authenticate);

// BUG: this route is registered before helmet() is applied below, so it
// runs without helmet's security headers even though helmet() is clearly
// used later in this same file.
app.get("/admin", (req, res) => {
  res.send("admin panel");
});

app.use(helmet());

app.get("/status", (req, res) => {
  res.send("ok");
});

export default app;
