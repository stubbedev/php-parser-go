<?php
namespace Cake\ORM;

use Cake\ORM\Locator\LocatorInterface;

class TableRegistry
{
    public static function getTableLocator(): LocatorInterface
    {
        throw new \LogicException();
    }
}
