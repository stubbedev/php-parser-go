<?php
namespace Cake\ORM\Locator;

use Cake\ORM\Table;

interface LocatorInterface
{
    public function get(string $alias, array $options = []): Table;
}
