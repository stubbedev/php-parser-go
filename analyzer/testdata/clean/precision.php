<?php

namespace Precision;

use Traversable;

class Node
{
    public string $name = '';

    public function label(): string
    {
        return $this->name;
    }
}

interface Application
{
}

class Fluent
{
    public function __construct(public Application $app)
    {
    }

    /** @return static */
    public static function make(): static
    {
        return self::build();
    }

    /** @return static */
    public static function build(): static
    {
        return new static(new class () implements Application {});
    }

    public function configured(): mixed
    {
        if (isset($this->app->config['view'])) {
            return $this->app->config['view'];
        }
        return null;
    }
}

trait Matches
{
    public function attempt(): mixed
    {
        if ($this instanceof Application) {
            return $this->hostOnly();
        }
        foreach ($this->glob('*', $resource) as $file) {
            echo $file;
        }
        return $resource;
    }
}

function byReferenceInBranches(bool $again, string $subject): string
{
    if ($again) {
        preg_match('/a/', $subject, $matches);
    }
    preg_match('/b/', $subject, $matches);
    return $matches[0] ?? '';
}

function tryFinally(callable $make): mixed
{
    try {
        $result = $make();
    } finally {
        echo 'done';
    }
    return $result;
}

function doWhile(array $tokens): mixed
{
    $i = 0;
    do {
        $token = $tokens[$i++];
    } while ($token === null);
    return $token;
}

function fallthrough(string $method): array
{
    switch ($method) {
        case 'POST':
        case 'PUT':
            $query = [];
            break;
        default:
            $query = ['method' => $method];
            break;
    }
    return $query;
}

function returningDefault(string $driver): ?string
{
    switch (true) {
        case $driver === 'mysql':
            $sql = 'replace';
            break;
        case $driver === 'sqlite':
            $sql = 'insert or replace';
            break;
        default:
            return null;
    }
    return $sql;
}

function notEmpty(array $groups): array
{
    if ($groups !== []) {
        $next = $groups;
    }
    if (!empty($next)) {
        return $next;
    }
    return [];
}

function issetDefines(bool $flag): mixed
{
    if ($flag) {
        $value = 1;
    }
    return isset($value) ? $value : null;
}

/** @param list<string> $files */
function continues(array $files): void
{
    foreach ($files as $file) {
        if (!class_exists($name = 'Precision\\' . $file)) {
            continue;
        }
        echo $name;
    }
}

function loopExit(array $table, int $state): int
{
    while (!($state > 0) || ($action = $table[$state]) === 0) {
        $state--;
    }
    return $action;
}

function stringCallable(bool $all, string $subject): array
{
    $match = $all ? 'preg_match_all' : 'preg_match';
    $match('/a/', $subject, $matches);
    return $matches;
}

function guards(): mixed
{
    if (\function_exists('some_extension_function')) {
        some_extension_function();
    }
    $value = \function_exists('other_extension_function') ? other_extension_function() : null;
    if (\defined('SOME_EXTENSION_CONSTANT')) {
        echo SOME_EXTENSION_CONSTANT;
    }
    if (!class_exists(\Missing\Library::class)) {
        throw new \RuntimeException('missing');
    }
    return [$value, new \Missing\Library()];
}

function asserted(mixed $node): string
{
    assert($node instanceof Node);
    return $node->label();
}

function isNull(?string $text): string
{
    return is_null($text) ? '' : strtoupper($text);
}

function switchTrue(mixed $connection): string
{
    switch (true) {
        case !\is_string($connection):
            throw new \InvalidArgumentException('not a string');
        case str_starts_with($connection, 'file://'):
            return substr($connection, 7);
    }
    return $connection;
}

function plainArrayKeys(array $headers): void
{
    foreach ($headers as $key => $values) {
        echo strtoupper($key);
    }
}

function assignedInCall(): string
{
    if (!is_null($class = \Precision\maybeClass())) {
        return strtoupper($class);
    }
    return '';
}

function maybeClass(): ?string
{
    return null;
}

function shortTernary(string|false $dsn, string $path): string
{
    return strtoupper($dsn ?: $path);
}

function doWhileCondition(string $locale): void
{
    do {
        echo $locale;
    } while (false !== $locale = strstr($locale, '_', true));
}

/** @param array<Node|null> $parts */
function dimPaths(array $parts): string
{
    if ($parts[0] instanceof Node && $parts[0]->name !== '') {
        return $parts[0]->label();
    }
    return '';
}

function coalescedCompare(?string $query): string
{
    if ('' === ($query ?? '')) {
        return '';
    }
    return strtoupper($query);
}

function coalesceAssign(?string $mime, string $fallback): ?string
{
    if (!$mime ??= $fallback) {
        return null;
    }
    return strtoupper($mime);
}

/** @param iterable<string> $replace */
function iterables(iterable $replace): ?string
{
    if ($replace instanceof Traversable) {
        $replace = iterator_to_array($replace);
    }
    return array_shift($replace);
}

/** @return non-empty-string|'' */
function coveredUnion(array $classes): string
{
    return implode(' ', $classes);
}

/** @return string|null */
function emptyReturn(bool $none)
{
    if ($none) {
        return;
    }
    return 'value';
}

/**
 * @template TValue
 * @param TValue|\Closure(): TValue $value
 * @return TValue
 */
function value(mixed $value): mixed
{
    return $value instanceof \Closure ? $value() : $value;
}

/**
 * @template TDefault
 * @param TDefault|\Closure(): TDefault $default
 * @return TDefault|int
 */
function first(array $array, mixed $default = null): mixed
{
    if ($array === []) {
        return value($default);
    }
    return 1;
}

function objectIsset(mixed $job): mixed
{
    return is_object($job) && isset($job->connection) ? $job->connection : null;
}
