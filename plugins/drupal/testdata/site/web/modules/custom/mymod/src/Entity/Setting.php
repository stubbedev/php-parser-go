<?php

namespace Drupal\mymod\Entity;

use Drupal\Core\Config\Entity\ConfigEntityBase;

/**
 * @ConfigEntityType(
 *   id = "mymod_setting",
 *   label = @Translation("Setting"),
 *   handlers = {
 *     "storage" = "\Drupal\mymod\SettingStorage",
 *   },
 * )
 */
abstract class Setting extends ConfigEntityBase {
}
