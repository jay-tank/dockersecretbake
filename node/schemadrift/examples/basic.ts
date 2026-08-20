/**
 * Run with: npx tsx examples/basic.ts   (or node --experimental-strip-types)
 * Demonstrates schemadrift catching a schema/interface that have drifted
 * apart: `email` was added to the interface but the Zod schema was never
 * updated to match.
 */
import { checkDrift } from "../src/index.js";

const source = `
const UserSchema = z.object({
  id: z.string(),
  name: z.string(),
  age: z.number().optional(),
});

interface User {
  id: string;
  name: string;
  age?: number;
  email: string; // added later, schema forgotten
}
`;

const result = checkDrift([{ fileName: "user.ts", text: source }]);

console.log(`Checked ${result.pairsChecked} pair(s).`);
for (const report of result.reports) {
  console.log(`\n${report.schemaName} <-> ${report.typeName}`);
  for (const v of report.violations) {
    console.log(`  - ${JSON.stringify(v)}`);
  }
}
