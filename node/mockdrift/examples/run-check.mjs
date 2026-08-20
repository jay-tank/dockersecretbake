import { checkDrift } from "../dist/index.js";
import * as real from "./real-user-service.mjs";
import * as mock from "./mock-user-service-drifted.mjs";

const findings = checkDrift(real, mock);

if (findings.length === 0) {
  console.log("No drift detected.");
} else {
  console.log(`${findings.length} drift finding(s):`);
  for (const f of findings) {
    console.log(`  [${f.kind}] ${f.message}`);
  }
  process.exitCode = 1;
}
