<?php

namespace Unknown;

class Payments
{
}

final class ConsolePayments extends Payments
{
}

function pay(ConsolePayments|Payments $payments): void
{
    $payments->charge();
}

/**
 * @param Missing\Gateway $gateway
 * @return list<Missing\Receipt>
 */
function settle($gateway): array
{
    $gateway->capture();
    return [];
}

/**
 * @method Missing\Builder query()
 * @property Missing\Connection $connection
 */
final class Repository
{
    /** @var Missing\Cache|null */
    private $cache = null;

    public function __construct(private Missing\Logger $logger)
    {
    }

    /** @param E_USER_NOTICE|E_USER_WARNING $level */
    public function log(int $level): void
    {
    }
}

function guarded(): void
{
    if (class_exists(Missing\Optional::class)) {
        $optional = new Missing\Optional();
        $optional->run();
    }
}
