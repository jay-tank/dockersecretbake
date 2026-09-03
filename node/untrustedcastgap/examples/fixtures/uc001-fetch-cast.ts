interface User {
  id: string;
  email: string;
  role: "admin" | "member";
}

export async function loadUser(userId: string): Promise<User> {
  const res = await fetch(`https://api.example.com/users/${userId}`);
  const data = await res.json();
  // No runtime validation anywhere in this function: the `as User` below is
  // the ONLY "check" performed, and it does nothing at runtime.
  const user = data as User;
  return user;
}
