<?php

namespace Drupal\Core\Entity;

abstract class ContentEntityBase implements ContentEntityInterface {

  public function &__get($name) {
    throw new \LogicException($name);
  }

  public function __set($name, $value) {
    throw new \LogicException($name);
  }

}
