<?php

namespace Prophecy\PhpUnit;

use Prophecy\Prophecy\ObjectProphecy;

trait ProphecyTrait
{
    /**
     * @param string|null $classOrInterface
     * @return ObjectProphecy
     */
    protected function prophesize($classOrInterface = null) {}
}
