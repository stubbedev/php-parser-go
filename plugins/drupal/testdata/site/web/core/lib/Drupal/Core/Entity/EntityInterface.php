<?php

namespace Drupal\Core\Entity;

interface EntityInterface {

  /**
   * @return string|int|null
   */
  public function id();

  /**
   * @return static|null
   */
  public static function load($id);

  /**
   * @return static
   */
  public static function create(array $values = []);

}
