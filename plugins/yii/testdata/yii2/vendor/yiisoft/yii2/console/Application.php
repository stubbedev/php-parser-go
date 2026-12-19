<?php
namespace yii\console;

/**
 * @property-read Request $request The request component.
 */
class Application extends \yii\base\Application
{
    public function coreComponents()
    {
        return array_merge(parent::coreComponents(), [
            'request' => ['class' => 'yii\console\Request'],
        ]);
    }
}
