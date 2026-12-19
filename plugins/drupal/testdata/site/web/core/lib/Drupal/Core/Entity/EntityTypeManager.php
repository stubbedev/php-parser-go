<?php

namespace Drupal\Core\Entity;

class EntityTypeManager implements EntityTypeManagerInterface {

  public function getStorage($entity_type_id) {
    throw new \LogicException($entity_type_id);
  }

  public function getAccessControlHandler($entity_type_id) {
    throw new \LogicException($entity_type_id);
  }

  public function getViewBuilder($entity_type_id) {
    throw new \LogicException($entity_type_id);
  }

}
