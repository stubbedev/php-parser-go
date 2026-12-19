<?php

namespace Checks\Values;

class Box
{
    public int $size = 0;
    public ?string $name = null;
    /** @var list<string> */
    public array $tags = [];
    public static int $created = 0;

    public function __construct(private string $label)
    {
    }

    public function fill(int|string $value, ?int $maybe): void
    {
        $this->size = 'large';
        $this->size = $value;
        $this->size = $maybe;
        $this->name = 'ok';
        $this->tags = [1, 2];
        $this->label = 3;
        self::$created = 'many';
    }
}

class Text
{
    public function __toString(): string
    {
        return 'text';
    }
}

/**
 * @param array{id: int, name?: string} $row
 * @param list<int>|false $maybe
 */
function offsets(array $row, int $number, $maybe, ?Box $box): void
{
    echo $row['id'];
    echo $row['name'];
    echo $row['missing'];
    echo $row['missing'] ?? 'fallback';
    echo isset($row['missing']) ? 1 : 0;
    echo $number[0];
    echo $maybe[0];
    echo $box['size'];
    $copy = $row;
    unset($copy['missing']);
    $grid = [];
    $grid['a']['b'] = 1;
    $pair = ['left' => 1];
    echo $pair['right'];
}

function operands(array $list, Box $box, Text $text, string $s): void
{
    echo $list + 1;
    echo $list + [2];
    echo $box * 2;
    echo 'abc' * 2;
    echo '12' * 2;
    echo 'x' . $list;
    echo 'x' . $text;
    echo $s . $box;
}

function conversions(array $list, Box $box, Text $text, ?object $object): string
{
    echo $list;
    echo $text;
    print $box;
    $a = (string) $text;
    $b = (string) $object;
    return "{$box} and {$text} and $a $b";
}

/**
 * @return \Generator<int, string>
 */
function produce(): \Generator
{
    yield 'fine';
    yield 1;
    yield 'key' => 'value';
}

function replaced(string $s, array $many): void
{
    echo strlen(str_replace('a', 'b', $s));
    echo strlen(str_replace('a', 'b', $many));
    echo strlen(preg_replace('/a/', 'b', $s));
}

function strings(Text $text): int
{
    return strlen($text);
}

function classStrings(string $class): bool
{
    return is_a($class, Box::class, true);
}
