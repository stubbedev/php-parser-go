<?php

namespace App;

/**
 * @template-covariant T
 * @extends \IteratorAggregate<int, T>
 */
interface Collection extends \IteratorAggregate
{
    /** @return T|null */
    public function first();

    /** @param T $item */
    public function add($item): static;
}

/**
 * @template TKey of array-key
 * @template TValue
 * @implements Collection<TValue>
 */
abstract class Base implements Collection
{
    /** @var array<TKey, TValue> */
    protected array $items = [];

    public function first() { return null; }

    public function add($item): static { return $this; }

    /** @return array<TKey, TValue> */
    public function all(): array { return $this->items; }

    private function secret(): void {}
}

/**
 * @extends Base<int, User>
 */
final class Users extends Base
{
    use Sorts, Filters {
        Sorts::sort insteadof Filters;
        Filters::sort as protected filterSort;
    }

    public function first(): ?User { return null; }
}

trait Sorts
{
    /** @return list<self> */
    public function sort(): array { return []; }
}

trait Filters
{
    public function sort(): int { return 0; }

    public function filter(): static { return $this; }
}

class User {}

/**
 * @property-read int $count
 * @method Users all()
 * @method void reset()
 */
class Magic extends Users {}

/** @template TItem */
trait Holds
{
    /** @return TItem */
    public function held() { return null; }
}

class Shelf
{
    /** @use Holds<User> */
    use Holds;

    /** @return Base<int, User> */
    public function items() { return new Users(); }

    /** @return Base<int, User> */
    public function rows() { return new Users(); }
}

class Cupboard extends Shelf
{
    public function items(): Users { return new Users(); }

    public function rows(): Base { return new Users(); }
}
