<?php

namespace Drupal\node\Hook;

use Drupal\Core\Hook\Attribute\Hook;
use Drupal\node\NodeInterface;

class NodeHooks {

  #[Hook('node_access')]
  public function access(NodeInterface $node, $operation, $account): string {
    return $operation;
  }

  public function helper(NodeInterface $node, $unused): string {
    return $node->getTitle();
  }

}
