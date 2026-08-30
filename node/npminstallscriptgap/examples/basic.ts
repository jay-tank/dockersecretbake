import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { scan, formatText } from "../src/index.js";

const __dirname = dirname(fileURLToPath(import.meta.url));
const projectDir = join(__dirname, "fixtures", "sample-project");

const result = scan({ projectDir });
console.log(formatText(result));
