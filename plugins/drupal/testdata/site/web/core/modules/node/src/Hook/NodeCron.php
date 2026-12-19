<?php

namespace Drupal\node\Hook;

use Drupal\Core\Hook\Attribute\Hook;

#[Hook('cron', method: 'run')]
class NodeCron {

  public function run($ignored): void {
  }

  public function other($reported): void {
  }

}
