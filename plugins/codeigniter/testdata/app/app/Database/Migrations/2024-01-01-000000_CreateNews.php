<?php

namespace App\Database\Migrations;

use CodeIgniter\Database\Migration;

class CreateNews extends Migration
{
    public function up()
    {
        $this->forge->addField('id');
        $this->forge->addField([
            'title' => ['type' => 'VARCHAR', 'constraint' => 128],
            'body' => ['type' => 'TEXT', 'null' => true],
            'views' => ['type' => 'INT', 'unsigned' => true],
            'score' => ['type' => 'DOUBLE', 'null' => true],
            'published' => ['type' => 'TINYINT'],
            'tags' => ['type' => 'TEXT'],
            'created_at' => ['type' => 'DATETIME', 'null' => true],
        ]);
        $this->forge->createTable('news');

        $this->forge->addField([
            'id' => ['type' => 'INT', 'auto_increment' => true],
            'email' => ['type' => 'VARCHAR', 'constraint' => 255],
            'nickname' => ['type' => 'VARCHAR', 'null' => true],
        ]);
        $this->forge->createTable('users', true);
    }

    public function down()
    {
    }
}
