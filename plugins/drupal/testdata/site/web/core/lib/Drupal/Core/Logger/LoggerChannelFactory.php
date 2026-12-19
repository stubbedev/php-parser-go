<?php

namespace Drupal\Core\Logger;

class LoggerChannelFactory {

  public function get(string $channel): LoggerChannelInterface {
    return new LoggerChannel();
  }

  public static function create(): LoggerChannel {
    return new LoggerChannel();
  }

}
