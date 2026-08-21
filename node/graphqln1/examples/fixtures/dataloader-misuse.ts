import DataLoader from "dataloader";

// GN002: a fresh DataLoader is constructed on every call to this resolver
// instead of once per request (context) or at module scope. This defeats
// DataLoader's batching/caching because each parent row gets its own loader
// with a batch size of one.
export const resolvers = {
  User: {
    posts: async (parent: { id: string }, _args: unknown, context: { db: any }) => {
      const postLoader = new DataLoader(async (ids: readonly string[]) => {
        return context.db.post.findByAuthorIds(ids);
      });
      return postLoader.load(parent.id);
    },
  },
};
