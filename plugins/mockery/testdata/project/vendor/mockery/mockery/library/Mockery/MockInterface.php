<?php

namespace Mockery;

interface MockInterface extends LegacyMockInterface
{
    /**
     * @return mixed
     */
    public function allows($something = []);

    /**
     * @return mixed
     */
    public function expects($something = null);
}
