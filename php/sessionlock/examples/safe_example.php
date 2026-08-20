<?php

// Safe: the session is read and released with session_write_close() before
// the outbound HTTP call, so the session file lock is not held during the
// long-running operation. Concurrent requests are free to proceed.
function fetchUserFeed(string $userId): array
{
    session_start();
    $lastFetch = $_SESSION['last_feed_fetch'] ?? null;
    session_write_close();

    $ch = curl_init("https://example.com/api/feed?user={$userId}");
    curl_setopt($ch, CURLOPT_RETURNTRANSFER, true);
    $response = curl_exec($ch);
    curl_close($ch);

    return json_decode($response, true) ?? [];
}

// Also safe: read_and_close releases the lock immediately, before any
// long-running operation would even have a chance to hold it.
function fetchUserFeedReadAndClose(string $userId): array
{
    session_start(['read_and_close' => true]);

    $ch = curl_init("https://example.com/api/feed?user={$userId}");
    curl_setopt($ch, CURLOPT_RETURNTRANSFER, true);
    $response = curl_exec($ch);
    curl_close($ch);

    return json_decode($response, true) ?? [];
}
