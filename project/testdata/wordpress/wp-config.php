<?php
define('DB_NAME', 'wordpress');
define('WP_CONTENT_DIR', '/srv/content');
if (!defined('ABSPATH')) {
    define('ABSPATH', __DIR__ . '/');
}
require_once ABSPATH . 'wp-settings.php';
