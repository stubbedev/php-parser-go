<?php

namespace PHPUnit\Framework;

use PHPUnit\Framework\MockObject\MockBuilder;
use PHPUnit\Framework\MockObject\MockObject;
use PHPUnit\Framework\MockObject\Stub;

abstract class TestCase extends Assert
{
    /**
     * @param string $originalClassName
     * @return MockObject
     */
    protected function createMock($originalClassName) {}

    /**
     * @param string $originalClassName
     * @return Stub
     */
    protected static function createStub($originalClassName) {}

    /**
     * @param string $originalClassName
     * @param array $configuration
     * @return MockObject
     */
    protected function createConfiguredMock($originalClassName, array $configuration) {}

    /**
     * @param string $originalClassName
     * @param string[] $methods
     * @return MockObject
     */
    protected function createPartialMock($originalClassName, array $methods) {}

    /**
     * @param string[] $interfaces
     * @return MockObject
     */
    protected function createMockForIntersectionOfInterfaces(array $interfaces) {}

    /**
     * @param string $originalClassName
     * @return MockObject
     */
    protected function getMockForAbstractClass($originalClassName) {}

    /**
     * @param string $className
     * @return MockBuilder
     */
    protected function getMockBuilder($className) {}

    public function once() {}
}
