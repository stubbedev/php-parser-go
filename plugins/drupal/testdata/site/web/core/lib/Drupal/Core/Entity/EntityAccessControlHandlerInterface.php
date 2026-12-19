<?php

namespace Drupal\Core\Entity;

interface EntityAccessControlHandlerInterface {

  public function access(EntityInterface $entity, $operation): bool;

}
