<?php

namespace Drupal\Core\Datetime\Entity;

use Drupal\Core\Config\Entity\ConfigEntityBase;
use Drupal\Core\Entity\Attribute\ConfigEntityType;

#[ConfigEntityType(
  id: 'date_format',
  label: new \stdClass(),
)]
abstract class DateFormat extends ConfigEntityBase {
}
