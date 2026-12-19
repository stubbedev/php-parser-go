<?php
namespace Cake\Controller;

use Cake\ORM\Locator\LocatorAwareTrait;

class Controller
{
    use LocatorAwareTrait;

    public function initialize(): void
    {
    }

    public function loadComponent(string $name, array $config = []): Component
    {
        throw new \LogicException();
    }

    /**
     * @return \Cake\Controller\Component|\Cake\ORM\Table|null
     */
    public function __get(string $name): mixed
    {
        return null;
    }

    public function set(array|string $name, mixed $value = null)
    {
        return $this;
    }
}
