<?php

declare(strict_types=1);

namespace IdorGuard;

use PhpParser\Error;
use PhpParser\Node;
use PhpParser\Node\Expr\FuncCall;
use PhpParser\Node\Expr\MethodCall;
use PhpParser\Node\Expr\StaticCall;
use PhpParser\Node\Param;
use PhpParser\Node\Stmt\Class_;
use PhpParser\Node\Stmt\ClassMethod;
use PhpParser\NodeTraverser;
use PhpParser\NodeVisitorAbstract;
use PhpParser\ParserFactory;
use RecursiveDirectoryIterator;
use RecursiveIteratorIterator;

/**
 * IDG001: a controller action receives a route-model-bound Eloquent model
 * (a class-typed parameter) but the method body contains no visible
 * authorization check.
 */
final class Scanner
{
    /**
     * Parameter type names that are common controller dependencies, not
     * route-model-bound Eloquent models -- excluded to avoid false positives.
     */
    public const EXCLUDED_TYPE_SUBSTRINGS = [
        'request',
        'response',
        'redirector',
        'validator',
        'filesystemadapter',
        'uploadedfile',
        'carbon',
        'closure',
        'collection',
        'view',
        'jsonresponse',
    ];

    /**
     * Function calls that count as a visible authorization signal anywhere
     * in the method body.
     */
    public const AUTH_FUNCTIONS = [
        'abort_unless',
        'abort_if',
    ];

    /**
     * Method-call names (e.g. `$this->authorize(...)`, `$user->can(...)`)
     * that count as a visible authorization signal.
     */
    public const AUTH_METHOD_CALLS = [
        'authorize',
        'authorizeforuser',
        'can',
        'cannot',
        'denies',
        'allows',
    ];

    /**
     * Static-call classes (e.g. `Gate::allows(...)`) that count as a
     * visible authorization signal.
     */
    public const AUTH_STATIC_CLASSES = [
        'gate',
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

        $classCollector = new class extends NodeVisitorAbstract {
            /** @var Class_[] */
            public array $classes = [];

            public function enterNode(Node $node)
            {
                if ($node instanceof Class_) {
                    $this->classes[] = $node;
                }
                return null;
            }
        };

        $traverser = new NodeTraverser();
        $traverser->addVisitor($classCollector);
        $traverser->traverse($ast);

        foreach ($classCollector->classes as $class) {
            if (!self::looksLikeController($class)) {
                continue;
            }

            foreach ($class->getMethods() as $method) {
                $finding = self::analyzeMethod($method, $filename);
                if ($finding !== null) {
                    $findings[] = $finding;
                }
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
     * A class "looks like" a Laravel controller if its name ends with
     * `Controller` or it extends a class whose name ends with `Controller`.
     */
    private static function looksLikeController(Class_ $class): bool
    {
        if ($class->name !== null && str_ends_with($class->name->toString(), 'Controller')) {
            return true;
        }

        if ($class->extends !== null && str_ends_with($class->extends->toString(), 'Controller')) {
            return true;
        }

        return false;
    }

    private static function analyzeMethod(ClassMethod $method, string $filename): ?Finding
    {
        if (!$method->isPublic() || $method->isAbstract() || $method->isStatic()) {
            return null;
        }

        $methodName = $method->name->toString();
        if (str_starts_with($methodName, '__')) {
            return null;
        }

        $modelParam = self::findModelBoundParam($method->params);
        if ($modelParam === null) {
            return null;
        }

        if ($method->stmts === null) {
            // Abstract/interface method with no body -- nothing to check.
            return null;
        }

        if (self::hasAuthorizationSignal($method->stmts)) {
            return null;
        }

        return new Finding(
            $filename,
            $method->getLine(),
            'IDG001',
            sprintf(
                'Method %s() receives a route-model-bound parameter ($%s) but has no '
                . 'visible authorization check (no ->authorize(), Gate::, ->can()/->cannot(), '
                . 'or abort_if()/abort_unless() call) in its body.',
                $methodName,
                self::paramName($modelParam)
            )
        );
    }

    private static function findModelBoundParam(array $params): ?Param
    {
        foreach ($params as $param) {
            if (!$param instanceof Param) {
                continue;
            }

            $type = $param->type;

            // Nullable types wrap the real type node.
            if ($type instanceof Node\NullableType) {
                $type = $type->type;
            }

            // Union/intersection types are not a single unambiguous model
            // binding -- skip rather than guess.
            if (!$type instanceof Node\Name) {
                continue;
            }

            $typeName = strtolower($type->toString());

            $excluded = false;
            foreach (self::EXCLUDED_TYPE_SUBSTRINGS as $needle) {
                if (str_contains($typeName, $needle)) {
                    $excluded = true;
                    break;
                }
            }

            if ($excluded) {
                continue;
            }

            return $param;
        }

        return null;
    }

    private static function paramName(Param $param): string
    {
        $var = $param->var;
        if ($var instanceof Node\Expr\Variable && is_string($var->name)) {
            return $var->name;
        }

        return '?';
    }

    /**
     * @param Node\Stmt[] $stmts
     */
    private static function hasAuthorizationSignal(array $stmts): bool
    {
        $found = new class {
            public bool $value = false;
        };

        $visitor = new class ($found) extends NodeVisitorAbstract {
            public function __construct(private $found)
            {
            }

            public function enterNode(Node $node)
            {
                if ($this->found->value) {
                    return null;
                }

                if ($node instanceof FuncCall && $node->name instanceof Node\Name) {
                    $name = strtolower($node->name->toString());
                    if (in_array($name, Scanner::AUTH_FUNCTIONS, true)) {
                        $this->found->value = true;
                        return null;
                    }
                }

                if ($node instanceof MethodCall && $node->name instanceof Node\Identifier) {
                    $name = strtolower($node->name->toString());
                    if (in_array($name, Scanner::AUTH_METHOD_CALLS, true)) {
                        $this->found->value = true;
                        return null;
                    }
                }

                if ($node instanceof StaticCall && $node->class instanceof Node\Name) {
                    $className = strtolower($node->class->toString());
                    foreach (Scanner::AUTH_STATIC_CLASSES as $needle) {
                        if (str_contains($className, $needle)) {
                            $this->found->value = true;
                            return null;
                        }
                    }
                }

                return null;
            }
        };

        $traverser = new NodeTraverser();
        $traverser->addVisitor($visitor);
        $traverser->traverse($stmts);

        return $found->value;
    }
}
