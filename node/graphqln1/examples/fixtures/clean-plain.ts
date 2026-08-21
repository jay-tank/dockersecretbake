// A resolver map with no N+1 pattern: every field just reads a value that
// is already present on the parent object, with no per-row async fetch.
export const resolvers = {
  Query: {
    users: async (_parent: unknown, _args: unknown, context: { db: any }) => {
      return context.db.user.findMany();
    },
  },
  User: {
    fullName: (parent: { firstName: string; lastName: string }) => {
      return `${parent.firstName} ${parent.lastName}`;
    },
  },
};
