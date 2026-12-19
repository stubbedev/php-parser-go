<?php

namespace Assert;

/**
 * @method static bool nullOrString(mixed $value, string $message = null)
 * @method static bool allInteger(mixed $value, string $message = null)
 * @method static bool allNotNull(mixed $value, string $message = null)
 * @method static bool nullOrIsInstanceOf(mixed $value, mixed $other, string $message = null)
 */
class Assertion
{
    public static function string($value, $message = null) {}
    public static function integer($value, $message = null) {}
    public static function isObject($value, $message = null) {}
    public static function objectOrClass($value, $message = null) {}
    public static function isTraversable($value, $message = null) {}
    public static function notNull($value, $message = null) {}
    public static function notBlank($value, $message = null) {}
    public static function noContent($value, $message = null) {}
    public static function isJsonString($value, $message = null) {}
    public static function isInstanceOf($value, $className, $message = null) {}
    public static function notIsInstanceOf($value, $className, $message = null) {}
    public static function subclassOf($value, $className, $message = null) {}
    public static function choice($value, array $choices, $message = null) {}
    public static function __callStatic($method, $args) {}
}
