<?php
/**
 * Plugin Name: Demo
 */

function demo_core(int $id, wpdb $db): void
{
    $post = get_post($id);
    $row = get_post($id, ARRAY_A);
    $now = current_time('timestamp');
    $mysql = current_time('mysql');
    $objects = $db->get_results('SELECT 1');
    $arrays = $db->get_results('SELECT 1', ARRAY_A);
    $title = apply_filters('the_title', null, $id);
    $count = apply_filters('demo_count', 3);
}

function demo_core_errors(): int
{
    $result = wp_insert_post(['post_title' => 'x'], true);
    if (is_wp_error($result)) {
        $message = $result->get_error_message();
        return 0;
    }
    $id = $result;
    return $id;
}

function demo_core_die(?WP_Post $post): string
{
    if ($post === null) {
        wp_die('missing');
    }
    $title = $post->post_title;
    return $title;
}
