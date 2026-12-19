<?php
namespace app\controllers;

use Yii;
use app\components\Payments;

function application(): void
{
    $payments = Yii::$app->payments;
    $profiler = Yii::$app->profiler;
    $queue = Yii::$app->queue;
    $mailer = Yii::$app->mailer;
    $db = Yii::$app->db;
    $unknown = Yii::$app->nothing;
    $located = Yii::$app->get('payments');
    $request = Yii::$app->get('request');
    $cache = Yii::$app->get('cache');
    $dynamic = Yii::$app->get($_GET['id']);
    $identity = Yii::$app->user->getIdentity();
    $charged = Yii::$app->payments->charge('ten');
    $balance = Yii::$app->payments->balance;
    $limit = Yii::$app->payments->limit;
}

function container(): void
{
    $created = Yii::createObject(Payments::class);
    $named = Yii::createObject('app\components\Payments');
    $configured = Yii::createObject(['class' => Payments::class, 'currency' => 'EUR']);
    $aliased = Yii::createObject('paymentGateway');
    $fromContainer = Yii::$container->get('paymentGateway');
    $mailer = Yii::$container->get(\yii\mail\MailerInterface::class);
    $missing = Yii::$container->get('nothing');
}
