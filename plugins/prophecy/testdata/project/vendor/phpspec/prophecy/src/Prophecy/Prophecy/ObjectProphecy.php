<?php

namespace Prophecy\Prophecy;

class ObjectProphecy implements ProphecyInterface
{
    /**
     * @param string $class
     * @return $this
     */
    public function willExtend($class) {}

    /**
     * @param string $interface
     * @return $this
     */
    public function willImplement($interface) {}

    /**
     * @return object
     */
    public function reveal() {}

    /**
     * @return MethodProphecy
     */
    public function __call($methodName, array $arguments) {}
}
