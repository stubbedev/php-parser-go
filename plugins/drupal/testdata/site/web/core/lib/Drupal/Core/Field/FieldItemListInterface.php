<?php

namespace Drupal\Core\Field;

interface FieldItemListInterface {

  public function getValue(): array;

  public function first(): ?FieldItemInterface;

}
