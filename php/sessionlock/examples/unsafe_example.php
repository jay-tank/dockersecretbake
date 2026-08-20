<?php

// SL001: session_start() is held open across an outbound HTTP call, with no
// session_write_close()/session_abort() anywhere in this function. Every
// other concurrent request for this session (e.g. parallel AJAX calls)
// blocks on the session file lock until this request finishes.
function fetchUserFeed(string $userId): array
{
    session_start();

    $ch = curl_init("https://example.com/api/feed?user={$userId}");
    curl_setopt($ch, CURLOPT_RETURNTRANSFER, true);
    $response = curl_exec($ch);
    curl_close($ch);

    $_SESSION['last_feed_fetch'] = time();

    return json_decode($response, true) ?? [];
}
