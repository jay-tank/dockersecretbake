export async function loadRawConfig(): Promise<unknown> {
  const res = await fetch("https://api.example.com/config");
  const data = await res.json();
  // `as const` and `as any` are not claiming a *specific* external shape,
  // so they are intentionally out of scope for this tool.
  const status = "loaded" as const;
  const anything = data as any;
  return { status, anything };
}

export function parseUnknownPayload(raw: string): unknown {
  const parsed = JSON.parse(raw) as unknown;
  return parsed;
}
