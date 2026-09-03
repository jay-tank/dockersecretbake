/**
 * Run with: npx tsx examples/basic.ts   (or node --experimental-strip-types)
 * Demonstrates untrustedcastgap flagging a fetch().json() result that is
 * cast with `as User` and never runtime-validated.
 */
import { Project } from "ts-morph";
import { analyzeSourceFile } from "../src/index.js";

const source = `
interface User { id: string; email: string; }

export async function loadUser(id: string): Promise<User> {
  const res = await fetch("https://api.example.com/users/" + id);
  const data = await res.json();
  return data as User;
}
`;

const project = new Project({ useInMemoryFileSystem: true });
const sourceFile = project.createSourceFile("load-user.ts", source);
const findings = analyzeSourceFile(sourceFile);

console.log(`Found ${findings.length} finding(s).`);
for (const finding of findings) {
  console.log(`\n${finding.rule} (${finding.severity}) at line ${finding.line}`);
  console.log(`  ${finding.message}`);
}
