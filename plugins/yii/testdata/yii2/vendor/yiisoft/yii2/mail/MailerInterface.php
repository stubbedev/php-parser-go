<?php
namespace yii\mail;

interface MailerInterface
{
    /**
     * @return bool
     */
    public function send();
}
