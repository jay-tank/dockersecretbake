<?php

declare(strict_types=1);

namespace SessionLock;

/**
 * Text / JSON rendering of Finding lists.
 */
final class Render
{
    /**
     * @param Finding[] $findings
     */
    public static function text(array $findings): string
    {
        if ($findings === []) {
            return "sessionlock: 0 finding(s).\n";
        }

        $lines = [];
        foreach ($findings as $finding) {
            $lines[] = (string) $finding;
        }
        $lines[] = '';
        $lines[] = sprintf('sessionlock: %d finding(s).', count($findings));

        return implode("\n", $lines) . "\n";
    }

    /**
     * @param Finding[] $findings
     */
    public static function json(array $findings): string
    {
        $data = array_map(static fn (Finding $f) => $f->toArray(), $findings);

        return json_encode($data, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES) . "\n";
    }
}
