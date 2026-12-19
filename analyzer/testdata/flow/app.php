<?php

namespace Flow;

class Node {}

class Builder
{
    public function node(): Node
    {
        return new Node();
    }
}

final class Leaf extends Node {}

enum Suit
{
    case Hearts;
    case Spades;
    case Clubs;
}

class Failure extends \RuntimeException {}

function missing(int $x): int
{
    if ($x > 0) {
        return 1;
    }
}

function complete(int $x): int
{
    if ($x > 0) {
        return 1;
    }
    return 2;
}

/** @return list<int> */
function docOnly()
{
    $items = [1];
}

function noType()
{
    $value = 1;
    return;
}

function voided(): void
{
    $value = 1;
    echo $value;
}

function generator(): \Generator
{
    yield 1;
}

function infinite(): int
{
    while (true) {
        if (rand() > 1) {
            return 1;
        }
    }
}

function infiniteWithBreak(): int
{
    while (true) {
        if (rand() > 1) {
            break;
        }
    }
}

function forever(): int
{
    for (;;) {
    }
}

function throwing(): int
{
    throw new \LogicException('no');
}

function exiting(): int
{
    exit(1);
}

function bothBranches(bool $flag): int
{
    if ($flag) {
        return 1;
    } else {
        return 2;
    }
}

function switched(int $x): string
{
    switch ($x) {
        case 1:
            return 'one';
        default:
            return 'other';
    }
}

function tried(): int
{
    try {
        return 1;
    } catch (\Exception $e) {
        return 2;
    }
}

function afterReturn(): int
{
    return 1;
    echo 'dead';
    echo 'also dead';
}

function afterThrow(): void
{
    throw new \LogicException('no');
    $x = 1;
}

function afterBreak(array $items): void
{
    foreach ($items as $item) {
        break;
        echo $item;
    }
    foreach ($items as $item) {
        continue;
        echo $item;
    }
}

function afterBranches(bool $flag): int
{
    if ($flag) {
        return 1;
    } else {
        return 2;
    }
    return 3;
}

function afterLabel(): void
{
    goto end;
    echo 'skipped';
    end:
    echo 'reached';
}

/** @param Node|Builder $node */
function normalize($node): Node
{
    if ($node instanceof Builder) {
        return $node->node();
    }

    if ($node instanceof Node) {
        return $node;
    }

    throw new \LogicException('Expected node or builder');
}

function instanceChecks(Node $node, Leaf $leaf, ?Node $maybe, string $text): void
{
    if ($leaf instanceof Node) {
        echo 'always';
    }
    if ($text instanceof Node) {
        echo 'never';
    }
    if ($node instanceof Leaf) {
        echo 'sometimes';
    }
    if ($maybe instanceof Node) {
        echo 'sometimes';
    }
}

function identities(string $text, ?Node $maybe, Node $node, int $number): void
{
    if ($node === null) {
        echo 'never';
    }
    if ($node !== null) {
        echo 'always';
    }
    if ($maybe === null) {
        echo 'sometimes';
    }
    if ($text === 1) {
        echo 'never';
    }
    $one = 1;
    if ($one === 1) {
        echo 'always';
    }
    if ($number === 1) {
        echo 'sometimes';
    }
}

function typeChecks(string $text, int|string $key, ?array $list): void
{
    if (is_string($text)) {
        echo 'always';
    }
    if (is_int($text)) {
        echo 'never';
    }
    if (is_int($key)) {
        echo 'sometimes';
    }
    if (is_null($list)) {
        echo 'sometimes';
    }
    if (!is_string($text)) {
        echo 'never';
    }
}

function logic(Node $node, string $text, bool $flag): void
{
    if ($flag && $text === 1) {
        echo 'never';
    }
    if ($flag || $node !== null) {
        echo 'always';
    }
    if (!$flag && $flag) {
        echo 'never';
    }
    $value = $node ? 'object' : 'none';
    echo $value;
}

function constants(): void
{
    if (false) {
        echo 'never';
    }
    while (true) {
        break;
    }
    do {
        echo 'once';
    } while (false);
}

function lastCondition(int|string $key): string
{
    if (is_int($key)) {
        return 'int';
    } elseif (is_string($key)) {
        return 'string';
    }
}

function matches(Suit $suit, int $number, string $text): string
{
    $name = match ($suit) {
        Suit::Hearts => 'hearts',
        Suit::Spades => 'spades',
    };
    $all = match ($suit) {
        Suit::Hearts, Suit::Spades => 'red or black',
        Suit::Clubs => 'clubs',
    };
    $numbers = match ($number) {
        1 => 'one',
        2 => 'two',
    };
    $defaulted = match ($text) {
        'a' => 1,
        default => 2,
    };
    return $name . $all . $numbers . $defaulted;
}

function loops(array $items): ?string
{
    $last = null;
    foreach ($items as $item) {
        if ($last === null) {
            $last = 'first';
        }
    }
    $done = false;
    while (!$done) {
        $done = true;
    }
    $count = 0;
    for ($i = 0; $i < 10; $i++) {
        $count = $count + 1;
    }
    return $last;
}

function caught(): string
{
    try {
        $value = 'set';
        risky();
        $value = 'reset';
    } catch (\Exception $e) {
        return $value;
    }
    return $value;
}

function risky(): void
{
}

function unusedThings(int $used, int $unused, int &$out, int $_ignored): int
{
    $never = 1;
    $read = 2;
    $out = $read;
    $names = 'x';
    $packed = compact('names');
    $callback = function () use ($packed) {
        return count($packed);
    };
    return $used + $callback();
}

interface Handler
{
    public function handle(int $event): void;
}

class Quiet implements Handler
{
    public function handle(int $event): void
    {
    }

    public function own(int $event): void
    {
    }
}

function arguments(int $first): int
{
    return func_get_args()[0];
}

function extracted(array $data): void
{
    extract($data);
    $value = 1;
}

/** @throws Failure */
function declared(): void
{
    throw new Failure('declared');
}

function undeclared(): void
{
    throw new Failure('undeclared');
}

function callsDeclared(): void
{
    declared();
}

/** @throws \RuntimeException */
function coversParent(): void
{
    declared();
}

function catchesIt(): void
{
    try {
        declared();
    } catch (Failure $e) {
        echo $e->getMessage();
    }
}

/** @param non-empty-array<int> $items */
function needsItems(array $items): void
{
    echo count($items);
}

function needsString(string $value): void
{
    echo $value;
}

function needsLiteral(string $mode): void
{
    echo $mode;
}

/** @param 'a'|'b' $mode */
function needsMode(string $mode): void
{
    echo $mode;
}

/** @param array<int> $items */
function counting(array $items): void
{
    if (count($items) > 0) {
        needsItems($items);
    }
    if (0 !== count($items)) {
        needsItems($items);
    }
    if (count($items) === 0) {
        return;
    }
    needsItems($items);
}

/** @param array<int> $items */
function countingMisses(array $items): void
{
    needsItems($items);
}

function kinds(mixed $value, Node $node): void
{
    if (gettype($value) === 'string') {
        needsString($value);
    }
    if (get_class($node) === Leaf::class) {
        echo 'leaf';
    }
    if ($node::class === Leaf::class) {
        echo 'leaf';
    }
}

function membership(string $mode): void
{
    if (in_array($mode, ['a', 'b'], true)) {
        needsMode($mode);
    }
    needsMode($mode);
}

/** @param array{name?: string} $row */
function keys(array $row): string
{
    if (array_key_exists('name', $row)) {
        return $row['name'];
    }
    if (isset($row['name'])) {
        return $row['name'];
    }
    return '';
}

function increments(): int
{
    $i = 0;
    $i++;
    if ($i === 0) {
        return 0;
    }
    return $i;
}

function ternaryAssigns(string $value): string
{
    $result = false;
    $value !== '' ? $result = 'set' : null;
    if ($result === false) {
        return 'unset';
    }
    return $result;
}

function byReference(): ?string
{
    $handler = null;
    $callback = function () use (&$handler) {
        return $handler === null ? 'none' : 'some';
    };
    $handler = 'x';
    return $callback();
}

/**
 * @param string|string[] $suffix
 */
function parentDoc(string|iterable|Node $suffix): bool
{
    return $suffix instanceof Node;
}

/** @param string $format */
function nullableNative(?string $format): bool
{
    return null === $format;
}

/** @param string $method */
function nullDefault($method = null): bool
{
    return $method === null;
}

function narrowedNever(Node $node): void
{
    if ($node instanceof Leaf) {
        echo 'leaf';
    } elseif ($node instanceof Node) {
        echo 'node';
    }
}

/** @param array{name?: string} $row */
function keysMiss(array $row): string
{
    return $row['name'];
}

function references(): int
{
    $value = 1;
    $alias = &$value;
    $alias = 'text';
    return $value;
}

/** @param list<int> $numbers */
function referencedLoop(array $numbers): int
{
    foreach ($numbers as &$number) {
        $number = 'text';
    }
    unset($number);
    return $numbers[0];
}

function extracted2(array $data): int
{
    extract($data);
    return $count;
}

function inferred(): int
{
    $make = function () {
        return 1;
    };
    return $make();
}

function inferredMismatch(): string
{
    $make = function () {
        return 1;
    };
    return $make();
}

function throwsInLoop(array $items): void
{
    foreach ($items as $item) {
        if ($item) {
            throw new Failure('loop');
        }
    }
}
