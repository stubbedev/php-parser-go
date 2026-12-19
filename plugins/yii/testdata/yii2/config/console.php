<?php

return \yii\helpers\ArrayHelper::merge(
    require __DIR__ . '/db-console.php',
    [
        'id' => 'basic-console',
        'components' => [
            'payments' => ['class' => \app\components\ConsolePayments::class],
            'queue' => function () {
                return new \app\components\Queue();
            },
            'broken' => fn () => null,
        ],
    ],
);
