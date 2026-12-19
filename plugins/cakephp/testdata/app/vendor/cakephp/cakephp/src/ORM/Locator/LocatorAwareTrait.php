<?php
namespace Cake\ORM\Locator;

use Cake\ORM\Table;

trait LocatorAwareTrait
{
    protected ?string $defaultTable = null;

    public function getTableLocator(): LocatorInterface
    {
        throw new \LogicException();
    }

    public function fetchTable(?string $alias = null, array $options = []): Table
    {
        throw new \LogicException();
    }
}
