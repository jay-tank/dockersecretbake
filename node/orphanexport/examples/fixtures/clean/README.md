# clean-example

A tiny example library where every export is documented.

## Usage

```ts
import { add, Logger } from "clean-example";

const logger = new Logger();
logger.log(String(add(1, 2)));
```

- `add(a, b)` adds two numbers.
- `Logger` is a minimal logging class.
- `LoggerOptions` configures the logger's level.
