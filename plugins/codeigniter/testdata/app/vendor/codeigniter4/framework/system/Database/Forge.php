<?php

namespace CodeIgniter\Database;

class Forge
{
    /**
     * @param array|string $fields
     *
     * @return $this
     */
    public function addField($fields)
    {
        return $this;
    }

    /**
     * @return $this
     */
    public function addKey($key, bool $primary = false, bool $unique = false)
    {
        return $this;
    }

    public function createTable(string $table, bool $ifNotExists = false, array $attributes = []): bool
    {
        return true;
    }
}
