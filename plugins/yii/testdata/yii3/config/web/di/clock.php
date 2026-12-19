<?php

declare(strict_types=1);

return [
    'clock' => static fn (): App\Clock\SystemClock => new App\Clock\SystemClock(),
    'clock.frozen' => new App\Clock\SystemClock(),
    'clock.lazy' => static function () {
        return new App\Clock\SystemClock();
    },
];
