<?php

namespace Pragmas;

function expectsInt(int $value): int
{
    return $value;
}

function lines(): void
{
    echo $a; // @phpstan-ignore-line
    // @phpstan-ignore-next-line
    echo $b;
    echo $c; // @phpstan-ignore variable.undefined
    echo $d; // @phpstan-ignore argument.type (the wrong identifier)
    /** @psalm-suppress UndefinedVariable */
    echo $e;
    // @mago-expect analysis:undefined-variable
    echo $f;
    // @mago-ignore analysis:undefined-variable,possibly-undefined-variable
    echo $g;
    echo $h;
    // @phpstan-ignore-next-line
    echo 'nothing';
}

/** @psalm-suppress InvalidArgument */
function wholeFunction(): void
{
    expectsInt('a');
    expectsInt('b');
}

/** @psalm-suppress UndefinedVariable */
function nothingToSuppress(): void
{
}

function unknownIdentifiers(): void
{
    expectsInt('c'); // @phpstan-ignore missingType.iterableValue
}
