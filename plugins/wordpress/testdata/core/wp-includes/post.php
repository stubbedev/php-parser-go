<?php

/**
 * @param int|WP_Post|null $post
 * @param string           $output
 * @param string           $filter
 * @return WP_Post|array|null
 */
function get_post($post = null, $output = OBJECT, $filter = 'raw')
{
    return null;
}

/**
 * @param array $postarr
 * @param bool  $wp_error
 * @return int|WP_Error
 */
function wp_insert_post($postarr, $wp_error = false)
{
    return 0;
}

/**
 * @param WP_Post $post
 * @return string
 */
function get_the_demo_title($post)
{
    /**
     * Filters the post title.
     *
     * @param string $title The post title.
     * @param int    $id    The post ID.
     */
    return apply_filters('the_title', $post->post_title, 0);
}
