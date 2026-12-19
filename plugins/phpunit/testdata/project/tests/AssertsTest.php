<?php

namespace Tests;

use App\Invoice;
use PHPUnit\Framework\TestCase;

use function PHPUnit\Framework\assertInstanceOf;
use function PHPUnit\Framework\assertIsString;
use function PHPUnit\Framework\assertNotNull;

final class AssertsTest extends TestCase
{
    public function testInstanceOf(mixed $value, ?Invoice $invoice, int|string $key): void
    {
        $this->assertInstanceOf(Invoice::class, $value);
        $instance = $value;
        $this->assertNotNull($invoice);
        $present = $invoice;
        self::assertNotInstanceOf(Invoice::class, $key);
        $notInstance = $key;
    }

    public function testScalars(mixed $a, mixed $b, mixed $c, mixed $d, mixed $e, mixed $f, mixed $g, mixed $h): void
    {
        $this->assertIsString($a);
        $string = $a;
        $this->assertIsInt($b);
        $int = $b;
        static::assertIsFloat($c);
        $float = $c;
        $this->assertIsBool($d);
        $bool = $d;
        $this->assertIsArray($e);
        $array = $e;
        $this->assertIsNumeric($f);
        $numeric = $f;
        $this->assertIsScalar($g);
        $scalar = $g;
        $this->assertIsObject($h);
        $object = $h;
    }

    public function testMoreTypes(mixed $a, mixed $b, mixed $c, mixed $d, int|string $e, int|string|null $f): void
    {
        $this->assertIsCallable($a);
        $callable = $a;
        $this->assertIsIterable($b);
        $iterable = $b;
        $this->assertIsList($c);
        $list = $c;
        $this->assertIsResource($d);
        $resource = $d;
        $this->assertIsNotString($e);
        $notString = $e;
        $this->assertIsNotInt($f);
        $notInt = $f;
    }

    public function testConstants(?bool $a, ?bool $b, ?bool $c, ?bool $d, ?string $e, int|string $f, int|string $g): void
    {
        $this->assertTrue($a);
        $true = $a;
        $this->assertFalse($b);
        $false = $b;
        $this->assertNotTrue($c);
        $notTrue = $c;
        $this->assertNotFalse($d);
        $notFalse = $d;
        $this->assertNull($e);
        $null = $e;
        $this->assertSame(5, $f);
        $same = $f;
        $this->assertNotSame('x', $g);
        $notSame = $g;
    }

    public function testEmptiness(?string $a, ?string $b, array $c): void
    {
        $this->assertEmpty($a);
        $empty = $a;
        $this->assertNotEmpty($b);
        $notEmpty = $b;
        $this->assertNotEmpty($c);
        $nonEmptyArray = $c;
    }

    public function testInternalAndContainers(mixed $a, int|string $b, iterable $c, mixed $d): void
    {
        $this->assertInternalType('string', $a);
        $internal = $a;
        $this->assertNotInternalType('int', $b);
        $notInternal = $b;
        $this->assertContainsOnlyInstancesOf(Invoice::class, $c);
        $instances = $c;
        $this->assertEquals('x', $d);
        $equals = $d;
    }

    public function testFunctions(mixed $a, mixed $b, ?Invoice $c): void
    {
        assertInstanceOf(Invoice::class, $a);
        $fnInstance = $a;
        assertIsString($b);
        $fnString = $b;
        assertNotNull($c);
        $fnPresent = $c;
    }
}
