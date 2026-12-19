<?php

namespace Mockery;

class Expectation implements ExpectationInterface
{
    /**
     * @return self
     */
    public function andReturn(...$args) {}

    /**
     * @return self
     */
    public function andReturns(...$args) {}

    /**
     * @return self
     */
    public function with(...$args) {}

    /**
     * @return self
     */
    public function once() {}
}
