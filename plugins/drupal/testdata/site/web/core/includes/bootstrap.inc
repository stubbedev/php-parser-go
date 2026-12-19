<?php

/**
 * @return string
 */
function t($string, array $args = []) {
  return strtr($string, $args);
}
