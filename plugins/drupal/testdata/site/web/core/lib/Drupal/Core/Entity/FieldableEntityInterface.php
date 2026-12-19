<?php

namespace Drupal\Core\Entity;

use Drupal\Core\Field\FieldItemListInterface;

interface FieldableEntityInterface extends EntityInterface {

  public function get($field_name): FieldItemListInterface;

  public function hasField($field_name): bool;

}
