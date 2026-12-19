<?php

namespace Drupal\Core\Entity;

interface RevisionableStorageInterface extends EntityStorageInterface {

  /**
   * @return \Drupal\Core\Entity\EntityInterface|null
   */
  public function loadRevision($revision_id);

}
