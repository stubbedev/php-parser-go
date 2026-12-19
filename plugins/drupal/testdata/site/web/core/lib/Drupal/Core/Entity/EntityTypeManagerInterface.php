<?php

namespace Drupal\Core\Entity;

interface EntityTypeManagerInterface {

  /**
   * @return \Drupal\Core\Entity\EntityStorageInterface
   */
  public function getStorage($entity_type_id);

  /**
   * @return \Drupal\Core\Entity\EntityAccessControlHandlerInterface
   */
  public function getAccessControlHandler($entity_type_id);

  /**
   * @return \Drupal\Core\Entity\EntityViewBuilderInterface
   */
  public function getViewBuilder($entity_type_id);

}
