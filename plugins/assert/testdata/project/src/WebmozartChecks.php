<?php

namespace App;

use Webmozart\Assert\Assert;

final class WebmozartChecks
{
    public function scalars(mixed $a, mixed $b, mixed $c, mixed $d, mixed $e, mixed $f, mixed $g, mixed $h, mixed $i): void
    {
        Assert::string($a);
        $string = $a;
        Assert::stringNotEmpty($b);
        $nonEmptyString = $b;
        Assert::integer($c);
        $int = $c;
        Assert::positiveInteger($d);
        $positive = $d;
        Assert::natural($e);
        $natural = $e;
        Assert::float($f);
        $float = $f;
        Assert::numeric($g);
        $numeric = $g;
        Assert::boolean($h);
        $bool = $h;
        Assert::scalar($i);
        $scalar = $i;
    }

    public function structures(mixed $a, mixed $b, mixed $c, mixed $d, mixed $e, mixed $f, mixed $g, mixed $h, mixed $i): void
    {
        Assert::object($a);
        $object = $a;
        Assert::isCallable($b);
        $callable = $b;
        Assert::isArray($c);
        $array = $c;
        Assert::isIterable($d);
        $iterable = $d;
        Assert::isList($e);
        $list = $e;
        Assert::isNonEmptyList($f);
        $nonEmptyList = $f;
        Assert::isMap($g);
        $map = $g;
        Assert::isCountable($h);
        $countable = $h;
        Assert::isArrayAccessible($i);
        $accessible = $i;
    }

    public function values(?bool $a, ?bool $b, ?string $c, string|false $d, ?Widget $e, ?string $f, mixed $g, mixed $h, mixed $i): void
    {
        Assert::true($a);
        $true = $a;
        Assert::false($b);
        $false = $b;
        Assert::null($c);
        $null = $c;
        Assert::notFalse($d);
        $notFalse = $d;
        Assert::notNull($e);
        $notNull = $e;
        Assert::notEmpty($f);
        $notEmpty = $f;
        Assert::validArrayKey($g);
        $key = $g;
        Assert::classExists($h);
        $class = $h;
        Assert::interfaceExists($i);
        $interface = $i;
    }

    public function classes(mixed $a, Thing|int $b, mixed $c, mixed $d, mixed $e): void
    {
        Assert::isInstanceOf($a, Widget::class);
        $instance = $a;
        Assert::notInstanceOf($b, Widget::class);
        $notInstance = $b;
        Assert::isInstanceOfAny($c, [Widget::class, \Countable::class]);
        $anyInstance = $c;
        Assert::isAOf($d, Widget::class);
        $aOf = $d;
        Assert::implementsInterface($e, Thing::class);
        $implements = $e;
    }

    public function comparisons(mixed $a, int|string $b, mixed $c, string $d, string $e, array $f): void
    {
        Assert::same($a, 'x');
        $same = $a;
        Assert::notSame($b, 'y');
        $notSame = $b;
        Assert::oneOf($c, ['a', 'b', 3]);
        $oneOf = $c;
        Assert::minLength($d, 1);
        $minLength = $d;
        Assert::lengthBetween($e, 0, 10);
        $lengthBetween = $e;
        Assert::minCount($f, 1);
        $minCount = $f;
    }

    public function variants(mixed $a, mixed $b, mixed $c, array $d, mixed $e): void
    {
        Assert::nullOrString($a);
        $nullOrString = $a;
        Assert::allInteger($b);
        $allInt = $b;
        Assert::allNullOrIsInstanceOf($c, Widget::class);
        $allNullOrInstance = $c;
        Assert::allString($d);
        $allStringArray = $d;
        Assert::nullOrNotNull($e);
        $unchanged = $e;
        Assert::email($e);
        $email = $e;
    }
}
