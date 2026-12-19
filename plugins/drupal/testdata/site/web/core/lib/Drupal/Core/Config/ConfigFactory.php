<?php

namespace Drupal\Core\Config;

class ConfigFactory implements ConfigFactoryInterface {

  public function getEditable(string $name): object {
    return new \stdClass();
  }

}
