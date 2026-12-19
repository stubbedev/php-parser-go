<?php

namespace App\Conditional;

function correlated(bool $verbose, array $rows): int
{
    if ($verbose) {
        $started = microtime(true);
    }
    $count = count($rows);
    if ($verbose) {
        echo $started;
    }
    if (!$verbose) {
        return $count;
    }
    return (int) $started;
}

function negated(?string $name): string
{
    $missing = $name === null;
    if (!$missing) {
        $label = 'x';
    } else {
        $fallback = 'y';
    }
    if ($missing) {
        return $fallback;
    }
    return $label;
}
