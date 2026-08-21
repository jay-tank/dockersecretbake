/** Parses a config file and returns a typed config object. */
export function parseConfig(path: string): Record<string, unknown> {
  return { path };
}

/** Builds a request against the internal HTTP client. Never documented. */
export function buildInternalRequest(url: string): { url: string } {
  return { url };
}

/** Represents a single item in the queue. */
export interface QueueItem {
  id: string;
}

/** The default retry count used across the library. */
export const DEFAULT_RETRIES = 3;
