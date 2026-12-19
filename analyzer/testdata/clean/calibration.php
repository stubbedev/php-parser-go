<?php

namespace Calibration;

enum Status: string
{
    case Active = 'active';
    case Gone = 'gone';

    public function label(): string
    {
        return $this->name . $this->value;
    }
}

trait Greets
{
    public function greet(): string
    {
        return $this->name();
    }
}

final class Person
{
    use Greets;

    public function name(): string
    {
        return 'person';
    }
}

/**
 * @template T of object
 * @param class-string<T> $class
 * @phpstan-assert T $value
 */
function assertIs(string $class, mixed $value): void
{
}

final class Checks
{
    /**
     * @template T of object
     * @param class-string<T> $class
     * @phpstan-assert T $value
     */
    public static function is(string $class, mixed $value): void
    {
    }
}

/** @return list<Status> */
function statuses(): array
{
    return Status::cases();
}

function status(string $value): ?Status
{
    return Status::tryFrom($value);
}

function byReference(string $text): string
{
    if (preg_match('/(\w+)/', $text, $matches) !== 1) {
        return '';
    }
    return $matches[1];
}

function either(mixed $id): string
{
    if ((is_int($id) || is_string($id)) && $id !== '') {
        return (string) $id;
    }
    return '';
}

function inCondition(): ?string
{
    $found = null;
    while (($line = fgets(STDIN)) !== false && $line !== '') {
        $found = $line;
    }
    return $found;
}

function finally_(): int
{
    $kept = 1;
    try {
        return $kept;
    } finally {
        $kept = 2;
    }
}

function matchTrue(Person|Status $value): string
{
    return match (true) {
        $value instanceof Person => $value->name(),
        $value instanceof Status => $value->label(),
    };
}

function asserted(mixed $value): string
{
    assertIs(Person::class, $value);
    return $value->name();
}

function staticAsserted(mixed $value): string
{
    Checks::is(Person::class, $value);
    return $value->greet();
}

/** @return list<string> */
function appended(): array
{
    $out = [];
    $out[] = 'a';
    $out[] = 'b';
    return $out;
}

/** @return array{a: int, b: string} */
function shaped(): array
{
    $out = [];
    $out['a'] = 1;
    $out['b'] = 'two';
    return $out;
}

/** @return list<string> */
function merged(array $a): array
{
    return array_merge(['x'], ['y']);
}

/** @return list<string> */
function mapped(array $names): array
{
    return array_map('strval', array_values($names));
}

function variadicArgs()
{
    return func_get_args();
}

function callsVariadic(): void
{
    variadicArgs(1, 2, 3);
}

function firstClass(): \Closure
{
    return strlen(...);
}

function byRefClosure(): mixed
{
    $set = function () use (&$value): void {
        $value = 1;
    };
    $set();
    return $value;
}

function dynamic(): mixed
{
    $object = new \stdClass();
    $object->id = 1;
    return $object->id;
}
