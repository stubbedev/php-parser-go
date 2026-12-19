<?php

namespace Drupal\Core\Entity\Query;

interface QueryInterface {

  /**
   * @return $this
   */
  public function condition($field, $value = NULL, $operator = NULL);

  /**
   * @return $this
   */
  public function accessCheck($access_check = TRUE);

  /**
   * @return $this
   */
  public function range($start = NULL, $length = NULL);

  /**
   * @return $this
   */
  public function count();

  /**
   * @return int|array
   */
  public function execute();

}
