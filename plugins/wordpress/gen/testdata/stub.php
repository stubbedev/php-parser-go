<?php
/**
 * Generated stub declarations.
 * @see https://example.com
 */

namespace {
    /**
     * Retrieves a post.
     *
     * @global WP_Post $post Global post object.
     *
     * @param int    $post   Post ID.
     * @param string $output Optional. The return type.
     * @return WP_Post|array|null Type corresponding to $output.
     * @phpstan-param 'OBJECT'|'ARRAY_A' $output
     * @phpstan-return (
     *     $output is 'ARRAY_A' ? array<string, mixed>|null : WP_Post|null
     * )
     */
    function get_post($post = \null, $output = \OBJECT)
    {
    }
    /**
     * Plain function without typed tags.
     *
     * @global wpdb $wpdb WordPress database abstraction object.
     * @since 1.0.0
     */
    function plain()
    {
    }
    /**
     * @param mixed $thing
     * @param $broken
     * @phpstan-assert-if-true WP_Error $thing
     */
    function is_wp_error($thing, $broken = null)
    {
    }
    class wpdb
    {
        /**
         * Runs a query.
         *
         * @global wpdb $wpdb
         * @param string $query
         * @phpstan-return ($query is non-falsy-string ? list<stdClass> : null)
         */
        public function get_results($query = \null)
        {
        }
        /**
         * @return string
         */
        public function prepare()
        {
        }
    }
}
