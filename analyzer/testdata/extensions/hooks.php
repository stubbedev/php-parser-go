<?php

namespace Ext;

function dump(mixed ...$values): void
{
}

class Tool
{
    public function me(): static
    {
        return $this;
    }
}

/**
 * @property ?Tool $tool
 */
class App
{
    public ?Container $container = null;
    public static ?Container $instance = null;
}

/**
 * @template T
 * @implements \ArrayAccess<array-key, T>
 */
class Box implements \ArrayAccess
{
    public function offsetExists(mixed $offset): bool
    {
        return true;
    }

    /** @return T */
    public function offsetGet(mixed $offset): mixed
    {
        throw new \LogicException();
    }

    /** @param T $value */
    public function offsetSet(mixed $offset, mixed $value): void
    {
    }

    public function offsetUnset(mixed $offset): void
    {
    }
}

class Dynamic
{
    public function __call(string $name, array $arguments): Tool
    {
        return new Tool();
    }

    public static function __callStatic(string $name, array $arguments): int
    {
        return 1;
    }
}

/**
 * @template T
 * @mixin T
 */
class Proxy
{
}

/**
 * @mixin Tool
 */
class Decorated
{
}

class Child extends Decorated
{
}

/**
 * @template T
 */
class Builder
{
    /**
     * @template U
     * @param U $value
     * @phpstan-self-out self<U>
     */
    public function with(mixed $value): void
    {
    }

    public function reset(): void
    {
    }

    /** @return T */
    public function get(): mixed
    {
        throw new \LogicException();
    }
}

class Flags
{
}

/**
 * @param Box<int> $box
 * @param Proxy<Tool> $proxy
 * @param Builder<float> $builder
 */
function hooks(App $app, Tool&\Countable $both, Box $box, Dynamic $dynamic, Proxy $proxy, Decorated $decorated, Child $child, Builder $builder, Flags $flags): void
{
    dump($app->container, App::$instance, $app->tool);
    dump($both->me());
    dump($box['key'], $box['special']);
    $box['key'] = 'text';
    dump($dynamic->anything(), Dynamic::anything(), $dynamic->special());
    dump($proxy->me(), $decorated->me(), $child->me());
    $decorated->absent();
    $builder->with(1);
    dump($builder->get());
    $builder->reset();
    dump($builder->get());
    dump($flags->pick(), $flags->pick(false));
    dump(values: 1);
    dump(1); // @phpstan-ignore ext.dump
}

function globals(): void
{
    global $tool, $other;
    dump($tool, $other);
}

function hook_init(int $unused): void
{
}

function helper(int $unused): void
{
}

class Handler
{
    public function hook_form(int $unused): void
    {
        dump(1);
    }
}
