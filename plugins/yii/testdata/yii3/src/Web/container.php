<?php
namespace App\Web;

use App\Mail\MailerInterface;
use Psr\Container\ContainerInterface;
use Yiisoft\Cache\CacheInterface;
use Yiisoft\Di\Container;

function container(ContainerInterface $container, Container $di, string $id): void
{
    $mailer = $container->get(MailerInterface::class);
    $sent = $container->get(MailerInterface::class)->send(42);
    $smtp = $container->get('mailer.smtp');
    $backup = $container->get('mailer.backup');
    $cache = $container->get(CacheInterface::class);
    $defaultCache = $di->get('cache.default');
    $clock = $di->get('clock');
    $frozen = $di->get('clock.frozen');
    $lazy = $di->get('clock.lazy');
    $named = $container->get('App\Clock\SystemClock');
    $unknown = $container->get('nothing');
    $dynamic = $container->get($id);
}
