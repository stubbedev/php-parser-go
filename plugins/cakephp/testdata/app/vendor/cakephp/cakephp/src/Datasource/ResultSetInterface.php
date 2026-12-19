<?php
namespace Cake\Datasource;

/**
 * @template TKey
 * @template-covariant TValue
 * @extends \IteratorAggregate<TKey, TValue>
 */
interface ResultSetInterface extends \IteratorAggregate, \Countable
{
    /**
     * @return TValue|null
     */
    public function first(): mixed;

    /**
     * @return array<TKey, TValue>
     */
    public function toArray(bool $keepKeys = true): array;
}
