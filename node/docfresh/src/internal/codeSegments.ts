export interface CodeSegment {
  text: string;
  line: number;
}

/**
 * Walks markdown line-by-line and extracts only the text that lives inside
 * code — fenced code blocks (``` ... ``` or ~~~ ... ~~~) and inline code
 * spans (`...`). Restricting rules to code-formatted text is a deliberate
 * false-positive guard: prose mentioning a word in passing should never be
 * flagged, only concrete instructional snippets.
 */
export function extractCodeSegments(markdown: string): CodeSegment[] {
  const segments: CodeSegment[] = [];
  const lines = markdown.split("\n");
  let inFence = false;

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    const lineNumber = i + 1;
    const fenceMatch = /^\s*(```|~~~)/.exec(line);

    if (fenceMatch) {
      inFence = !inFence;
      continue;
    }

    if (inFence) {
      segments.push({ text: line, line: lineNumber });
      continue;
    }

    const inlineRe = /`([^`]+)`/g;
    let match: RegExpExecArray | null;
    while ((match = inlineRe.exec(line)) !== null) {
      segments.push({ text: match[1], line: lineNumber });
    }
  }

  return segments;
}
