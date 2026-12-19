<?php

namespace Drupal\node;

use Drupal\Core\Entity\EntityAccessControlHandler;

class NodeAccessControlHandler extends EntityAccessControlHandler {

  public function checkAllGrants(): bool {
    return TRUE;
  }

}
