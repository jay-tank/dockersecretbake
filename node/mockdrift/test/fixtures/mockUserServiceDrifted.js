export function getUser(id, includeArchived, extraLegacyFlag) {
  return { id, includeArchived, extraLegacyFlag };
}

export const DEFAULT_ROLE = "member";

export function legacyFetchUser(id) {
  return id;
}
