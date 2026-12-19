<?php

namespace Drupal\Core\Config;

interface ConfigFactoryInterface {

  public function getEditable(string $name): object;

}
