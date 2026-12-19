<?php

namespace Drupal\mymod\Usage;

use Drupal\Core\Entity\EntityStorageInterface;
use Drupal\Core\Entity\EntityTypeManagerInterface;
use Drupal\node\Entity\Node;
use Drupal\node\NodeStorageInterface;

function entities(EntityTypeManagerInterface $manager, NodeStorageInterface $typed, EntityStorageInterface $generic, string $type): void {
  $nodeStorage = \Drupal::entityTypeManager()->getStorage('node');
  $userStorage = $manager->getStorage('user');
  $settingStorage = $manager->getStorage('mymod_setting');
  $formatStorage = $manager->getStorage('date_format');
  $unknownStorage = $manager->getStorage('nope');
  $dynamicStorage = $manager->getStorage($type);
  $node = $nodeStorage->load(1);
  $unchanged = $nodeStorage->loadUnchanged(1);
  $revision = $nodeStorage->loadRevision(1);
  $nodes = $nodeStorage->loadMultiple([1, 2]);
  $byProperties = $userStorage->loadByProperties(['name' => 'admin']);
  $created = $userStorage->create([]);
  $setting = $settingStorage->load('x');
  $settings = $settingStorage->loadMultiple();
  $format = $formatStorage->load('short');
  $typedNode = $typed->load(1);
  $genericEntity = $generic->load(1);
  $static = Node::load(1);
  $title = $node->getTitle();
  $chained = \Drupal::entityTypeManager()->getStorage('node')->create(['type' => 'page']);
}
