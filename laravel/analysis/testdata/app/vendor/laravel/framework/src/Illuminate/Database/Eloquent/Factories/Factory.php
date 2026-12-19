<?php
namespace Illuminate\Database\Eloquent\Factories;

/**
 * @template TModel of \Illuminate\Database\Eloquent\Model
 */
abstract class Factory
{
    /** @return static */
    public function count(?int $count)
    {
        return $this;
    }

    /** @return \Illuminate\Database\Eloquent\Collection<int, TModel>|TModel */
    public function create($attributes = [])
    {
    }
}
