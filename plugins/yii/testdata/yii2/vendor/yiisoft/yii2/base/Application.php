<?php
namespace yii\base;

/**
 * @property-read \yii\db\Connection $db The database connection.
 * @property-read \yii\log\Dispatcher $log The log dispatcher application component.
 */
abstract class Application extends Module
{
    /**
     * @return array
     */
    public function coreComponents()
    {
        return [
            'log' => ['class' => 'yii\log\Dispatcher'],
            'cache' => ['class' => \yii\caching\FileCache::class],
        ];
    }
}
