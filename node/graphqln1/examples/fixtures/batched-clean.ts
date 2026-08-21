import DataLoader from "dataloader";

// Clean: DataLoader is constructed once, at module scope (in real code this
// would typically be per-request, created in the GraphQL context factory),
// and the resolver batches through context.loaders.<name>.load(...) instead
// of issuing a direct per-parent-row query.
export const postsByAuthorLoader = new DataLoader(async (authorIds: readonly string[]) => {
  return [];
});

export const resolvers = {
  User: {
    posts: async (
      parent: { id: string },
      _args: unknown,
      context: { loaders: { posts: DataLoader<string, unknown[]> } },
    ) => {
      return context.loaders.posts.load(parent.id);
    },
  },
};
