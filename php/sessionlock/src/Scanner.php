<?php

declare(strict_types=1);

namespace SessionLock;

use PhpParser\Error;
use PhpParser\Node;
use PhpParser\Node\Expr\MethodCall;
use PhpParser\Node\Expr\FuncCall;
use PhpParser\Node\Expr\Closure;
use PhpParser\Node\Expr\ArrowFunction;
use PhpParser\Node\Stmt\ClassMethod;
use PhpParser\Node\Stmt\Function_;
use PhpParser\Node\Scalar\String_;
use PhpParser\NodeTraverser;
use PhpParser\NodeVisitorAbstract;
use PhpParser\ParserFactory;
use RecursiveDirectoryIterator;
use RecursiveIteratorIterator;

/**
 * SL001: session_start() held across a long-running operation without a
 * matching session_write_close()/session_abort() in the same function.
 */
final class Scanner
{
    public const LONG_OP_FUNCTIONS = [
        'curl_exec',
        'sleep',
        'usleep',
        'exec',
        'shell_exec',
    ];

    public const CLOSE_FUNCTIONS = [
        'session_write_close',
        'session_abort',
    ];

    /**
     * @return Finding[]
     */
    public static function scanSource(string $source, string $filename): array
    {
        $parser = (new ParserFactory())->createForNewestSupportedVersion();

        try {
            $ast = $parser->parse($source);
        } catch (Error) {
            return [];
        }

        if ($ast === null) {
            return [];
        }

        $findings = [];

        // Collect every function-like node in the file (functions, methods,
        // closures, arrow functions) — each is analyzed as its own scope.
        $functionLikeNodes = [];
        $collector = new class ($functionLikeNodes) extends NodeVisitorAbstract {
            public array $nodes = [];

            public function enterNode(Node $node)
            {
                if (self::isFunctionLike($node)) {
                    $this->nodes[] = $node;
                }
                return null;
            }

            private static function isFunctionLike(Node $node): bool
            {
                return $node instanceof Function_
                    || $node instanceof ClassMethod
                    || $node instanceof Closure
                    || $node instanceof ArrowFunction;
            }
        };

        $traverser = new NodeTraverser();
        $traverser->addVisitor($collector);
        $traverser->traverse($ast);

        foreach ($collector->nodes as $node) {
            $finding = self::analyzeScope($node, $filename);
            if ($finding !== null) {
                $findings[] = $finding;
            }
        }

        return $findings;
    }

    /**
     * @return Finding[]
     */
    public static function scanPath(string $path): array
    {
        $findings = [];

        if (is_file($path)) {
            $findings = self::scanFile($path);
        } elseif (is_dir($path)) {
            $iterator = new RecursiveIteratorIterator(
                new RecursiveDirectoryIterator($path, RecursiveDirectoryIterator::SKIP_DOTS)
            );

            $files = [];
            foreach ($iterator as $fileInfo) {
                if ($fileInfo->isFile() && strtolower($fileInfo->getExtension()) === 'php') {
                    $files[] = $fileInfo->getPathname();
                }
            }
            sort($files);

            foreach ($files as $file) {
                $findings = [...$findings, ...self::scanFile($file)];
            }
        }

        return $findings;
    }

    /**
     * @return Finding[]
     */
    private static function scanFile(string $path): array
    {
        $source = file_get_contents($path);
        if ($source === false) {
            return [];
        }

        return self::scanSource($source, $path);
    }

    /**
     * Analyze a single function-like node's own scope (not descending into
     * nested function-like nodes, so signals never cross scope boundaries).
     */
    private static function analyzeScope(Node $scopeNode, string $filename): ?Finding
    {
        $stmts = $scopeNode->stmts ?? null;

        if ($stmts === null) {
            // Arrow functions have a single expression, not a stmts array.
            if ($scopeNode instanceof ArrowFunction) {
                $stmts = [$scopeNode->expr];
            } else {
                return null;
            }
        }

        // Single-pass, order-sensitive state machine: `lockHeld` becomes true
        // on a lock-acquiring session_start() and false on a close call. A
        // long-op call is only flagged if it is encountered while the lock
        // is believed held at that point in the (source-order) walk. This
        // fixes a false negative where a close call appearing anywhere in
        // the function -- even AFTER the long-op call, too late to matter --
        // used to suppress the finding.
        $state = new class {
            public bool $lockHeld = false;
            public ?Finding $finding = null;
        };

        $visitor = new class ($state, $scopeNode, $filename) extends NodeVisitorAbstract {
            public function __construct(private $state, private Node $root, private string $filename)
            {
            }

            public function enterNode(Node $node)
            {
                // Don't descend into nested function-like scopes — they are
                // analyzed independently as their own scopes.
                if ($node !== $this->root && Scanner::isFunctionLikeNode($node)) {
                    return NodeTraverser::DONT_TRAVERSE_CHILDREN;
                }

                // Once a finding has been recorded for this scope, no need
                // to keep mutating state (first violation wins, matching
                // prior single-finding-per-scope behavior).
                if ($this->state->finding !== null) {
                    return null;
                }

                if ($node instanceof FuncCall && $node->name instanceof Node\Name) {
                    $name = strtolower($node->name->toString());

                    if ($name === 'session_start') {
                        if (!Scanner::hasReadAndCloseTrue($node)) {
                            $this->state->lockHeld = true;
                        }
                    } elseif (in_array($name, Scanner::LONG_OP_FUNCTIONS, true)) {
                        if ($this->state->lockHeld) {
                            $this->state->finding = Scanner::makeFinding($this->filename, $node);
                        }
                    } elseif ($name === 'file_get_contents') {
                        if ($this->state->lockHeld && Scanner::hasUrlLikeArgument($node)) {
                            $this->state->finding = Scanner::makeFinding($this->filename, $node);
                        }
                    } elseif (in_array($name, Scanner::CLOSE_FUNCTIONS, true)) {
                        $this->state->lockHeld = false;
                    }
                }

                if ($node instanceof MethodCall && $node->name instanceof Node\Identifier) {
                    $methodName = strtolower($node->name->toString());
                    if ($this->state->lockHeld && preg_match('/(request|fetch|http)/', $methodName) === 1) {
                        $this->state->finding = Scanner::makeFinding($this->filename, $node);
                    }
                }

                return null;
            }
        };

        $traverser = new NodeTraverser();
        $traverser->addVisitor($visitor);
        $traverser->traverse($stmts);

        return $state->finding;
    }

    /**
     * @internal used by the inline visitor above
     */
    public static function makeFinding(string $filename, Node $longOpNode): Finding
    {
        return new Finding(
            $filename,
            $longOpNode->getLine(),
            'SL001',
            'session_start() is held across a long-running operation in this function '
            . 'with no session_write_close()/session_abort() call before it -- concurrent '
            . 'requests for the same session will block until this request finishes.'
        );
    }

    /**
     * @internal used by the inline visitor above
     */
    public static function isFunctionLikeNode(Node $node): bool
    {
        return $node instanceof Function_
            || $node instanceof ClassMethod
            || $node instanceof Closure
            || $node instanceof ArrowFunction;
    }

    /**
     * @internal used by the inline visitor above
     */
    public static function hasReadAndCloseTrue(FuncCall $call): bool
    {
        foreach ($call->args as $arg) {
            if (!$arg instanceof Node\Arg) {
                continue;
            }

            $value = $arg->value;
            if (!$value instanceof Node\Expr\Array_) {
                continue;
            }

            foreach ($value->items as $item) {
                if ($item === null || $item->key === null) {
                    continue;
                }

                if (!$item->key instanceof String_) {
                    continue;
                }

                if (strtolower($item->key->value) !== 'read_and_close') {
                    continue;
                }

                if ($item->value instanceof Node\Expr\ConstFetch
                    && strtolower($item->value->name->toString()) === 'true'
                ) {
                    return true;
                }
            }
        }

        return false;
    }

    /**
     * @internal used by the inline visitor above
     */
    public static function hasUrlLikeArgument(FuncCall $call): bool
    {
        if (count($call->args) === 0) {
            return false;
        }

        $firstArg = $call->args[0];
        if (!$firstArg instanceof Node\Arg) {
            return false;
        }

        $value = $firstArg->value;

        if ($value instanceof String_) {
            return preg_match('#^[a-zA-Z][a-zA-Z0-9+.\-]*://#', $value->value) === 1;
        }

        // Non-literal argument (variable, concatenation, etc.) -- treat as
        // potentially URL-like since we cannot statically resolve it, unless
        // it is a scalar we can be sure is not URL-like. Being conservative
        // here matches the "long-running operation signal" intent.
        if ($value instanceof Node\Scalar) {
            return false;
        }

        return true;
    }
}
