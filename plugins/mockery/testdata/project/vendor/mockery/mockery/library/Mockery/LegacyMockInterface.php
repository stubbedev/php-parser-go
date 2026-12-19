<?php

namespace Mockery;

interface LegacyMockInterface
{
    /**
     * @return CompositeExpectation|Expectation
     */
    public function shouldReceive(...$methodNames);

    /**
     * @return CompositeExpectation|Expectation
     */
    public function shouldNotReceive(...$methodNames);

    /**
     * @return mixed
     */
    public function shouldHaveReceived($method = null, $args = null);

    /**
     * @return LegacyMockInterface
     */
    public function makePartial();

    /**
     * @return LegacyMockInterface
     */
    public function shouldIgnoreMissing($returnValue = null);

    /**
     * @return LegacyMockInterface
     */
    public function shouldAllowMockingProtectedMethods();
}
