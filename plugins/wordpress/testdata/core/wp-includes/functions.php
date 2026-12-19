<?php

/**
 * @param string|WP_Error $message
 * @param string|int      $title
 * @param string|array|int $args
 */
function wp_die($message = '', $title = '', $args = array())
{
    die();
}

/**
 * @param string   $type
 * @param int|bool $gmt
 * @return int|string
 */
function current_time($type, $gmt = 0)
{
    return 0;
}
