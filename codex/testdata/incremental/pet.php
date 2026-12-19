<?php

namespace Zoo;

/** @template T */
abstract class Pet implements Animal
{
    /** @return T */
    public function owner() { return null; }

    public function name() { return 'pet'; }
}
