/**
 * Run with: npx tsx examples/basic.ts   (or node --experimental-strip-types)
 * Demonstrates graphqln1 flagging a resolver that queries per parent row
 * with no DataLoader in sight.
 */
import { Project } from "ts-morph";
import { analyzeSourceFile } from "../src/index.js";

const source = `
export const resolvers = {
  User: {
    posts: async (parent, args, context) => {
      return context.db.post.findMany({ where: { authorId: parent.id } });
    },
  },
};
`;

const project = new Project({ useInMemoryFileSystem: true });
const sourceFile = project.createSourceFile("resolvers.ts", source);
const findings = analyzeSourceFile(sourceFile);

console.log(`Found ${findings.length} finding(s).`);
for (const finding of findings) {
  console.log(`\n${finding.rule} (${finding.severity}) at line ${finding.line}`);
  console.log(`  ${finding.message}`);
}
