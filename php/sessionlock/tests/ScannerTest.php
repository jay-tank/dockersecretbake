<?php

declare(strict_types=1);

namespace SessionLock\Tests;

use PHPUnit\Framework\TestCase;
use SessionLock\Scanner;

final class ScannerTest extends TestCase
{
    public function testFlagsSessionHeldAcrossCurlExec(): void
    {
        $source = <<<'PHP'
<?php
function fetchFeed() {
    session_start();
    $result = curl_exec($ch);
    return $result;
}
PHP;

        $findings = Scanner::scanSource($source, 'test.php');

        $this->assertCount(1, $findings);
        $this->assertSame('SL001', $findings[0]->code);
    }

    public function testNoFindingWhenNoSessionStartAtAll(): void
    {
        // False-positive-avoidance: a long-running-operation signal with NO
        // session_start() anywhere in the function must produce zero
        // findings, even though curl_exec() is present.
        $source = <<<'PHP'
<?php
function fetchFeed() {
    $result = curl_exec($ch);
    return $result;
}
PHP;

        $findings = Scanner::scanSource($source, 'test.php');

        $this->assertSame([], $findings);
    }

    public function testCleanExampleSessionStartWithShortWorkOnly(): void
    {
        $source = <<<'PHP'
<?php
function readName() {
    session_start();
    $name = $_SESSION['name'] ?? 'guest';
    return $name;
}
PHP;

        $findings = Scanner::scanSource($source, 'test.php');

        $this->assertSame([], $findings);
    }

    public function testNoFindingWhenSessionWriteCloseCalledBeforeLongOp(): void
    {
        $source = <<<'PHP'
<?php
function fetchFeed() {
    session_start();
    $userId = $_SESSION['user_id'];
    session_write_close();
    $result = curl_exec($ch);
    return $result;
}
PHP;

        $findings = Scanner::scanSource($source, 'test.php');

        $this->assertSame([], $findings);
    }

    public function testFlagsWhenCloseCalledAfterLongOpTooLateToMatter(): void
    {
        // Ordering regression test: session_write_close() appears in the
        // function, but AFTER the curl_exec() call -- so the lock was still
        // held for the entire duration of the long-running operation. Prior
        // to the ordering fix, the mere presence of a close call anywhere in
        // the function suppressed this finding (a false negative on exactly
        // the pattern SL001 exists to catch).
        $source = <<<'PHP'
<?php
function handler() {
    session_start();
    curl_exec($ch);
    session_write_close();
}
PHP;

        $findings = Scanner::scanSource($source, 'test.php');

        $this->assertCount(1, $findings);
        $this->assertSame('SL001', $findings[0]->code);
    }

    public function testNoFindingWhenSessionAbortCalled(): void
    {
        $source = <<<'PHP'
<?php
function fetchFeed() {
    session_start();
    session_abort();
    $result = curl_exec($ch);
    return $result;
}
PHP;

        $findings = Scanner::scanSource($source, 'test.php');

        $this->assertSame([], $findings);
    }

    public function testNoFindingWhenReadAndCloseTrue(): void
    {
        $source = <<<'PHP'
<?php
function fetchFeed() {
    session_start(['read_and_close' => true]);
    $result = curl_exec($ch);
    return $result;
}
PHP;

        $findings = Scanner::scanSource($source, 'test.php');

        $this->assertSame([], $findings);
    }

    public function testFlagsSleepAsLongOpSignal(): void
    {
        $source = <<<'PHP'
<?php
function slowJob() {
    session_start();
    sleep(5);
}
PHP;

        $findings = Scanner::scanSource($source, 'test.php');

        $this->assertCount(1, $findings);
    }

    public function testFlagsFileGetContentsWithUrlArgument(): void
    {
        $source = <<<'PHP'
<?php
function fetchPage() {
    session_start();
    $data = file_get_contents('https://example.com/data');
}
PHP;

        $findings = Scanner::scanSource($source, 'test.php');

        $this->assertCount(1, $findings);
    }

    public function testDoesNotFlagFileGetContentsWithLocalPath(): void
    {
        $source = <<<'PHP'
<?php
function readFile() {
    session_start();
    $data = file_get_contents('/var/www/data.txt');
}
PHP;

        $findings = Scanner::scanSource($source, 'test.php');

        $this->assertSame([], $findings);
    }

    public function testFlagsHttpClientMethodCallSignal(): void
    {
        $source = <<<'PHP'
<?php
function fetchFromApi($client) {
    session_start();
    $response = $client->sendRequest($req);
}
PHP;

        $findings = Scanner::scanSource($source, 'test.php');

        $this->assertCount(1, $findings);
    }

    public function testScopingDoesNotCrossFunctionBoundaries(): void
    {
        // session_start() in one function, curl_exec() in a sibling
        // function -- must not cross-pollinate into a finding.
        $source = <<<'PHP'
<?php
function readSession() {
    session_start();
    return $_SESSION['x'] ?? null;
}

function fetchRemote() {
    return curl_exec($ch);
}
PHP;

        $findings = Scanner::scanSource($source, 'test.php');

        $this->assertSame([], $findings);
    }

    public function testScanPathScansDirectoryRecursively(): void
    {
        $dir = sys_get_temp_dir() . '/sessionlock_test_' . uniqid();
        mkdir($dir);
        mkdir($dir . '/nested');

        file_put_contents($dir . '/unsafe.php', <<<'PHP'
<?php
function fetchFeed() {
    session_start();
    curl_exec($ch);
}
PHP);

        file_put_contents($dir . '/nested/clean.php', <<<'PHP'
<?php
function ok() {
    session_start();
    return $_SESSION['x'] ?? null;
}
PHP);

        try {
            $findings = Scanner::scanPath($dir);
            $this->assertCount(1, $findings);
        } finally {
            unlink($dir . '/unsafe.php');
            unlink($dir . '/nested/clean.php');
            rmdir($dir . '/nested');
            rmdir($dir);
        }
    }
}
