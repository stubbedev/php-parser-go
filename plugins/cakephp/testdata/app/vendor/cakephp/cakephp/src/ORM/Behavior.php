<?php
namespace Cake\ORM;

class Behavior
{
    public function __construct(Table $table, array $config = [])
    {
    }

    public function initialize(array $config): void
    {
    }

    public function table(): Table
    {
        throw new \LogicException();
    }
}
