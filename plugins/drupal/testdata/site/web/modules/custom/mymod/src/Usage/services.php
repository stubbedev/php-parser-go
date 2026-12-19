<?php

namespace Drupal\mymod\Usage;

use Drupal\Core\Config\ConfigFactoryInterface;
use Symfony\Component\DependencyInjection\ContainerInterface;

function services(ContainerInterface $container, \Psr\Container\ContainerInterface $psr, string $id): void {
  $config = \Drupal::service('config.factory');
  $byInterface = \Drupal::service(ConfigFactoryInterface::class);
  $greeter = \Drupal::service('mymod.greeter');
  $alias = \Drupal::service('mymod.greeter_alias');
  $child = \Drupal::service('mymod.child');
  $byClass = \Drupal::service('Drupal\mymod\Greeter');
  $parent = \Drupal::service('logger.channel.default');
  $factory = \Drupal::service('logger.channel.php');
  $serviceFactory = \Drupal::service('logger.channel.cron');
  $staticFactory = \Drupal::service('logger.channel.static');
  $listed = \Drupal::service('logger.channel.listed');
  $flow = \Drupal::service('flow.service');
  $long = \Drupal::service('aliased.long');
  $quoted = \Drupal::service('double.quoted');
  $parameter = \Drupal::service('logger.channel.parameter');
  $missing = \Drupal::service('missing.class');
  $cycle = \Drupal::service('cycle.a');
  $unknown = \Drupal::service('no.such.service');
  $dynamic = \Drupal::service($id);
  $fromContainer = $container->get('entity_type.manager');
  $fromPsr = $psr->get('node.grant_storage');
  $viaContainer = \Drupal::getContainer()->get('mymod.greeter');
  $greeting = $greeter->greet('x');
  $wrong = \Drupal::service('mymod.greeter')->greet(1);
  $nope = \Drupal::service('mymod.greeter')->missing();
}
