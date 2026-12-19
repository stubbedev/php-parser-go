<?php

namespace CodeIgniter;

/**
 * @phpstan-type row_array array<int|string, float|int|null|object|string|bool>
 */
abstract class BaseModel
{
    /**
     * @var 'array'|'object'|class-string
     */
    protected $returnType = 'array';

    /**
     * @var array<string, string>
     */
    protected array $casts = [];

    /**
     * @param array|int|string|null $id
     *
     * @return ($id is int|string ? object|row_array|null :  list<object|row_array>)
     */
    public function find($id = null)
    {
        return null;
    }

    /**
     * @return list<object|row_array>
     */
    public function findAll(?int $limit = null, int $offset = 0)
    {
        return [];
    }

    /**
     * @return object|row_array|null
     */
    public function first()
    {
        return null;
    }

    /**
     * @return $this
     */
    public function where($key, $value = null)
    {
        return $this;
    }
}
