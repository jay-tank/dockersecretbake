export function getUser(id, includeArchived) {
  return { id, includeArchived: Boolean(includeArchived) };
}

export function deleteUser(id) {
  return { id, deleted: true };
}

export const DEFAULT_ROLE = "member";
