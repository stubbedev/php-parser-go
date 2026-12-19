<?php

namespace Drupal\node;

use Drupal\Core\Entity\ContentEntityInterface;

interface NodeInterface extends ContentEntityInterface {

  public function getTitle(): string;

}
