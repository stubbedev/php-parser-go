<?php

namespace Drupal\mymod\Usage;

use Drupal\Core\Entity\EntityTypeManagerInterface;

function queries(EntityTypeManagerInterface $manager): void {
  $query = $manager->getStorage('node')->getQuery();
  $ids = $query->accessCheck(TRUE)->condition('status', 1)->execute();
  $count = $manager->getStorage('node')->getQuery()->accessCheck(FALSE)->count()->execute();
  $configIds = $manager->getStorage('mymod_setting')->getQuery()->execute();
  $legacy = \Drupal::entityQuery('user')->condition('uid', 1)->range(0, 1)->execute();
  $grants = $manager->getAccessControlHandler('node')->checkAllGrants();
  $access = $manager->getAccessControlHandler('user');
  $viewBuilder = $manager->getViewBuilder('node');
  $plain = \Drupal::entityQuery('unknown')->execute();
}
