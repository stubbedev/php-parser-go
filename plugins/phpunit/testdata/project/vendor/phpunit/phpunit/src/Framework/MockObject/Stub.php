<?php

namespace PHPUnit\Framework\MockObject;

use PHPUnit\Framework\MockObject\Builder\InvocationMocker;

interface Stub
{
    /**
     * @return InvocationMocker
     */
    public function method($constraint);
}
