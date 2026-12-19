<?php

namespace PluginFixes;

const OBJECT = 'OBJECT';

final class InputArgument
{
    public const REQUIRED = 1;
    public const OPTIONAL = 2;
    public const IS_ARRAY = 4;
}

final class Command
{
    /** @param int-mask-of<InputArgument::*>|null $mode */
    public function addArgument(string $name, ?int $mode = null): static
    {
        return $this;
    }
}

function configure(Command $command): void
{
    $command->addArgument('items', InputArgument::REQUIRED | InputArgument::IS_ARRAY);
    $mode = InputArgument::OPTIONAL;
    $mode |= InputArgument::IS_ARRAY;
    $command->addArgument('more', $mode);
    $command->addArgument('masked', InputArgument::IS_ARRAY & ~InputArgument::OPTIONAL ^ InputArgument::REQUIRED);
}

final class Mailer
{
}

/** @param 'PluginFixes\Mailer[send]'|'alias:PluginFixes\Mailer' $spec */
function partial(string $spec): void
{
}

function mockSpecs(): void
{
    partial(Mailer::class . '[send]');
    partial('alias:' . Mailer::class);
}

/** @return ($output is 'OBJECT' ? \stdClass : array<string, mixed>) */
function get_row(string $output = OBJECT): \stdClass|array
{
    return new \stdClass();
}

function takesObject(\stdClass $row): void
{
}

/** @return ($strict is true ? int : string) */
function parse(string $value, bool $strict = \true): int|string
{
    return $strict ? (int) $value : $value;
}

function conditionalDefaults(): int
{
    takesObject(get_row());
    return parse('1');
}

/** @param E_USER_NOTICE|E_USER_WARNING $level */
function notify(string $message, $level = E_USER_NOTICE): void
{
}

function notices(): void
{
    notify('soft', E_USER_NOTICE);
    notify('loud', E_USER_WARNING);
}

/**
 * @template TKey of array-key
 * @template T
 */
interface Collection
{
}

/**
 * @template TKey of array-key
 * @template T
 * @implements Collection<TKey, T>
 */
final class ArrayCollection implements Collection
{
    /** @param array<TKey, T> $elements */
    public function __construct(private array $elements = [])
    {
    }
}

final class Book
{
}

final class Library
{
    /** @var Collection<int, Book> */
    private Collection $books;

    public function __construct()
    {
        $this->books = new ArrayCollection();
    }

    /** @return Collection<int, Book> */
    public function books(): Collection
    {
        return $this->books;
    }
}

/** @template T of object */
final class Repository
{
    /** @return T|null */
    public function find(int $id): ?object
    {
        return null;
    }
}

final class EntityManager
{
    /**
     * @template T of object
     * @param class-string<T> $className
     * @return Repository<T>
     */
    public function getRepository(string $className): Repository
    {
        return new Repository();
    }
}

function load(EntityManager $em): ?Book
{
    return $em->getRepository('PluginFixes\Book')->find(1);
}

class Model
{
    private int $attributes = 0;
}

/**
 * @property-read array<string, string> $attributes
 */
final class Post extends Model
{
}

/** @return array<string, string> */
function attributes(Post $post): array
{
    return $post->attributes;
}

function utf8(int $num, string $packed, string $mask): string
{
    return chr(($num & 0x3F) + 0x80) . chr($num & 255) . chr(255 - ($num & 0x3F)) . inet_ntop($packed & $mask)
        . inet_ntop($packed & inet_pton($mask));
}
