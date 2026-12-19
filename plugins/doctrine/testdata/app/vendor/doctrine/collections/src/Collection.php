<?php
namespace Doctrine\Common\Collections;

use ArrayAccess;

/**
 * @template TKey of array-key
 * @template T
 * @template-extends ReadableCollection<TKey, T>
 * @template-extends ArrayAccess<TKey, T>
 */
interface Collection extends ReadableCollection, ArrayAccess
{
    /** @phpstan-param T $element */
    public function add(mixed $element): void;
}
