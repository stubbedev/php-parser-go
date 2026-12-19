<?php

namespace Mockery;

interface ExpectationInterface
{
    /**
     * @return self
     */
    public function andReturn(...$args);
}
