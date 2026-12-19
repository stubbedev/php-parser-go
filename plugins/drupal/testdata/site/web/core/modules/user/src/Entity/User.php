<?php

namespace Drupal\user\Entity;

use Drupal\Core\Entity\ContentEntityBase;
use Drupal\user\UserInterface;

/**
 * Defines the user entity class.
 *
 * @ContentEntityType(
 *   id = "user",
 *   label = @Translation("User"),
 *   handlers = {
 *     "access" = "Drupal\user\UserAccessControlHandler",
 *     "form" = {
 *       "default" = "Drupal\user\ProfileForm",
 *     },
 *   },
 *   entity_keys = {
 *     "id" = "uid",
 *   },
 * )
 */
abstract class User extends ContentEntityBase implements UserInterface {
}
