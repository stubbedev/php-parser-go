<?php
namespace yii;

use yii\di\Container;

class BaseYii
{
    /**
     * @var \yii\console\Application|\yii\web\Application the application instance
     */
    public static $app;

    /**
     * @var Container
     */
    public static $container;

    /**
     * @param string|array|callable $type
     * @param array $params
     * @return object
     */
    public static function createObject($type, array $params = [])
    {
        return static::$container->get($type, $params);
    }
}
