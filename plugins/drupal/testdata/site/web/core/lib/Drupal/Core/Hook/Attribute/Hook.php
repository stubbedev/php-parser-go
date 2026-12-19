<?php

namespace Drupal\Core\Hook\Attribute;

#[\Attribute(\Attribute::TARGET_CLASS | \Attribute::TARGET_METHOD | \Attribute::IS_REPEATABLE)]
class Hook {

  public function __construct(public string $hook, public string $method = '') {}

}
