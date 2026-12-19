<?php

namespace Mockery;

class CompositeExpectation implements ExpectationInterface
{
    /**
     * @return self
     */
    public function andReturn(...$args) {}
}
