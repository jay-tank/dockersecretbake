// A hand-written manual mock, e.g. living at __mocks__/user-service.mjs,
// that was written when getUser() took only an id and deleteUser() didn't
// exist yet. Nobody updated it when the real module grew.

export function getUser(id) {
  return { id };
}

export const DEFAULT_ROLE = "member";

export function legacyFetchUser(id) {
  // The real module removed this years ago; the mock kept it around,
  // so any test still calling it is exercising dead behavior.
  return { id };
}
