<?php

class Broken
{
    /** @return int< */
    public function a() {}

    /** @param list<int, string> $x */
    public function b($x) {}

    /** @extends int */
    public function c() {}
}

/** @extends array */
class WrongParent {}

/** @return self */
function outside() {}
