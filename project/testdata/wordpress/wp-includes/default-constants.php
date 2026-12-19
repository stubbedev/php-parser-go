<?php
function wp_initial_constants() {
    if (!defined('WP_CONTENT_DIR')) {
        define('WP_CONTENT_DIR', ABSPATH . 'wp-content');
    }
    if (!defined('WP_DEBUG')) {
        define('WP_DEBUG', false);
    }
}
