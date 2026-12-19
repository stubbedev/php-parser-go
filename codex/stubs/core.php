<?php

/**
 * @template-covariant TKey
 * @template-covariant TValue
 */
interface Traversable
{
}

/**
 * @template-covariant TKey
 * @template-covariant TValue
 * @extends Traversable<TKey, TValue>
 */
interface Iterator extends Traversable
{
    /** @return TValue */
    public function current(): mixed;

    /** @return TKey */
    public function key(): mixed;
}

/**
 * @template-covariant TKey
 * @template-covariant TValue
 * @extends Traversable<TKey, TValue>
 */
interface IteratorAggregate extends Traversable
{
    /** @return Traversable<TKey, TValue> */
    public function getIterator(): Traversable;
}

/**
 * @template TKey
 * @template TValue
 */
interface ArrayAccess
{
    /** @param TKey $offset */
    public function offsetExists(mixed $offset): bool;

    /**
     * @param TKey $offset
     * @return TValue
     */
    public function offsetGet(mixed $offset): mixed;

    /**
     * @param TKey|null $offset
     * @param TValue $value
     */
    public function offsetSet(mixed $offset, mixed $value): void;

    /** @param TKey $offset */
    public function offsetUnset(mixed $offset): void;
}

/**
 * @template-covariant TKey
 * @template-covariant TValue
 * @template TSend
 * @template-covariant TReturn
 * @implements Iterator<TKey, TValue>
 */
final class Generator implements Iterator
{
    /** @return TValue */
    public function current(): mixed {}

    /** @return TKey */
    public function key(): mixed {}

    /**
     * @param TSend $value
     * @return TValue
     */
    public function send(mixed $value): mixed {}

    /** @return TReturn */
    public function getReturn(): mixed {}
}

/**
 * @template TKey of array-key
 * @template TValue
 * @implements ArrayAccess<TKey, TValue>
 * @implements SeekableIterator<TKey, TValue>
 */
class ArrayIterator implements SeekableIterator, ArrayAccess, Serializable, Countable
{
    /** @param array<TKey, TValue>|object $array */
    public function __construct(array|object $array = [], int $flags = 0) {}

    /** @return TValue */
    public function current(): mixed {}

    /** @return TKey */
    public function key(): string|int|null {}

    /** @return array<TKey, TValue> */
    public function getArrayCopy(): array {}
}

/**
 * @template TKey
 * @template TValue
 * @extends Iterator<TKey, TValue>
 */
interface SeekableIterator extends Iterator
{
}

/**
 * @template TKey of array-key
 * @template TValue
 * @implements IteratorAggregate<TKey, TValue>
 * @implements ArrayAccess<TKey, TValue>
 */
class ArrayObject implements IteratorAggregate, ArrayAccess, Serializable, Countable
{
    /** @param array<TKey, TValue>|object $array */
    public function __construct(array|object $array = [], int $flags = 0, string $iteratorClass = ArrayIterator::class) {}

    /** @return ArrayIterator<TKey, TValue> */
    public function getIterator(): Iterator {}

    /** @return array<TKey, TValue> */
    public function getArrayCopy(): array {}
}

/**
 * @template TObject of object
 * @template TData
 * @implements Iterator<int, TObject>
 * @implements ArrayAccess<TObject, TData>
 */
class SplObjectStorage implements Countable, Iterator, Serializable, ArrayAccess
{
    /**
     * @param TObject $object
     * @param TData $info
     */
    public function attach(object $object, mixed $info = null): void {}

    /** @param TObject $object */
    public function detach(object $object): void {}

    /** @param TObject $object */
    public function contains(object $object): bool {}

    /** @return TObject */
    public function current(): object {}

    /** @return TData */
    public function getInfo(): mixed {}
}

/**
 * @template TValue
 * @implements Iterator<int, TValue>
 * @implements ArrayAccess<int, TValue>
 */
class SplDoublyLinkedList implements Iterator, Countable, ArrayAccess, Serializable
{
    /** @param TValue $value */
    public function push(mixed $value): void {}

    /** @return TValue */
    public function pop(): mixed {}

    /** @return TValue */
    public function shift(): mixed {}

    /** @return TValue */
    public function top(): mixed {}

    /** @return TValue */
    public function bottom(): mixed {}

    /** @return TValue */
    public function current(): mixed {}
}

/**
 * @template TKey of object
 * @template TValue
 * @implements ArrayAccess<TKey, TValue>
 * @implements IteratorAggregate<TKey, TValue>
 */
final class WeakMap implements ArrayAccess, Countable, IteratorAggregate
{
    /** @return Iterator<TKey, TValue> */
    public function getIterator(): Iterator {}
}

/**
 * @template TKey
 * @template TValue
 * @param array<TKey, TValue>|Countable $value
 * @return int<0, max>
 */
function count(Countable|array $value, int $mode = COUNT_NORMAL): int {}

/**
 * @template TKey of array-key
 * @param array<TKey, mixed> $array
 * @return list<TKey>
 */
function array_keys(array $array, mixed $filter_value = null, bool $strict = false): array {}

/**
 * @template TValue
 * @param array<array-key, TValue> $array
 * @return list<TValue>
 */
function array_values(array $array): array {}

/**
 * @template TKey of array-key
 * @template TIn
 * @template TOut
 * @param callable(TIn, mixed...): TOut $callback
 * @param array<TKey, TIn> $array
 * @return (TKey is int<0, max> ? list<TOut> : array<TKey, TOut>)
 */
function array_map(?callable $callback, array $array, array ...$arrays): array {}

/**
 * @template TKey of array-key
 * @template TValue
 * @param array<TKey, TValue> $array
 * @return array<TKey, TValue>
 */
function array_filter(array $array, ?callable $callback = null, int $mode = 0): array {}

/**
 * @template TKey of array-key
 * @template TValue
 * @param array<TKey, TValue> ...$arrays
 * @return (TKey is int ? list<TValue> : array<TKey, TValue>)
 */
function array_merge(array ...$arrays): array {}

/**
 * @template TKey of array-key
 * @template TValue
 * @param array<TKey, TValue> $array
 * @return array<TValue, TKey>
 */
function array_flip(array $array): array {}

/**
 * @template TKey
 * @template TValue
 * @param Traversable<TKey, TValue>|array<TKey, TValue> $iterator
 * @return array<TKey, TValue>
 */
function iterator_to_array(Traversable|array $iterator, bool $preserve_keys = true): array {}

/** @return list<string> */
function explode(string $separator, string $string, int $limit = PHP_INT_MAX): array {}

/** @return int<0, max> */
function strlen(string $string): int {}

/** @phpstan-assert-if-true int $value */
function is_int(mixed $value): bool {}

/** @phpstan-assert-if-true float $value */
function is_float(mixed $value): bool {}

/** @phpstan-assert-if-true string $value */
function is_string(mixed $value): bool {}

/** @phpstan-assert-if-true bool $value */
function is_bool(mixed $value): bool {}

/** @phpstan-assert-if-true array $value */
function is_array(mixed $value): bool {}

/** @phpstan-assert-if-true object $value */
function is_object(mixed $value): bool {}

/** @phpstan-assert-if-true null $value */
function is_null(mixed $value): bool {}

/** @phpstan-assert-if-true numeric $value */
function is_numeric(mixed $value): bool {}

/** @phpstan-assert-if-true scalar $value */
function is_scalar(mixed $value): bool {}

/** @phpstan-assert-if-true iterable $value */
function is_iterable(mixed $value): bool {}

/** @phpstan-assert-if-true callable $value */
function is_callable(mixed $value, bool $syntax_only = false, &$callable_name = null): bool {}

/** @phpstan-assert-if-true resource $value */
function is_resource(mixed $value): bool {}

interface UnitEnum
{
    /** @return list<static> */
    public static function cases(): array;
}

interface BackedEnum extends UnitEnum
{
    /** @return static */
    public static function from(int|string $value): static;

    /** @return static|null */
    public static function tryFrom(int|string $value): ?static;
}
