<?php

namespace Checks\Usage;

/** @deprecated */
class Old
{
    /** @deprecated */
    public const LEGACY = 1;

    /** @deprecated */
    public int $count = 0;

    /** @deprecated */
    public function run(): void
    {
    }
}

/** @deprecated */
function retired(): void
{
}

/** @internal */
function hidden(): int
{
    return 1;
}

function log(string $message): void
{
}

/** @pure */
function compute(int $x): int
{
    log('computing');
    return $x + hidden();
}

function uses(Old $old): void
{
    new Old();
    $old->run();
    echo $old->count;
    echo Old::LEGACY;
    retired();
}
