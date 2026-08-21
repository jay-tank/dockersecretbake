# leaky-example

A tiny example library used to demonstrate `orphanexport` finding gaps.

## Usage

```ts
import { parseConfig } from "leaky-example";

const config = parseConfig("./config.json");
```

`parseConfig` reads a config file. A `QueueItem` describes one queue entry.

That's the whole public API covered in this document.
