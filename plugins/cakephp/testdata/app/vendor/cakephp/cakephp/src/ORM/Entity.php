<?php
namespace Cake\ORM;

use Cake\Datasource\EntityInterface;

class Entity implements EntityInterface
{
    protected array $_fields = [];

    public function &__get(string $field): mixed
    {
        return $this->_fields[$field];
    }

    public function __set(string $field, mixed $value): void
    {
        $this->_fields[$field] = $value;
    }

    public function get(string $field): mixed
    {
        return $this->_fields[$field] ?? null;
    }

    public function set(array|string $field, mixed $value = null, array $options = [])
    {
        return $this;
    }

    public function isNew(): bool
    {
        return true;
    }
}
