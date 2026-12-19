<?php

namespace Prophecy\Prophecy;

class MethodProphecy
{
    /**
     * @return $this
     */
    public function willReturn(...$return) {}

    /**
     * @return $this
     */
    public function shouldBeCalled() {}

    /**
     * @return $this
     */
    public function shouldHaveBeenCalled() {}
}
