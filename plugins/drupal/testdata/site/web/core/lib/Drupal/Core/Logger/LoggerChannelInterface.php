<?php

namespace Drupal\Core\Logger;

interface LoggerChannelInterface {

  public function info(string $message): void;

}
