<?php

namespace CodeIgniter\Entity;

class Entity
{
    /**
     * @var array<string, string>
     */
    protected $datamap = [];

    /**
     * @var list<string>
     */
    protected $dates = [
        'created_at',
        'updated_at',
        'deleted_at',
    ];

    /**
     * @var array<string, string>
     */
    protected $casts = [];

    /**
     * @var array<string, mixed>
     */
    protected $attributes = [];

    /**
     * @return mixed
     */
    public function __get(string $key)
    {
        return null;
    }

    public function __set(string $key, $value = null)
    {
    }
}
