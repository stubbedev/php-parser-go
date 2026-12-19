<?php

namespace App;

/**
 * @template T
 */
final class Box
{
    /** @param T $value */
    public function __construct(private mixed $value) {}

    /** @return T */
    public function get(): mixed
    {
        return $this->value;
    }

    /**
     * @template U
     * @param callable(T): U $map
     * @return Box<U>
     */
    public function map(callable $map): Box
    {
        return new Box($map($this->value));
    }
}

class User
{
    public ?string $email = null;

    public function __construct(public string $name) {}

    public function name(): string
    {
        return $this->name;
    }

    public function mail(): string
    {
        if ($this->email !== null) {
            return $this->email;
        }
        return 'none';
    }
}

/**
 * @param list<User> $users
 * @return list<string>
 */
function names(array $users): array
{
    $out = [];
    foreach ($users as $user) {
        $out[] = $user->name();
    }
    return array_values($out);
}

function find(?User $user): string
{
    if ($user === null) {
        return 'nobody';
    }
    return $user->name();
}

function describe(mixed $value): string
{
    if (is_string($value)) {
        return $value;
    }
    if ($value instanceof User) {
        return $value->name();
    }
    return 'other';
}

function total(int $a, float $b): float
{
    return $a + $b;
}

function maybe(bool $flag): int
{
    if ($flag) {
        $n = 1;
    } else {
        $n = 2;
    }
    return $n;
}

function boxed(): string
{
    $box = new Box(new User('a'));
    return $box->get()->name();
}

function mapped(): int
{
    $box = new Box('text');
    return $box->map(fn (string $s): int => strlen($s))->get();
}

function closures(int $base): int
{
    $add = function (int $x) use ($base): int {
        return $x + $base;
    };
    return $add(1);
}

function count_them(array $items): int
{
    return count($items);
}

function nullsafe(?User $user): ?string
{
    return $user?->name();
}

function loops(): int
{
    $sum = 0;
    for ($i = 0; $i < 10; $i++) {
        $sum += $i;
    }
    while ($sum > 100) {
        $sum -= 1;
    }
    return $sum;
}

function tries(): string
{
    try {
        $result = 'ok';
    } catch (\RuntimeException $e) {
        $result = $e->getMessage();
    }
    return $result;
}

function matched(int $code): string
{
    return match ($code) {
        200 => 'ok',
        404 => 'missing',
        default => 'error',
    };
}
