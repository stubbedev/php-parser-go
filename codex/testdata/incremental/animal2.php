<?php

namespace Zoo;

interface Animal
{
    /** @return lowercase-string */
    public function name();

    public function legs(): int;
}
