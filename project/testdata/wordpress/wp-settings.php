<?php
define('WPINC', 'wp-includes');
if (!defined('WPLANG')) {
    define('WPLANG', '');
}
require ABSPATH . WPINC . '/default-constants.php';
wp_initial_constants();
