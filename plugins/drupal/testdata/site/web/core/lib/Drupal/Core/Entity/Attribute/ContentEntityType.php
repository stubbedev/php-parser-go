<?php

namespace Drupal\Core\Entity\Attribute;

#[\Attribute(\Attribute::TARGET_CLASS)]
class ContentEntityType {

  public function __construct(public readonly string $id, public readonly array $handlers = [], public readonly mixed $label = NULL) {}

}
