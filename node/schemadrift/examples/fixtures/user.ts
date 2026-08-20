import { z } from "zod";

export const UserSchema = z.object({
  id: z.string(),
  name: z.string(),
  age: z.number().optional(),
  role: z.enum(["admin", "member"]),
});

// Drifted: `email` exists here but was never added to UserSchema above,
// and `role` widened to a plain string instead of staying in sync.
export interface User {
  id: string;
  name: string;
  age?: number;
  role: string;
  email: string;
}
