<?php
namespace Doctrine\Common\Collections;

use Countable;
use IteratorAggregate;

/**
 * @template TKey of array-key
 * @template-covariant T
 * @template-extends IteratorAggregate<TKey, T>
 * @template-extends Selectable<TKey, T>
 */
interface ReadableCollection extends Countable, IteratorAggregate, Selectable
{
    public function isEmpty(): bool;

    /** @phpstan-return list<T> */
    public function getValues(): array;

    /** @phpstan-return T|false */
    public function first(): mixed;
}
