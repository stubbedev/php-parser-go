<?php

namespace PHPUnit\Framework\MockObject;

use PHPUnit\Framework\MockObject\Builder\InvocationMocker;

interface MockObject extends Stub
{
    /**
     * @return InvocationMocker
     */
    public function expects($invocationRule);
}
