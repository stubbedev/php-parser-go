<?php

namespace PHPUnit\Framework\MockObject;

use PHPUnit\Framework\TestCase;

final class MockBuilder
{
    public function __construct(TestCase $testCase, $type) {}

    /**
     * @return MockObject
     */
    public function getMock() {}

    /**
     * @return MockObject
     */
    public function getMockForAbstractClass() {}

    /**
     * @param string[] $methods
     * @return self
     */
    public function onlyMethods(array $methods) {}

    /**
     * @return $this
     */
    public function disableOriginalConstructor() {}

    /**
     * @param array $arguments
     * @return MockBuilder
     */
    public function setConstructorArgs(array $arguments) {}
}
