<?php

namespace App;

class Account
{
    public int $balance = 0;

    public function deposit(int $amount): void
    {
        $this->balance += $amount;
    }

    public function owner(): ?Owner
    {
        return null;
    }
}

class Owner
{
    public function name(): string
    {
        return 'owner';
    }
}

function undefined(): int
{
    return $missing;
}

function possibly(bool $flag): int
{
    if ($flag) {
        $value = 1;
    }
    return $value;
}

function unknownClass(): void
{
    new Missing();
}

function unknownFunction(): void
{
    does_not_exist();
}

function unknownMethod(Account $account): void
{
    $account->withdraw(1);
}

function unknownProperty(Account $account): int
{
    return $account->total;
}

function unknownConstant(): int
{
    return Account::LIMIT + NOT_DEFINED;
}

function arguments(Account $account): void
{
    $account->deposit();
    $account->deposit(1, 2);
    $account->deposit('ten');
}

function possiblyInvalid(Account $account, int|string $amount): void
{
    $account->deposit($amount);
}

function wrongReturn(): string
{
    return 42;
}

function possiblyWrongReturn(bool $flag): string
{
    return $flag ? 'yes' : null;
}

function nullCalls(Account $account): string
{
    $owner = $account->owner();
    return $owner->name();
}

function nullAlways(): void
{
    $nothing = null;
    $nothing->name();
}

function onScalar(int $n): void
{
    $n->name();
}

function coalesced(array $values): mixed
{
    return $undefinedButIsset ?? $values['key'] ?? unknownThing() ?? null;
}

class Registry
{
    /** @param-closure-this static $macro */
    public static function macro(string $name, callable $macro): void
    {
    }

    public function label(): string
    {
        return 'registry';
    }
}

class Manager
{
    /** @param-closure-this $this $callback */
    public function extend(string $driver, \Closure $callback): static
    {
        return $this;
    }

    public function config(): array
    {
        return [];
    }
}

class Plain
{
    public function size(): int
    {
        return 1;
    }
}

/**
 * @template T of object
 * @param T $target
 * @param-closure-this T $callback
 */
function withThis(object $target, \Closure $callback): void
{
}

function closureThis(Manager $manager): void
{
    Registry::macro('shout', function (): string {
        return $this->label() . $this->missing();
    });
    Registry::macro('short', fn (): string => $this->label());
    $manager->extend('x', fn () => $this->config() + $this->absent());
    withThis(new Plain(), function (): int {
        return $this->size() + $this->gone();
    });
}

function reassigned(bool $verbose): void
{
    if ($verbose) {
        $started = 1;
    }
    $verbose = !$verbose;
    if ($verbose) {
        echo $started;
    }
}

/**
 * @template TKey
 * @template TValue
 */
class Pairs
{
    /**
     * @template TMakeKey
     * @template TMakeValue
     * @param iterable<TMakeKey, TMakeValue> $items
     * @return static<TMakeKey, TMakeValue>
     */
    public static function make(iterable $items): static
    {
        return new static();
    }
}

/** @param Pairs<int, int> $pairs */
function numbers(Pairs $pairs): void
{
}

function made(): void
{
    numbers(Pairs::make(['x']));
}

function onObject(object $o): void
{
    $o->undeclared();
    if (method_exists($o, 'declared')) {
        $o->declared();
    }
    if (property_exists($o, 'field')) {
        echo $o->field;
    }
    echo $o->field;
}

/** @template T */
final class Typed
{
    /** @return Typed<int> */
    public function ints(): Typed
    {
        return $this;
    }
}
