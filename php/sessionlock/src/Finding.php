<?php

declare(strict_types=1);

namespace SessionLock;

/**
 * A single static-analysis finding.
 */
final class Finding
{
    public function __construct(
        public readonly string $file,
        public readonly int $line,
        public readonly string $code,
        public readonly string $message,
    ) {
    }

    public function toArray(): array
    {
        return [
            'file' => $this->file,
            'line' => $this->line,
            'code' => $this->code,
            'message' => $this->message,
        ];
    }

    public function __toString(): string
    {
        return sprintf('%s:%d: %s %s', $this->file, $this->line, $this->code, $this->message);
    }
}
