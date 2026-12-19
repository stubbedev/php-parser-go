<?php
namespace app\components;

class Mailer extends \yii\base\Component implements \yii\mail\MailerInterface
{
    public function send()
    {
        return true;
    }
}
