<?php

// Oopsdex example: A variable is put directly into an SQL query (WordPress)
//
// Open this file in VS Code with the Oopsdex extension. The get_results line
// below is underlined. Move the mouse over it to read why:
// a name like "x' OR 1=1 -- " changes the query and returns every row.

function find_members() {
    global $wpdb;
    $name = wp_unslash($_GET['name']);
    $rows = $wpdb->get_results("SELECT * FROM {$wpdb->prefix}members WHERE name = '$name'");
    wp_send_json($rows);
}

add_action('wp_ajax_find_members', 'find_members');
