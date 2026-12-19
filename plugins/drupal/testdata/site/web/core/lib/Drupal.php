<?php

use Drupal\Core\Entity\EntityTypeManagerInterface;
use Drupal\Core\Entity\Query\QueryInterface;
use Symfony\Component\DependencyInjection\ContainerInterface;

class Drupal {

  /**
   * @return mixed
   */
  public static function service($id) {
    return static::getContainer()->get($id);
  }

  public static function getContainer(): ContainerInterface {
    throw new \LogicException();
  }

  public static function entityTypeManager(): EntityTypeManagerInterface {
    return static::service('entity_type.manager');
  }

  public static function entityQuery(string $entity_type): QueryInterface {
    return static::entityTypeManager()->getStorage($entity_type)->getQuery();
  }

}
