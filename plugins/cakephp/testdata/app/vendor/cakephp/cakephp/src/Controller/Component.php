<?php
namespace Cake\Controller;

class Component
{
    public function initialize(array $config): void
    {
    }

    public function __get(string $name): ?Component
    {
        return null;
    }
}
