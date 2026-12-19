<?php
namespace Cake\Datasource;

interface EntityInterface
{
    public function get(string $field): mixed;

    public function set(array|string $field, mixed $value = null, array $options = []);

    public function isNew(): bool;
}
