<?php

namespace Webmozart\Assert;

class Assert
{
    public static function string($value, $message = '') {}
    public static function nullOrString($value, $message = '') {}
    public static function allString($value, $message = '') {}
    public static function stringNotEmpty($value, $message = '') {}
    public static function integer($value, $message = '') {}
    public static function allInteger($value, $message = '') {}
    public static function positiveInteger($value, $message = '') {}
    public static function natural($value, $message = '') {}
    public static function float($value, $message = '') {}
    public static function numeric($value, $message = '') {}
    public static function boolean($value, $message = '') {}
    public static function scalar($value, $message = '') {}
    public static function object($value, $message = '') {}
    public static function isCallable($value, $message = '') {}
    public static function isArray($value, $message = '') {}
    public static function isIterable($value, $message = '') {}
    public static function isList($value, $message = '') {}
    public static function isNonEmptyList($value, $message = '') {}
    public static function isMap($value, $message = '') {}
    public static function isCountable($value, $message = '') {}
    public static function isArrayAccessible($value, $message = '') {}
    public static function true($value, $message = '') {}
    public static function false($value, $message = '') {}
    public static function null($value, $message = '') {}
    public static function notFalse($value, $message = '') {}
    public static function notNull($value, $message = '') {}
    public static function nullOrNotNull($value, $message = '') {}
    public static function notEmpty($value, $message = '') {}
    public static function validArrayKey($value, $message = '') {}
    public static function classExists($value, $message = '') {}
    public static function interfaceExists($value, $message = '') {}
    public static function email($value, $message = '') {}
    public static function isInstanceOf($value, $class, $message = '') {}
    public static function allNullOrIsInstanceOf($value, $class, $message = '') {}
    public static function notInstanceOf($value, $class, $message = '') {}
    public static function isInstanceOfAny($value, array $classes, $message = '') {}
    public static function isAOf($value, $class, $message = '') {}
    public static function implementsInterface($value, $interface, $message = '') {}
    public static function same($value, $expect, $message = '') {}
    public static function notSame($value, $expect, $message = '') {}
    public static function oneOf($value, array $values, $message = '') {}
    public static function minLength($value, $min, $message = '') {}
    public static function minCount($value, $min, $message = '') {}
    public static function lengthBetween($value, $min, $max, $message = '') {}
}
