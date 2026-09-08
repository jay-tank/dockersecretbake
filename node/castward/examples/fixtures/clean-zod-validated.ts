import { z } from "zod";

const UserSchema = z.object({
  id: z.string(),
  email: z.string().email(),
  role: z.enum(["admin", "member"]),
});
type User = z.infer<typeof UserSchema>;

export async function loadUser(userId: string): Promise<User> {
  const res = await fetch(`https://api.example.com/users/${userId}`);
  const data = await res.json();
  // The payload is actually validated at runtime before it is trusted.
  const user = UserSchema.parse(data);
  return user;
}
