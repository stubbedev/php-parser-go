<?php

namespace Drupal\node;

use Drupal\Core\Entity\RevisionableStorageInterface;

interface NodeStorageInterface extends RevisionableStorageInterface {

  public function countDefaultLanguageRevisions(NodeInterface $node): int;

}
