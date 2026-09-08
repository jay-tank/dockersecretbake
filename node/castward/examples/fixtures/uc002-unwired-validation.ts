import { z } from "zod";

const UserSchema = z.object({ id: z.string(), email: z.string() });
const SessionSchema = z.object({ token: z.string() });
type User = z.infer<typeof UserSchema>;

export async function loadUserAndSession(userId: string) {
  const userRes = await fetch(`https://api.example.com/users/${userId}`);
  const userData = await userRes.json();
  // Validation IS present in this function, but it validates a completely
  // different value (`sessionData`), not `userData`, so the `as User` cast
  // below is still effectively untrusted. Flagged as UC002, not UC001,
  // because a validation-shaped call does exist somewhere nearby.
  const user = userData as User;

  const sessionRes = await fetch("https://api.example.com/session");
  const sessionData = await sessionRes.json();
  const session = SessionSchema.parse(sessionData);

  return { user, session };
}
