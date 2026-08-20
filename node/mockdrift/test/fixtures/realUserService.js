export function getUser(id, includeArchived) {
  return { id, includeArchived };
}

export function deleteUser(id) {
  return id;
}

export const DEFAULT_ROLE = "member";
