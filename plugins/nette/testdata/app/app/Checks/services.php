<?php

namespace App\Checks;

use App\Model\Account;
use App\Model\Clock;
use Nette\Database\Row;
use Nette\Database\Table\ActiveRow;
use Nette\DI\Container;
use Nette\Utils\Arrays;
use Nette\Utils\Helpers;
use Nette\Utils\Html;
use Nette\Utils\Validators;

function services(Container $container): void
{
    $router = $container->getService('router');
    $articles = $container->getService('articles');
    $mailer = $container->getService('mailer');
    $legacy = $container->getByName('legacy');
    $clock = $container->getService('clock');
    $quoted = $container->getService('quoted');
    $reference = $container->getService('reference');
    $configured = $container->getService('configured');
    $missing = $container->getService('missing');
    $byType = $container->getByType(Clock::class);
}

function validators(mixed $value, string $text, int|string $key): void
{
    if (Validators::is($value, 'int|string')) {
        $scalar = $value;
    } else {
        $rest = $value;
    }
    if (Validators::is($value, '?list')) {
        $list = $value;
    }
    if (Validators::is($key, 'int:1..10')) {
        $ranged = $key;
    } else {
        $other = $key;
    }
    if (Validators::is($value, 'unicode')) {
        $unicode = $value;
    }
    if (Validators::is($value, Account::class)) {
        $account = $value;
    }
    if (Validators::isNumericInt($value)) {
        $numericInt = $value;
    }
    if (Arrays::isList($value)) {
        $arrayList = $value;
    }
    if (Validators::isEmail($text)) {
        $email = $text;
    }
    Validators::assert($value, 'float');
    $asserted = $value;
}

function helpers(int|false $found, bool $flag, string $plain): void
{
    $nullable = Helpers::falseToNull($found);
    $flagged = Helpers::falseToNull($flag);
    $kept = Helpers::falseToNull($plain);
}

function magic(Account $account, Html $html, Row $row, ActiveRow $active): void
{
    $name = $account->name;
    $isActive = $account->active;
    $none = $account->missing;
    $login = $account->onLogin($account);
    $element = $html->setHref('/');
    $added = Html::el('div')->addClass('x');
    $attribute = $html->getHref();
    $crate = $html->anything;
    $column = $row->title;
    $field = $active->title;
}
