<?php

namespace Drupal\node\Entity;

use Drupal\Core\Entity\Attribute\ContentEntityType;
use Drupal\Core\Entity\ContentEntityBase;
use Drupal\node\NodeAccessControlHandler;
use Drupal\node\NodeInterface;
use Drupal\node\NodeStorage;

#[ContentEntityType(
  id: 'node',
  label: new \stdClass(),
  handlers: [
    'storage' => NodeStorage::class,
    'access' => NodeAccessControlHandler::class,
    'list_builder' => 'Drupal\node\NodeListBuilder',
    'form' => ['default' => NodeStorage::class],
  ],
)]
abstract class Node extends ContentEntityBase implements NodeInterface {

  public $in_preview = NULL;

}
