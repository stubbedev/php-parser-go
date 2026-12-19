<?php

namespace Mockery;

class HigherOrderMessage
{
    /**
     * @return Expectation|ExpectationInterface|HigherOrderMessage
     */
    public function __call($method, $args) {}
}
