<?php

namespace App;

use Assert\Assertion;

final class BeberleiChecks
{
    public function basics(mixed $a, mixed $b, mixed $c, mixed $d, mixed $e, mixed $f, mixed $g, ?string $h, mixed $i): void
    {
        Assertion::string($a);
        $string = $a;
        Assertion::integer($b);
        $int = $b;
        Assertion::isObject($c);
        $object = $c;
        Assertion::objectOrClass($d);
        $objectOrClass = $d;
        Assertion::isTraversable($e);
        $traversable = $e;
        Assertion::isJsonString($f);
        $json = $f;
        Assertion::notBlank($g);
        $notBlank = $g;
        Assertion::notNull($h);
        $notNull = $h;
        Assertion::noContent($i);
        $noContent = $i;
    }

    public function classes(mixed $a, Thing|int $b, mixed $c, mixed $d): void
    {
        Assertion::isInstanceOf($a, Widget::class);
        $instance = $a;
        Assertion::notIsInstanceOf($b, Widget::class);
        $notInstance = $b;
        Assertion::subclassOf($c, Thing::class);
        $subclass = $c;
        Assertion::choice($d, [1, 2]);
        $choice = $d;
    }

    public function variants(mixed $a, mixed $b, mixed $c, mixed $d): void
    {
        Assertion::nullOrString($a);
        $nullOrString = $a;
        Assertion::allInteger($b);
        $allInt = $b;
        Assertion::nullOrIsInstanceOf($c, Widget::class);
        $nullOrInstance = $c;
        Assertion::allNotNull($d);
        $allNotNull = $d;
    }
}
