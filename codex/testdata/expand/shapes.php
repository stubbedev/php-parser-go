<?php

namespace E;

/**
 * @phpstan-type Point array{x: int, y: int}
 * @phpstan-type Points list<Point>
 */
class Shapes
{
    const STATUS_ON = 1;
    const STATUS_OFF = 0;
    const NAME = 'shapes';
    const NAMES = ['a' => 1, 'b' => 2];
    const LIMIT = self::STATUS_ON;

    /** @return Point */
    public function point() {}

    /** @return Points */
    public function points() {}

    /** @return self::STATUS_* */
    public function status() {}

    /** @return key-of<self::NAMES> */
    public function keys() {}

    /** @return value-of<self::NAMES> */
    public function values() {}

    /** @return self::LIMIT */
    public function limit() {}

    /** @return Suit::Hearts|Suit::* */
    public function suit() {}

    /** @return value-of<Suit> */
    public function suitValue() {}

    /** @return key-of<list<string>> */
    public function listKeys() {}

    /** @return Missing::X */
    public function missing() {}
}

/** @phpstan-import-type Point from Shapes as Spot */
class User
{
    /** @return Spot|null */
    public function at() {}
}

enum Suit: string
{
    case Hearts = 'H';
    case Spades = 'S';
}
