<?php

namespace Inspect;

function inspect(?int $n, array $list): void
{
    $a = 1;
    $b = [$a, 'two'];
    if ($n !== null) {
        $c = $n + 1;
    }
    foreach ($list as $key => $value) {
        echo $key;
    }
    echo $c;
}
