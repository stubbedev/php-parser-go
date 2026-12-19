<?php

namespace PHPUnit\Framework\MockObject\Builder;

final class InvocationMocker
{
    /**
     * @return self
     */
    public function willReturn($value, ...$nextValues) {}

    /**
     * @return self
     */
    public function with(...$arguments) {}
}
