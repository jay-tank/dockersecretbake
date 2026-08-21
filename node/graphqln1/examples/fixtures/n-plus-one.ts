// GN001: for every User parent row, `posts` issues a separate DB query
// keyed on that row's own id, with no DataLoader/batching anywhere in the
// module. This is the classic per-parent-row N+1 shape.
export const resolvers = {
  User: {
    posts: async (parent: { id: string }, _args: unknown, context: { db: any }) => {
      return context.db.post.findMany({ where: { authorId: parent.id } });
    },
    profile: async (root: { id: string }, _args: unknown, context: { db: any }) => {
      return context.db.profile.findOne({ where: { userId: root.id } });
    },
  },
};
