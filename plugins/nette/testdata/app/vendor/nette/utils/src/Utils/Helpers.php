<?php

namespace Nette\Utils;

class Helpers
{
    public static function falseToNull(mixed $value): mixed
    {
        return $value === false ? null : $value;
    }
}
