<?php

namespace Drupal\Core\Entity;

interface EntityStorageInterface {

  /**
   * @return \Drupal\Core\Entity\EntityInterface|null
   */
  public function load($id);

  /**
   * @return \Drupal\Core\Entity\EntityInterface|null
   */
  public function loadUnchanged($id);

  /**
   * @return \Drupal\Core\Entity\EntityInterface[]
   */
  public function loadMultiple(?array $ids = NULL);

  /**
   * @return \Drupal\Core\Entity\EntityInterface[]
   */
  public function loadByProperties(array $values = []);

  /**
   * @return \Drupal\Core\Entity\EntityInterface
   */
  public function create(array $values = []);

  /**
   * @return \Drupal\Core\Entity\Query\QueryInterface
   */
  public function getQuery($conjunction = 'AND');

}
