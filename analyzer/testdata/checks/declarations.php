<?php

namespace Checks\Declarations;

abstract class Shape
{
    abstract public function area(): float;

    public function name(): string
    {
        return 'shape';
    }

    final public function id(): int
    {
        return 1;
    }

    public function scale(int $factor): static
    {
        return $this;
    }
}

interface Drawable
{
    public function draw(string $canvas): void;
}

final class Point
{
}

enum Suit: string
{
    case Hearts = 'H';
    case Spades = 1;
}

enum Plain
{
    case One;
}

class Square extends Shape implements Drawable
{
    public function area(): float
    {
        return 1.0;
    }

    public function name(): int
    {
        return 4;
    }

    public function id(): int
    {
        return 2;
    }

    public function draw(int $canvas): void
    {
    }

    #[\Override]
    public function scale(int $factor): static
    {
        return $this;
    }

    #[\Override]
    public function nothing(): void
    {
    }
}

class Circle extends Shape implements Drawable
{
}

class Pixel extends Point
{
}

function build(): void
{
    new Shape();
    new Drawable();
    new Suit();
    new Plain();
    new Square();
}

/**
 * @param int $value
 * @return string
 */
function mismatch(string $value): int
{
    return 1;
}

/**
 * @template T
 */
class Bag
{
    /** @var list<T> */
    public array $items = [];

    public function add(Bag $other): Bag
    {
        return $other;
    }
}

/**
 * @template T = mixed
 */
class Defaulted
{
}

class Bags extends Bag
{
    public function all(Defaulted $d): array
    {
        return [];
    }
}

/**
 * @extends Bag<int>
 */
class Ints extends Bag
{
    /** @return Bag<string>|Bags */
    public function other(): Bag
    {
        return new Bags();
    }

    public function iterate(\Iterator $it): \Generator
    {
        yield 1;
    }
}

function generics(Bag $bag): ?Bag
{
    return $bag;
}
