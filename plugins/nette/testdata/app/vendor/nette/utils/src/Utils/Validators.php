<?php

namespace Nette\Utils;

class Validators
{
    public static function is(mixed $value, string $expected): bool
    {
        return true;
    }

    public static function assert(mixed $value, string $expected, string $label = 'variable'): void
    {
    }

    public static function isNumericInt(mixed $value): bool
    {
        return true;
    }

    public static function isNumeric(mixed $value): bool
    {
        return true;
    }

    public static function isUnicode(mixed $value): bool
    {
        return true;
    }

    public static function isEmail(string $value): bool
    {
        return true;
    }
}
