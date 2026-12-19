<?php

namespace Illuminate\Foundation\Testing\Concerns;

trait InteractsWithContainer
{
    /**
     * @param  string  $abstract
     * @param  \Closure|null  $mock
     * @return \Mockery\MockInterface
     */
    protected function mock($abstract, ?\Closure $mock = null) {}

    /**
     * @param  string  $abstract
     * @param  \Closure|null  $mock
     * @return \Mockery\MockInterface
     */
    protected function partialMock($abstract, ?\Closure $mock = null) {}

    /**
     * @param  string  $abstract
     * @param  \Closure|null  $mock
     * @return \Mockery\MockInterface
     */
    protected function spy($abstract, ?\Closure $mock = null) {}
}
