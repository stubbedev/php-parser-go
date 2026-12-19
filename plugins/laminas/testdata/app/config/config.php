<?php

use Laminas\ConfigAggregator\ConfigAggregator;

$aggregator = new ConfigAggregator([
    App\ConfigProvider::class,
]);

return $aggregator->getMergedConfig();
