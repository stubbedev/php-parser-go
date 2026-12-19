<?php

namespace Drupal\Core\Entity;

class EntityAccessControlHandler implements EntityAccessControlHandlerInterface {

  public function access(EntityInterface $entity, $operation): bool {
    return $operation !== '';
  }

}
