<?php

declare(strict_types=1);

define('ABSPATH', '/');
define('WP_CONTENT_DIR', sprintf('%swp-content', ABSPATH));
define('WP_DEBUG', true);
define('MINUTE_IN_SECONDS', 60);
define('HOUR_IN_SECONDS', 60 * MINUTE_IN_SECONDS);
define('EB_IN_BYTES', 1152921504606846976);
define('ZB_IN_BYTES', 1024 * EB_IN_BYTES);
define('EP_ALL', EP_NONE | 1);
define('EP_NONE', 0);
define('OBJECT', 'OBJECT');
