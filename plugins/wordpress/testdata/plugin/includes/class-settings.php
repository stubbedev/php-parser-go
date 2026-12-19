<?php

namespace Demo;

use WP_Term as Term;

class Settings
{
    public function terms(): void
    {
        /**
         * Filters the settings term.
         *
         * @param Term|null $term The term.
         */
        $term = apply_filters('demo_settings_term', null);
        $label = apply_filters('demo_title', 'fallback');
    }
}
