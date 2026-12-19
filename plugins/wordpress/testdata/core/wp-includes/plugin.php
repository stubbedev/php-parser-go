<?php

/**
 * @param string $hook_name
 * @param mixed  $value
 * @param mixed  ...$args
 * @return mixed
 */
function apply_filters($hook_name, $value, ...$args)
{
    return $value;
}

/**
 * @param string $hook_name
 * @param array  $args
 * @return mixed
 */
function apply_filters_ref_array($hook_name, $args)
{
    return $args[0];
}

/**
 * @param string   $hook_name
 * @param callable $callback
 * @param int      $priority
 * @param int      $accepted_args
 * @return true
 */
function add_filter($hook_name, $callback, $priority = 10, $accepted_args = 1)
{
    return true;
}

/**
 * @param string   $hook_name
 * @param callable $callback
 * @param int      $priority
 * @param int      $accepted_args
 * @return true
 */
function add_action($hook_name, $callback, $priority = 10, $accepted_args = 1)
{
    return add_filter($hook_name, $callback, $priority, $accepted_args);
}
