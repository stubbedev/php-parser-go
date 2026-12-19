<?php

namespace App\Generics;

/**
 * @template TKey of array-key
 * @template-covariant TValue
 */
interface Bag
{
    /** @return Bag<int, TKey> */
    public function keys(): Bag;

    /**
     * @template TMapValue
     * @param callable(TValue, TKey): TMapValue $callback
     * @return Bag<TKey, TMapValue>
     */
    public function map(callable $callback): Bag;
}

/** @param Bag<array-key, mixed> $bag */
function nested(Bag $bag): void
{
    $bag->map(fn ($row) => $bag->map(fn ($cell) => $bag->keys()));
}

/** @template TModel of object */
class Builder
{
}

/** @extends Builder<User> */
class UserBuilder extends Builder
{
}

class Model
{
    /** @return Builder<*> */
    public function builder()
    {
        return new Builder();
    }
}

class User extends Model
{
    public function builder(): UserBuilder
    {
        return new UserBuilder();
    }
}

/** @template T */
final class Stack
{
    /** @var list<T> */
    private array $items = [];

    /** @param T $item */
    public function push(mixed $item): void
    {
        $this->items[] = $item;
    }

    /** @return T|null */
    public function peek(): mixed
    {
        return $this->items[0] ?? null;
    }

    /** @return Stack<T> */
    public function self(): Stack
    {
        return $this;
    }
}

/** @implements \ArrayAccess<string, int> */
class Settings implements \ArrayAccess
{
    /** @var array<string, int> */
    private array $values = [];

    public function offsetExists(mixed $offset): bool
    {
        return isset($this->values[$offset]);
    }

    public function offsetGet(mixed $offset): int
    {
        return $this->values[$offset];
    }

    public function offsetSet(mixed $offset, mixed $value): void
    {
        $this->values[$offset] = $value;
    }

    public function offsetUnset(mixed $offset): void
    {
        unset($this->values[$offset]);
    }

    public function with(string $key, int $value): static
    {
        $copy = clone $this;
        $copy[$key] = $value;
        $copy->offsetUnset('stale');
        return $copy;
    }
}

