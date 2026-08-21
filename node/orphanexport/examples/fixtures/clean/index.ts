/** Adds two numbers. */
export function add(a: number, b: number): number {
  return a + b;
}

/** A minimal logger. */
export class Logger {
  log(message: string): void {
    console.log(message);
  }
}

/** Options accepted by the logger. */
export interface LoggerOptions {
  level: "info" | "warn" | "error";
}
