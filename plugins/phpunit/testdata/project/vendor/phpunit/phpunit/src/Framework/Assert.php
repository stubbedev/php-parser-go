<?php

namespace PHPUnit\Framework;

abstract class Assert
{
    public static function assertInstanceOf($expected, $actual, $message = '') {}
    public static function assertNotInstanceOf($expected, $actual, $message = '') {}
    public static function assertSame($expected, $actual, $message = '') {}
    public static function assertNotSame($expected, $actual, $message = '') {}
    public static function assertNull($actual, $message = '') {}
    public static function assertNotNull($actual, $message = '') {}
    public static function assertTrue($condition, $message = '') {}
    public static function assertNotTrue($condition, $message = '') {}
    public static function assertFalse($condition, $message = '') {}
    public static function assertNotFalse($condition, $message = '') {}
    public static function assertEmpty($actual, $message = '') {}
    public static function assertNotEmpty($actual, $message = '') {}
    public static function assertIsArray($actual, $message = '') {}
    public static function assertIsBool($actual, $message = '') {}
    public static function assertIsFloat($actual, $message = '') {}
    public static function assertIsInt($actual, $message = '') {}
    public static function assertIsNumeric($actual, $message = '') {}
    public static function assertIsObject($actual, $message = '') {}
    public static function assertIsResource($actual, $message = '') {}
    public static function assertIsString($actual, $message = '') {}
    public static function assertIsScalar($actual, $message = '') {}
    public static function assertIsCallable($actual, $message = '') {}
    public static function assertIsIterable($actual, $message = '') {}
    public static function assertIsList($actual, $message = '') {}
    public static function assertIsNotString($actual, $message = '') {}
    public static function assertIsNotInt($actual, $message = '') {}
    public static function assertInternalType($expected, $actual, $message = '') {}
    public static function assertNotInternalType($expected, $actual, $message = '') {}
    public static function assertContainsOnlyInstancesOf($className, $haystack, $message = '') {}
    public static function assertArrayHasKey($key, $array, $message = '') {}
    public static function assertCount($expectedCount, $haystack, $message = '') {}
    public static function assertEquals($expected, $actual, $message = '') {}
}
