<?php
namespace yii\web;

/**
 * @property-read User $user The user component.
 * @property-read Request $request The request component.
 */
class Application extends \yii\base\Application
{
    public function coreComponents()
    {
        return array_merge(parent::coreComponents(), [
            'request' => ['class' => 'yii\web\Request'],
            'user' => ['class' => 'yii\web\User'],
        ]);
    }
}
