<?php

namespace Drupal\Core\Form;

interface FormStateInterface {

  public function getValue(string $key): mixed;

}
