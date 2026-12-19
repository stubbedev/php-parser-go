<?php

namespace Drupal\mymod\Usage;

use Drupal\Core\Config\Entity\ConfigEntityInterface;
use Drupal\Core\Entity\EntityInterface;
use Drupal\Core\Field\FieldItemInterface;
use Drupal\node\Entity\Node;
use Drupal\node\NodeInterface;

function fields(NodeInterface $node, Node $concrete, EntityInterface $entity, FieldItemInterface $item, ConfigEntityInterface $config): void {
  $list = $node->field_tags;
  $value = $node->field_tags->value;
  $target = $node->field_tags->target_id;
  $got = $node->get('field_tags');
  $gotValue = $node->get('field_tags')->value;
  $first = $node->field_tags->first();
  $declared = $concrete->in_preview;
  $magic = $concrete->body;
  $itemValue = $item->value;
  $node->field_tags = 'new';
  $anyEntity = $entity->field_x;
  $noFields = $config->field_x;
}
